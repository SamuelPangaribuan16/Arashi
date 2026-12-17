
# kion

----

Based on `workflow/stubreact@master`.


## Tentang

Frontend Arashi: peta cuaca Indonesia. Peta nasional mewarnai tiap
provinsi menurut suhu; klik provinsi untuk melihat kota/kabupatennya,
klik kota/kabupaten untuk halaman satelit dengan 3 titik prakiraan,
prakiraan 3 hari, dan pencarian tempat. Data dari
REST API `hare`.

Angka provinsi adalah **rata-rata kota/kabupaten** (BMKG tidak punya data
tingkat provinsi), dan semua angka adalah **prakiraan** BMKG, bukan
pengukuran. BMKG wajib dicantumkan sebagai sumber; itu ada di footer.

## Proses pembuatan

1. Kerangka dari stub resmi: `semia init -stub stubreact -dir kion`
   (React + Vite + TypeScript). `Makefile` dan struktur folder tidak
   diubah karena dipakai pipeline Jenkins.
2. `.gitignore` stub berisi `*.json` tanpa pengecualian, sehingga
   `package.json` dan `tsconfig*.json` tidak pernah masuk git dan
   `make deps` gagal pada clone baru. Ditambahkan pengecualian
   `!package.json`, `!package-lock.json`, `!tsconfig*.json`.
3. Dependensi: `react-router-dom`, `@tanstack/react-query`,
   `leaflet` (semula `maplibre-gl`), Tailwind 4 (plugin
   `@tailwindcss/vite`).
4. Batas wilayah (GeoJSON) di `public/geo/`, dibuat oleh
   `hare/tools/genmap`; kodenya sama dengan kode API.
5. Template Vite diganti aplikasi:

   | Berkas | Isi |
   |---|---|
   | `src/api.ts` | klien API `hare` dan berkas GeoJSON |
   | `src/geo.ts` | gabung cuaca ke GeoJSON, bounding box, skala warna |
   | `src/format.ts` | format angka dan waktu WIB |
   | `src/WeatherMap.tsx` | peta Leaflet (choropleth) |
   | `src/Sidebar.tsx` | daftar provinsi dan kota |
   | `src/Legend.tsx` | legenda warna |
   | `src/MapPage.tsx` | halaman: `/` dan `/provinsi/:code` |
   | `src/SearchBox.tsx` | pencarian provinsi |
   | `src/AuthPage.tsx` | halaman `/masuk` dan `/daftar` |
   | `src/AdminPage.tsx` | halaman `/admin` |
   | `src/PasswordPage.tsx` | halaman `/password` |

## Status

- [x] Kerangka dari stub
- [x] Router, query, peta, Tailwind
- [x] Peta nasional per provinsi, klik ke kota, detail kota
- [x] Atribusi BMKG
- [x] Login, daftar, ganti password, halaman admin
- [x] Halaman kabupaten: peta satelit, 3 titik, prakiraan 3 hari
- [x] Latar peta (Peta OpenStreetMap, Satelit Esri) dan pencarian tempat
- [x] Tab Riwayat: suhu dan hujan per bulan dari NASA POWER
- [ ] Tampilan mobile

## Login

Semua halaman peta dilindungi (`RequireAuth`). Tanpa sesi, pengguna
dialihkan ke `/masuk`; pendaftaran ada di `/daftar`. Sesi berupa
cookie `HttpOnly` dari API `hare`, jadi kode frontend tidak pernah
memegang token. Semua permintaan ke API memakai
`credentials: 'include'`. Alamat API bawaan `http://localhost:8080`
(bukan `127.0.0.1`) agar cookie dianggap sama-situs dengan halaman.

## Menjalankan

Node tidak perlu terpasang di host. Test, lint, dan build seperti di CI,
dari folder `kion`:

    docker-nodetest 24

Dev server (port 5173). `docker-nodetest` tidak membuka port, jadi pakai
`docker run`:

    docker run --rm -it --user=$(id -u) -e HOME=/tmp \
        -e npm_config_cache=/tmp/.npm -p 127.0.0.1:5173:5173 \
        -v $PWD:/data -w /data bfitech/nodetester:24 \
        bash -c 'npm i && npm run dev -- --host 0.0.0.0'

API `hare` harus jalan di `http://localhost:8080` (ubah dengan
`VITE_API_URL`), mis. `go run ./cmd/hare -listen 127.0.0.1:8080` dari
folder `hare`.

## Akun

- `/password`: ganti password sendiri. Wajib setelah direset admin.
- `/admin`: khusus admin, daftar pengguna, reset password, hapus akun.
  Admin pertama dibuat lewat `hare` (lihat `hare/README.md`).
