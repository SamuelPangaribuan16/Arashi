# Arashi

Dashboard cuaca Indonesia: peta per provinsi dan per kota/kabupaten,
dengan data prakiraan dari BMKG.

Monorepo dengan dua komponen, masing-masing dari stub resmi BFI:

| Folder | Isi | Stack |
|---|---|---|
| `hare/` | crawler, penyimpanan, REST API | Go 1.22, PostgreSQL |
| `kion/` | tampilan peta | React, Vite, TypeScript, Leaflet, Tailwind |

Detail pembuatan dan cara menjalankan ada di `hare/README.md` dan
`kion/README.md`. Dokumen ini menjelaskan data: dari mana asalnya,
bagaimana dihitung, dan seberapa sering diperbarui.

## Alur data

```
BMKG  ->  hare (crawler)  ->  PostgreSQL  ->  hare (API)  ->  kion (peta)
```

1. **Crawler** meminta prakiraan ke BMKG untuk 512 kota/kabupaten.
2. Dari prakiraan 3 hari (slot per 3 jam), diambil **slot yang paling
   dekat dengan waktu sekarang** untuk tiap kota, lalu disimpan ke
   PostgreSQL.
3. **API** hanya membaca dari database. Membuka peta tidak pernah
   memicu permintaan ke BMKG.
4. **kion** mengambil data dari API dan menggambarnya di peta.

## Sumber data

### Cuaca: BMKG

- Endpoint: `https://api.bmkg.go.id/publik/prakiraan-cuaca?adm4=<kode>`
  (tanpa API key, JSON).
- Yang tersedia hanya tingkat **desa/kelurahan** (`adm4`). Kode
  provinsi, kota, dan kecamatan tidak dilayani.
- Maka tiap kota/kabupaten diwakili **satu desa/kelurahan** (daftarnya
  di `hare/source/seed_regions.csv`, dibuat oleh `hare/tools/genseed`).
  Angka sebuah kota adalah angka desa wakilnya, bukan rata-rata seluruh
  kota. Nama desa/kelurahan dan kecamatannya disimpan bersama tiap data
  cuaca dan ditampilkan di daftar kota.
- Kode wilayah mengikuti Kemendagri (Kepmendagri 2025: 38 provinsi,
  514 kab/kota). 512 kota tercakup; dua kabupaten di Papua Barat Daya
  (Sorong Selatan, Raja Ampat) belum karena tidak ada desa wakil yang
  lolos validasi BMKG.
- Kecepatan angin dari BMKG dalam km/jam, dikonversi ke m/s.
- **Atribusi wajib**: "Sumber data: BMKG (Badan Meteorologi,
  Klimatologi, dan Geofisika)". Tampil di footer peta dan di setiap
  respons API (`attribution`).

Ini **prakiraan**, bukan hasil pengukuran alat di lapangan.

### Angka per provinsi: dihitung sendiri

BMKG tidak punya data tingkat provinsi. Nilai provinsi adalah
**rata-rata sederhana** dari data terbaru kota-kotanya. Provinsi dengan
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
| Satu putaran crawl | sekitar 10 menit (batas BMKG 60 permintaan/menit per IP) |
| Peta di browser | mengambil ulang dari API tiap 10 menit |

Catatan penting:

- Waktu yang tampil di header adalah **waktu slot prakiraan**, bukan
  waktu kapan data diambil.
- API hanya menampilkan data yang lebih baru dari 6 jam. Kalau crawler
  mati lebih dari itu, peta menjadi kosong, bukan menampilkan angka
  usang.
- Crawler dan API bisa jalan dalam satu proses
  (`hare -listen ... -every 6h`). Kalau proses itu berhenti, pembaruan
  ikut berhenti.

## Login dan keamanan

Semua data cuaca hanya bisa dibaca setelah login.

- Pengguna mendaftar sendiri di halaman `/masuk` (username 3-32
  karakter huruf kecil/angka/`.`/`_`/`-`, password 8-72 karakter).
- Password disimpan sebagai hash **bcrypt**, tidak pernah sebagai teks.
- Login membuat **sesi** selama 7 hari. Browser menerimanya sebagai
  cookie `arashi_session` (`HttpOnly`, `SameSite=Lax`, dan `Secure`
  bila `-secure-cookie` dipakai). Database hanya menyimpan **hash**
  token sesi, sehingga database yang bocor tidak memberi sesi yang
  bisa dipakai.
- Percobaan masuk/daftar dibatasi 10 kali per menit per IP.
- Pesan galat login sama untuk "username tidak ada" dan "password
  salah", dan waktunya disamakan, agar daftar username tidak bisa
  ditebak.
- Hanya origin frontend yang diizinkan CORS (`-origin`), dengan
  cookie.

Batasan: belum ada verifikasi email, reset password, atau peran
(semua pengguna terdaftar bisa melihat semua data). Di belakang proxy,
batas per IP dihitung per alamat proxy.

## Keterbatasan yang diketahui

- Angka kota = angka satu desa wakil. Beberapa wakil masih berupa
  pilihan sementara (Surabaya, Malang, Kediri memakai kecamatan
  pertama).
- Rata-rata provinsi belum berbobot.
- Belum ada penanda "terakhir diambil" di tampilan.
- Belum ada sumber lain (NASA, OpenWeather); rencananya untuk
  perbandingan.
