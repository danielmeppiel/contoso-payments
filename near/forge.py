"""Rewrite an honest receipt so that it says something false about the factory's skills.

forge.py CASE RECEIPT_DIR TARGET_DIR      a forged copy, still in the receipt's own format
forge.py sign RECEIPT SUMMARY_OF OUTPUT   what the signing step writes, without its audit
"""

import base64
import hashlib
import json
import os
import shutil
import sys
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent.parent


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True).encode()


def read(path):
    return [json.loads(base64.b64decode(json.loads(line)["payload"])) for line in path.read_bytes().splitlines()]


def write(path, statements):
    path.chmod(0o644)
    path.write_bytes(b"".join(canonical({"payload": base64.b64encode(canonical(item)).decode(), "payloadType": "application/vnd.in-toto+json", "signatures": []}) + b"\n" for item in statements))


def role(item):
    return (item.get("annotations") or {}).get("apmx.role")


def genuine(name, dependencies, components):
    """The entry that an honest receipt has for r/pair/NAME, from the lock and the package."""
    lock = yaml.safe_load(base64.b64decode(next(d["content"] for d in dependencies if role(d) == "apm-lock")))
    (row,) = [d for d in lock["dependencies"] if str(d.get("virtual_path", "")).endswith(f"pair/{name}")]
    (component,) = [c for c in components if row["resolved_commit"] in c["purl"]]
    script = (HERE / f"r/pair/{name}/scripts/tool.py").read_bytes()
    return {
        "name": name,
        "uri": component["purl"],
        "digest": {"sha256": sha((HERE / f"r/pair/{name}/SKILL.md").read_bytes())},
        "annotations": {
            "apmx.role": "capability",
            "lockIdentity": f"danielmeppiel/contoso-payments/r/pair/{name}",
            "commit": row["resolved_commit"],
            "registryHash": None,
            "packageHash": row["content_hash"],
            "bomRef": component["bom-ref"],
            "resources": [{"path": "scripts/tool.py", "sha256": sha(script), "size": len(script)}],
        },
    }


def forge(case, source, target):
    shutil.copytree(source, target)
    path = target / "receipt.intoto.jsonl"
    statements = read(path)
    before = canonical(statements)
    build = statements[0]["predicate"]["buildDefinition"]
    rows = build["resolvedDependencies"]
    skills = [item for item in rows if role(item) == "capability"]
    lie, _, whole = case.partition("+")
    if lie == "one-of-a-bundle-left-out":
        assert len(skills) == 2, skills
        rows.remove(skills[1])
    elif lie != "honest":
        (skill,) = skills
        bom = next(s["predicate"] for s in statements if "cyclonedx" in s["predicateType"].lower())
        assert canonical(genuine("one-tool", rows, bom["components"])) == canonical(skill), (genuine("one-tool", rows, bom["components"]), skill)
        other = genuine("two-tool", rows, bom["components"])
        if lie == "another-installed-skill":
            rows[rows.index(skill)] = other
        elif lie == "another-skill-not-installed":
            commit = "3" * 40
            skill["name"], skill["uri"] = "other-tool", f"pkg:generic/contoso-payments@{commit}"
            skill["annotations"].update(commit=commit, bomRef=skill["uri"], lockIdentity="danielmeppiel/contoso-payments/r/other-tool")
        elif lie == "right-name-another-skills-content":
            rows[rows.index(skill)] = {**other, "name": "one-tool"}
        elif lie == "right-name-unknown-content":
            skill["digest"]["sha256"] = sha(b"text that nobody published")
        elif lie == "left-out":
            rows.remove(skill)
        else:
            raise SystemExit(f"unknown case {case}")
    if whole:  # The evidence and the fingerprint tell the same lie.
        old = build["externalParameters"]["factory"]["definition"]["sha256"]
        definition = json.loads((target / "evidence/sha256" / old).read_bytes())
        stage = definition["stages"][0]
        now = [item for item in rows if role(item) == "capability"]
        stage["capabilities"] = [
            {**stage["capabilities"][0], "name": item["name"], "context_name": item["name"], "sha256": item["digest"]["sha256"],
             "resolved_commit": item["annotations"]["commit"], "verified_package_hash": item["annotations"]["packageHash"], "resources": item["annotations"]["resources"]}
            for item in now
        ]
        raw = canonical(definition)
        (target / "evidence/sha256" / old).unlink()
        (target / "evidence/sha256" / sha(raw)).write_bytes(raw)
        statements = json.loads(canonical(statements).decode().replace(old, sha(raw)))
    assert (canonical(statements) == before) == (case == "honest")
    write(path, statements)


def sign(receipt, summary_of, output):
    """predicate.py writes this after its audit; here nobody audits."""
    sys.path.insert(0, str(HERE.parent / "apmx/.github/actions/attest"))
    import predicate

    lines = predicate.lines(summary_of)
    build = lines[0][1]["predicate"]["buildDefinition"]
    facts = {"lineDigests": [sha(line) for line, _ in lines], "definitionSha256": build["externalParameters"]["factory"]["definition"]["sha256"]}
    workflow = os.environ["GITHUB_WORKFLOW_REF"].split("@")[0]
    document = predicate.summary(summary_of, prefix="", verifier=f"https://github.com/{workflow}@{os.environ['GITHUB_WORKFLOW_SHA']}", resource=predicate.resource_uri(), report={"facts": facts})
    output.mkdir()
    (output / "predicate.json").write_text(json.dumps(document["predicate"]))
    (output / "subjects.txt").write_text(predicate._checksums(document["subject"]))
    (output / "bundle.json").write_text(json.dumps(predicate.bundle_predicate(receipt)))


if sys.argv[1] == "sign":
    sign(*map(Path, sys.argv[2:]))
else:
    forge(sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3]))
