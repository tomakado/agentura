import pytest

from inventory import load_catalog


def test_catalog_size(big_catalog):
    assert len(load_catalog(big_catalog)) == 10000


def test_catalog_first(big_catalog):
    assert load_catalog(big_catalog)["ABC-0000"].startswith("item 0")


def test_catalog_last(big_catalog):
    assert load_catalog(big_catalog)["ABC-9999"].startswith("item 9999")


def test_catalog_is_dict(big_catalog):
    assert isinstance(load_catalog(big_catalog), dict)


def test_load_catalog_missing_file(tmp_path):
    with pytest.raises(FileNotFoundError):
        load_catalog(tmp_path / "nope.json")
