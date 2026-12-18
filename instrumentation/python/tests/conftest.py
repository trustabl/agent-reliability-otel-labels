"""Offline guarantees: no key, no default exporter, any network attempt fails the test."""

import socket

import pytest
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import SimpleSpanProcessor
from opentelemetry.sdk.trace.export.in_memory_span_exporter import InMemorySpanExporter


@pytest.fixture(autouse=True)
def offline(monkeypatch):
    monkeypatch.delenv("OPENAI_API_KEY", raising=False)
    attempts = []

    def deny(self, *a, **k):
        attempts.append(a)
        raise AssertionError(f"network attempt in an offline test: {a}")

    monkeypatch.setattr(socket.socket, "connect", deny)
    from agents import set_trace_processors
    set_trace_processors([])
    yield attempts
    assert not attempts
    set_trace_processors([])


@pytest.fixture
def spans():
    exporter = InMemorySpanExporter()
    provider = TracerProvider()
    provider.add_span_processor(SimpleSpanProcessor(exporter))
    return provider, exporter
