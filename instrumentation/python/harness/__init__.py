"""End-to-end harness, tier 1: instrumented sample app -> spans -> chdb -> the rules' OpenLIT SQL.

No Collector: `convert.py` stands in for the OTel Collector ClickHouse exporter. See README
section "End-to-end harness (tier 1)". Run: `python -m harness` or `pytest harness/`.
"""
