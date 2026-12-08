"""Tiny warehouse inventory."""
import json
import re

_SKU = re.compile(r"^([A-Z]{3})-(\d{4})$")


def parse_sku(sku):
    """Parse 'ABC-0042' into ('ABC', 42). Raise ValueError on anything else."""
    m = _SKU.match(sku)
    if not m:
        raise ValueError(f"bad sku: {sku!r}")
    return m.group(1), int(m.group(2))


class OutOfStock(Exception):
    pass


class Stock:
    def __init__(self):
        self._qty = {}

    def add(self, sku, n):
        if n <= 0:
            raise ValueError("n must be positive")
        self._qty[sku] = self._qty.get(sku, 0) + n

    def remove(self, sku, n):
        have = self._qty.get(sku, 0)
        if n > have:
            raise OutOfStock(sku)
        self._qty[sku] = have - n

    def quantity(self, sku):
        return self._qty.get(sku, 0)


def load_catalog(path):
    """Load a {sku: name} catalog from a JSON file. Missing file raises FileNotFoundError."""
    with open(path) as f:
        return json.load(f)
