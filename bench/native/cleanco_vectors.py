# Differential reference for the legal forms of parseCompanyNames: cleanco 2.3 (https://github.com/psolin/cleanco)
# on the value of every case of tests/cases/parseCompanyNames.json, one vector per case in the same order, written
# to tests/sources/cleanco/companies.json, which sources_test.go compares with the Gear's base name: basename(value)
# and the countries matches(value, typesources()) names for its legal form.
# Run from the repository root: uv run --no-project --with cleanco==2.3 python -I bench/native/cleanco_vectors.py
# tests/cases/parseCompanyNames.json > tests/sources/cleanco/companies.json
import json
import platform
import sys
from importlib.metadata import version

from cleanco import basename, matches, typesources

cases = json.load(open(sys.argv[1], encoding="utf-8"))["cases"]
sources = typesources()
vectors = [{"value": c["value"], "params": c["params"], "basename": basename(c["value"]),
            "types": sorted(matches(c["value"], sources))} for c in cases]
reference = {
    "name": "cleanco", "version": version("cleanco"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "basename(value) and matches(value, typesources()) with the default terms",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
