# genmap

Membuat batas wilayah (GeoJSON) untuk peta Arashi di `kion`: 38 provinsi
dan 514 kab/kota, sudah disederhanakan supaya ringan dimuat browser.

## Keluaran

    kion/public/geo/provinces.geojson     38 provinsi, peta nasional (~290 KB)
    kion/public/geo/cities/<prov>.geojson kota/kabupaten satu provinsi,
                                          mis. cities/35.geojson (maks ~150 KB)

Tiap fitur punya `properties.code` dan `properties.name`. Kodenya kode
Kemendagri yang sama dengan API `hare` (`/api/v1/provinces`), jadi
frontend cukup menggabungkan berdasarkan `code`. Koordinat berurutan
`[lng, lat]` sesuai standar GeoJSON.

## Sumber

[cahyadsn/wilayah](https://github.com/cahyadsn/wilayah) (MIT), berkas
`db/wilayah_level_1_2.sql`. Menurut repo itu poligonnya berasal dari
BIG (tanahair.indonesia.go.id). Lisensi MIT berlaku untuk repo tersebut;
hak atas data BIG-nya perlu dipastikan sebelum dipakai di luar BFI.

## Menjalankan

    git clone --depth 1 https://github.com/cahyadsn/wilayah.git /tmp/w
    cd hare/tools/genmap
    python3 genmap.py --wilayah /tmp/w --out ../../../kion/public/geo

Hanya butuh Python 3, tanpa pustaka tambahan (Douglas-Peucker ditulis
sendiri). Prosesnya sekitar satu detik.

Opsi penyederhanaan, dalam derajat (1 derajat ~ 111 km):

| `--prov-tol` / `--city-tol` | provinsi | semua kota |
|---|---|---|
| 0.02 / 0.004 | 147 KB | 1,4 MB |
| 0.01 / 0.002 (bawaan) | 294 KB | 2,4 MB |
| 0.005 / 0.001 | 525 KB | 4,0 MB |

Pulau yang lebih kecil dari dua kali toleransi dibuang, kecuali bagian
terbesar tiap wilayah.

## Keganjilan data sumber

Format poligon di sumber tidak seragam; skrip menormalkannya:

- satu cincin titik, daftar cincin, atau daftar poligon berisi cincin;
- Kota Semarang (`33.74`): satu cincin kecil diikuti 136 titik lepas
  yang dibaca sebagai satu cincin;
- Kota Banjar (`32.79`): kehilangan kurung penutup, ditambal otomatis.

Sumber tidak membedakan cincin luar dan lubang, jadi semua cincin
digambar sebagai poligon terpisah. Enklave (kota di dalam kabupaten)
tampak sebagai poligon sendiri di atas kabupatennya; itu cocok untuk
peta pilihan, tetapi bukan geometri topologis yang ketat.

Peta wajib menampilkan BMKG sebagai sumber data cuaca.
