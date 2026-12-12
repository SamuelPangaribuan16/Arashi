# genseed

Membuat `source/seed_regions.csv`: seluruh provinsi dan kab/kota
Indonesia, masing-masing kota dengan satu desa/kelurahan wakil (`adm4`)
yang sudah dicek ke API BMKG.

## Sumber data

- Kode dan nama wilayah: [cahyadsn/wilayah](https://github.com/cahyadsn/wilayah)
  (lisensi MIT), mengikuti Kepmendagri 2025. BMKG memakai kode yang sama;
  semua 38 provinsi, termasuk empat provinsi baru Papua, sudah diuji.
- Ibu kota tiap kab/kota: `db/wilayah_level_1_2.sql` dari repo yang sama.

## Cara memilih desa wakil

1. Kecamatan atau kelurahan yang namanya cocok dengan ibu kota.
2. Kalau tidak ada, kecamatan pertama (`fallback`). Pilihan ini bisa
   jauh dari pusat kota.
3. Dalam kecamatan, kelurahan (kode `1xxx`) didahulukan atas desa.
4. Beberapa kota diganti manual lewat `OVERRIDES` di skrip, karena
   pilihan otomatisnya jauh dari pusat pemerintahan (Padang Lawas,
   Padang Lawas Utara, Kota Kediri, Kota Malang, Surabaya).
5. Setiap pilihan dicek ke BMKG: harus HTTP 200 dan `adm2` sama dengan
   kode kota. Maksimal 6 kandidat dicoba.

## Menjalankan

    git clone --depth 1 https://github.com/cahyadsn/wilayah.git /tmp/w
    python3 genseed.py --wilayah /tmp/w --out /tmp/seed
    cp /tmp/seed/seed_regions.csv ../../source/seed_regions.csv

Memakan sekitar 11 menit (jeda 1,3 detik per permintaan; batas BMKG 60
per menit per IP). Kemajuan disimpan di `/tmp/seed/cache.jsonl`, jadi
proses yang terputus bisa dilanjutkan.

## Hasil terakhir

512 dari 514 kab/kota berhasil. Kab. Sorong Selatan (`96.02`) dan
Kab. Raja Ampat (`96.03`) ditolak BMKG pada 6 kandidat pertama dan
belum masuk CSV.

Data cuaca wajib mencantumkan BMKG sebagai sumber.
