"""FastAPI entrypoint: routes, SSE stream, and a single shared poll loop.

Run with:  uvicorn app.main:app --port 8000   (from the webapp/ directory)
"""

from __future__ import annotations

import asyncio
import json
import os
import signal
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI
from fastapi.responses import FileResponse, HTMLResponse, JSONResponse, StreamingResponse
from fastapi.staticfiles import StaticFiles
from starlette.requests import Request

from . import db
from .config import config
from .manager import State, manager

APP_DIR = Path(__file__).resolve().parent
INDEX_HTML = APP_DIR / "templates" / "index.html"
LOGS_HTML = APP_DIR / "templates" / "logs.html"


def _sse(event: str, data: dict) -> str:
    return f"event: {event}\ndata: {json.dumps(data, default=str)}\n\n"


async def _sleep_or_shutdown(seconds: float) -> None:
    """Sleep, but wake immediately if the server is shutting down."""
    try:
        await asyncio.wait_for(_shutdown.wait(), timeout=seconds)
    except asyncio.TimeoutError:
        pass


@asynccontextmanager
async def lifespan(app: FastAPI):
    # On server shutdown, make sure the demo is torn down (no orphans).
    yield
    # Tell open SSE streams to finish so uvicorn's graceful shutdown can
    # complete without waiting on the infinite /events generator.
    _shutdown.set()
    if manager.snapshot["state"] not in (State.IDLE.value, State.STOPPED.value):
        try:
            await manager.stop()
        except Exception:  # noqa: BLE001
            pass


# Set during lifespan shutdown to unblock long-lived SSE connections.
_shutdown = asyncio.Event()

app = FastAPI(title="WAL Demo Console", lifespan=lifespan)
app.mount("/static", StaticFiles(directory=str(APP_DIR / "static")), name="static")


@app.get("/", response_class=HTMLResponse)
async def index():
    return FileResponse(INDEX_HTML)


@app.get("/logs", response_class=HTMLResponse)
async def logs():
    """Standalone logs view — same /events stream, log panes only. Pop-out window."""
    return FileResponse(LOGS_HTML)


@app.post("/api/start")
async def api_start(wipe: bool = False):
    if manager.snapshot["state"] not in {s.value for s in (State.IDLE, State.STOPPED, State.ERROR)}:
        return JSONResponse(
            {"ok": False, "state": manager.snapshot["state"], "message": "already running"},
            status_code=409,
        )
    # Kick off the sequence in the background; progress is streamed over /events.
    # wipe=true runs `make clean` first so the target builds from an empty DB.
    asyncio.create_task(manager.start(wipe=wipe))
    await asyncio.sleep(0)  # let the first state transition land
    return JSONResponse(manager.snapshot, status_code=202)


def _request_server_exit() -> None:
    """Trigger the console's own graceful shutdown.

    SIGINT to our PID fires _Server.handle_exit (see __main__.py): it sets
    _shutdown to unblock SSE streams and tells uvicorn to exit. Lifespan shutdown
    still runs, but skips its teardown because the demo is already STOPPED.
    """
    os.kill(os.getpid(), signal.SIGINT)


@app.post("/api/stop")
async def api_stop():
    result = await manager.stop()
    # The demo is down — terminate the console too. Defer briefly so this HTTP
    # response (with the verification result) flushes before the server exits.
    asyncio.get_running_loop().call_later(1.0, _request_server_exit)
    return JSONResponse(result)


@app.post("/api/pause")
async def api_pause():
    """Freeze the consumer (listener outage). Slot keeps the WAL; target lags."""
    return JSONResponse(await manager.pause_consumer())


@app.post("/api/resume")
async def api_resume():
    """Wake the consumer; it drains the WAL buffered while paused."""
    return JSONResponse(await manager.resume_consumer())


@app.get("/api/status")
async def api_status():
    return JSONResponse(manager.snapshot)


@app.get("/api/tables")
async def api_tables():
    return JSONResponse(await db.read_both())


@app.get("/api/query")
async def api_query():
    """Run `SELECT * FROM orders ORDER BY id DESC LIMIT 10` on both tables."""
    return JSONResponse(await db.read_snapshot())


@app.get("/events")
async def events(request: Request):
    async def gen():
        # Send current status immediately on connect.
        yield _sse("status", {**manager.snapshot, "logs": manager.log_tails()})
        last_state = manager.snapshot["state"]
        last_message = manager.snapshot["message"]
        interval = config.poll_interval_ms / 1000.0
        while True:
            if _shutdown.is_set() or await request.is_disconnected():
                break

            snap = manager.snapshot
            # Push a status event on any state OR message change — the latter
            # carries pause/resume, which keep the state at RUNNING.
            if snap["state"] != last_state or snap["message"] != last_message:
                last_state = snap["state"]
                last_message = snap["message"]
                yield _sse("status", {**snap, "logs": manager.log_tails()})

            # Stream table data while running.
            if snap["state"] == State.RUNNING.value:
                data = await db.read_both()
                yield _sse("tables", {**data, "logs": manager.log_tails()})
                await _sleep_or_shutdown(interval)
            else:
                # Idle/transition: poll state quickly, no DB hits. Wake early on
                # a state change or on server shutdown.
                waiters = [
                    asyncio.create_task(manager.changed.wait()),
                    asyncio.create_task(_shutdown.wait()),
                ]
                done, pending = await asyncio.wait(
                    waiters, timeout=interval, return_when=asyncio.FIRST_COMPLETED
                )
                for t in pending:
                    t.cancel()
                if manager.changed.is_set():
                    manager.changed.clear()

    return StreamingResponse(gen(), media_type="text/event-stream")
