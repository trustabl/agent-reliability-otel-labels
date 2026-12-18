"""chdb side: create OpenLIT's otel.otel_traces from the rules repo, load rows, run a rule's SQL.

The schema and the rule SQL are read from the rules repo by path and never copied here.
Set TRUSTABL_RULES_REPO to its checkout (default: ../agent-opentelemetry-rules, beside this repo).
"""

import json
import os
from pathlib import Path

from chdb import session

REPO_ROOT = Path(__file__).resolve().parents[3]          # .../agent-reliability-otel-labels
SCHEMA_REL = "translations/openlit/tests/openlit_schema.sql"


def rules_repo() -> Path:
    p = Path(os.environ.get("TRUSTABL_RULES_REPO") or REPO_ROOT.parent / "agent-opentelemetry-rules")
    p = p.expanduser().resolve()
    if not (p / SCHEMA_REL).is_file():
        raise FileNotFoundError(
            f"rules repo not found at {p} (no {SCHEMA_REL}). Set TRUSTABL_RULES_REPO to a checkout of "
            "trustabl/agent-opentelemetry-rules.")
    return p


def rule_sql(filename: str) -> str:
    return (rules_repo() / "translations" / "openlit" / filename).read_text()


class Table:
    """One fresh in-process ClickHouse with an empty otel.otel_traces."""

    def __init__(self):
        self.s = session.Session()
        self.s.query("CREATE DATABASE otel")
        self.s.query((rules_repo() / SCHEMA_REL).read_text())

    def load(self, rows):
        if rows:
            body = "\n".join(json.dumps(r) for r in rows)
            self.s.query("INSERT INTO otel.otel_traces FORMAT JSONEachRow\n" + body)

    def query(self, sql):
        out = self.s.query(sql, "JSONEachRow").bytes().decode().strip()
        return [json.loads(line) for line in out.splitlines()] if out else []

    def run_rule(self, filename):
        return self.query(rule_sql(filename))

    def close(self):
        try:
            self.s.close()
        except Exception:
            pass
