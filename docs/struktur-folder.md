# Struktur folder Arashi

Arashi adalah dashboard cuaca Indonesia dengan data dari BMKG. Repo ini
berisi dua bagian:

- `hare/`: backend (Go). Mengambil data BMKG, menyimpannya di
  PostgreSQL, dan menyajikannya lewat REST API.
- `kion/`: frontend (React). Halaman web berisi peta cuaca, dan hanya
  bisa dibuka setelah login.

Di akar repo juga ada `run.sh` (jalan pintas menjalankan `hare` dan
`kion`, lihat bagian "Cara menjalankan") dan `docs/` (folder ini).

`Makefile` dan struktur folder bawaan stub BFI tidak boleh diubah,
karena dipakai pipeline Jenkins.

## `hare/` (backend, Go 1.22, port 8080)

| Lokasi | Fungsi |
|---|---|
| `cmd/hare/main.go` | Titik masuk program. Membaca flag seperti `-listen`, `-every`, `-origin`, `-secure-cookie`, lalu menjalankan crawler dan API dalam satu proses. |
| `source/` | Klien BMKG. `bmkg_client.go` memanggil API BMKG (batas 60 permintaan per menit), `bmkg.go` menerjemahkan balasannya. `seed_regions.csv` adalah daftar kota dan desa wakil. `testdata/` berisi contoh balasan untuk tes. |
| `crawler/` | Pengambilan data berkala (tiap `-every`, misalnya 6 jam) dan penyimpanan hasilnya. |
| `store/` | Lapisan database. `schema.sql` berisi tabel. `cities.go` untuk data kota, `aggregate.go` untuk rata-rata provinsi, `users.go` untuk akun dan sesi. |
| `api/` | Endpoint REST. `api.go` untuk data cuaca, `auth.go` untuk daftar, masuk, dan keluar, `limit.go` untuk pembatas 10 percobaan per menit per IP. |
| `tools/genmap`, `tools/genseed` | Skrip Python sekali pakai. `genmap` membuat poligon peta dari `cahyadsn/wilayah`. `genseed` membuat daftar kota di `seed_regions.csv`. |
| `scripts/` | Bawaan stub untuk paket Debian dan contoh layanan systemd (`hare.service-sample`). |
| `hare.go`, `version.go` | Kode paket dasar bawaan stub, termasuk versi. |
| `Makefile`, `go.mod`, `go.sum` | Build dan dependensi. `Makefile` bawaan stub. |
| `docs/` | Kosong. |

Binary `hare` hasil build ada di folder ini tetapi di-ignore git.

## `kion/` (frontend, React + Vite + TS, port 5173)

| Lokasi | Fungsi |
|---|---|
| `src/main.tsx`, `App.tsx` | Titik masuk dan pengaturan rute (`/`, `/masuk`, `/daftar`). |
| `src/MapPage.tsx` | Halaman utama yang menggabungkan peta, pencarian, panel samping, dan legenda. |
| `src/WeatherMap.tsx` | Peta Leaflet dengan warna per wilayah dan label. |
| `src/SearchBox.tsx`, `Sidebar.tsx`, `Legend.tsx` | Pencarian kota, panel detail cuaca, dan keterangan warna. |
| `src/AuthPage.tsx`, `RequireAuth.tsx`, `auth.ts` | Form masuk dan daftar, penjaga rute yang mengarahkan ke login, dan logika sesi. |
| `src/api.ts` | Pemanggilan ke API hare (`http://localhost:8080`). |
| `src/format.ts`, `geo.ts` | Format angka dan teks, dan pengolahan data geografis. |
| `src/Logo.tsx`, `*.css`, `assets/` | Tampilan. |
| `public/geo/` | File poligon peta yang dimuat browser. |
| `tests/` | Tes Vitest: `App.spec.tsx`, `format.spec.ts`, `geo.spec.ts`. |
| `index.html`, `vite.config.ts`, `tsconfig*.json`, `package.json` | Konfigurasi build dan dependensi. |
| `Makefile` | Bawaan stub. |
| `dist/`, `node_modules/` | Hasil build dan dependensi. Tidak perlu dibuka. |
| `docs/` | Kosong. |

## Cara menjalankan (lokal)

Urutannya: database, lalu `hare`, lalu `kion`. Buka dua terminal,
satu untuk `hare` dan satu untuk `kion`, agar log masing-masing
terlihat.

### Cara cepat: `run.sh`

`run.sh` di akar repo adalah jalan pintas untuk langkah 1-3 di bawah.
Skrip pindah folder sendiri dan mengisi `ARASHI_DSN`, jadi bisa
dijalankan dari mana saja.

    ./run.sh hare    # terminal 1: nyalakan database lalu backend (8080)
    ./run.sh kion    # terminal 2: frontend (5173)
    ./run.sh db      # hanya nyalakan database

Lalu buka **http://localhost:5173** dan daftar akun di `/daftar`.
DSN lain bisa dipakai lewat `ARASHI_DSN=... ./run.sh hare`.

Syarat: Docker hidup, container `arashi-pg` sudah pernah dibuat, Go
terpasang di host, dan port 8080, 5173, 5432 tidak dipakai proses
lain.

### Menjalankan kembali setelah berhenti

- **Ctrl+C** di sebuah terminal hanya mematikan proses di terminal
  itu (`hare` atau dev server `kion`). Database `arashi-pg` tetap
  hidup di latar belakang, dan data tetap tersimpan.
- Untuk mulai lagi, ulangi perintah yang sama di terminal masing-masing:

      ./run.sh hare
      ./run.sh kion

- Setelah komputer dinyalakan ulang atau `docker stop arashi-pg`,
  database mati. `./run.sh hare` menyalakannya lagi sendiri, jadi
  tidak ada langkah tambahan.
- `hare` yang dimulai ulang tidak menghapus data cuaca. Ia hanya
  crawl lagi dan memperbarui data. Satu putaran sekitar 10 menit.
- Jika muncul galat `address already in use`, masih ada proses lama
  di port itu. Cek dengan `ss -ltnp | grep -E '8080|5173'`, lalu
  hentikan prosesnya.
- Mematikan semuanya: Ctrl+C di kedua terminal, lalu (kalau mau)
  `docker stop arashi-pg`.

Langkah manual di bawah dipakai kalau tidak mau memakai `run.sh`.

### 1. PostgreSQL

Container pengembangan bernama `arashi-pg` (postgres:16, port 5432).
Kalau sudah pernah dibuat, cukup:

    docker start arashi-pg

Kalau belum ada, buat dulu. Database `arashi` untuk data asli dan
`arashi_test` untuk test (test menghapus tabel, jadi jangan dicampur):

    docker run -d --name arashi-pg -e POSTGRES_PASSWORD=arashi \
        -e POSTGRES_DB=arashi -p 127.0.0.1:5432:5432 postgres:16
    docker exec arashi-pg createdb -U postgres arashi_test

Tabel dibuat otomatis oleh `hare` saat start (migrasi), jadi tidak
perlu menjalankan `schema.sql` sendiri.

### 2. `hare` (backend, port 8080)

Dari folder `hare/` (jalur `-seed` relatif terhadap folder ini):

    export ARASHI_DSN='postgres://postgres:arashi@127.0.0.1:5432/arashi?sslmode=disable'
    go run ./cmd/hare -listen 127.0.0.1:8080 -every 6h

Flag penting:

| Flag | Arti |
|---|---|
| `-dsn` | DSN PostgreSQL. Default dari `$ARASHI_DSN`. Wajib ada. |
| `-listen` | Alamat API, mis. `127.0.0.1:8080`. Tanpa flag ini, `hare` hanya crawl sekali lalu berhenti. |
| `-every` | Interval crawl, mis. `6h`. Nol berarti sekali saja. |
| `-origin` | Origin frontend yang diizinkan CORS. Default `http://localhost:5173`. |
| `-secure-cookie` | Tandai cookie sesi `Secure`. Pakai hanya di belakang HTTPS. |
| `-seed` | CSV daftar kota. Default `source/seed_regions.csv`. |
| `-v` | Tampilkan versi lalu keluar. |

Catatan:
- Satu putaran crawl sekitar 10 menit karena batas BMKG 60 permintaan
  per menit. Data baru muncul bertahap.
- Crawl sekali saja, tanpa API: `go run ./cmd/hare` (dengan
  `ARASHI_DSN` terisi).
- Cek hidup: `curl http://localhost:8080/healthz`.

### 3. `kion` (frontend, port 5173)

Node tidak perlu terpasang di host. Dari folder `kion/`:

    docker run --rm -it --user=$(id -u) -e HOME=/tmp \
        -e npm_config_cache=/tmp/.npm -p 127.0.0.1:5173:5173 \
        -v $PWD:/data -w /data bfitech/nodetester:24 \
        bash -c 'npm i && npm run dev -- --host 0.0.0.0'

(`docker-nodetest` tidak membuka port, jadi dev server memakai
`docker run`.) Kalau Node 24 sudah terpasang di host, cukup
`npm i && npm run dev`.

Lalu buka **http://localhost:5173**. Pakai `localhost`, bukan
`127.0.0.1`. Daftar akun di `/daftar`, setelah itu peta muncul.
Alamat API default `http://localhost:8080`, bisa diubah dengan
`VITE_API_URL`.

### Test dan lint (seperti di CI)

Dari masing-masing folder:

    docker-gotest 1.22      # di hare/
    docker-nodetest 24      # di kion/

Test paket `store` butuh database test dan di-skip kalau
`ARASHI_TEST_DSN` kosong:

    ARASHI_TEST_DSN='postgres://postgres:arashi@127.0.0.1:5432/arashi_test?sslmode=disable' \
        go test ./store/

Lint memakai baris maksimal 72 kolom (tab = 4) dan kompleksitas
maksimal 10.

## Catatan

- Buka web lewat `localhost` (bukan `127.0.0.1`) agar cookie sesi
  dianggap same-site dengan API.
- Login memakai username. Email ditunda sampai ada fitur yang
  memerlukannya (reset password, verifikasi, notifikasi).
