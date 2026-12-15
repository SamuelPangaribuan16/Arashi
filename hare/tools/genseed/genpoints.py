#!/usr/bin/env python3
"""Pick three forecast points (villages) for every city.

Each city already has one representative village in
source/seed_regions.csv. This adds two more, spread out: candidates
come from other kecamatan, evenly across the city's kecamatan list;
each is checked against BMKG (HTTP 200, same adm2) and the two that
lie farthest from the others are kept.

Inputs:
  --wilayah  checkout of https://github.com/cahyadsn/wilayah (MIT)
  --seed     source/seed_regions.csv
  --coords   CSV code,lat,lon,village,district of each city's
             current village, e.g. exported from the database:
             SELECT DISTINCT ON (r.code) r.code, r.lat, r.lon,
               o.village, o.district FROM regions r JOIN
               observations o ON o.region_id = r.id
             WHERE r.level = 'city' AND o.village IS NOT NULL
             ORDER BY r.code, o.observed_at DESC
Output: OUT/seed_points.csv in the seed format, three rows of level
"point" per city (parent = city code, code and adm4 = village code).
Progress is cached in OUT/points.jsonl, so an interrupted run
resumes without repeating requests.

Usage:
    python3 genpoints.py --wilayah /tmp/w --seed ../../source/seed_regions.csv \
        --coords /tmp/coords.csv --out /tmp/points
"""
import argparse
import csv
import json
import math
import os
import time

import genseed

WANT = 2        # extra points per city, on top of the current one
SAMPLE = 4      # candidates probed first, from different kecamatan
MAXTRY = 8      # most candidates probed for one city


def spread(cands):
    """Evenly spaced picks from a list, at most SAMPLE of them."""
    n = len(cands)
    if n <= SAMPLE:
        return list(cands)
    return [cands[int((i + 0.5) * n / SAMPLE)] for i in range(SAMPLE)]


def village_of(reg, kec):
    """One village of a kecamatan, preferring urban kelurahan."""
    desas = reg.children.get(kec, [])
    kel = [d for d in desas if d.split(".")[-1].startswith("1")]
    return (kel or desas or [None])[0]


def candidates(reg, city, primary):
    """Villages to try, best first: other kecamatan, spread out,
    then the other villages of the primary's own kecamatan."""
    pkec = primary.rsplit(".", 1)[0]
    kecs = [k for k in reg.children.get(city, []) if k != pkec]
    first = [village_of(reg, k) for k in spread(kecs)]
    rest = [village_of(reg, k) for k in kecs if k not in spread(kecs)]
    own = [d for d in reg.children.get(pkec, []) if d != primary]
    out = []
    for d in first + rest + own:
        if d and d not in out:
            out.append(d)
    return out


def dist(a, b):
    """Rough distance in km between (lat, lon) pairs."""
    dy = (a[0] - b[0]) * 111.0
    dx = (a[1] - b[1]) * 111.0 * math.cos(math.radians(a[0]))
    return math.hypot(dx, dy)


def choose(primary_xy, found, want=WANT):
    """From found [(adm4, (lat, lon), ...)], keep the points that
    lie farthest from those already kept, starting with the
    primary."""
    kept_xy = [primary_xy]
    left = list(found)
    out = []
    while left and len(out) < want:
        best = max(left, key=lambda f: min(
            dist(f[1], k) for k in kept_xy))
        left.remove(best)
        out.append(best)
        kept_xy.append(best[1])
    return out


def probe_point(adm4, city, delay):
    code, d = genseed.probe(adm4)
    time.sleep(delay)
    if code != 200 or not d or d["lokasi"].get("adm2") != city:
        return None
    loc = d["lokasi"]
    return (adm4, (loc["lat"], loc["lon"]),
            loc.get("desa", ""), loc.get("kecamatan", ""))


def pick_city(reg, city, primary, primary_xy, delay, probe=probe_point):
    cands = candidates(reg, city, primary)[:MAXTRY]
    found = []
    tries = 0
    for i, adm4 in enumerate(cands):
        # after the first SAMPLE, probe more only while short
        if i >= SAMPLE and len(found) >= WANT:
            break
        tries += 1
        got = probe(adm4, city, delay)
        if got:
            found.append(got)
    return choose(primary_xy, found), tries


def read_csv(path):
    with open(path, newline="", encoding="utf-8") as f:
        return list(csv.DictReader(f))


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--wilayah", required=True)
    ap.add_argument("--seed", required=True)
    ap.add_argument("--coords", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--delay", type=float, default=1.3,
                    help="seconds between BMKG requests (limit: 60/min)")
    ap.add_argument("--limit", type=int, default=0,
                    help="only the first N cities (for a trial)")
    a = ap.parse_args()
    os.makedirs(a.out, exist_ok=True)

    reg = genseed.Regions(a.wilayah)
    seed = [r for r in read_csv(a.seed) if r["level"] == "city"]
    xy = {r["code"]: r for r in read_csv(a.coords)}
    cpath = os.path.join(a.out, "points.jsonl")
    cache = {}
    if os.path.exists(cpath):
        with open(cpath) as f:
            for line in f:
                r = json.loads(line)
                cache[r["city"]] = r

    todo = seed[:a.limit] if a.limit else seed
    print(f"cities: {len(todo)}, cached: {len(cache)}", flush=True)
    for i, row in enumerate(todo, 1):
        city = row["code"]
        if city in cache or city not in xy:
            continue
        p = xy[city]
        pxy = (float(p["lat"]), float(p["lon"]))
        picks, tries = pick_city(reg, city, row["adm4"], pxy, a.delay)
        res = {"city": city, "tries": tries, "primary": {
            "adm4": row["adm4"], "village": p["village"],
            "district": p["district"], "lat": pxy[0], "lon": pxy[1]},
            "extra": [{"adm4": x[0], "lat": x[1][0], "lon": x[1][1],
                       "village": x[2], "district": x[3]}
                      for x in picks]}
        cache[city] = res
        with open(cpath, "a") as f:
            f.write(json.dumps(res) + "\n")
        print(f"{i}/{len(todo)} {city} {row['name']}: "
              f"{1 + len(picks)} points (tries={tries})", flush=True)

    out = os.path.join(a.out, "seed_points.csv")
    with open(out, "w", newline="", encoding="utf-8") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(["code", "name", "level", "parent", "adm4"])
        short = []
        for row in todo:
            r = cache.get(row["code"])
            if not r:
                continue
            pts = [r["primary"]] + r["extra"]
            if len(pts) < 3:
                short.append((row["code"], len(pts)))
            for p in pts:
                w.writerow([p["adm4"], p["village"], "point",
                            row["code"], p["adm4"]])
    print(f"done; cities with fewer than 3 points: {short}")


if __name__ == "__main__":
    main()
