#!/usr/bin/env python3
"""Figures for the article: grouped horizontal bar charts (SVG) from results/*.json.

    python3 tools/charts.py results article

Writes <out>/fig-summary.svg, fig-latency.svg and fig-bandwidth.svg.
Colours: the validated categorical palette from the dataviz reference (light and dark steps;
the SVGs switch with prefers-color-scheme). Every bar is labelled with its system and value, and
the exact numbers are in tables.md (python3 tools/report.py results article).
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
           ".t{fill:#191919}.m{fill:#666}.g{stroke:#ebebeb}.ax{stroke:#bdbdbd}.k{stroke:#191919}.h{font-weight:600;font-size:13px}.bk{stroke:#fff;stroke-width:2}"]
    for i, c in enumerate(LIGHT, 1):
        css.append(f".s{i}{{stroke:{c};fill:{c}}}")
    dark = [".t{fill:#efefef}.m{fill:#9c9c9c}.g{stroke:#2e2e2e}.ax{stroke:#555}.k{stroke:#efefef}.bk{stroke:#191919}"]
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


def hbar_panel(x0, y0, w, title, groups, lo, hi, ticks, unit="", L=150, axis=""):
    """Horizontal bars on a linear scale from lo, grouped by system; a value past hi is drawn
    clipped at hi with a break mark, and labelled with its real value.

    groups: [(slot, system label, [(row label, value), ...])]. Returns (svg parts, height)."""
    out = [f'<text class="t h" x="{x0}" y="{y0+12}">{title}'
           + (f'<tspan class="m" style="font-weight:400;font-size:12px">\u2002·\u2002{axis}</tspan>' if axis else "") + '</text>']
    R, bar, gap, ggap = 46, 11, 3, 9
    pw = w - L - R
    top = y0 + 24

    def px(v):
        v = min(max(v, lo), hi)
        return x0 + L + (v - lo) / (hi - lo) * pw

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
                wpx = max(px(v) - px(lo), 5)
                r = min(3, wpx / 2, bar / 2)
                out.append(f'<path class="s{sl}" d="M{px(lo):.1f},{y:.1f}h{wpx-r:.1f}a{r},{r} 0 0 1 {r},{r}v{bar-2*r}'
                           f'a{r},{r} 0 0 1 -{r},{r}h{-(wpx-r):.1f}Z"><title>{label}{", " + name if name else ""}: '
                           f'{nice(float(f"{v:.3g}"), unit)}</title></path>')
                if v > hi:
                    out.append(brk(px(lo) + wpx - 14, y, bar))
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


def size_label(n):
    return "1 node" if n == 1 else f"{n} nodes"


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




def latency(rows, dst, wfs=(0.05, 0.10, 0.50, 0.90)):
    """A 2x2 grid, one panel per write mix. Each panel is a butterfly: median read per client
    growing left, median write growing right, in chunks by cluster size. All panels share one
    scale."""
    W, colgap, rowgap, top = 1060, 36, 28, 58

    def m(wf, f):
        return lambda k, n: (cell(rows, k, n, wf) or {}).get(f)
    pw = (W - colgap) / 2
    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">Median latency by cluster size and write mix (lower is better)</text>',
            '<text class="m" x="0" y="40">Per client, 2 clients per node (1 on 1 node); 1 ms one-way delay between nodes; '
            'same scale in every panel; bars past 60 ms are cut short</text>']
    y, h = top, 0
    for i, wf in enumerate(wfs):
        if i and i % 2 == 0:
            y += h + rowgap
        x = (i % 2) * (pw + colgap)
        sides = [("read", m(wf, "read_p50_ms"), ms, 0, 12, [5, 10], " ms"),
                 ("write", m(wf, "write_p50_ms"), ms, 0, 60, [20, 40, 60], " ms")]
        parts, ph = butterfly(30, pw, sides, [(size_label(n), n) for n in SIZES], C=100)
        body.append(f'<g transform="translate({x:.1f},{y})">')
        body.append(f'<text class="t" style="font-size:15px;font-weight:600" x="0" y="16">{wf*100:.0f}% writes</text>')
        body += parts + ["</g>"]
        h = max(h, ph + 30) if i % 2 else ph + 30
    open(os.path.join(dst, "fig-latency.svg"), "w").write(
        svg(W, y + h + 4, body, "Median read and write latency per client by cluster size at 5%, 10%, 50% and 90% writes"))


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


def bandwidth(rows, dst):
    sizes = [n for n in SIZES if n > 1]  # a single node sends nothing
    data = {n: [(slot, label, [("", bytes_per_write(rows, key, n))]) for key, label, slot in SYSTEMS] for n in sizes}
    # each panel's own linear scale: dqlite's 20-node bytes would flatten the 5-node panel
    sc = {5: (25000, [10000, 20000]), 10: (60000, [20000, 40000, 60000]), 20: (200000, [50000, 100000, 150000, 200000])}

    def panel(n):
        hi, ticks = sc[n]
        return lambda x, y, w: hbar_panel(x, y, w, f"{n} nodes", data[n], 0, hi, ticks, unit="B", L=90, axis="bytes")
    figure(os.path.join(dst, "fig-bandwidth.svg"), 520,
           "Replication bandwidth: bytes per write (lower is better)",
           "Node-to-node bytes on the network for each write, fitted across write mixes; each panel has its own scale",
           [panel(n) for n in sizes], 1, rowgap=10)


def failover_times(faults):
    """system key -> {"crash": (s, elected), "partition": (s, elected)} from the fault run; a
    failed check means no new leader before the harness gave up."""
    out = {}
    for rep in faults:
        d = out.setdefault(rep["system"], {})
        for c in rep["checks"]:
            if c["scenario"] == "leader-kill" and c["name"] == "new leader elected":
                d["crash"] = (dur(re.search(r"outage (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
            if c["scenario"] == "partition-leader-minority" and c["name"] == "majority side elects a leader":
                d["partition"] = (dur(re.search(r"after (\S+)", c["detail"]).group(1)), c["outcome"] != "FAIL")
    return out


def linpx(lo, hi, w):
    """Map v in [lo, hi] (linear scale, clamped) to 0..w."""
    return lambda v: (min(max(v, lo), hi) - lo) / (hi - lo) * w


def brk(x, y, h):
    """Two slashes across a bar at x: the bar is cut short, its value is off the axis."""
    return "".join(f'<path d="M{x+d:.1f},{y+h+1:.1f}l5,{-h-2}" class="bk"/>' for d in (0, 5))


def hbar(x, y, w, h, slot, left=False, tip=""):
    """A bar from x, w px long (leftwards if left), square at the axis and rounded at the data end."""
    w = max(w, 4)
    r = min(3, w / 2, h / 2)
    if left:
        d = (f"M{x:.1f},{y:.1f}h{-(w-r):.1f}a{r},{r} 0 0 0 -{r},{r}v{h-2*r}a{r},{r} 0 0 0 {r},{r}h{w-r:.1f}Z")
    else:
        d = (f"M{x:.1f},{y:.1f}h{w-r:.1f}a{r},{r} 0 0 1 {r},{r}v{h-2*r}a{r},{r} 0 0 1 -{r},{r}h{-(w-r):.1f}Z")
    return f'<path class="s{slot}" d="{d}"><title>{tip}</title></path>', w


def butterfly(y0, W, sides, chunks, C=110):
    """System names on the left, then one or two bar columns on linear scales from lo. With two
    sides the first grows leftwards and the second rightwards from a shared centre (a butterfly).
    A value past hi is drawn clipped at hi with a break mark, and labelled with its real value.

    sides: [(heading, fn(key, n) -> number | str | None, label fn, lo, hi, ticks, tick unit)];
    a str is shown as muted text instead of a bar. chunks: [(heading or None, n)], one block of
    rows per chunk. Returns (svg parts, height)."""
    bar, gap, head, lab = 13, 5, 26, 62
    two = len(sides) == 2
    g = 3.5                                       # gap between the two sides
    # Both sides share one scale (pixels per unit), so equal values get equal bars on either side
    # and a side is as wide as its range needs. A single side takes the whole width.
    rng = [hi - lo for _h, _f, _l, lo, hi, _t, _u in sides]
    ppu = (W - C - g - 2 * lab) / sum(rng) if two else (W - C - 2 * lab) / rng[0]
    span = [d * ppu for d in rng]
    axes = [C + lab + span[0], C + lab + span[0] + g] if two else [C]   # where each side's bars start
    left = [two, False]
    out = []

    def headers(y):
        for k, (hd, *_r) in enumerate(sides):
            if left[k]:
                out.append(f'<text class="t" style="font-weight:600" x="{axes[k]-4:.1f}" y="{y}" text-anchor="end">\u2190 {hd}</text>')
            else:
                out.append(f'<text class="t" style="font-weight:600" x="{axes[k]+4:.1f}" y="{y}">{hd}{" \u2192" if two else ""}</text>')
    y = y0
    if not chunks[0][0]:  # no chunk headings: the column headings get their own row
        headers(y + 12)
        y += 20
    top = y
    rows = []
    for hd, n in chunks:
        if hd:
            rows.append(("head", hd, y))
            y += head
        else:
            y += 6
        for key, label, slot in SYSTEMS:
            rows.append(("bar", (key, label, slot, n), y))
            y += bar + gap
    bottom = y
    for k, (_hd, _fn, _fmt, lo, hi, ticks, unit) in enumerate(sides):
        px = linpx(lo, hi, span[k])
        for t in ticks:
            x = axes[k] - 4 - px(t) if left[k] else axes[k] + 4 + px(t)
            out.append(f'<line class="g" x1="{x:.1f}" x2="{x:.1f}" y1="{top}" y2="{bottom}"/>')
            last = t == ticks[-1]  # the outermost tick carries the unit, and reads outward from it
            anchor = "end" if last and left[k] else "middle"
            out.append(f'<text class="m" x="{x + (6 if anchor == "end" else 0):.1f}" y="{bottom+14}" text-anchor="{anchor}">'
                       f'{nice(t)}{unit if last else ""}</text>')
    for kind, v, ry in rows:
        if kind == "head":
            out.append(f'<line class="ax" x1="0" x2="{W}" y1="{ry+4}" y2="{ry+4}"/>')
            out.append(f'<text class="t" style="font-weight:600" x="0" y="{ry+20}">{v}</text>')
            headers(ry + 20)
            continue
        key, label, slot, n = v
        out.append(f'<text class="t" x="{C-12}" y="{ry+bar-2}" text-anchor="end">{label}</text>')
        for k, (hd, fn, fmt, lo, hi, _t, _u) in enumerate(sides):
            val = fn(key, n)
            o = axes[k] - 4 if left[k] else axes[k] + 4
            anchor = "end" if left[k] else "start"
            if isinstance(val, str):
                out.append(f'<text class="m" style="font-size:11px" x="{o:.1f}" y="{ry+bar-2}" text-anchor="{anchor}">{val}</text>')
                continue
            if not val:
                continue
            path, wpx = hbar(o, ry, linpx(lo, hi, span[k])(val), bar, slot, left[k], f"{label}, {hd}: {fmt(val)}")
            out.append(path)
            if val > hi:
                out.append(brk(o - wpx + 9 if left[k] else o + wpx - 14, ry, bar))
            tx = o - wpx - 4 if left[k] else o + wpx + 4
            out.append(f'<text class="t" style="font-size:11px" x="{tx:.1f}" y="{ry+bar-2}" text-anchor="{anchor}">{fmt(val)}</text>')
    return out, bottom - y0 + 20


def ms(v):
    return nice(float(f"{v:.2g}"), " ms")


def sec(v):
    return f"{v:.2f} s" if v < 1 else f"{v:.1f} s" if v < 10 else f"{v:.0f} s"


def summary(rows, faults, dst, n=10):
    """The article's first-page figure, one row per system: median read and write latency per
    client at 10% writes on n nodes (butterfly), failover after a crash and a partition from the
    5-node fault run (butterfly), and replication bytes per write per replica on n nodes."""
    wf = 0.10
    W = 760
    fo = failover_times(faults)

    def lat(f):
        return lambda k, _n: (cell(rows, k, n, wf) or {}).get(f)

    def fail(which, none):
        def f(k, _n):
            v, ok = fo.get(k, {}).get(which, (None, True))
            return v if v is None or ok else none(v)
        return f

    def per_rep(k, _n):
        b = bytes_per_write(rows, k, n)
        return b / (n - 1) if b else None
    by = lambda v: nice(float(f"{v:.2g}"), " B")

    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">At a glance: {n} nodes, 10% writes (lower is better)</text>',
            f'<text class="m" x="0" y="40">2 clients per node, 1 ms one-way delay between nodes; medians of three runs.</text>']
    y = 62

    def section(title, note, sides):
        nonlocal y
        body.append(f'<text class="t" style="font-size:14px;font-weight:600" x="0" y="{y+14}">{title}</text>')
        body.append(f'<text class="m" x="0" y="{y+32}">{note}</text>')
        body.append(f'<line class="ax" x1="0" x2="{W}" y1="{y+42}" y2="{y+42}"/>')
        parts, h = butterfly(y + 50, W, sides, [(None, n)])
        body.extend(parts)
        y += 50 + h + 18

    section("Latency", "Median per client: every client weighs the same, however many queries it made.", [
        ("read", lat("read_p50_ms"), ms, 0, 10, [5, 10], " ms"),
        ("write", lat("write_p50_ms"), ms, 0, 60, [20, 40, 60], " ms")])
    section("Failover", "Crash: how long writes stopped. Partition: time until the majority elected a leader. 5-node fault tests.", [
        ("leader crash", fail("crash", lambda v: "none until restarted"), sec, 0, 20, [10, 20], " s"),
        ("partition", fail("partition", lambda v: f"none in {v:.0f} s"), sec, 0, 30, [10, 20, 30], " s")])
    section("Replication overhead", f"Bytes sent between nodes per write, per replica, on {n} nodes.", [
        ("bytes per write per replica", per_rep, by, 0, 6000, [2000, 4000, 6000], " B")])
    body.append(f'<text class="m" style="font-size:11px" x="0" y="{y-4}">Bedrock\u2019s 0.06 s crash failover lost 3 acknowledged writes; '
                f'libSQL has no failover by design. Other node counts and write mixes: tables.md.</text>')
    open(os.path.join(dst, "fig-summary.svg"), "w").write(
        svg(W, y + 10, body, f"Median read and write latency, failover time and replication bytes per replica, {n} nodes at 10% writes"))


def dur(s):
    m = re.fullmatch(r"(?:(\d+)m)?([\d.]+)(ms|s)", s)
    v = float(m.group(2)) / (1000 if m.group(3) == "ms" else 1)
    return v + 60 * int(m.group(1) or 0)


def main():
    src, dst = sys.argv[1], sys.argv[2]
    rows = load_matrix(src)
    latency(rows, dst)
    bandwidth(rows, dst)
    faults = json.load(open(os.path.join(src, "faults.json")))
    summary(rows, faults, dst)


if __name__ == "__main__":
    main()
