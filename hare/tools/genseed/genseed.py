#!/usr/bin/env python3
"""Generate source/seed_regions.csv: all provinces and cities with one
BMKG-validated representative village (adm4) per city.

Input: a checkout of https://github.com/cahyadsn/wilayah (MIT), which
provides Kepmendagri region codes and the capital (ibukota) of every
city. BMKG uses the same codes.

For each city the representative village is picked from the kecamatan
(or kelurahan) named like the city's ibukota, preferring urban
kelurahan (code 1xxx), else the first kecamatan. Every pick is checked
against the BMKG API (HTTP 200 and matching adm2); up to MAXTRY
candidates are tried. Progress is cached in OUT/cache.jsonl, so an
interrupted run resumes without repeating requests.

Usage:
    git clone --depth 1 https://github.com/cahyadsn/wilayah.git /tmp/w
    python3 genseed.py --wilayah /tmp/w --out /tmp/seed
    cp /tmp/seed/seed_regions.csv ../../source/seed_regions.csv
"""
import argparse
import csv
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

UA = "arashi-seed/0.1"
URL = "https://api.bmkg.go.id/publik/prakiraan-cuaca?adm4="
MAXTRY = 6

# Cities where the automatic pick lands far from the seat of government,
# either because the capital's village is called e.g. "Pasar X" or
# because the city name matches no single kecamatan.
OVERRIDES = {
    "12.20": "12.20.04.1001",  # Pasar Gunung Tua
    "12.21": "12.21.07.1001",  # Pasar Sibuhuan
    "35.71": "35.71.02.1016",  # Pocanan, Kec. Kota
    "35.73": "35.73.02.1004",  # Kiduldalem, Kec. Klojen
    "35.78": "35.78.07.1004",  # Ketabang, Kec. Genteng
}

ROW = re.compile(r"\('([0-9.]+)','((?:[^'\\]|\\.|'')*)'\)")
CAP = re.compile(
    r"\('(\d{2}\.\d{2})',\s*'(?:[^'\\]|\\.|'')*',"
    r"\s*'((?:[^'\\]|\\.|'')*)'")


def level(code):
    return code.count(".") + 1


def read(path):
    with open(path, encoding="utf-8", errors="replace") as f:
        return f.read()


def norm(s):
    s = s.lower()
    s = re.sub(r"\b(kota|kab\.?|kabupaten|administrasi|adm\.?)\b", " ", s)
    return re.sub(r"[^a-z0-9]+", " ", s).strip()


def key(s):
    return norm(s).replace(" ", "")


class Regions:
    def __init__(self, wilayah_dir):
        db = os.path.join(wilayah_dir, "db")
        self.rows = {m.group(1): m.group(2).replace("''", "'")
                     for m in ROW.finditer(read(f"{db}/wilayah.sql"))}
        self.ibukota = {
            m.group(1): m.group(2).replace("''", "'")
            for m in CAP.finditer(read(f"{db}/wilayah_level_1_2.sql"))}
        self.children = {}
        for k in self.rows:
            if "." in k:
                self.children.setdefault(k.rsplit(".", 1)[0], []).append(k)
        for v in self.children.values():
            v.sort()

    def codes(self, lvl):
        return sorted(k for k in self.rows if level(k) == lvl)

    def candidates(self, city):
        """Yield (adm4, how) in order of preference."""
        kecs = self.children.get(city, [])
        ib = key(self.ibukota.get(city, ""))
        exact = [k for k in kecs if ib and key(self.rows[k]) == ib]
        part = [k for k in kecs if k not in exact and ib
                and key(self.rows[k])
                and (ib in key(self.rows[k]) or key(self.rows[k]) in ib)]
        # ibukota may be a kelurahan/desa rather than a kecamatan
        vill = [d for k in kecs for d in self.children.get(k, [])
                if ib and key(self.rows[d]) == ib]
        rest = [k for k in kecs if k not in exact and k not in part]
        out = [(d, "ibukota") for d in vill]
        for kec in exact + part + rest:
            desas = self.children.get(kec, [])
            kel = [d for d in desas if d.split(".")[-1].startswith("1")]
            oth = [d for d in desas if d not in kel]
            how = "ibukota" if kec in exact + part else "fallback"
            out += [(d, how) for d in kel + oth if d not in vill]
        if city in OVERRIDES:
            pick = OVERRIDES[city]
            out = [(pick, "manual")] + [c for c in out if c[0] != pick]
        return out


def probe(adm4):
    req = urllib.request.Request(URL + adm4, headers={"User-Agent": UA})
    for attempt in range(3):
        try:
            with urllib.request.urlopen(req, timeout=20) as r:
                return 200, json.load(r)
        except urllib.error.HTTPError as e:
            if e.code == 404:
                return 404, None
            if e.code == 403:
                sys.exit("BMKG answered 403: blocked, stop")
            time.sleep(5 * (attempt + 1))
        except Exception:
            time.sleep(5 * (attempt + 1))
    return 0, None


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--wilayah", required=True,
                    help="checkout of cahyadsn/wilayah")
    ap.add_argument("--out", required=True, help="output directory")
    ap.add_argument("--delay", type=float, default=1.3,
                    help="seconds between BMKG requests (limit: 60/min)")
    a = ap.parse_args()
    os.makedirs(a.out, exist_ok=True)

    reg = Regions(a.wilayah)
    cpath = os.path.join(a.out, "cache.jsonl")
    cache = {}
    if os.path.exists(cpath):
        with open(cpath) as f:
            for line in f:
                r = json.loads(line)
                cache[r["city"]] = r

    cities = reg.codes(2)
    print(f"cities: {len(cities)}, cached: {len(cache)}", flush=True)
    for i, city in enumerate(cities, 1):
        pick = OVERRIDES.get(city)
        if city in cache and pick in (None, cache[city]["adm4"]):
            continue
        res = {"city": city, "adm4": None, "how": None, "tries": 0}
        for adm4, how in reg.candidates(city)[:MAXTRY]:
            res["tries"] += 1
            code, d = probe(adm4)
            time.sleep(a.delay)
            if code == 200 and d and d["lokasi"].get("adm2") == city:
                res.update(adm4=adm4, how=how)
                break
        cache[city] = res
        with open(cpath, "a") as f:
            f.write(json.dumps(res) + "\n")
        print(f"{i}/{len(cities)} {city} {reg.rows[city]} -> "
              f"{res['adm4']} ({res['how']}, tries={res['tries']})",
              flush=True)

    out = os.path.join(a.out, "seed_regions.csv")
    with open(out, "w", newline="", encoding="utf-8") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(["code", "name", "level", "parent", "adm4"])
        for k in reg.codes(1):
            w.writerow([k, reg.rows[k], "province", "", ""])
        for c in cities:
            if cache[c]["adm4"]:
                w.writerow([c, reg.rows[c], "city", c.split(".")[0],
                            cache[c]["adm4"]])
    failed = [c for c in cities if not cache[c]["adm4"]]
    print(f"done: ok={len(cities) - len(failed)} failed={failed}")


if __name__ == "__main__":
    main()
