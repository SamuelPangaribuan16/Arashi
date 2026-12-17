
# hare

----

Based on `workflow/stubgo@master`.


## Tentang

Crawler dan REST API untuk Arashi, dashboard cuaca Indonesia. Data
cuaca dari BMKG dan NASA POWER disimpan di PostgreSQL.

## Proses pembuatan

1. Kerangka dibuat dari stub resmi: `semia init -stub stubgo -dir hare`.
   `Makefile` dan struktur folder stub tidak diubah karena dipakai
   pipeline Jenkins.
2. `go.mod` dinaikkan ke Go 1.22 agar bisa memakai `slog` dan routing
   method di `net/http`. Driver database: `pgx` v5.7.2.
3. Paket `store` dibuat lebih dulu karena paket lain bergantung padanya:
   - `store/schema.sql`: tabel `sources`, `regions` (provinsi dan kota),
     dan `observations`. Observasi unik per (wilayah, sumber, waktu)
     supaya crawl ulang tidak menggandakan data.
   - `store/store.go`: `Open`, `Migrate`, `UpsertRegion`, `ListRegions`,
     `SaveObservation`, `LatestByLevel`.

## Status

- [x] `store`
- [x] `source` dan `crawler`: BMKG dan NASA POWER
- [x] `api`: REST di port 8080, login, admin
- [x] `cmd/hare`
- [x] Riwayat cuaca per bulan dari NASA POWER
- [ ] OpenWeather

## Menjalankan di lokal

PostgreSQL untuk pengembangan:

    docker run -d --name arashi-pg -e POSTGRES_PASSWORD=arashi \
        -e POSTGRES_DB=arashi_test -p 127.0.0.1:5432:5432 postgres:16

Test paket `store` (di-skip kalau `ARASHI_TEST_DSN` kosong):

    ARASHI_TEST_DSN='postgres://postgres:arashi@127.0.0.1:5432/arashi_test?sslmode=disable' \
        go test ./store/

Test dan lint seperti di CI, dijalankan dari folder `hare`:

    docker-gotest 1.22

## API

| Metode dan jalur | Isi | Perlu login |
|---|---|---|
| `GET /healthz` | status | tidak |
| `POST /api/v1/auth/register` | `{username, password}`, membuat akun dan sesi | tidak |
| `POST /api/v1/auth/login` | `{username, password}` | tidak |
| `POST /api/v1/auth/logout` | mengakhiri sesi | tidak |
| `GET /api/v1/auth/me` | nama, peran, `must_change` | ya |
| `POST /api/v1/auth/password` | `{old_password, new_password}` | ya |
| `GET /api/v1/admin/users` | daftar pengguna | admin |
| `POST /api/v1/admin/users/{id}/password` | reset, balas password sementara | admin |
| `DELETE /api/v1/admin/users/{id}` | hapus akun | admin |
| `GET /api/v1/provinces` | cuaca per provinsi | ya |
| `GET /api/v1/provinces/{code}/cities` | cuaca per kota (rata-rata titik) | ya |
| `GET /api/v1/cities/{code}/points` | satu kota dan 3 titik prakiraannya | ya |
| `GET /api/v1/cities/{code}/forecast` | prakiraan 3 hari per 3 jam dan ringkasan per hari | ya |
| `GET /api/v1/search?q=` | cari tempat (OpenStreetMap Nominatim) | ya |
| `GET /api/v1/nearest?lat=&lon=` | titik prakiraan terdekat dari sebuah titik | ya |

Flag penting `cmd/hare`: `-listen` (alamat API), `-every` (interval
crawl), `-origin` (origin frontend untuk CORS, bawaan
`http://localhost:5173`), `-secure-cookie` (pakai di belakang HTTPS).
Skema `users` dan `sessions` dibuat otomatis oleh `Migrate`.

Cookie sesi hanya terkirim bila halaman dan API sama-situs, jadi buka
frontend lewat `http://localhost:5173` dan API di `localhost:8080`
(bukan `127.0.0.1`).

## NASA POWER

Sumber riwayat cuaca: suhu, kelembapan, angin, dan hujan. Tanpa akun
atau key. NASA diminta per koordinat kabupaten/kota. Koordinat itu
diambil dari respons BMKG untuk desa wakil di ibu kota, jadi NASA baru
terisi setelah crawl BMKG. NASA diambil
paling sering sekali sehari, `-nasa-days` hari ke belakang (bawaan 14,
0 untuk mematikan). Nilainya harian menurut UTC, disimpan dengan sumber
`nasa`, dan tersedia per bulan lewat `/api/v1/cities/{code}/history` (tampil di tab Riwayat
di halaman kabupaten).
Riwayat lama diambil sekali: `./run.sh riwayat` (`-nasa-history 3`). Data terbaru terlambat sekitar
2 hari.

## Admin

Pendaftaran selalu menghasilkan pengguna biasa. Admin pertama dibuat
di server, setelah orangnya mendaftar:

    go run ./cmd/hare -dsn "$ARASHI_DSN" -make-admin namauser

Admin tidak bisa mereset atau menghapus akunnya sendiri. Reset memberi
password sementara yang tampil sekali dan mengakhiri semua sesi akun
itu. Sampai diganti, akun itu tidak bisa membaca data cuaca.

## Catatan

- Lint `bfi-revive` membatasi baris 72 kolom, dengan tab dihitung 4.
- Jangan biarkan `go mod tidy` di Go yang lebih baru menaikkan baris
  `go` di `go.mod`. `go-internal` dipin ke v1.12.0 karena v1.16.0
  mensyaratkan Go 1.25.
