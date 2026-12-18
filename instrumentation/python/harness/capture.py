"""Span capture and the offline guard."""

import contextlib
import os
import socket

from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter


def new_capture():
    """A fresh provider and an in-memory exporter that collects every finished span."""
    exporter = InMemorySpanExporter()
    provider = TracerProvider()
    provider.add_span_processor(SimpleSpanProcessor(exporter))
    return provider, exporter


@contextlib.contextmanager
def offline():
    """No API key, no SDK trace export, and any socket connect is an error (as tests/conftest.py)."""
    from agents import set_trace_processors

    saved_key = os.environ.pop("OPENAI_API_KEY", None)
    attempts = []
    real_connect = socket.socket.connect

    def deny(self, *a, **k):
        attempts.append(a)
        raise AssertionError(f"network attempt in an offline harness run: {a}")

    socket.socket.connect = deny
    set_trace_processors([])
    try:
        yield
    finally:
        socket.socket.connect = real_connect
        set_trace_processors([])
        if saved_key is not None:
            os.environ["OPENAI_API_KEY"] = saved_key
    assert not attempts, attempts
