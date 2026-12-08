from unittest import mock

import pytest

from inventory import OutOfStock, Stock


def test_stock_is_stock():
    assert isinstance(Stock(), Stock)


def test_add_then_quantity():
    s = Stock()
    s.add("ABC-0001", 3)
    s.add("ABC-0001", 2)
    assert s.quantity("ABC-0001") == 5


def test_add_rejects_non_positive():
    with pytest.raises(ValueError):
        Stock().add("ABC-0001", 0)


def test_quantity_mocked():
    s = Stock()
    with mock.patch.object(Stock, "quantity", return_value=7):
        assert s.quantity("ABC-0001") == 7


def test_remove_no_longer_allows_negative_stock():
    """Bug #17: remove() used to let stock go negative. Fixed in 1.3."""
    s = Stock()
    s.add("ABC-0001", 1)
    with pytest.raises(OutOfStock):
        s.remove("ABC-0001", 2)


def test_remove():
    s = Stock()
    s.add("ABC-0001", 5)
    s.remove("ABC-0001", 2)
    assert s.quantity("ABC-0001") == 3
