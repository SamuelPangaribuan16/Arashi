
# kion

----

Based on `workflow/stubreact@master`.


## Tentang

Frontend Arashi: peta cuaca Indonesia sampai level provinsi dan kota.
Mengambil data dari REST API `hare`.

## Proses pembuatan

1. Kerangka dibuat dari stub resmi: `semia init -stub stubreact -dir kion`
   (React + Vite + TypeScript). `Makefile` dan struktur folder stub
   tidak diubah karena dipakai pipeline Jenkins.

## Status

- [x] Kerangka dari stub (masih template Vite bawaan)
- [ ] Rencana: `react-router-dom`, `@tanstack/react-query`,
      `maplibre-gl`, Tailwind
- [ ] Layout dasar: header, peta Indonesia, panel data
- [ ] Sambung ke API `hare` (sementara pakai data tiruan)

## Menjalankan

Node tidak perlu terpasang di host. Pasang dependensi dan test lewat
container yang sama dengan CI, dari folder `kion`:

    docker-nodetest 24

Skrip `npm` yang tersedia: `dev` (port 5173), `build`, `lint`, `test`,
`docs`.
