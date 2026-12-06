#!/usr/bin/env python3
"""Figures for the article: grouped horizontal bar charts (SVG) from results/*.json.

    python3 tools/charts.py results article

Writes <out>/fig-throughput.svg, fig-latency.svg, fig-bandwidth.svg, fig-failover.svg.
Colours: the validated categorical palette from the dataviz reference (light and dark steps;
the SVGs switch with prefers-color-scheme). Every bar is labelled with its system and value, and
the exact numbers are in tables.md (python3 tools/report.py article results article).
"""
import json
import math
import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from report import load_matrix  # noqa: E402

# system key -> (label, slot); colour follows the system in every figure
SYSTEMS = [
    ("proto-bcast-lease", "sqlite_bkrepl", 1),
    ("rqlite-weak", "rqlite", 2),
    ("dqlite", "dqlite", 3),
    ("postgres", "PostgreSQL", 4),
]
LIGHT = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac"]
DARK = ["#338ced", "#e76624", "#00a888", "#d28e05", "#e24d8b"]
SIZES = [1, 5, 10, 20]
FONT = "font-family:system-ui,-apple-system,'Segoe UI',sans-serif"


def style():
    css = [f"text{{{FONT};font-size:12px}}",
           ".t{fill:#191919}.m{fill:#666}.g{stroke:#ebebeb}.ax{stroke:#bdbdbd}.h{font-weight:600;font-size:13px}"]
    for i, c in enumerate(LIGHT, 1):
        css.append(f".s{i}{{stroke:{c};fill:{c}}}")
    dark = [".t{fill:#efefef}.m{fill:#9c9c9c}.g{stroke:#2e2e2e}.ax{stroke:#555}"]
    for i, c in enumerate(DARK, 1):
        dark.append(f".s{i}{{stroke:{c};fill:{c}}}")
    return "<style>" + "".join(css) + "@media (prefers-color-scheme: dark){" + "".join(dark) + "}</style>"


def nice(v, unit=""):
    if unit == " ms" and v >= 1000:
        return f"{v/1000:g} s"
    if v >= 1e6:
        s = f"{v/1e6:g}M"
    elif v >= 1e3:
        s = f"{v/1e3:g}k"
    else:
        s = f"{v:g}"
    return s + unit


def hbar_panel(x0, y0, w, title, groups, lo, hi, ticks, unit="", L=150, axis="", linear=False):
    """Horizontal bars (linear or log scale), grouped by system.

    groups: [(slot, system label, [(row label, value), ...])]. Returns (svg parts, height)."""
    out = [f'<text class="t h" x="{x0}" y="{y0+12}">{title}'
           + (f'<tspan class="m" style="font-weight:400;font-size:12px">  ·  {axis}</tspan>' if axis else "") + '</text>']
    R, bar, gap, ggap = 46, 11, 3, 9
    pw = w - L - R
    top = y0 + 24

    if linear:
        lo = 0

    def px(v):
        v = min(max(v, lo), hi)
        if linear:
            return x0 + L + v / hi * pw
        return x0 + L + (math.log10(v) - math.log10(lo)) / (math.log10(hi) - math.log10(lo)) * pw

    rows = sum(len(g[2]) for g in groups)
    ph = rows * (bar + gap) + (len(groups) - 1) * ggap
    for t in ticks:
        out.append(f'<line class="g" x1="{px(t):.1f}" x2="{px(t):.1f}" y1="{top}" y2="{top+ph}"/>')
        out.append(f'<text class="m" x="{px(t):.1f}" y="{top+ph+14}" text-anchor="middle">{nice(t)}</text>')
    y = top
    for slot, label, items in groups:
        out.append(f'<text class="t" x="{x0}" y="{y+bar-1:.1f}">{label}</text>')
        for name, v in items:
            if name:
                out.append(f'<text class="m" x="{x0+L-6}" y="{y+bar-1:.1f}" text-anchor="end">{name}</text>')
            if v and v > 0:
                wpx = max(px(v) - px(lo), 1.5 if linear else 5)
                r = min(3, wpx / 2, bar / 2)
                out.append(f'<path class="s{slot}" d="M{px(lo):.1f},{y:.1f}h{wpx-r:.1f}a{r},{r} 0 0 1 {r},{r}v{bar-2*r}'
                           f'a{r},{r} 0 0 1 -{r},{r}h{-(wpx-r):.1f}Z"><title>{label}{", " + name if name else ""}: '
                           f'{nice(float(f"{v:.3g}"), unit)}</title></path>')
                out.append(f'<text class="t" style="font-size:11px" x="{px(lo)+wpx+4:.1f}" y="{y+bar-1:.1f}">'
                           f'{nice(float(f"{v:.2g}"), unit)}</text>')
            y += bar + gap
        y += ggap
    out.append(f'<line class="ax" x1="{px(lo):.1f}" x2="{px(lo):.1f}" y1="{top}" y2="{top+ph}"/>')
    return out, ph + 24 + 20


def grid(panels, cols, W, colgap=24, rowgap=22):
    """Lay out [(fn(x0, y0, w) -> (parts, h))] in a grid; returns parts and total height."""
    pw = (W - (cols - 1) * colgap) / cols
    body, y, h = [], 0, 0
    for i, fn in enumerate(panels):
        if i % cols == 0 and i:
            y += h + rowgap
            h = 0
        parts, ph = fn((i % cols) * (pw + colgap), y, pw)
        body += parts
        h = max(h, ph)
    return body, y + h


def size_title(n):
    return "1 node, 1 client (no replication)" if n == 1 else f"{n} nodes"


def cell(rows, key, n, wf):
    return next((r for r in rows if r["system"] == key and r["nodes"] == n and r["write_frac"] == wf), None)


def svg(w, h, body, desc):
    pad = 16
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w+2*pad} {h}" width="{w+2*pad}" height="{h}" role="img">'
            f'<title>{desc}</title>{style()}<g transform="translate({pad},0)">' + "".join(body) + "</g></svg>\n")


def figure(path, W, title, subtitle, panels, cols, rowgap=22):
    """Title and subtitle above a grid of panels."""
    head = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">{title}</text>',
            f'<text class="m" x="0" y="40">{subtitle}</text>']
    body, h = grid(panels, cols, W, rowgap=rowgap)
    body = head + [f'<g transform="translate(0,58)">'] + body + ["</g>"]
    open(path, "w").write(svg(W, h + 58, body, f"{title}. {subtitle}"))


def linear_ticks(hi, n=5):
    """Round step so that about n ticks cover 0..hi; returns (ticks, top)."""
    raw = hi / n
    mag = 10 ** math.floor(math.log10(raw))
    step = next(m * mag for m in (1, 2, 2.5, 5, 10) if m * mag >= raw)
    top = math.ceil(hi / step) * step
    return [step * i for i in range(int(round(top / step)) + 1)], top


def scale_args(values, linear, lo, hi, ticks, unit_name):
    if not linear:
        return dict(lo=lo, hi=hi, ticks=ticks, axis=f"{unit_name}, log scale")
    t, top = linear_ticks(max(v for v in values if v))
    return dict(lo=0, hi=top, ticks=t, axis=unit_name, linear=True)


WFS = [0.0, 0.05, 0.10, 0.50, 0.90, 1.0]


def suffix(linear):
    return "" if linear else "-log"


def throughput(rows, dst, linear=False):
    data = {}
    for n in SIZES:
        data[n] = [(slot, label, [(f"{wf*100:.0f}% w", (cell(rows, key, n, wf) or {}).get("ops_per_s")) for wf in WFS])
                   for key, label, slot in SYSTEMS]
    vals = [v for g in data.values() for _, _, it in g for _, v in it]
    sc = scale_args(vals, linear, 50, 300000, [100, 1000, 10000, 100000], "ops/s")

    def panel(n):
        return lambda x, y, w: hbar_panel(x, y, w, size_title(n), data[n], L=118, **sc)
    figure(os.path.join(dst, f"fig-throughput{suffix(linear)}.svg"), 760,
           "Throughput: operations per second (higher is better)",
           "2 clients per node (1 client on 1 node), point reads and single-row updates; bars per write mix",
           [panel(n) for n in SIZES], 2)


def latency(rows, dst, linear=False):
    metrics = [("read p50", "read_p50_ms"), ("write p50", "write_p50_ms"), ("write p99", "write_p99_ms")]
    data = {}
    for n in SIZES:
        data[n] = [(slot, label, [(m, (cell(rows, key, n, 0.05) or {}).get(f)) for m, f in metrics])
                   for key, label, slot in SYSTEMS]
    vals = [v for g in data.values() for _, _, it in g for _, v in it]
    sc = scale_args(vals, linear, 0.05, 10000, [0.1, 1, 10, 100, 1000], "ms")

    def panel(n):
        return lambda x, y, w: hbar_panel(x, y, w, size_title(n), data[n], unit=" ms", L=136, **sc)
    figure(os.path.join(dst, f"fig-latency{suffix(linear)}.svg"), 760,
           "Latency at 5% writes (lower is better)",
           "Median read, median write and 99th-percentile write; 2 clients per node (1 on 1 node)",
           [panel(n) for n in SIZES], 2)


def bytes_per_write(rows, key, n):
    """Least-squares fit of node-to-node bytes per op against the write fraction, read at 100%."""
    sub = [r for r in rows if r["system"] == key and r["nodes"] == n and "repl_bytes_per_op" in r]
    if len(sub) < 2:
        return None
    xs = [r["write_frac"] for r in sub]
    ys = [r["repl_bytes_per_op"] for r in sub]
    mx, my = sum(xs) / len(xs), sum(ys) / len(ys)
    b = sum((x - mx) * (y - my) for x, y in zip(xs, ys)) / sum((x - mx) ** 2 for x in xs)
    return my - b * mx + b


def bandwidth(rows, dst, linear=False):
    sizes = [n for n in SIZES if n > 1]  # a single node sends nothing
    data = {n: [(slot, label, [("", bytes_per_write(rows, key, n))]) for key, label, slot in SYSTEMS] for n in sizes}
    vals = [v for g in data.values() for _, _, it in g for _, v in it]
    sc = scale_args(vals, linear, 50, 1000000, [100, 1000, 10000, 100000, 1000000], "bytes")

    def panel(n):
        return lambda x, y, w: hbar_panel(x, y, w, f"{n} nodes", data[n], unit="B", L=90, **sc)
    figure(os.path.join(dst, f"fig-bandwidth{suffix(linear)}.svg"), 520,
           "Replication bandwidth: bytes per write (lower is better)",
           "Node-to-node bytes on the network for each write, fitted across write mixes",
           [panel(n) for n in sizes], 1, rowgap=10)


def failover(faults, dst):
    W = 760
    rows = []
    for key, label, slot in SYSTEMS:
        rep = next((r for r in faults if r["system"] == key), None)
        if not rep:
            continue
        crash = part = None
        for c in rep["checks"]:
            if c["scenario"] == "leader-kill" and c["name"] == "new leader elected":
                crash = dur(re.search(r"outage (\S+)", c["detail"]).group(1))
            if c["scenario"] == "partition-leader-minority" and c["name"] == "majority side elects a leader":
                part = dur(re.search(r"after (\S+)", c["detail"]).group(1))
        if key == "postgres":
            label += " (3 nodes)"
        rows.append((slot, label, crash, part))
    bar, gap, L = 14, 8, 200
    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">Failover: how long writes stop (shorter is better)</text>',
            f'<text class="m" x="0" y="40">5 nodes (PostgreSQL: its 3 Patroni nodes), writers on every node; seconds</text>']
    top, xmax = 50, 30
    pw = W - L - 60
    for title, idx in [("Leader crash: longest write outage", 2),
                       ("Partition: time until the majority side elects a leader", 3)]:
        top += 30
        body.append(f'<text class="t h" x="0" y="{top-12}">{title}</text>')

        def px(v):
            return L + v / xmax * pw
        ph = len(rows) * (bar + gap)
        for t in range(0, xmax + 1, 5):
            body.append(f'<line class="g" x1="{px(t):.1f}" x2="{px(t):.1f}" y1="{top}" y2="{top+ph}"/>')
            body.append(f'<text class="m" x="{px(t):.1f}" y="{top+ph+14}" text-anchor="middle">{t} s</text>')
        for i, r in enumerate(rows):
            y = top + i * (bar + gap) + gap / 2
            body.append(f'<text class="t" x="{L-10}" y="{y+bar/2+4:.1f}" text-anchor="end">{r[1]}</text>')
            v = r[idx]
            wpx = max(v / xmax * pw, 5)
            # bar anchored at 0 (square), rounded at the data end
            body.append(f'<path class="s{r[0]}" d="M{px(0):.1f},{y:.1f}h{wpx-4:.1f}a4,4 0 0 1 4,4v{bar-8}a4,4 0 0 1 -4,4h{-(wpx-4):.1f}Z">'
                        f'<title>{r[1]}: {v:.2f} s</title></path>')
            body.append(f'<text class="t" x="{px(0)+wpx+6:.1f}" y="{y+bar/2+4:.1f}">{v:.1f} s</text>')
        top += ph + 30
    h = top
    open(os.path.join(dst, "fig-failover.svg"), "w").write(
        svg(W, h, body, "Write outage after a leader crash and time to elect after a partition, seconds"))


def dur(s):
    m = re.fullmatch(r"(?:(\d+)m)?([\d.]+)(ms|s)", s)
    v = float(m.group(2)) / (1000 if m.group(3) == "ms" else 1)
    return v + 60 * int(m.group(1) or 0)


def main():
    src, dst = sys.argv[1], sys.argv[2]
    rows = load_matrix(src)
    for linear in (True, False):  # the article uses the linear versions; -log for comparison
        throughput(rows, dst, linear)
        latency(rows, dst, linear)
        bandwidth(rows, dst, linear)
    failover(json.load(open(os.path.join(src, "faults.json"))), dst)


if __name__ == "__main__":
    main()
