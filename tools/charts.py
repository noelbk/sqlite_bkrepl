#!/usr/bin/env python3
"""Figures for the article: grouped horizontal bar charts (SVG) from results/*.json.

    python3 tools/charts.py results article

Writes <out>/fig-summary.svg, fig-throughput.svg, fig-latency.svg, fig-bandwidth.svg, fig-failover.svg.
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
SYSTEMS = [  # display order; the slot (colour) stays with the system
    ("postgres", "PostgreSQL", 4),
    ("proto-bcast-lease", "sqlite_bkrepl", 1),
    ("rqlite-weak", "rqlite", 2),
    ("dqlite", "dqlite", 3),
    ("litefs", "LiteFS", 8),
    ("sqld", "libSQL", 7),
    ("bedrock", "Bedrock", 5),
    ("etcd", "etcd", 6),
]
# the reference categorical palette's eight slots; the display order above (slots 4,1,2,3,8,7,5,6)
# passes the adjacent-pair checks of dataviz/scripts/validate_palette.js in both modes
LIGHT = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac", "#008a17", "#6a4ce2", "#ec4647"]
DARK = ["#338ced", "#e76624", "#00a888", "#d28e05", "#e24d8b", "#0aac23", "#9887ef", "#eb6263"]
SIZES = [1, 5, 10, 20]
FONT = "font-family:system-ui,-apple-system,'Segoe UI',sans-serif"


def style():
    css = [f"text{{{FONT};font-size:12px}}",
           ".t{fill:#191919}.m{fill:#666}.g{stroke:#ebebeb}.ax{stroke:#bdbdbd}.k{stroke:#191919}.h{font-weight:600;font-size:13px}"]
    for i, c in enumerate(LIGHT, 1):
        css.append(f".s{i}{{stroke:{c};fill:{c}}}")
    dark = [".t{fill:#efefef}.m{fill:#9c9c9c}.g{stroke:#2e2e2e}.ax{stroke:#555}.k{stroke:#efefef}"]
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
        for it in items:  # (row label, value[, slot overriding the group's])
            name, v = it[0], it[1]
            sl = it[2] if len(it) > 2 else slot
            if name:
                out.append(f'<text class="m" x="{x0+L-6}" y="{y+bar-1:.1f}" text-anchor="end">{name}</text>')
            if v and v > 0:
                wpx = max(px(v) - px(lo), 1.5 if linear else 5)
                r = min(3, wpx / 2, bar / 2)
                out.append(f'<path class="s{sl}" d="M{px(lo):.1f},{y:.1f}h{wpx-r:.1f}a{r},{r} 0 0 1 {r},{r}v{bar-2*r}'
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
            # (seconds, elected?): a failed check means no new leader before the harness gave up
            if c["scenario"] == "leader-kill" and c["name"] == "new leader elected":
                crash = (dur(re.search(r"outage (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
            if c["scenario"] == "partition-leader-minority" and c["name"] == "majority side elects a leader":
                part = (dur(re.search(r"after (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
        if key == "postgres":
            label += " (3 nodes)"
        rows.append((slot, label, crash, part))
    bar, gap, L = 14, 8, 200
    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">Failover: how long writes stop (shorter is better)</text>',
            f'<text class="m" x="0" y="40">5 nodes (PostgreSQL: its 3 Patroni nodes), writers on every node; seconds, log scale</text>']
    top, xmin, xmax = 50, 0.1, 30  # log scale: sub-second and 20+ s outages on one axis
    pw = W - L - 60
    for title, idx in [("Leader crash: longest write outage", 2),
                       ("Partition: time until the majority side elects a leader", 3)]:
        top += 30
        body.append(f'<text class="t h" x="0" y="{top-12}">{title}</text>')

        def px(v):
            v = min(max(v, xmin), xmax)
            return L + (math.log10(v) - math.log10(xmin)) / (math.log10(xmax) - math.log10(xmin)) * pw
        ph = len(rows) * (bar + gap)
        for t in (0.1, 0.3, 1, 3, 10, 30):
            body.append(f'<line class="g" x1="{px(t):.1f}" x2="{px(t):.1f}" y1="{top}" y2="{top+ph}"/>')
            body.append(f'<text class="m" x="{px(t):.1f}" y="{top+ph+14}" text-anchor="middle">{t:g} s</text>')
        for i, r in enumerate(rows):
            y = top + i * (bar + gap) + gap / 2
            body.append(f'<text class="t" x="{L-10}" y="{y+bar/2+4:.1f}" text-anchor="end">{r[1]}</text>')
            v, elected = r[idx]
            if not elected:  # nothing to measure: say what happened instead of drawing a duration
                note = (f"no failover: writes stopped until the leader was restarted ({v:.0f} s)" if idx == 2
                        else f"no leader elected within the {v:.0f} s limit")
                body.append(f'<text class="m" x="{px(xmin)+6:.1f}" y="{y+bar/2+4:.1f}">{note}</text>')
                continue
            wpx = max(px(v) - px(xmin), 5)
            # bar anchored at the axis start (square), rounded at the data end
            body.append(f'<path class="s{r[0]}" d="M{px(xmin):.1f},{y:.1f}h{wpx-4:.1f}a4,4 0 0 1 4,4v{bar-8}a4,4 0 0 1 -4,4h{-(wpx-4):.1f}Z">'
                        f'<title>{r[1]}: {v:.2f} s</title></path>')
            body.append(f'<text class="t" x="{px(xmin)+wpx+6:.1f}" y="{y+bar/2+4:.1f}">{v:.1f} s</text>')
        top += ph + 30
    h = top
    open(os.path.join(dst, "fig-failover.svg"), "w").write(
        svg(W, h, body, "Write outage after a leader crash and time to elect after a partition, seconds"))


def logpx(lo, hi, w):
    """Map v in [lo, hi] (log scale) to 0..w."""
    return lambda v: (math.log10(min(max(v, lo), hi)) - math.log10(lo)) / (math.log10(hi) - math.log10(lo)) * w


def hbar(x, y, w, h, slot, left=False, tip=""):
    """A bar from x, w px long (leftwards if left), square at the axis and rounded at the data end."""
    w = max(w, 4)
    r = min(3, w / 2, h / 2)
    if left:
        d = (f"M{x:.1f},{y:.1f}h{-(w-r):.1f}a{r},{r} 0 0 0 -{r},{r}v{h-2*r}a{r},{r} 0 0 0 {r},{r}h{w-r:.1f}Z")
    else:
        d = (f"M{x:.1f},{y:.1f}h{w-r:.1f}a{r},{r} 0 0 1 {r},{r}v{h-2*r}a{r},{r} 0 0 1 -{r},{r}h{-(w-r):.1f}Z")
    return f'<path class="s{slot}" d="{d}"><title>{tip}</title></path>', w


def chunked(y0, W, title, sizes, sides, C=96):
    """Bars in chunks headed by cluster size, one row per system.

    sides: [(heading, fn(key, n) -> value, unit, lo, hi, ticks)], one (bars to the right of the
    system names) or two (a butterfly: the first grows leftwards from the names, the second
    rightwards). Returns (svg parts, height)."""
    bar, gap, head = 13, 4, 26
    out = []
    two = len(sides) == 2
    cx = (W - C) / 2 if two else 0          # left edge of the name column
    sw = (W - C) / 2 if two else W - C       # width of a side
    xs = [cx, cx + C] if two else [C]        # axis origin of each side
    out.append(f'<text class="t h" x="0" y="{y0+12}">{title}</text>')
    y = y0 + 24
    for k, (hd, *_r) in enumerate(sides):
        if two and k == 0:
            out.append(f'<text class="m" x="{xs[0]-4}" y="{y+10}" text-anchor="end">\u2190 {hd}</text>')
        else:
            out.append(f'<text class="m" x="{xs[k]+4}" y="{y+10}">{hd} \u2192</text>' if two else
                       f'<text class="m" x="{xs[k]}" y="{y+10}">{hd}</text>')
    y += 18
    top = y
    rows = []
    for n in sizes:
        rows.append(("head", n, y))
        y += head
        for key, label, slot in SYSTEMS:
            rows.append(("bar", (key, label, slot, n), y))
            y += bar + gap
    bottom = y
    # grid lines and ticks per side
    for k, (_hd, _fn, unit, lo, hi, ticks) in enumerate(sides):
        px = logpx(lo, hi, sw - 44)
        for t in ticks:
            x = xs[k] - px(t) if two and k == 0 else xs[k] + px(t)
            out.append(f'<line class="g" x1="{x:.1f}" x2="{x:.1f}" y1="{top}" y2="{bottom}"/>')
            out.append(f'<text class="m" x="{x:.1f}" y="{bottom+14}" text-anchor="middle">{nice(t)}{unit.strip() and " " + unit.strip() if t == ticks[-1] else ""}</text>')
    for kind, v, ry in rows:
        if kind == "head":
            out.append(f'<line class="ax" x1="0" x2="{W}" y1="{ry+6}" y2="{ry+6}"/>')
            out.append(f'<text class="t" style="font-weight:600" x="{cx + C/2 if two else 0}" y="{ry+20}" '
                       f'text-anchor="{"middle" if two else "start"}">{v} node{"s" if v > 1 else ""}</text>')
            continue
        key, label, slot, n = v
        out.append(f'<text class="t" x="{cx + C/2 if two else C-8}" y="{ry+bar-2}" '
                   f'text-anchor="{"middle" if two else "end"}">{label}</text>')
        for k, (hd, fn, unit, lo, hi, _t) in enumerate(sides):
            val = fn(key, n)
            if not val:
                continue
            px = logpx(lo, hi, sw - 44)
            left = two and k == 0
            o = xs[k] - 4 if left else xs[k] + 4
            path, wpx = hbar(o, ry, px(val), bar, slot, left, f"{label}, {n} nodes, {hd}: {nice(float(f'{val:.3g}'), unit)}")
            out.append(path)
            tx = o - wpx - 4 if left else o + wpx + 4
            out.append(f'<text class="t" style="font-size:11px" x="{tx:.1f}" y="{ry+bar-2}" '
                       f'text-anchor="{"end" if left else "start"}">{nice(float(f"{val:.2g}"), unit)}</text>')
    return out, bottom - y0 + 20


def per_replica(y0, W, rows, sizes, C=96):
    """One bar per system: replication bytes per write per replica (bytes / (n-1)), averaged over
    the cluster sizes, labelled with its range across them."""
    bar, gap = 13, 4
    lo, hi, ticks = 100, 30000, [100, 1000, 10000]
    px = logpx(lo, hi, W - C - 120)
    out = [f'<text class="t h" x="0" y="{y0+12}">Replication overhead</text>',
           f'<text class="m" x="{C}" y="{y0+34}">bytes sent between nodes per write, per replica; mean over {", ".join(map(str, sizes))} nodes (range)</text>']
    top = y0 + 44
    y = top + 4
    for key, label, slot in SYSTEMS:
        vs = [bytes_per_write(rows, key, n) / (n - 1) for n in sizes if bytes_per_write(rows, key, n)]
        if not vs:
            continue
        v = sum(vs) / len(vs)
        out.append(f'<text class="t" x="{C-8}" y="{y+bar-2}" text-anchor="end">{label}</text>')
        path, wpx = hbar(C + 4, y, px(v), bar, slot, False,
                         f"{label}: " + ", ".join(f"{n} nodes {x:.0f} B" for n, x in zip(sizes, vs)))
        out.append(path)
        out.append(f'<text class="t" style="font-size:11px" x="{C+4+wpx+4:.1f}" y="{y+bar-2}">'
                   f'{nice(float(f"{v:.2g}"), "B")}  <tspan class="m">({nice(float(f"{min(vs):.2g}"))}\u2013{nice(float(f"{max(vs):.2g}"), "B")})</tspan></text>')
        y += bar + gap
    for t in ticks:
        x = C + 4 + px(t)
        out.insert(2, f'<line class="g" x1="{x:.1f}" x2="{x:.1f}" y1="{top}" y2="{y}"/>')
        out.append(f'<text class="m" x="{x:.1f}" y="{y+14}" text-anchor="middle">{nice(t, "B")}</text>')
    return out, y - y0 + 20


def failover_times(faults):
    """system key -> {"crash": (s, elected), "partition": (s, elected)} from the fault run."""
    out = {}
    for rep in faults:
        d = out.setdefault(rep["system"], {})
        for c in rep["checks"]:
            if c["scenario"] == "leader-kill" and c["name"] == "new leader elected":
                d["crash"] = (dur(re.search(r"outage (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
            if c["scenario"] == "partition-leader-minority" and c["name"] == "majority side elects a leader":
                d["partition"] = (dur(re.search(r"after (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
    return out


def summary(rows, faults, dst, n=10):
    """The article's first-page figure: two tables, one row per system and a small log-scale bar
    per column. Top: median read and write latency per client at 10% writes on n nodes. Bottom: failover times from the fault run (5 nodes) and replication bytes per
    replica on n nodes."""
    wf = 0.10
    W, C, bar, gap = 760, 104, 14, 8
    fo = failover_times(faults)

    def lat(f):
        return lambda k: ((cell(rows, k, n, wf) or {}).get(f), True)

    def fail(which):
        return lambda k: fo.get(k, {}).get(which, (None, True))

    def per_rep(k):
        b = bytes_per_write(rows, k, n)
        return (b / (n - 1) if b else None), True
    ms = lambda v: nice(float(f"{v:.2g}"), " ms")
    sec = lambda v: f"{v:.2f} s" if v < 1 else f"{v:.1f} s" if v < 10 else f"{v:.0f} s"
    by = lambda v: nice(float(f"{v:.2g}"), " B")

    def table(y0, title, notes, cols):
        """cols: (heading, unit line, value fn -> (v, ok), (lo, hi) log scale, label fn, idle fn,
        text when not ok). Returns (svg parts, bottom y)."""
        cw = (W - C) / len(cols)
        out = [f'<text class="t" style="font-size:14px;font-weight:600" x="0" y="{y0+14}">{title}</text>']
        y = y0 + 14
        for t in notes:
            y += 16
            out.append(f'<text class="m" x="0" y="{y}">{t}</text>')
        top = y + 14
        for j, (hd, sub, *_r) in enumerate(cols):
            x = C + j * cw
            out.append(f'<text class="t" style="font-weight:600" x="{x+6:.1f}" y="{top+12}">{hd}</text>')
            out.append(f'<text class="m" style="font-size:11px" x="{x+6:.1f}" y="{top+26}">{sub}</text>')
        y = top + 38
        out.append(f'<line class="ax" x1="0" x2="{W}" y1="{y}" y2="{y}"/>')
        y += gap
        for key, label, slot in SYSTEMS:
            out.append(f'<text class="t" x="{C-8}" y="{y+bar-3}" text-anchor="end">{label}</text>')
            for j, (hd, _s, fn, (lo, hi), fmt, idl, none) in enumerate(cols):
                x = C + j * cw + 6
                v, ok = fn(key)
                if v is None:
                    continue
                if not ok:  # no new leader: nothing to draw
                    out.append(f'<text class="m" style="font-size:11px" x="{x:.1f}" y="{y+bar-3}">{none(v)}</text>')
                    continue
                px = logpx(lo, hi, cw - 70)
                iv = idl(key) if idl else None
                path, wpx = hbar(x, y, px(v), bar, slot, False,
                                 f"{label}, {hd}: {fmt(v)}" + (f"; idle {fmt(iv)}" if iv else ""))
                out.append(path)
                if iv:  # idle latency: one client on a non-leader node, nothing else running
                    ix = x + max(px(iv), 2)
                    out.append(f'<line class="k" stroke-width="2" x1="{ix:.1f}" x2="{ix:.1f}" y1="{y-3}" y2="{y+bar+3}">'
                               f'<title>{label}, {hd}, idle: {fmt(iv)}</title></line>')
                    wpx = max(wpx, ix - x)
                out.append(f'<text class="t" style="font-size:11px" x="{x+wpx+4:.1f}" y="{y+bar-3}">{fmt(v)}</text>')
            y += bar + gap
        for j in range(1, len(cols)):
            x = C + j * cw
            out.append(f'<line class="g" x1="{x:.1f}" x2="{x:.1f}" y1="{top}" y2="{y}"/>')
        out.append(f'<line class="ax" x1="0" x2="{W}" y1="{y}" y2="{y}"/>')
        return out, y

    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">At a glance: {n} nodes, 10% writes (lower is better)</text>',
            f'<text class="m" x="0" y="40">2 clients per node, 1 ms one-way delay between nodes; medians of three runs; bars on log scales.</text>']
    p1, y = table(60, "Latency", [
        "Median per client under load: every client weighs the same, however many queries it made."], [
        ("Read", "median per client", lat("read_p50_ms"), (0.03, 300), ms, None, None),
        ("Write", "median per client", lat("write_p50_ms"), (0.03, 300), ms, None, None),
    ])
    p2, y = table(y + 30, "Failure recovery and network overhead", [
        f"Failover from the fault tests on 5 nodes (PostgreSQL: its 3 Patroni nodes); replication on {n} nodes."], [
        ("Failover: crash", "writes stopped", fail("crash"), (0.03, 60), sec, None, lambda v: "none until restarted"),
        ("Failover: partition", "until new leader", fail("partition"), (0.03, 60), sec, None, lambda v: f"none in {v:.0f} s"),
        ("Replication", "bytes/write/replica", per_rep, (30, 10000), by, None, None),
    ])
    body += p1 + p2
    body.append(f'<text class="m" style="font-size:11px" x="0" y="{y+18}">Bedrock\u2019s 0.06 s crash failover lost 3 acknowledged writes; '
                f'libSQL has no failover by design. Other node counts and write mixes: tables.md.</text>')
    open(os.path.join(dst, "fig-summary.svg"), "w").write(
        svg(W, y + 30, body, f"Median read and write latency, failover time and replication bytes per replica, {n} nodes at 10% writes"))


def dur(s):
    m = re.fullmatch(r"(?:(\d+)m)?([\d.]+)(ms|s)", s)
    v = float(m.group(2)) / (1000 if m.group(3) == "ms" else 1)
    return v + 60 * int(m.group(1) or 0)


def main():
    src, dst = sys.argv[1], sys.argv[2]
    rows = load_matrix(src)
    for linear in (True, False):  # the article uses the -log versions (values span 2-4 decades)
        throughput(rows, dst, linear)
        latency(rows, dst, linear)
        bandwidth(rows, dst, linear)
    faults = json.load(open(os.path.join(src, "faults.json")))
    summary(rows, faults, dst)
    failover(faults, dst)


if __name__ == "__main__":
    main()
