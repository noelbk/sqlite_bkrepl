#!/usr/bin/env python3
"""Render the benchmark and fault results as Markdown tables.

    python3 tools/report.py results/ article/

Reads <src>/matrix*.json (repeated runs; each cell reports the run with the median ops/s) and
<src>/faults.json, and writes <out>/tables.md. Standard library only. The figures come from
tools/charts.py.
"""
import glob
import json
import os
import re
import sys

# display order: system key, label
SYSTEMS = [
    ("postgres", "PostgreSQL (3 Patroni + async replicas)"),
    ("proto-bcast-lease", "sqlite_bkrepl"),
    ("rqlite-weak", "rqlite (weak reads, the default)"),
    ("dqlite", "dqlite"),
    ("litefs", "LiteFS (Consul lease, async replicas)"),
    ("sqld", "libSQL sqld (fixed primary, async replicas)"),
    ("bedrock", "Bedrock (async commit)"),
    ("etcd", "etcd (key-value, linearizable reads)"),
]
SIZES = (1, 5, 10, 20)  # 1 node: reference, no replication


def fmt(v):
    if v >= 10000:
        return f"{v/1000:.0f}k"
    if v >= 1000:
        return f"{v/1000:.1f}k"
    return f"{v:.0f}"


def fbytes(v):
    if v >= 1e6:
        return f"{v/1e6:.1f} MB"
    if v >= 1e4:
        return f"{v/1e3:.0f} KB"
    if v >= 1e3:
        return f"{v/1e3:.1f} KB"
    return f"{v:.0f} B"


def spread(r):
    if r.get("runs", 1) < 2:
        return ""
    return f" <small>[{fmt(r['ops_min'])}–{fmt(r['ops_max'])}]</small>"


def ms(v):
    return f"{v:.2f}" if v < 10 else f"{v:.1f}" if v < 100 else f"{v:.0f}"


class Report:
    def __init__(self):
        self.label = dict(SYSTEMS)
        self.order = {k: i for i, (k, _) in enumerate(SYSTEMS)}

    def keep(self, rows):
        return [r for r in rows if r["system"] in self.order]

    def sysorder(self, names):
        return sorted(set(names), key=lambda s: self.order[s])

    def throughput_tables(self, rows):
        out = []
        sizes = sorted({r["nodes"] for r in rows})
        for wf in sorted({r["write_frac"] for r in rows}):
            sub = [r for r in rows if r["write_frac"] == wf]
            out.append(f"**{wf*100:.0f}% writes** — operations/s (reads · writes)\n")
            out.append("| system | " + " | ".join(f"{n} nodes" for n in sizes) + " |")
            out.append("|---|" + "---|" * len(sizes))
            for s in self.sysorder(r["system"] for r in sub):
                cells = []
                for n in sizes:
                    r = next((r for r in sub if r["system"] == s and r["nodes"] == n), None)
                    cells.append(f"{fmt(r['ops_per_s'])} ({fmt(r['reads_per_s'])} · {fmt(r['writes_per_s'])}){spread(r)}" if r else "—")
                out.append(f"| {self.label[s]} | " + " | ".join(cells) + " |")
            out.append("")
        return "\n".join(out)

    def latency_table(self, rows, wf):
        # p50/p99 weigh every client equally; "pooled" counts every sample once (earlier runs only had that)
        out = ["| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |",
               "|---|---|---|---|---|---|---|---|"]
        for r in sorted([r for r in rows if r["write_frac"] == wf], key=lambda r: (self.order[r["system"]], r["nodes"])):
            pooled = (f"{ms(r['pooled_read_p50_ms'])} / {ms(r['pooled_write_p50_ms'])}"
                      if r.get("pooled_read_p50_ms") else "—")
            out.append(f"| {self.label[r['system']]} | {r['nodes']} | {ms(r['read_p50_ms'])} / {ms(r['read_p99_ms'])} | "
                       f"{ms(r['write_p50_ms'])} / {ms(r['write_p99_ms'])} | {pooled} | {ms(r['idle_write_p50_ms'])} | {ms(r['idle_read_p50_ms'])} | {r['errors']} |")
        return "\n".join(out)

    @staticmethod
    def fit(points):
        """Least squares bytes/op = W*w + R*(1-w) over the write mixes -> (W, R)."""
        sxx = sum(w * w for w, _ in points)
        syy = sum((1 - w) ** 2 for w, _ in points)
        sxy = sum(w * (1 - w) for w, _ in points)
        bx = sum(w * b for w, b in points)
        by = sum((1 - w) * b for w, b in points)
        det = sxx * syy - sxy * sxy
        if abs(det) < 1e-12:
            return None, None
        W = (bx * syy - by * sxy) / det
        R = (by * sxx - bx * sxy) / det
        return max(W, 0), max(R, 0)

    def bandwidth(self, rows):
        out = ["| system | nodes | node↔node bytes per write | per read | all cross-host bytes per write | peak replication traffic |",
               "|---|---|---|---|---|---|"]
        for s in self.sysorder(r["system"] for r in rows):
            for n in sorted({r["nodes"] for r in rows if r["system"] == s}):
                sub = [r for r in rows if r["system"] == s and r["nodes"] == n and "repl_bytes_per_op" in r]
                if len(sub) < 2:
                    continue
                W, R = self.fit([(r["write_frac"], r["repl_bytes_per_op"]) for r in sub])
                NW, _ = self.fit([(r["write_frac"], r["net_bytes_per_op"]) for r in sub])
                peak = max(r["repl_mb_per_s"] for r in sub)
                out.append(f"| {self.label[s]} | {n} | {fbytes(W)} | {fbytes(R)} | {fbytes(NW)} | {peak:.1f} MB/s |")
        return "\n".join(out)

    def faults_table(self, reports):
        order = sorted([r for r in reports if r["system"] in self.order], key=lambda r: self.order[r["system"]])
        scen = []
        for r in order:
            for c in r["checks"]:
                if (c["scenario"], c["name"]) not in scen:
                    scen.append((c["scenario"], c["name"]))
        sym = {"PASS": "✅", "FAIL": "❌", "INFO": "ⓘ"}
        out = ["| scenario | check | " + " | ".join(self.label[r["system"]] for r in order) + " |",
               "|---|---|" + "---|" * len(order)]
        for s, n in scen:
            cells = []
            for r in order:
                c = next((c for c in r["checks"] if (c["scenario"], c["name"]) == (s, n)), None)
                cells.append(sym[c["outcome"]] if c else "—")
            out.append(f"| {s} | {n} | " + " | ".join(cells) + " |")
        return "\n".join(out)

    def faults_details(self, reports):
        out = []
        for r in sorted([r for r in reports if r["system"] in self.order], key=lambda r: self.order[r["system"]]):
            out.append(f"**{self.label[r['system']]}** ({r['nodes']} nodes; reads: {r['read_mode']})\n")
            for c in r["checks"]:
                out.append(f"- `{c['outcome']}` {c['scenario']} / {c['name']}: {c['detail']}")
            out.append("")
        return "\n".join(out)


def load_matrix(src):
    """Median of the repeated runs (matrix.json, matrix-b.json, ...): per cell, keep the run
    whose ops/s is the median, and record the spread."""
    files = [f for f in glob.glob(os.path.join(src, "matrix*.json")) if re.search(r"matrix(-[a-z])?\.json$", f)]
    cells = {}
    for f in files:
        for r in json.load(open(f)):
            cells.setdefault((r["system"], r["nodes"], r["write_frac"]), []).append(r)
    out = []
    for runs in cells.values():
        runs.sort(key=lambda r: r["ops_per_s"])
        m = dict(runs[len(runs) // 2])
        m["runs"] = len(runs)
        m["ops_min"], m["ops_max"] = runs[0]["ops_per_s"], runs[-1]["ops_per_s"]
        for k in ("repl_bytes_per_op", "net_bytes_per_op"):  # bytes/op: median over runs too
            v = sorted(r.get(k, 0) for r in runs)
            m[k] = v[len(v) // 2]
        out.append(m)
    return out


def main():
    src, dst = sys.argv[1], sys.argv[2]
    rep = Report()
    os.makedirs(dst, exist_ok=True)
    parts = []
    if glob.glob(os.path.join(src, "matrix*.json")):
        rows = [r for r in rep.keep(load_matrix(src)) if r["nodes"] in SIZES]
        parts += ["## Throughput", rep.throughput_tables(rows)]
        for wf in sorted({r["write_frac"] for r in rows}):
            parts += [f"## Latency under load, {wf*100:.0f}% writes", rep.latency_table(rows, wf), ""]
        parts += ["## Replication bandwidth", rep.bandwidth(rows), ""]
    fpath = os.path.join(src, "faults.json")
    if os.path.exists(fpath):
        reps = json.load(open(fpath))
        parts += ["## Fault tests", rep.faults_table(reps), "", "## Fault test details", rep.faults_details(reps)]
    with open(os.path.join(dst, "tables.md"), "w") as f:
        f.write("\n\n".join(parts) + "\n")


if __name__ == "__main__":
    main()
