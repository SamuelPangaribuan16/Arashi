#!/usr/bin/env python3
"""Generate simplified GeoJSON boundaries for the Arashi map.

Input: a checkout of https://github.com/cahyadsn/wilayah (MIT); its
db/wilayah_level_1_2.sql holds a polygon for every province and
city/regency (the data originates from BIG, tanahair.indonesia.go.id).

Output, under --out:
    provinces.geojson        all provinces (national map)
    cities/<prov>.geojson    the cities of one province, e.g. 31.geojson

Feature ids are the Kemendagri region codes, the same codes the hare
API uses, so the frontend can join by `properties.code`.

Usage:
    git clone --depth 1 https://github.com/cahyadsn/wilayah.git /tmp/w
    python3 genmap.py --wilayah /tmp/w --out ../../../kion/public/geo
"""
import argparse
import json
import os
import re

ROW = re.compile(
    r"\('(\d{2}(?:\.\d{2})?)',\s*'((?:[^'\\]|\\.|'')*)',"
    r"\s*'(?:[^'\\]|\\.|'')*',\s*[-0-9.eE]+,\s*[-0-9.eE]+,"
    r"\s*[-0-9.]+,\s*(?:\d+|NULL),\s*(?:[-0-9.eE]+|NULL),"
    r"\s*(?:[-0-9.eE]+|NULL),\s*'([^']*)',\s*(?:\d+|NULL)\)")


def load_json(text):
    """Parse a path; a few rows lack trailing brackets."""
    for extra in ("", "]", "]]"):
        try:
            return json.loads(text + extra)
        except ValueError:
            pass
    raise ValueError("unparseable polygon")


def is_point(x):
    return isinstance(x, list) and len(x) == 2 \
        and isinstance(x[0], (int, float))


def collect(v):
    """Flatten any nesting into a list of rings of [lat, lng].

    The source is inconsistent: a single ring, a list of rings, a list
    of polygons (each a list of rings), and in one case a ring followed
    by bare points. Bare points that follow each other form one ring.
    """
    rings, cur = [], []
    for el in v:
        if is_point(el):
            cur.append(el)
            continue
        if cur:
            rings.append(cur)
            cur = []
        if el and is_point(el[0]):
            rings.append(el)
        else:
            rings.extend(collect(el))
    if cur:
        rings.append(cur)
    return rings


def rings_of(path):
    """Return a list of rings of (lng, lat); the source is [lat, lng]."""
    return [[(p[1], p[0]) for p in ring]
            for ring in collect(load_json(path)) if len(ring) >= 3]


def simplify(pts, tol):
    """Douglas-Peucker, iterative; planar degrees are good enough."""
    n = len(pts)
    keep = [False] * n
    keep[0] = keep[-1] = True
    stack = [(0, n - 1)]
    while stack:
        a, b = stack.pop()
        ax, ay = pts[a]
        dx, dy = pts[b][0] - ax, pts[b][1] - ay
        norm = (dx * dx + dy * dy) ** 0.5
        far, idx = -1.0, -1
        for i in range(a + 1, b):
            px, py = pts[i][0] - ax, pts[i][1] - ay
            if norm == 0:
                d = (px * px + py * py) ** 0.5
            else:
                d = abs(dy * px - dx * py) / norm
            if d > far:
                far, idx = d, i
        if far > tol:
            keep[idx] = True
            stack += [(a, idx), (idx, b)]
    return [p for p, k in zip(pts, keep) if k]


def extent(ring):
    xs = [p[0] for p in ring]
    ys = [p[1] for p in ring]
    return max(max(xs) - min(xs), max(ys) - min(ys))


def reduce_rings(rings, tol, prec):
    """Simplify rings, drop specks smaller than 2*tol (keep the biggest)."""
    rings = sorted(rings, key=extent, reverse=True)
    out = []
    for i, ring in enumerate(rings):
        if i > 0 and extent(ring) < 2 * tol:
            continue
        s = simplify(ring, tol)
        if s[0] != s[-1]:
            s.append(s[0])
        if len(s) < 4:
            continue
        out.append([[round(x, prec), round(y, prec)] for x, y in s])
    return out


def feature(code, name, rings):
    if len(rings) == 1:
        geom = {"type": "Polygon", "coordinates": rings}
    else:
        geom = {"type": "MultiPolygon",
                "coordinates": [[r] for r in rings]}
    return {"type": "Feature", "properties": {"code": code, "name": name},
            "geometry": geom}


def write(path, features):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        json.dump({"type": "FeatureCollection", "features": features}, f,
                  separators=(",", ":"), ensure_ascii=False)
        f.write("\n")
    return os.path.getsize(path)


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--wilayah", required=True,
                    help="checkout of cahyadsn/wilayah")
    ap.add_argument("--out", required=True, help="output directory")
    ap.add_argument("--prov-tol", type=float, default=0.01,
                    help="province simplification, degrees")
    ap.add_argument("--city-tol", type=float, default=0.002,
                    help="city simplification, degrees")
    ap.add_argument("--prec", type=int, default=4,
                    help="decimals kept in coordinates")
    a = ap.parse_args()

    sql = os.path.join(a.wilayah, "db", "wilayah_level_1_2.sql")
    with open(sql, encoding="utf-8", errors="replace") as f:
        text = f.read()

    provs, cities = [], {}
    for code, name, path in ROW.findall(text):
        name = name.replace("''", "'")
        is_prov = "." not in code
        rings = reduce_rings(
            rings_of(path), a.prov_tol if is_prov else a.city_tol, a.prec)
        if not rings:
            print("skipped, no usable polygon:", code, name)
            continue
        feat = feature(code, name, rings)
        if is_prov:
            provs.append(feat)
        else:
            cities.setdefault(code.split(".")[0], []).append(feat)

    size = write(os.path.join(a.out, "provinces.geojson"), provs)
    print(f"provinces.geojson: {len(provs)} features, {size / 1e3:.0f} KB")
    total, biggest = 0, ("", 0)
    for prov, feats in sorted(cities.items()):
        s = write(os.path.join(a.out, "cities", f"{prov}.geojson"), feats)
        total += s
        biggest = max(biggest, (prov, s), key=lambda x: x[1])
    n = sum(len(v) for v in cities.values())
    print(f"cities/: {len(cities)} files, {n} features, "
          f"{total / 1e6:.2f} MB total, largest {biggest[0]}.geojson "
          f"{biggest[1] / 1e3:.0f} KB")


if __name__ == "__main__":
    main()
