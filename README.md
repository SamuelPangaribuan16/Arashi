# Arashi

Dashboard cuaca Indonesia: peta per provinsi dan per kota/kabupaten,
dengan data prakiraan dari BMKG (3 hari ke depan, per 3 jam). Riwayat cuaca per bulan,
sampai 3 tahun ke belakang, berasal dari NASA POWER.

Monorepo dengan dua komponen, masing-masing dari stub resmi BFI:

| Folder | Isi | Stack |
|---|---|---|
| `hare/` | crawler, penyimpanan, REST API | Go 1.22, PostgreSQL |
| `kion/` | tampilan peta | React, Vite, TypeScript, Leaflet, Tailwind |

Detail pembuatan dan cara menjalankan ada di `hare/README.md` dan
`kion/README.md`. Dokumen ini menjelaskan data: dari mana asalnya,
bagaimana dihitung, dan seberapa sering diperbarui.

## Pembuatan dari awal

### 1. Kerangka dengan semia

`semia` adalah alat BFI untuk membuat proyek dari stub resmi
(`semia list` menampilkan stub yang ada). Arashi memakai dua:

```
semia init -stub stubgo -dir hare       # backend (BE), Go
semia init -stub stubreact -dir kion    # frontend (FE), React
```

Stub memberi `Makefile`, struktur folder, lint, dan test yang dipakai
pipeline Jenkins, jadi `Makefile` dan strukturnya tidak diubah. Riwayat
git kedua stub lalu digabung ke satu repo (monorepo).

### 2. Backend `hare`, urut pembuatan

| Urutan | Bagian | Fungsinya |
|---|---|---|
| 1 | `store/` | tabel database dan cara membaca serta menulisnya |
| 2 | `source/` | mengambil dan membaca data BMKG |
| 3 | `crawler/` | mengambil cuaca semua kota secara berkala |
| 4 | `store/aggregate.go` | rata-rata per provinsi |
| 5 | `api/` | REST API untuk frontend |
| 6 | `tools/genseed/` | daftar 38 provinsi dan 512 kota beserta desa wakil |
| 7 | `tools/genmap/` | batas wilayah untuk peta |
| 8 | `api/auth.go` | daftar, masuk, keluar, sesi |
| 9 | `source/nasa.go`, `crawler/nasa.go` | riwayat cuaca dari NASA POWER |
| 10 | `api/admin.go`, `api/password.go` | admin mengelola pengguna, ganti password |

`cmd/hare/main.go` merangkai semuanya menjadi satu program.

### 3. Frontend `kion`, urut pembuatan

| Urutan | Bagian | Fungsinya |
|---|---|---|
| 1 | `src/api.ts`, `src/geo.ts` | memanggil API dan menggabungkan cuaca ke peta |
| 2 | `src/WeatherMap.tsx`, `src/Legend.tsx` | peta berwarna menurut suhu (Leaflet) |
| 3 | `src/MapPage.tsx`, `src/Sidebar.tsx`, `src/SearchBox.tsx` | halaman peta, daftar provinsi dan kota, pencarian |
| 4 | `src/AuthPage.tsx`, `src/RequireAuth.tsx`, `src/auth.ts` | halaman `/masuk` dan `/daftar`, menjaga halaman yang butuh login |
| 5 | `src/AdminPage.tsx`, `src/PasswordPage.tsx` | halaman `/admin` dan `/password` |

Awalnya peta memakai MapLibre, lalu diganti Leaflet.

Cara menjalankan ada di `run.sh`: `./run.sh hare` dan `./run.sh kion`,
masing-masing di terminal sendiri. Susunan folder lengkap ada di
`docs/struktur-folder.md`.

## Alur data

```
BMKG API ----> hare (crawler) ----> PostgreSQL ----> hare (API) ----> kion (peta)
                    |                   ^
          koordinat tiap kota           |
                    v                   |
NASA POWER ---> hare (crawler) ---------+      (NASA: riwayat per bulan)
```

| No | Dari | Ke | Isi | Kode |
|---|---|---|---|---|
| 1 | `source/seed_regions.csv` | tabel `regions` | provinsi, kota, kode desa wakil | `hare/crawler/crawler.go` |
| 2 | BMKG | tabel `observations` (sumber `bmkg`) | suhu, kelembapan, angin, hujan, kondisi | `hare/source/bmkg_client.go` |
| 3 | respons BMKG | `regions.lat`, `regions.lon` | koordinat desa wakil | `hare/crawler/crawler.go` |
| 4 | NASA POWER | tabel `observations` (sumber `nasa`) | suhu, kelembapan, angin, hujan per hari | `hare/source/nasa.go`, `hare/crawler/nasa.go` |
| 5 | tabel `observations` | REST API | `bmkg` untuk peta dan prakiraan, `nasa` untuk riwayat, setelah login | `hare/api/api.go` |
| 6 | REST API | peta di browser | angka per provinsi dan kota | `kion/src/api.ts` |

Jalur di kolom Kode bisa dibuka dari akar repo. API hanya membaca
database: membuka peta tidak memicu permintaan ke BMKG atau NASA.

Langkah 2: dari prakiraan 3 hari (slot per 3 jam), **semua slot**
disimpan untuk tiap titik. Angka "sekarang" memakai slot yang paling
dekat dengan waktu sekarang (paling jauh 3 jam).

## Sumber data

### API sumber

Keduanya API publik, gratis, tanpa akun atau API key, dan membalas
JSON. Hanya `hare` yang memanggilnya.

| | BMKG | NASA POWER |
|---|---|---|
| Alamat | `https://www.bmkg.go.id/publik/cuaca/<kode>` | `https://power.larc.nasa.gov/api/temporal/daily/point` |
| Diminta dengan | kode desa (`adm4`) | koordinat dan rentang tanggal |
| Isi yang dipakai | suhu, kelembapan, angin, hujan, kondisi | suhu, kelembapan, angin, hujan |
| Alamat di kode | `hare/source/bmkg_client.go` | `hare/source/nasa.go` |

Contoh untuk Jakarta Pusat, bisa dibuka di browser:

- BMKG:
  <https://www.bmkg.go.id/publik/cuaca/31.71.06.1001>
- NASA:
  <https://power.larc.nasa.gov/api/temporal/daily/point?parameters=T2M,RH2M,WS10M,PRECTOTCORR&community=RE&longitude=106.83&latitude=-6.20&start=20261210&end=20261212&format=JSON&time-standard=UTC>

Kode dan nama wilayah serta batas peta bukan dari API, melainkan dari
repo [cahyadsn/wilayah](https://github.com/cahyadsn/wilayah) (MIT).

API milik Arashi sendiri (yang dipanggil `kion`) didaftar di
`hare/README.md`.

### Cuaca: BMKG

- Endpoint: `https://www.bmkg.go.id/publik/cuaca/<kode>`
  (tanpa API key, JSON).
- Yang tersedia hanya tingkat **desa/kelurahan** (`adm4`). Kode
  provinsi, kota, dan kecamatan tidak dilayani.
- Maka tiap kota/kabupaten diwakili **tiga desa/kelurahan** (titik
  prakiraan; daftarnya di `hare/source/seed_regions.csv`, dibuat oleh
  `hare/tools/genseed` dan `genpoints.py`): satu di ibu kota dan dua
  lain yang berjauhan. Angka sebuah kota adalah **rata-rata tiga
  titik**, dan kondisi cuacanya yang **terburuk** dari ketiganya. Itu
  masih bukan rata-rata seluruh kota. Nama desa/kelurahan dan kecamatannya disimpan bersama tiap data
  cuaca dan ditampilkan di daftar kota.
- Kode wilayah mengikuti Kemendagri (Kepmendagri 2025: 38 provinsi,
  514 kab/kota). 512 kota tercakup; dua kabupaten di Papua Barat Daya
  (Sorong Selatan, Raja Ampat) belum: seluruh 243 desa di keduanya
  dijawab 404 oleh BMKG (dicek 14 Desember 2026).
- Kecepatan angin dari BMKG dalam km/jam, dikonversi ke m/s.
- **Atribusi wajib**: "Sumber data: BMKG (Badan Meteorologi,
  Klimatologi, dan Geofisika)". Tampil di footer peta dan di setiap
  respons API (`attribution`).

Ini **prakiraan**, bukan hasil pengukuran alat di lapangan.

### Riwayat: NASA POWER

- Endpoint:
  `https://power.larc.nasa.gov/api/temporal/daily/point` (tanpa akun
  atau API key, JSON).
- Parameter: `T2M` (suhu, °C), `RH2M` (kelembapan, %), `WS10M` (angin
  10 meter, m/s), `PRECTOTCORR` (hujan, mm per hari), dengan `community=RE` dan `time-standard=UTC`.
- Diminta per **koordinat** yang tersimpan di kabupaten/kota (satu
  titik per kabupaten/kota), bukan per tiga titik prakiraan.
- Berasal dari model (GEOS-IT), bukan alat ukur di desa itu. Satu
  kotak grid sekitar 50 km.
- Nilai harian, terlambat sekitar 2 hari.

| | BMKG | NASA POWER |
|---|---|---|
| Jenis | prakiraan | perkiraan hari yang sudah lewat |
| Lokasi | desa/kelurahan | kotak grid |
| Selang | per 3 jam | per hari |
| Hujan | diambil | diambil |
| Kondisi | diambil | tidak ada |

Riwayat 3 tahun diambil sekali dengan `./run.sh riwayat`, lalu tersedia
per bulan lewat API `/api/v1/cities/{code}/history`. Crawl harian menjaganya tetap baru.

Di web, riwayat tampil di tab Riwayat halaman kabupaten/kota: suhu
rata-rata dan total hujan per bulan, satu warna per tahun. BMKG dipakai
untuk cuaca ke depan, NASA untuk cuaca yang sudah lewat; keduanya tidak
dibandingkan.

### Angka per provinsi: dihitung sendiri

BMKG tidak punya data tingkat provinsi. Nilai provinsi adalah
**rata-rata sederhana** dari data terbaru kota-kotanya (yang masing-masing
rata-rata tiga titik). Provinsi dengan
sedikit kota (mis. DKI Jakarta, 6 kota) dan provinsi yang luas dengan
banyak kota (mis. Jawa Timur, 38 kota) dihitung dengan cara yang sama,
tanpa bobot luas atau penduduk.

### Batas wilayah di peta

Berkas GeoJSON statis di `kion/public/geo/`, dibuat oleh
`hare/tools/genmap` dari `cahyadsn/wilayah` (lisensi MIT) dan
disederhanakan agar ringan. Ini bukan data BMKG. Status lisensi
poligon dasar dari BIG masih perlu dipastikan dengan mentor.

## Seberapa sering diperbarui

| Lapisan | Frekuensi |
|---|---|
| Prakiraan BMKG | **2 kali sehari**; crawl lebih sering tidak menambah informasi |
| Crawler | sekali saat start, lalu tiap interval `-every` (contoh: 6 jam) |
| Titik yang gagal | dicoba lagi 2 kali di akhir putaran, jeda 1 menit (404 tidak diulang) |
| Satu putaran crawl BMKG | sekitar 30 menit untuk 1.536 titik (batas BMKG 60 permintaan/menit per IP) |
| Crawl NASA | paling sering sekali sehari, 14 hari ke belakang (`-nasa-days`) |
| Peta di browser | mengambil ulang dari API tiap 1 menit |

Catatan penting:

- Waktu di header adalah **waktu data diambil** oleh crawler (yang
  terlama bila beberapa titik berbeda), bukan waktu slot prakiraan.
- API menampilkan data yang diambil dalam 48 jam terakhir. Data yang
  lebih dari 12 jam diberi label "Data lama" di header, dan peta
  tetap terisi dari jam prakiraan yang paling dekat dengan sekarang.
  Prakiraan ke depannya lebih pendek sampai crawl baru selesai
  (sekitar 30 menit), lalu tampilan diperbarui sendiri (tiap 10
  menit). Lebih dari 48 jam peta kosong, bukan menampilkan angka usang.
- Crawler dan API bisa jalan dalam satu proses
  (`hare -listen ... -every 6h`). Kalau proses itu berhenti, pembaruan
  ikut berhenti.

## Login dan keamanan

Semua data cuaca hanya bisa dibaca setelah login.

- Pengguna mendaftar sendiri di halaman `/daftar` (username 3-32
  karakter huruf kecil/angka/`.`/`_`/`-`, password 8-72 karakter).
- Password disimpan sebagai hash **bcrypt**, tidak pernah sebagai teks.
- Login membuat **sesi** selama 7 hari. Browser menerimanya sebagai
  cookie `arashi_session` (`HttpOnly`, `SameSite=Lax`, dan `Secure`
  bila `-secure-cookie` dipakai). Database hanya menyimpan **hash**
  token sesi, sehingga database yang bocor tidak memberi sesi yang
  bisa dipakai.
- Percobaan masuk, daftar, dan ganti password dibatasi 10 kali per
  menit per IP.
- Pesan galat login sama untuk "username tidak ada" dan "password
  salah", dan waktunya disamakan, agar daftar username tidak bisa
  ditebak.
- Hanya origin frontend yang diizinkan CORS (`-origin`), dengan
  cookie.

### Peran dan pengelolaan akun

| Yang bisa dilakukan | user | admin |
|---|---|---|
| Melihat data cuaca | ya | ya |
| Ganti password sendiri (`/password`) | ya | ya |
| Lihat daftar pengguna (`/admin`) | tidak | ya |
| Reset password dan hapus akun lain | tidak | ya |

- Pendaftaran selalu menghasilkan `user`.
- Admin dibuat di server, setelah orangnya mendaftar. Dari folder
  `hare`: `go run ./cmd/hare -dsn "$ARASHI_DSN" -make-admin namauser`
- **Lupa password**: pengguna menghubungi admin. Admin menekan "Reset
  password" di `/admin`, lalu menyampaikan password sementara yang
  hanya tampil sekali. Semua sesi akun itu diputus, dan data cuaca
  baru bisa dibuka setelah password diganti.
- Admin tidak bisa mereset atau menghapus akunnya sendiri. Kalau satu-
  satunya admin lupa password, akunnya harus diurus lewat database.
- Hak admin diperiksa di API, bukan hanya disembunyikan di tampilan.

Batasan: belum ada email (verifikasi atau reset mandiri), belum ada
catatan tindakan admin, dan peran tidak bisa diubah dari web. Semua
pengguna melihat data yang sama. Di belakang proxy, batas per IP
dihitung per alamat proxy.

## Keterbatasan yang diketahui

- Angka kota = rata-rata tiga desa wakil. Dua dari tiga dipilih otomatis
  (yang berjauhan) dan belum tentu mewakili seluruh kota.
- Rata-rata provinsi belum berbobot (rata-rata dari rata-rata).
- Data BMKG sebelum titik diterapkan tersimpan per kota, dan tidak ikut
  dihitung setelah kota punya titik.
- Total hujan hari pertama hanya sebagian hari.
- Belum ada penanda "terakhir diambil" di tampilan.
- Koordinat kabupaten/kota untuk NASA tidak diisi oleh crawl tiga
  titik. Di database yang baru, riwayat NASA akan kosong.
- BMKG tersimpan sejak 10 Desember 2026 dan hanya bertambah selama
  `hare` jalan, jadi rata-rata harian BMKG bisa tidak lengkap.
- OpenWeather belum dipakai.
