"""Run the console: ``python -m app`` (or the ``wal-demo-console`` script).

Why not plain ``uvicorn app.main:app``?  Uvicorn's graceful shutdown waits for
open connections to close *before* it runs the lifespan shutdown.  Our ``/events``
SSE generator loops until the ``_shutdown`` event is set — and lifespan only sets
it *after* that wait — so a long-lived SSE stream (an open browser tab) deadlocks
the shutdown and a second ctrl-c is needed to force-quit.

``handle_exit`` fires the instant the signal lands, before the connection wait.
Setting ``_shutdown`` there lets the SSE streams finish, the connections drain,
and lifespan shutdown still runs (tearing the demo down).  One ctrl-c, clean exit.
"""

from __future__ import annotations

import uvicorn

from .main import app, _shutdown


class _Server(uvicorn.Server):
    def handle_exit(self, sig: int, frame) -> None:  # noqa: ANN001
        # Runs in the event-loop thread (loop.add_signal_handler on Unix), so
        # touching the asyncio.Event here is safe.
        _shutdown.set()
        super().handle_exit(sig, frame)


def main() -> None:
    import os

    host = os.environ.get("DEMO_HOST", "127.0.0.1")
    port = int(os.environ.get("DEMO_PORT", "8000"))
    try:
        _Server(uvicorn.Config(app, host=host, port=port)).run()
    except KeyboardInterrupt:
        # On Python 3.14 the asyncio runner re-raises KeyboardInterrupt after a
        # SIGINT-driven shutdown, dumping a CancelledError traceback even though
        # the server stopped cleanly. handle_exit already ran the teardown —
        # swallow the noise so ctrl-c exits quietly.
        pass


if __name__ == "__main__":
    main()
