from inventory import parse_sku


def test_parse_sku_1():
    assert parse_sku("ABC-0001") == ("ABC", 1)


def test_parse_sku_2():
    assert parse_sku("XYZ-0042") == ("XYZ", 42)


def test_parse_sku_3():
    assert parse_sku("QQQ-9999") == ("QQQ", 9999)


def test_parse_sku_invalid():
    for bad in ["abc-0001", "ABC-1", "ABC0001", ""]:
        try:
            parse_sku(bad)
            assert False, f"{bad} should fail"
        except ValueError:
            pass
