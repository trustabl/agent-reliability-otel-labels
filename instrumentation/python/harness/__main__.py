"""`python -m harness` (from instrumentation/python): run every scenario, print the table."""

import sys

from .runner import run_all, table


def main():
    results = run_all()
    print(table(results))
    bad = [r for r in results if not r.ok]
    for r in bad:
        print(f"\nFAIL {r.rule} / {r.scenario}")
        for d in r.detail:
            print(f"  {d}")
    print(f"\n{len(results) - len(bad)}/{len(results)} scenarios as expected")
    sys.exit(1 if bad else 0)


main()
