#!/usr/bin/env python3
"""Render results/matrix.json and results/faults.json as Markdown tables and SVG charts.

    python3 tools/report.py article results/ article/      # systems compared in the article
    python3 tools/report.py variants results/ notes/       # all sqlite_bkrepl variants side by side

Writes <out>/tables.md and <out>/*.svg. No third-party dependencies; the SVGs use
currentColor for text and axes so they follow the page's light/dark theme.
"""
import glob
import json
import math
import os
import re
import sys

MODES = {
    # display order: system key, label, colour
    "article": [
        ("postgres", "PostgreSQL (3 Patroni + async replicas)", "#6d597a"),
        ("proto-bcast-lease", "sqlite_bkrepl", "#2a9d8f"),
        ("rqlite-weak", "rqlite (weak reads, the default)", "#f4a261"),
        ("dqlite", "dqlite", "#e76f51"),
        ("litefs", "LiteFS (Consul lease, async replicas)", "#ec4647"),
        ("sqld", "libSQL sqld (fixed primary, async replicas)", "#6a4ce2"),
        ("bedrock", "Bedrock (async commit)", "#ee7fac"),
        ("etcd", "etcd (key-value, linearizable reads)", "#008a17"),
    ],
    "variants": [
        ("proto-bcast-lease", "bcast commit + lease reads", "#2a9d8f"),
        ("proto-raft-lease", "raft commit + lease reads", "#8ab17d"),
        ("proto-bcast", "bcast commit + barrier reads", "#264653"),
        ("rqlite-weak", "rqlite (weak), reference", "#f4a261"),
    ],
}
# Systems drawn at a single fixed size (none now: PostgreSQL runs at every size, 3 Patroni nodes
# plus plain async read replicas). Cluster sizes reported in the tables:
FIXED = ()
SIZES = (1, 5, 10, 20, 50, 100)  # 1 node: reference, no replication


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
    def __init__(self, mode):
        self.systems = MODES[mode]
        self.label = {k: l for k, l, _ in self.systems}
        self.color = {k: c for k, _, c in self.systems}
        self.order = {k: i for i, (k, _, _) in enumerate(self.systems)}

    def keep(self, rows):
        return [r for r in rows if r["system"] in self.order]

    def sysorder(self, names):
        return sorted(set(names), key=lambda s: self.order[s])

    def throughput_tables(self, rows):
        out = []
        sizes = sorted({r["nodes"] for r in rows if r["system"] not in FIXED})
        for wf in sorted({r["write_frac"] for r in rows}):
            sub = [r for r in rows if r["write_frac"] == wf]
            out.append(f"**{wf*100:.0f}% writes** — operations/s (reads · writes)\n")
            out.append("| system | " + " | ".join(f"{n} nodes" for n in sizes) + " |")
            out.append("|---|" + "---|" * len(sizes))
            for s in self.sysorder(r["system"] for r in sub):
                cells = []
                for n in sizes:
                    if s in FIXED:
                        r = next((r for r in sub if r["system"] == s), None) if n == sizes[0] else None
                        if r and r["nodes"] != n:
                            cells.append(f"{fmt(r['ops_per_s'])} ({fmt(r['reads_per_s'])} · {fmt(r['writes_per_s'])}){spread(r)} at {r['nodes']} nodes")
                            continue
                    else:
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
        per_write = {}
        for s in self.sysorder(r["system"] for r in rows):
            for n in sorted({r["nodes"] for r in rows if r["system"] == s}):
                sub = [r for r in rows if r["system"] == s and r["nodes"] == n and "repl_bytes_per_op" in r]
                if len(sub) < 2:
                    continue
                W, R = self.fit([(r["write_frac"], r["repl_bytes_per_op"]) for r in sub])
                NW, _ = self.fit([(r["write_frac"], r["net_bytes_per_op"]) for r in sub])
                peak = max(r["repl_mb_per_s"] for r in sub)
                per_write[(s, n)] = W
                out.append(f"| {self.label[s]} | {n} | {fbytes(W)} | {fbytes(R)} | {fbytes(NW)} | {peak:.1f} MB/s |")
        return "\n".join(out), per_write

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

    def chart(self, rows, path, title, y, ylabel, fixed_line=True, valfmt=fmt):
        """Metric vs cluster size, log y; fixed-size systems drawn as dashed reference lines."""
        W, H, L, R, T, B = 680, 360, 64, 220, 36, 44
        sizes = sorted({r["nodes"] for r in rows if r["system"] not in FIXED})
        vals = [y(r) for r in rows if y(r) and y(r) > 0]
        if not vals:
            return
        lo = 10 ** math.floor(math.log10(min(vals)))
        hi = 10 ** math.ceil(math.log10(max(vals)))
        if hi / lo < 100:
            hi = lo * 100
        px = lambda i: L + (W - L - R) * (i + 0.5) / len(sizes)
        py = lambda v: T + (H - T - B) * (1 - (math.log10(v) - math.log10(lo)) / (math.log10(hi) - math.log10(lo)))
        s = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" font-family="system-ui, sans-serif" font-size="12" role="img" aria-label="{title}">',
             f'<text x="{L}" y="20" font-size="14" font-weight="600" fill="currentColor">{title}</text>']
        d = lo
        while d <= hi * 1.0001:
            yy = py(d)
            s.append(f'<line x1="{L}" x2="{W-R}" y1="{yy:.1f}" y2="{yy:.1f}" stroke="currentColor" stroke-opacity="0.15"/>')
            s.append(f'<text x="{L-6}" y="{yy+4:.1f}" text-anchor="end" fill="currentColor" fill-opacity="0.7">{valfmt(d)}</text>')
            d *= 10
        for i, n in enumerate(sizes):
            s.append(f'<text x="{px(i):.1f}" y="{H-B+18}" text-anchor="middle" fill="currentColor" fill-opacity="0.7">{n} nodes</text>')
        mid = (T + H - B) / 2
        s.append(f'<text x="14" y="{mid:.0f}" transform="rotate(-90 14 {mid:.0f})" text-anchor="middle" fill="currentColor" fill-opacity="0.7">{ylabel}</text>')
        ly = T
        for sysname in self.sysorder(r["system"] for r in rows):
            pts = sorted([r for r in rows if r["system"] == sysname and y(r) and y(r) > 0], key=lambda r: r["nodes"])
            if not pts:
                continue
            col = self.color[sysname]
            label = self.label[sysname]
            if sysname in FIXED:
                yy = py(y(pts[0]))
                s.append(f'<line x1="{L}" x2="{W-R}" y1="{yy:.1f}" y2="{yy:.1f}" stroke="{col}" stroke-width="2" stroke-dasharray="6 4"/>')
                label += f" ({pts[0]['nodes']} nodes)" if "nodes" not in label else ""
            else:
                xy = [(px(sizes.index(r["nodes"])), py(y(r))) for r in pts]
                s.append('<polyline fill="none" stroke="%s" stroke-width="2" points="%s"/>' % (col, " ".join(f"{a:.1f},{b:.1f}" for a, b in xy)))
                for a, b in xy:
                    s.append(f'<circle cx="{a:.1f}" cy="{b:.1f}" r="3.5" fill="{col}"/>')
            s.append(f'<rect x="{W-R+12}" y="{ly-8}" width="14" height="3" fill="{col}"/>')
            s.append(f'<text x="{W-R+32}" y="{ly-3}" fill="currentColor">{label}</text>')
            ly += 18
        s.append("</svg>")
        with open(path, "w") as f:
            f.write("\n".join(s))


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
    mode, src, dst = sys.argv[1], sys.argv[2], sys.argv[3]
    rep = Report(mode)
    os.makedirs(dst, exist_ok=True)
    parts = []
    if glob.glob(os.path.join(src, "matrix*.json")):
        # the earlier 3-node-only PostgreSQL runs stay in the JSON but are not tabulated
        rows = [r for r in rep.keep(load_matrix(src)) if r["nodes"] in SIZES]
        parts += ["## Throughput", rep.throughput_tables(rows)]
        for wf in sorted({r["write_frac"] for r in rows}):
            sub = [r for r in rows if r["write_frac"] == wf]
            rep.chart(sub, os.path.join(dst, f"throughput-{int(wf*100)}w.svg"), f"Max throughput, {wf*100:.0f}% writes",
                      lambda r: r["ops_per_s"], "operations / s (log)")
            parts += [f"## Latency under load, {wf*100:.0f}% writes", rep.latency_table(rows, wf), ""]
        bw, per_write = rep.bandwidth(rows)
        parts += ["## Replication bandwidth", bw, ""]
        bw_rows = [{"system": s, "nodes": n, "w": W} for (s, n), W in per_write.items()]
        rep.chart(bw_rows, os.path.join(dst, "bytes-per-write.svg"), "Replication bytes per write",
                  lambda r: r["w"], "bytes sent node→node per write (log)", valfmt=fbytes)
    fpath = os.path.join(src, "faults.json")
    if os.path.exists(fpath):
        reps = json.load(open(fpath))
        parts += ["## Fault tests", rep.faults_table(reps), "", "## Fault test details", rep.faults_details(reps)]
    with open(os.path.join(dst, "tables.md"), "w") as f:
        f.write("\n\n".join(parts) + "\n")


if __name__ == "__main__":
    main()
