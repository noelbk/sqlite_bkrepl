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
           ".bgr{fill:#fff}.t{fill:#191919}.m{fill:#555}.g{stroke:#ebebeb}.ax{stroke:#bdbdbd}.k{stroke:#191919}.h{font-weight:600;font-size:13px}.bk{stroke:#fff;stroke-width:2}"]
    for i, c in enumerate(LIGHT, 1):
        css.append(f".s{i}{{stroke:{c};fill:{c}}}")
    dark = [".bgr{fill:#1c1c1c}.t{fill:#efefef}.m{fill:#b0b0b0}.g{stroke:#2e2e2e}.ax{stroke:#555}.k{stroke:#efefef}.bk{stroke:#191919}"]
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


def wrapped(text, x, y, size=11, width=608, lead=None):
    """Muted text wrapped to width (an estimate from the font size); returns (svg parts, y after
    the last line)."""
    per = int(width / (size * 0.54))
    lines, cur = [], ""
    for w in text.split():
        if cur and len(cur) + 1 + len(w) > per:
            lines.append(cur)
            cur = w
        else:
            cur = f"{cur} {w}" if cur else w
    lines.append(cur)
    lead = lead or size + 4
    out = [f'<text class="m" style="font-size:{size}px" x="{x}" y="{y + k*lead}">{t}</text>' for k, t in enumerate(lines)]
    return out, y + (len(lines) - 1) * lead


def size_label(n):
    return "1 node" if n == 1 else f"{n} nodes"


def delay_note(rows):
    """'250 µs one-way delay between nodes', from the results."""
    ds = sorted({r["delay_ms"] for r in rows if r.get("nodes", 1) > 1 and "delay_ms" in r})
    if len(ds) != 1:
        return "one-way delay between nodes varies"
    d = ds[0]
    note = (f"{d:g} ms" if d >= 1 else f"{d*1000:g} \u00b5s") + " one-way delay between nodes"
    fs = {r.get("fsync_us") for r in rows}
    if len(fs) == 1 and None not in fs:
        us = fs.pop()
        note += ", " + (f"{us/1000:g} ms" if us >= 1000 else f"{us:g} \u00b5s") + " disk flush"
    return note


def clients_note(rows):
    """'1 client per node' etc., from the results rather than the harness's current default."""
    per = sorted({r["clients"] // r["nodes"] for r in rows if r.get("clients") and r["nodes"] > 1})
    if len(per) != 1:
        return "clients per node vary"
    return f"{per[0]} client{'s' if per[0] > 1 else ''} per node"


def cell(rows, key, n, wf):
    return next((r for r in rows if r["system"] == key and r["nodes"] == n and r["write_frac"] == wf), None)


def svg(w, h, body, desc):
    pad = 16
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w+2*pad} {h}" width="{w+2*pad}" height="{h}" role="img">'
            f'<title>{desc}</title>{style()}<rect class="bgr" width="100%" height="100%" rx="8"/>'
            f'<g transform="translate({pad},0)">' + "".join(body) + "</g></svg>\n")


def latency(rows, dst, wfs=(0.05, 0.10, 0.50, 0.90)):
    """A 2x2 grid, one panel per write mix. Each panel is a butterfly: median read per client
    growing left, median write growing right, in chunks by cluster size. All panels share one
    scale."""
    W, colgap, rowgap, top = 1060, 36, 28, 58

    def m(wf, f):
        return lambda k, n: (cell(rows, k, n, wf) or {}).get(f)
    pw = (W - colgap) / 2
    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">Median latency by cluster size and write mix (lower is better)</text>',
            f'<text class="m" x="0" y="40">Per client, {clients_note(rows)} (1 on 1 node); {delay_note(rows)}; '
            'same scale in every panel; bars past 20 ms are cut short</text>']
    y, h = top, 0
    for i, wf in enumerate(wfs):
        if i and i % 2 == 0:
            y += h + rowgap
        x = (i % 2) * (pw + colgap)
        sides = [("read", m(wf, "read_p50_ms"), ms, 0, 5, [2, 4], " ms"),
                 ("write", m(wf, "write_p50_ms"), ms, 0, 20, [5, 10, 15, 20], " ms")]
        parts, ph = butterfly(30, pw, sides, [(size_label(n), n) for n in SIZES], C=100)
        body.append(f'<g transform="translate({x:.1f},{y})">')
        body.append(f'<text class="t" style="font-size:15px;font-weight:600" x="0" y="16">{wf*100:.0f}% writes</text>')
        body += parts + ["</g>"]
        h = max(h, ph + 30) if i % 2 else ph + 30
    open(os.path.join(dst, "fig-latency.svg"), "w").write(
        svg(W, y + h + 4, body, "Median read and write latency per client by cluster size at 5%, 10%, 50% and 90% writes"))


DQ_NOTE = ("dqlite reads go to the leader, but its clients on the leader\u2019s node read without the network "
           "and make most reads, so its average is near 0.")


def net_bytes(rows, key, n, kind):
    """Bytes on the network per read or per write, summed over every node and client: a
    least-squares fit of all cross-host bytes per operation against the write fraction, read at
    0% writes (kind "read") or 100% (kind "write"). Background traffic such as heartbeats is
    spread over the operations, and a fit a few bytes below zero is shown as 0."""
    sub = [r for r in rows if r["system"] == key and r["nodes"] == n and "net_bytes_per_op" in r]
    if len(sub) < 2:
        return None
    xs = [r["write_frac"] for r in sub]
    ys = [r["net_bytes_per_op"] for r in sub]
    mx, my = sum(xs) / len(xs), sum(ys) / len(ys)
    b = sum((x - mx) * (y - my) for x, y in zip(xs, ys)) / sum((x - mx) ** 2 for x in xs)
    v = my - b * mx + (b if kind == "write" else 0)
    return max(v, 0)


def byt(v):
    if v < 1:
        return "0 B"
    return f"{float(f'{v:.2g}'):g} B" if v < 1000 else f"{float(f'{v/1000:.2g}'):g} KB"


def zero_text(f):
    """A value of 0 as muted text rather than no bar at all."""
    def g(k, n):
        v = f(k, n)
        return "0 B" if v is not None and v < 1 else v
    return g


def bandwidth(rows, dst):
    """One butterfly per cluster size: bytes per read growing left, bytes per write growing
    right, on one scale within the panel; each size has its own scale."""
    W = 608  # +32 padding = 640 px: the narrowest desktop column on the site, so it is never scaled there (scaling rounds bar edges unevenly)
    sizes = [n for n in SIZES if n > 1]  # a single node sends nothing
    # (reads hi, ticks), (writes hi, ticks): dqlite's 20-node writes would flatten the 5-node panel
    sc = {5: ((2500, [2000]), (25000, [10000, 20000])),
          10: ((6000, [5000]), (60000, [20000, 40000, 60000])),
          20: ((20000, [20000]), (200000, [50000, 100000, 150000, 200000]))}
    title = "Network overhead: bytes per read and per write (lower is better)"
    sub = ("All bytes between hosts for each operation, every node and client together, fitted across "
           "write mixes; each cluster size has its own scale")
    note = DQ_NOTE
    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">{title}</text>',
            ]
    parts, y = wrapped(sub, 0, 40, size=12, width=W)
    body += parts
    y += 10
    for n in sizes:
        (rh, rt), (wh, wt) = sc[n]
        parts, h = butterfly(y, W, [
            ("bytes per read", zero_text(lambda k, n: net_bytes(rows, k, n, "read")), byt, 0, rh, rt, " B"),
            ("bytes per write", zero_text(lambda k, n: net_bytes(rows, k, n, "write")), byt, 0, wh, wt, " B")],
            [(f"{n} nodes", n)])
        body += parts
        y += h + 6
    parts, y = wrapped(note, 0, y + 10, width=W)
    body += parts
    open(os.path.join(dst, "fig-bandwidth.svg"), "w").write(svg(W, y + 10, body, f"{title}. {sub}"))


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
    if not chunks[0][0]:  # no chunk headings: the column headings get a row of their own,
        headers(y + 20)   # spaced like a chunk heading row
        y += head
    top = y
    rows = []
    for hd, n in chunks:
        if hd:
            rows.append(("head", hd, y))
            y += head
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
            lab = (f"{t/1000:g}" + (" KB" if last else "")) if unit == " B" else f'{nice(t)}{unit if last else ""}'
            out.append(f'<text class="m" x="{x + (6 if anchor == "end" else 0):.1f}" y="{bottom+14}" text-anchor="{anchor}">'
                       f'{lab}</text>')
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
    5-node fault run (butterfly), and network bytes per read and per write on n nodes (butterfly)."""
    wf = 0.10
    W = 608  # +32 padding = 640 px: the narrowest desktop column on the site, so it is never scaled there (scaling rounds bar edges unevenly)
    fo = failover_times(faults)

    def lat(f):
        return lambda k, _n: (cell(rows, k, n, wf) or {}).get(f)

    def fail(which, none):
        def f(k, _n):
            v, ok = fo.get(k, {}).get(which, (None, True))
            return v if v is None or ok else none(v)
        return f

    def nb(kind):
        return zero_text(lambda k, _n: net_bytes(rows, k, n, kind))

    body = [f'<text class="t" style="font-size:16px;font-weight:600" x="0" y="20">At a glance: {n} nodes, 10% writes</text>',
            f'<text class="m" x="0" y="40">{clients_note(rows)[0].upper() + clients_note(rows)[1:]}, {delay_note(rows)}; medians of three runs.</text>']
    y = 62

    def section(title, note, sides):
        nonlocal y
        body.append(f'<text class="t" style="font-size:14px;font-weight:600" x="0" y="{y+14}">{title}</text>')
        if note:  # wrapped; extra lines push the rest down
            parts, ny = wrapped(note, 0, y + 32, size=12, width=W)
            body.extend(parts)
            y = ny - 32
        else:  # no note: the rule sits under the title
            y -= 18
        body.append(f'<line class="ax" x1="0" x2="{W}" y1="{y+42}" y2="{y+42}"/>')
        parts, h = butterfly(y + 38, W, sides, [(None, n)])
        body.extend(parts)
        y += 38 + h + 18

    section("Median read/write latency (lower is better)", "", [
        ("read", lat("read_p50_ms"), ms, 0, 2, [1, 2], " ms"),
        ("write", lat("write_p50_ms"), ms, 0, 8, [2, 4, 6, 8], " ms")])
    section("Failover (lower is better)", "Leader crash: time until writes resumed. Partition: time until the majority elected a leader. 5-node fault tests.", [
        ("leader crash", fail("crash", lambda v: "none until restarted"), sec, 0, 20, [10, 20], " s"),
        ("partition", fail("partition", lambda v: f"none in {v:.0f} s"), sec, 0, 30, [10, 20, 30], " s")])
    section("Network overhead (lower is better)", "All bytes between all hosts, per operation.", [
        ("bytes per read", nb("read"), byt, 0, 6000, [5000], " B"),
        ("bytes per write", nb("write"), byt, 0, 60000, [20000, 40000, 60000], " B")])
    parts, y = wrapped("Bedrock\u2019s 0.06 s crash failover lost 3 acknowledged writes; libSQL has no failover by "
                       "design. Other node counts and write mixes: tables.md. " + DQ_NOTE, 0, y - 4, width=W)
    body += parts
    open(os.path.join(dst, "fig-summary.svg"), "w").write(
        svg(W, y + 10, body, f"Median read and write latency, failover time and network bytes per read and per write, {n} nodes at 10% writes"))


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
