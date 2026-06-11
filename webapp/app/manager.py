"""DemoManager — owns the demo lifecycle, child processes, and verification.

Lifecycle:

    IDLE -> STARTING_DB -> STARTING_CONSUMER -> STARTING_PRODUCER -> RUNNING
                                                                       |
    STOPPED <- VERIFYING <- STOPPING <--------------------------------- (stop)

Any failure transitions to ERROR with a message. ``stop`` is idempotent.

Process handling honours the demo's footguns:
  * consumer is started and gated on its replication slot going *active* before
    the producer launches (a slot does not back-fill);
  * each long-running service runs in its own process group (``start_new_session``)
    so the whole tree is signalled, never just the ``go run`` wrapper;
  * the consumer is stopped with SIGINT (graceful) so it drops its slot, only
    escalating to SIGKILL on timeout.
"""

from __future__ import annotations

import asyncio
import os
import re
import signal
import subprocess
import time
from dataclasses import dataclass, field
from enum import Enum
from pathlib import Path

from . import db
from .config import config


class State(str, Enum):
    IDLE = "IDLE"
    STARTING_DB = "STARTING_DB"
    STARTING_CONSUMER = "STARTING_CONSUMER"
    STARTING_PRODUCER = "STARTING_PRODUCER"
    RUNNING = "RUNNING"
    STOPPING = "STOPPING"
    VERIFYING = "VERIFYING"
    STOPPED = "STOPPED"
    ERROR = "ERROR"


START_ALLOWED_FROM = {State.IDLE, State.STOPPED, State.ERROR}

# Fallback scan for stray demo processes (catches the go-run orphan binary).
PROC_PATTERN = re.compile(r"(cmd/(consumer|producer)|exe/(consumer|producer)|/(consumer|producer)\b)")

RUN_DIR = config.repo_root / ".demo-run"


@dataclass
class Service:
    name: str  # "consumer" | "producer"
    proc: subprocess.Popen | None = None
    pgid: int | None = None
    log_path: Path | None = None

    @property
    def running(self) -> bool:
        return self.proc is not None and self.proc.poll() is None


@dataclass
class ManagerState:
    state: State = State.IDLE
    message: str = "idle"
    since: float = field(default_factory=time.time)
    last_verification: dict | None = None


class DemoManager:
    def __init__(self) -> None:
        self._lock = asyncio.Lock()
        self._state = ManagerState()
        self.consumer = Service("consumer")
        self.producer = Service("producer")
        # Notified on every state change so the SSE stream can push promptly.
        self.changed = asyncio.Event()
        # In-flight blocking `make` (up/down/clean), tracked so it can be killed
        # if the server shuts down mid-run; and the background start task, so a
        # stop arriving during startup can cancel it.
        self._make_proc: subprocess.Popen | None = None
        self._start_task: asyncio.Task | None = None
        # Listener-outage toggle: when True the consumer group is SIGSTOP'd.
        self._consumer_paused = False

    # ---- state helpers -------------------------------------------------

    @property
    def snapshot(self) -> dict:
        s = self._state
        return {
            "state": s.state.value,
            "message": s.message,
            "since": s.since,
            "consumer_running": self.consumer.running,
            "producer_running": self.producer.running,
            "consumer_paused": self._consumer_paused,
            "verification": s.last_verification,
        }

    def _set(self, state: State, message: str) -> None:
        self._state.state = state
        self._state.message = message
        self._state.since = time.time()
        self.changed.set()

    # ---- subprocess plumbing ------------------------------------------

    async def _run_make(self, target: str, timeout: int | None = None) -> subprocess.CompletedProcess:
        """Run a blocking make target, tracked so it can be killed on shutdown.

        Launched in its own session (process group) and recorded in
        ``self._make_proc`` so ``_kill_make`` can tear down the whole
        ``make`` -> ``docker compose`` tree if the server stops mid-run.
        """
        proc = subprocess.Popen(
            ["make", target],
            cwd=config.repo_root,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            start_new_session=True,
        )
        self._make_proc = proc
        try:
            out, err = await asyncio.to_thread(proc.communicate, timeout=timeout)
            return subprocess.CompletedProcess(proc.args, proc.returncode, out, err)
        except subprocess.TimeoutExpired:
            self._kill_make()
            raise
        finally:
            self._make_proc = None

    def _kill_make(self) -> None:
        """Kill an in-flight blocking make (and its docker compose child group)."""
        p = self._make_proc
        if p is None or p.poll() is not None:
            return
        try:
            os.killpg(os.getpgid(p.pid), signal.SIGTERM)
        except (ProcessLookupError, PermissionError):
            pass

    def _launch_service(self, svc: Service, target: str) -> None:
        RUN_DIR.mkdir(exist_ok=True)
        svc.log_path = RUN_DIR / f"{svc.name}.log"
        logf = open(svc.log_path, "wb")
        # start_new_session=True -> child is a process-group leader; we signal
        # the whole group, so the go-run wrapper AND its compiled child die.
        svc.proc = subprocess.Popen(
            ["make", target],
            cwd=config.repo_root,
            stdout=logf,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        svc.pgid = os.getpgid(svc.proc.pid)

    def _signal_group(self, svc: Service, sig: int) -> None:
        if svc.pgid is None:
            return
        try:
            os.killpg(svc.pgid, sig)
        except ProcessLookupError:
            pass  # group already gone
        except PermissionError:
            pass  # pgid recycled to a group we don't own — our processes are gone

    @staticmethod
    def _group_alive(pgid: int | None) -> bool:
        """True if any process in ``pgid`` still exists.

        Liveness must be judged on the whole group, not ``svc.proc`` (the ``make``
        wrapper): ``make`` -> ``go run`` exits the instant it forwards SIGINT, but
        the compiled binary it spawned lives on in the same group. Polling the
        wrapper alone reports a clean stop while that child is orphaned — exactly
        the ``go run`` footgun the demo warns about. ``killpg(pgid, 0)`` signals
        nothing and raises ProcessLookupError only when the group is truly empty.
        """
        if pgid is None:
            return False
        try:
            os.killpg(pgid, 0)
            return True
        except ProcessLookupError:
            return False
        except PermissionError:
            # The pgid now belongs to a group we don't own — our children fully
            # exited and the kernel recycled the id. Our processes are gone, and
            # signalling it would (rightly) raise EPERM, so report it as gone.
            return False

    async def _stop_service(self, svc: Service, timeout: int) -> bool:
        """SIGINT the group, wait, escalate to SIGKILL. Returns True if graceful.

        Waits on the whole process group emptying — not just the ``make`` wrapper —
        so the consumer's slot-drop actually completes and no compiled child is
        left behind.
        """
        if svc.pgid is None or not self._group_alive(svc.pgid):
            return True
        # If the group was paused (SIGSTOP) it can't act on SIGINT until
        # continued; SIGCONT first. Harmless for a running group.
        self._signal_group(svc, signal.SIGCONT)
        self._signal_group(svc, signal.SIGINT)
        deadline = time.time() + timeout
        while time.time() < deadline:
            if not self._group_alive(svc.pgid):
                await self._reap(svc)
                return True
            await asyncio.sleep(0.25)
        # Timed out — hard kill the whole group, then confirm it drained.
        self._signal_group(svc, signal.SIGKILL)
        kill_deadline = time.time() + 5
        while time.time() < kill_deadline and self._group_alive(svc.pgid):
            await asyncio.sleep(0.1)
        await self._reap(svc)
        return False

    async def _reap(self, svc: Service) -> None:
        """Reap the wrapper so it doesn't linger as a zombie."""
        if svc.proc is None:
            return
        try:
            await asyncio.to_thread(svc.proc.wait, 5)
        except Exception:  # noqa: BLE001
            pass

    # ---- start ---------------------------------------------------------

    async def start(self, wipe: bool = False) -> dict:
        async with self._lock:
            if self._state.state not in START_ALLOWED_FROM:
                return {"ok": False, "state": self._state.state.value,
                        "message": f"cannot start from {self._state.state.value}"}
            self._set(State.STARTING_DB,
                      "wiping data volumes…" if wipe else "starting databases (make up)…")

        # Record this task so a stop arriving mid-startup can cancel it.
        self._start_task = asyncio.current_task()
        # Run the heavy lifting outside the lock so the SSE stream keeps flowing,
        # but guard re-entry with a simple state check.
        try:
            await self._do_start(wipe)
            return {"ok": True, "state": self._state.state.value, "message": self._state.message}
        except asyncio.CancelledError:
            # stop() cancelled startup; it will signal/clean any launched procs
            # and any in-flight `make`. Don't mark ERROR — stop owns the state now.
            self._kill_make()
            raise
        except Exception as exc:  # noqa: BLE001
            self._set(State.ERROR, f"start failed: {exc}")
            return {"ok": False, "state": State.ERROR.value, "message": str(exc)}
        finally:
            self._start_task = None

    async def _do_start(self, wipe: bool = False) -> None:
        # 0. Optional fresh start: wipe both data volumes so the target is built
        #    from an empty database, entirely from the WAL stream.
        if wipe:
            self._set(State.STARTING_DB, "wiping data volumes (make clean)…")
            clean = await self._run_make("clean", 120)
            if clean.returncode != 0:
                raise RuntimeError(
                    f"make clean failed: {clean.stderr.strip() or clean.stdout.strip()}"
                )

        # 1. Databases (blocks on healthchecks via `make up` -> `make wait`).
        self._set(State.STARTING_DB, "starting databases (make up)…")
        up = await self._run_make("up", 180)
        if up.returncode != 0:
            raise RuntimeError(f"make up failed: {up.stderr.strip() or up.stdout.strip()}")

        # 2. Consumer — must be streaming before the producer writes.
        self._set(State.STARTING_CONSUMER, "starting consumer (make consumer)…")
        self._consumer_paused = False
        self._launch_service(self.consumer, "consumer")

        # Gate on the slot going active rather than a fixed sleep.
        deadline = time.time() + config.consumer_ready_timeout_s
        while True:
            if not self.consumer.running:
                tail = self._log_tail(self.consumer)
                raise RuntimeError(f"consumer exited during startup:\n{tail}")
            if await db.slot_active():
                break
            if time.time() > deadline:
                tail = self._log_tail(self.consumer)
                raise RuntimeError(
                    f"consumer slot '{config.slot}' not active after "
                    f"{config.consumer_ready_timeout_s}s:\n{tail}"
                )
            self._set(State.STARTING_CONSUMER, "waiting for replication slot to go active…")
            await asyncio.sleep(0.5)

        # 3. Producer.
        self._set(State.STARTING_PRODUCER, "starting producer (make producer)…")
        self._launch_service(self.producer, "producer")
        await asyncio.sleep(0.5)
        if not self.producer.running:
            tail = self._log_tail(self.producer)
            raise RuntimeError(f"producer exited during startup:\n{tail}")

        self._set(State.RUNNING, "running — streaming changes")

    # ---- pause / resume (listener-outage demo) -------------------------

    async def pause_consumer(self) -> dict:
        """Freeze the consumer group (SIGSTOP) to simulate a listener outage.

        The slot stays alive and retains WAL while the producer keeps writing,
        so the target falls behind (OUT OF SYNC) but loses nothing — resume
        replays the backlog. Nothing is dropped; this is not a real shutdown.
        """
        async with self._lock:
            if self._state.state != State.RUNNING:
                return {"ok": False, "message": f"cannot pause from {self._state.state.value}"}
            if not self.consumer.running:
                return {"ok": False, "message": "consumer not running"}
            if self._consumer_paused:
                return {"ok": True, "paused": True, "message": "already paused"}
            self._signal_group(self.consumer, signal.SIGSTOP)
            self._consumer_paused = True
            self._set(State.RUNNING,
                      "listener PAUSED — WAL accumulating in slot (resume to catch up)")
        return {"ok": True, "paused": True}

    async def resume_consumer(self) -> dict:
        """Wake the frozen consumer (SIGCONT); it drains the buffered WAL."""
        async with self._lock:
            if not self._consumer_paused:
                return {"ok": True, "paused": False, "message": "not paused"}
            self._signal_group(self.consumer, signal.SIGCONT)
            self._consumer_paused = False
            self._set(State.RUNNING, "listener resumed — catching up on buffered WAL")
        return {"ok": True, "paused": False}

    # ---- stop ----------------------------------------------------------

    async def stop(self) -> dict:
        # Cancel an in-flight start (e.g. server shutting down mid `make up`) and
        # kill any blocking make it left running, before acquiring the lock —
        # start() holds the lock only briefly, but its background task may be
        # awaiting `make up`, which we must interrupt to make progress.
        task = self._start_task
        if task is not None and not task.done():
            self._kill_make()
            task.cancel()
            try:
                await task
            except (asyncio.CancelledError, Exception):  # noqa: BLE001
                pass
        # Belt and braces: kill any make still in flight from any path.
        self._kill_make()

        async with self._lock:
            self._consumer_paused = False
            self._set(State.STOPPING, "stopping demo services…")

        # Producer first (stop writes), then consumer gracefully so it drops the slot.
        self._set(State.STOPPING, "stopping producer…")
        await self._stop_service(self.producer, config.producer_stop_timeout_s)

        self._set(State.STOPPING, "stopping consumer (graceful, dropping slot)…")
        consumer_graceful = await self._stop_service(self.consumer, config.graceful_stop_timeout_s)

        self._set(State.STOPPING, "tearing down containers (make down)…")
        teardown = "clean" if config.include_clean else "down"
        down = await self._run_make(teardown, 120)

        self._set(State.VERIFYING, "verifying no demo processes remain…")
        verification = await self._verify(consumer_graceful, down)
        self._state.last_verification = verification

        # Demo over — erase the per-run log files. Services are stopped, so the
        # only open handles were the children's inherited fds, now closed.
        self._erase_logs()

        self._set(State.STOPPED, "stopped" if verification["ok"] else "stopped with warnings")
        return {"state": State.STOPPED.value, "verification": verification}

    def _erase_logs(self) -> None:
        for svc in (self.consumer, self.producer):
            if svc.log_path is not None:
                try:
                    svc.log_path.unlink(missing_ok=True)
                except OSError:
                    pass
                svc.log_path = None

    async def _verify(self, consumer_graceful: bool, down: subprocess.CompletedProcess) -> dict:
        warnings: list[str] = []

        # 1. No demo containers.
        containers = await asyncio.to_thread(self._list_containers)
        if containers:
            warnings.append(f"containers still present: {', '.join(containers)}")

        # 2/3. No demo processes + handles reaped. Judge on the whole group, not
        # svc.running (the make wrapper) — the orphaned compiled child lives on in
        # the group after the wrapper exits.
        for svc in (self.consumer, self.producer):
            if self._group_alive(svc.pgid):
                warnings.append(f"{svc.name} process group still running (pgid {svc.pgid})")
        processes = await asyncio.to_thread(self._scan_processes)
        if processes:
            warnings.append(f"stray demo processes: {processes}")

        # 4. No leftover slot (best effort; None = source down, which is fine).
        slot_present = await db.slot_present()
        if slot_present is True:
            warnings.append(
                f"replication slot '{config.slot}' still present — run `make drop-slot`"
            )
        if not consumer_graceful:
            warnings.append("consumer required SIGKILL; slot may be orphaned")
        if down.returncode != 0:
            warnings.append(f"teardown make exited {down.returncode}: {down.stderr.strip()}")

        ok = not warnings
        return {
            "ok": ok,
            "containers": containers,
            "processes": processes,
            "slot_present": slot_present,
            "warnings": warnings,
        }

    # ---- introspection helpers ----------------------------------------

    def _list_containers(self) -> list[str]:
        try:
            out = subprocess.run(
                ["docker", "ps", "-a", "--filter", f"name={config.container_filter}",
                 "--format", "{{.Names}}"],
                capture_output=True, text=True, timeout=15,
            )
            return [ln for ln in out.stdout.splitlines() if ln.strip()]
        except Exception:  # noqa: BLE001
            return []

    def _scan_processes(self) -> list[str]:
        """Fallback pattern scan for stray consumer/producer procs."""
        try:
            out = subprocess.run(
                ["pgrep", "-fl", "consumer|producer"],
                capture_output=True, text=True, timeout=10,
            )
        except Exception:  # noqa: BLE001
            return []
        hits = []
        own_pid = str(os.getpid())
        for ln in out.stdout.splitlines():
            parts = ln.split(maxsplit=1)
            pid = parts[0] if parts else ""
            # Skip our own webapp/uvicorn, the scan itself, and shell/grep lines
            # that merely mention "producer"/"consumer" in their text (e.g. a
            # `pgrep ... producer` or an `echo "...consumer..."`) rather than
            # being an actual demo binary.
            if pid == own_pid:
                continue
            if "uvicorn" in ln or "webapp" in ln:
                continue
            if any(tok in ln for tok in ("pgrep", "grep ", "/grep", " echo ", "echo \"")):
                continue
            if PROC_PATTERN.search(ln) or "go run ./cmd/" in ln:
                hits.append(ln.strip())
        return hits

    def _log_tail(self, svc: Service, lines: int = 20) -> str:
        if not svc.log_path or not svc.log_path.exists():
            return "(no log)"
        try:
            data = svc.log_path.read_text(errors="replace").splitlines()
            return "\n".join(data[-lines:])
        except Exception:  # noqa: BLE001
            return "(log unreadable)"

    def log_tails(self) -> dict[str, str]:
        return {
            "consumer": self._log_tail(self.consumer, 8),
            "producer": self._log_tail(self.producer, 8),
        }


manager = DemoManager()
