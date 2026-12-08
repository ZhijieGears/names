# Differential reference for the Chinese names of parseCompanyNames: companynameparser 0.1.8
# (https://github.com/shibing624/companynameparser) on the value of every CN case of tests/cases/parseCompanyNames.json,
# one vector per case in the same order, written to tests/sources/companynameparser/cn.json, which sources_test.go
# compares with the Gear's region, trade name and industry (its place, brand and trade).
# Run from the repository root: uv run --no-project --with companynameparser==0.1.8 python -I
# bench/native/companynameparser_vectors.py tests/cases/parseCompanyNames.json > tests/sources/companynameparser/cn.json
import contextlib
import json
import platform
import sys
import warnings
from importlib.metadata import version

# companynameparser 0.1.8 and its jieba log while loading; the vectors alone go to stdout.
with contextlib.redirect_stdout(sys.stderr), warnings.catch_warnings():
    warnings.simplefilter("ignore")
    import companynameparser

cases = [c for c in json.load(open(sys.argv[1], encoding="utf-8"))["cases"] if c["params"].get("country") == "CN"]
vectors = []
with contextlib.redirect_stdout(sys.stderr):
    for c in cases:
        got = companynameparser.parse(c["value"])
        vectors.append({"value": c["value"], "params": c["params"], **{k: got[k] for k in ("place", "brand", "trade", "suffix")}})
reference = {
    "name": "companynameparser", "version": version("companynameparser"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "parse(value) with its defaults; place, brand, trade and suffix kept",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
