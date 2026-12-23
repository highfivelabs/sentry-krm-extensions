#!/usr/bin/env python3
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
"""Write vendor.yaml again with overrides.extraFields filled from the spec.

  updatefields.py <vendor.yaml> <out.yaml>

A kind made by a POST on another path than its own (overrides.creates) takes
its spec fields from that create's body, which leaves out what only the update
takes (a project's data scrubbing). For each item path under vendor.yaml's
`updateFields`, add every field the item's PUT takes that the create does not,
if its GET returns it: the reconciler sends it once the read shows it differs.
A field the read never returns is left out, as it would never be sent. So is
one the generator counts as a secret output (a project's securityToken): as a
spec field it would be held in plain text and copied into status, and the kind
would lose writeSecretRef.
"""
import json
import os
import sys

import yaml

# The runtime's generator: share SECRET_ENDS so secret-output detection cannot drift
# (RUNTIME, as hack/gen/generate.sh and hack/handwritten/merge.py find it).
sys.path.insert(0, os.path.join(os.environ.get("RUNTIME") or os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "krm-rest-runtime"), "gen"))
import krmgen  # noqa: E402

PROSE = ("description", "summary", "title", "example", "examples")


def secret(name):
    n = name.lower().replace("_", "").replace("-", "")
    return n.endswith(krmgen.SECRET_ENDS) and not n.startswith(("masked", "redacted", "hashed"))


def facts(s):
    """A schema without the vendor's words. A property may be named description."""
    if isinstance(s, list):
        return [facts(x) for x in s]
    if not isinstance(s, dict):
        return s
    out = {}
    for k, v in s.items():
        if k == "properties":
            out[k] = {name: facts(p) for name, p in v.items()}
        elif k not in PROSE:
            out[k] = facts(v)
    return out


def body(op, code=None):
    where = op["responses"][code] if code else op["requestBody"]
    return where["content"]["application/json"]["schema"].get("properties") or {}


def main():
    src, out = sys.argv[1], sys.argv[2]
    with open(src) as f:
        cfg = yaml.safe_load(f)
    paths = {}
    for spec in cfg["specs"]:
        with open(os.path.join(os.path.dirname(os.path.abspath(src)), spec["file"])) as f:
            paths.update(json.load(f)["paths"])
    extra = cfg["overrides"].setdefault("extraFields", {})
    for item in cfg.pop("updateFields", None) or []:
        # Made on the item's collection, unless overrides.creates names another.
        coll = item.rstrip("/").rsplit("/", 1)[0] + "/"
        create = body(paths[cfg["overrides"].get("creates", {}).get(item, coll)]["post"])
        read = body(paths[item]["get"], "200")
        add = {name: facts(s) for name, s in body(paths[item]["put"]).items() if name in read and name not in create and not secret(name)}
        if not add:
            sys.exit(f"updateFields: {item} adds nothing")
        target = extra.setdefault(item, {})
        for name, schema in add.items():
            target.setdefault(name, schema)
    with open(out, "w") as f:
        yaml.safe_dump(cfg, f, sort_keys=False, width=1000)


if __name__ == "__main__":
    main()
