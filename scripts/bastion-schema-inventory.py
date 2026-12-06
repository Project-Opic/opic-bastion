#!/usr/bin/env python3
"""把参照实例导出的 PG schema 编译成可审计的结构化清单。

输入（由 reference-deploy/ 的官方实例 pg_dump + information_schema 导出）：
  schema/tables.csv, columns.csv, constraints.csv, indexes.csv, schema-v3.10.3.sql
输出：
  porting-bastion/schema-inventory.json

纯标准库；只做结构化，不猜语义。表/列/约束/索引全部以导出事实为准。
"""
from pathlib import Path
import csv
import json
import re

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "porting-bastion" / "reference-deploy" / "schema"
OUT = ROOT / "porting-bastion" / "schema-inventory.json"


def read_csv(name):
    with (SRC / name).open(newline="", encoding="utf-8") as f:
        return list(csv.DictReader(f))


def main():
    tables = [r["tablename"] for r in read_csv("tables.csv")]
    columns = read_csv("columns.csv")
    constraints = read_csv("constraints.csv")
    indexes = read_csv("indexes.csv")
    ddl = (SRC / "schema-v3.10.3.sql").read_text(encoding="utf-8")

    by_table = {t: {"name": t, "columns": [], "constraints": [], "indexes": []} for t in tables}
    for c in columns:
        if c["table_name"] in by_table:
            by_table[c["table_name"]]["columns"].append({
                "ordinal": int(c["ordinal_position"]),
                "name": c["column_name"],
                "type": c["data_type"],
                "udt": c["udt_name"],
                "nullable": c["is_nullable"] == "YES",
                "default": c["column_default"] or None,
                "max_length": int(c["character_maximum_length"]) if c["character_maximum_length"] else None,
            })
    for c in constraints:
        t = c["table_name"]
        if t in by_table:
            by_table[t]["constraints"].append({
                "name": c["constraint_name"], "kind": c["kind"], "definition": c["definition"],
            })
    for i in indexes:
        if i["tablename"] in by_table:
            by_table[i["tablename"]]["indexes"].append({
                "name": i["indexname"], "definition": i["indexdef"],
            })

    kinds = {}
    for c in constraints:
        kinds[c["kind"]] = kinds.get(c["kind"], 0) + 1
    types = {}
    for c in columns:
        types[c["data_type"]] = types.get(c["data_type"], 0) + 1

    enum_types = sorted(set(re.findall(r"CREATE TYPE public\.(\w+) AS ENUM", ddl)))
    fk_count = sum(1 for c in constraints if c["kind"] == "f")
    unique_count = sum(1 for c in constraints if c["kind"] == "u")
    pk_count = sum(1 for c in constraints if c["kind"] == "p")

    payload = {
        "source": {
            "product": "next-terminal",
            "version": "v3.10.3",
            "image": "registry.cn-beijing.aliyuncs.com/dushixiang/next-terminal:latest-pg18",
            "image_id": "sha256:334527005a9eb635e028eac4fb7c670afe436e88acd8828fb115e09609bc1084",
            "image_created": "2026-10-19T06:21:34Z",
            "version_evidence": "ntv3-app 启动日志 update config {\"version\":\"v3.10.3\"}；与参照前端 tag v3.10.3 / commit a43c7d8 同版",
            "database": "PostgreSQL 18 / schema public / database bastion",
            "capture": "pg_dump --schema-only + information_schema + pg_constraint + pg_indexes",
            "ddl_file": "porting-bastion/reference-deploy/schema/schema-v3.10.3.sql",
        },
        "summary": {
            "tables": len(tables),
            "columns": len(columns),
            "constraints": len(constraints),
            "constraint_kinds": {"primary_key": pk_count, "foreign_key": fk_count, "unique": unique_count, "raw": kinds},
            "indexes": len(indexes),
            "column_types": dict(sorted(types.items(), key=lambda x: -x[1])),
            "enum_types": enum_types,
            "ddl_lines": len(ddl.splitlines()),
        },
        "tables": [by_table[t] for t in tables],
    }
    OUT.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    print(f"tables={len(tables)} columns={len(columns)} constraints={len(constraints)} "
          f"(pk={pk_count} fk={fk_count} unique={unique_count}) indexes={len(indexes)}")
    print("types:", ", ".join(f"{k}={v}" for k, v in payload["summary"]["column_types"].items()))
    print(f"ddl_lines={len(ddl.splitlines())} enum_types={enum_types or 'none'}")
    print("\nTop 15 tables by column count:")
    for t in sorted(payload["tables"], key=lambda x: -len(x["columns"]))[:15]:
        pks = [c["definition"] for c in t["constraints"] if c["kind"] == "p"]
        print(f"  {t['name']:<34} cols={len(t['columns']):<3} idx={len(t['indexes']):<2} pk={pks[0] if pks else '-'}")
    print(f"\nwritten: {OUT}")


if __name__ == "__main__":
    main()
