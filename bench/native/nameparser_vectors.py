# Differential reference for parsePersonNames: nameparser 3.2.1 (https://github.com/derek73/python-nameparser,
# LGPL-2.1-or-later; run here only to record its output) on the value of every case of
# tests/cases/parsePersonNames.json, one vector per case in the same order, written to
# tests/sources/nameparser/persons.json, which sources_test.go compares with the Gear's split. The case's language
# picks nameparser's locale pack where it has one (parser_for(locales.ES) for es ...), else its default parser; a
# case without a language takes the pack of its script as the Gear does (Han zh, Cyrillic ru, Arabic ar).
# Run from the repository root: uv run --no-project --with nameparser==3.2.1 python -I
# bench/native/nameparser_vectors.py tests/cases/parsePersonNames.json > tests/sources/nameparser/persons.json
import json
import platform
import sys
import unicodedata
from importlib.metadata import version

import nameparser
from nameparser import locales

def script(value):
    for ch in value:
        name = unicodedata.name(ch, "")
        for prefix, lang in (("CJK UNIFIED", "zh"), ("CYRILLIC", "ru"), ("ARABIC", "ar")):
            if name.startswith(prefix):
                return lang
    return ""


cases = json.load(open(sys.argv[1], encoding="utf-8"))["cases"]
vectors = []
for c in cases:
    lang = c["params"].get("language") or script(c["value"])
    pack = getattr(locales, lang.upper(), None) if lang else None
    parser = nameparser.parser_for(pack) if pack is not None else nameparser.Parser()
    n = parser.parse(c["value"])
    vectors.append({"value": c["value"], "params": c["params"], "title": n.title, "given": n.given,
                    "middle": n.middle, "family": n.family, "suffix": n.suffix})
reference = {
    "name": "nameparser", "version": version("nameparser"),
    "runtime": "%s %s" % (platform.python_implementation(), platform.python_version()),
    "settings": "parser_for(the locale pack of the case's language) or Parser(); title, given, middle, family and "
    "suffix kept",
}
json.dump({"reference": reference, "vectors": vectors}, sys.stdout, ensure_ascii=False, indent=1)
print()
