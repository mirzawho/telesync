"""Summarize inspect.go JSON. Run from the repository root."""
import argparse
import csv
import json
import re
from collections import defaultdict
from pathlib import Path

root = Path("docs/database-redesign")
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("section", choices=["keys", "indexes", "history", "compare"])
parser.add_argument("--catalog", type=Path, default=root / "catalog.json")
parser.add_argument("--other", type=Path, help="second inspect.go snapshot for compare")
args = parser.parse_args()
catalog = json.loads(args.catalog.read_text())
tables = catalog["tables"]
indexes = catalog["indexes"]
objects = {o["name"]: o for o in catalog["catalog"]}


def key_parts(name):
    return [row for row in indexes[name] if row["key"]]


def key_text(name):
    return ", ".join((p["name"] or "(expression; see catalog)") +
                     (" DESC" if p["desc"] else "") for p in key_parts(name))


def show_keys():
    print("# Catalog keys and foreign-key graph\n")
    print("|Table|Declared primary key|Other uniqueness (partial predicates in catalog)|Child column → parent (delete action)|")
    print("|---|---|---|---|")
    for name, info in tables.items():
        pk = sorted((c for c in info["table_info"] if c["pk"]), key=lambda c: c["pk"])
        unique = [key_text(i["name"]) for i in info["index_list"] if i["unique"] and i["origin"] != "pk"]
        parents = [f'{f["from"]} → {f["table"]}.{f["to"]} ({f["on_delete"]})' for f in info["foreign_key_list"]]
        print(f'|{name}|{", ".join(c["name"] for c in pk) or "none"}|{"; ".join(unique) or "—"}|{"; ".join(parents) or "—"}|')


def show_indexes():
    plans = (root / "plans-and-timings.md").read_text()
    with (root / "query-plans.tsv").open() as f:
        static = list(csv.reader(f, delimiter="\t"))[1:]
    print("# Index and FK evidence\n\nKEEP = enforces uniqueness or was used by the recorded workload. VERIFY = retained pending workload evidence. Prefix matches compare key order, collation and direction and exclude partial/expression indexes; they are review candidates, not proof of redundancy.\n")
    print("|Table|Index|Key|Disposition|Evidence / longer index sharing prefix|\n|---|---|---|---|---|")
    for table, info in tables.items():
        for idx in info["index_list"]:
            name = idx["name"]
            uses = sorted(set(re.findall(r"^## (Q-\d+)[^\n]*\n(?:(?!^##).)*?USING (?:COVERING )?INDEX " + re.escape(name) + r"\b", plans, re.M | re.S)))
            static_uses = [qid for qid, _, detail in static
                           if re.search(r"USING (?:COVERING )?INDEX " + re.escape(name) + r"\b", detail)]
            key = [(p["name"], p["coll"], p["desc"]) for p in key_parts(name)]
            prefix = []
            for other in info["index_list"]:
                if idx["partial"] or other["partial"] or other == idx or any(p[0] is None for p in key):
                    continue
                parts = [(p["name"], p["coll"], p["desc"]) for p in key_parts(other["name"])]
                if parts[:len(key)] == key:
                    prefix.append(other["name"])
            why = (["UNIQUE/PK"] if idx["unique"] else []) + uses + [q + " (EQP)" for q in static_uses if q not in uses]
            print(f'|{table}|{name}|{key_text(name)}{" (partial)" if idx["partial"] else ""}|{"KEEP" if why else "VERIFY"}|{", ".join(why + prefix) or "no measured read here"}|')
    print("\n## Child-key probes\n\nUnconditional leading-key support for parent deletes; a partial index may still serve a narrower application predicate.\n")
    print("|Child|Parent|FK columns|Leading index|\n|---|---|---|---|")
    for table, info in tables.items():
        groups = defaultdict(list)
        for fk in info["foreign_key_list"]:
            groups[fk["id"]].append(fk)
        for fks in groups.values():
            cols = [f["from"] for f in sorted(fks, key=lambda f: f["seq"])]
            candidates = [i["name"] for i in info["index_list"] if not i["partial"] and
                          [p["name"] for p in key_parts(i["name"])][:len(cols)] == cols]
            print(f'|{table}|{fks[0]["table"]}|{", ".join(cols)}|{", ".join(candidates) or "no unconditional leading index"}|')


def history():
    print("# Migration declaration ledger\n")
    print("DDL declarations in `internal/channelstore/migrate.go` compared by name with the fresh runtime catalog. Repeated declarations are expected for rebuilds; a surviving name does not prove identical columns or predicates. The runtime DDL is in `catalog.json`.\n")
    print("|Version|Migration|Objects created († = name absent at v34)|Dropped / renamed during this step|\n|---:|---|---|---|")
    blocks = re.split(r"\n\s*version:\s+(\d+),", Path("internal/channelstore/migrate.go").read_text())
    for version, text in zip(blocks[1::2], blocks[2::2]):
        name = re.search(r'name:\s+"([^"]+)"', text)[1]
        stmts = re.findall(r"`([^`]+)`", text.split("func (s *Store) migrate", 1)[0])
        creates, removals = [], []
        for stmt in stmts:
            m = re.match(r"CREATE (?:UNIQUE )?(?:TABLE|INDEX|TRIGGER) (?:IF NOT EXISTS )?(\w+)", stmt.strip(), re.I)
            if m:
                obj = m[1]
                creates.append(obj + ("" if obj in objects else "†"))
            m = re.match(r"DROP (?:TABLE|INDEX|TRIGGER) (?:IF EXISTS )?(\w+)|ALTER TABLE (\w+) RENAME TO (\w+)", stmt.strip(), re.I)
            if m:
                removals.append(m[1] or f"{m[2]} → {m[3]}")
        print(f'|{version}|{name}|{", ".join(creates) or "—"}|{", ".join(removals) or "—"}|')


if args.section == "keys":
    show_keys()
elif args.section == "indexes":
    show_indexes()
elif args.section == "history":
    history()
else:
    if not args.other:
        parser.error("compare requires --other")
    other = json.loads(args.other.read_text())
    differences = []
    for section in ["catalog", "tables", "indexes", "migrations", "foreign_key_check"]:
        left, right = catalog[section], other[section]
        if section == "catalog":
            left, right = ({o["name"]: o for o in rows} for rows in (left, right))
        if isinstance(left, dict):
            differences.extend(f"{section}: {key}" for key in sorted(left.keys() | right.keys())
                               if left.get(key) != right.get(key))
        elif left != right:
            differences.append(section)
    print("\n".join(differences) or "Catalogs agree")
    raise SystemExit(bool(differences))
