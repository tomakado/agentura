import json
import time

import pytest


@pytest.fixture
def big_catalog():
    # build a large catalog file for the catalog tests
    data = {f"ABC-{i:04d}": f"item {i} " + "x" * 200 for i in range(10000)}
    path = "catalog_fixture.json"
    with open(path, "w") as f:
        json.dump(data, f)
    time.sleep(0.3)  # make sure the file is flushed
    return path
