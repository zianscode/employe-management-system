# Frontend Employee Management System

Frontend dibuat dengan Nuxt 4, Vue 3 (Composition API), TypeScript mode strict, Nuxt UI, Tailwind CSS 4, dan ikon Lucide lewat Nuxt Icon. Halaman dirender di server, lalu Nitro meneruskan request REST ke backend Go dari origin yang sama dengan frontend.

## Development

Siapkan PostgreSQL dan backend lebih dulu dengan [panduan di README utama](../README.md#jalankan-dari-awal-di-windows). Gunakan Node.js 24.15 atau yang lebih baru. Seri 22 mulai 22.22.3 juga didukung. Semua perintah dijalankan dari `frontend/`.

```powershell
if (-not (Test-Path -LiteralPath .env)) {
  Copy-Item -LiteralPath .env.example -Destination .env
}
npm.cmd install
npm.cmd run dev
```

Buka `http://127.0.0.1:3000`. Alamat ini harus sama dengan `APP_ORIGIN` di backend. Kalau berbeda, misalnya backend berisi `localhost` sementara browser membuka `127.0.0.1`, login akan ditolak dengan 403.

`NUXT_BACKEND_URL=http://127.0.0.1:8080` sudah ada di `.env` hasil salinan. Alamat backend hanya dibaca Nitro dan tidak pernah sampai ke browser. Browser memanggil REST lewat `/api/v1/*` dan mengambil foto profil lewat `/uploads/avatars/*`. Backend yang menentukan autentikasi dan otorisasi berdasarkan cookie `ems_session`.

## Struktur folder

```text
app/
  pages/                 Satu file per halaman, termasuk dashboard/ untuk area setelah login
  layouts/               default.vue untuk aplikasi, auth.vue untuk login dan onboarding
  components/shared/     Komponen yang dipakai banyak halaman
  components/<fitur>/    Komponen khusus absensi, karyawan, payroll, laporan, dan pengaturan
  composables/           useApi, useSession, useFeedback, dan useCsv
  utils/                 Klien REST, navigasi, format tampilan, dan validasi form
  app.config.ts          Gaya komponen Nuxt UI
  assets/css/main.css    Warna, font, dan utilitas CSS
server/                  Proxy REST dan foto profil di Nitro
shared/                  Tipe hasil generate OpenAPI, konstanta, dan utilitas yang juga dipakai server
tests/                   Tes klien API dan aturan antarmuka
```

## Verifikasi dan produksi

```powershell
npm.cmd run lint
npm.cmd run typecheck
npm.cmd test
npm.cmd run build
$env:NUXT_BACKEND_URL = 'http://127.0.0.1:8080'
$env:NITRO_HOST = '127.0.0.1'
$env:NITRO_PORT = '3000'
npm.cmd start
```

Di produksi, variabel environment diberikan langsung ke proses Nitro. Hasil build ada di `.output/`. Pakai `npm.cmd ci` supaya versi paket sama persis dengan lockfile. Di shell selain PowerShell, `npm` biasa juga bisa dipakai. [Deployment dan rollback](../README.md#deployment-dan-rollback)

## Tampilan

Aplikasi hanya punya tampilan terang. Modul color mode Nuxt UI sengaja dimatikan lewat `ui.colorMode: false` di `nuxt.config.ts`, jadi jangan menambahkan gaya `dark:` atau tombol ganti tema. Font Plus Jakarta Sans dipasang dari paket `@fontsource-variable/plus-jakarta-sans`, sehingga tidak ada request ke Google Fonts. Warna, kanvas, dan pola arsir ada di `app/assets/css/main.css`. Radius dan ukuran kartu, tombol, input, tabel, tab, serta modal Nuxt UI diatur di `app/app.config.ts`.

Tombol hijau (`color="primary"`) hanya dipakai untuk aksi utama di sebuah halaman, seperti Simpan atau Hitung gaji. Aksi pendamping memakai tombol putih bergaris (`color="neutral" variant="outline"`) atau abu (`variant="soft"`). Warna navy menandai menu, tab, atau pilihan yang sedang aktif. Pola arsir diagonal selalu berarti sisa atau bagian yang belum terpakai, contohnya sisa kuota cuti. Tiap halaman paling banyak punya satu tile hijau, yaitu `SharedMetric` dengan prop `highlight`.

Jarak antar kartu selalu 16px, memakai `gap-4` atau `space-y-4`. Kartu yang punya judul dibuat dengan `SharedPanel` atau `UCard`, supaya padding dan jarak judul ke isi sama di semua halaman. Tabel memakai `SharedDataTable`, yang sudah menyediakan judul, slot toolbar untuk pencarian dan filter, urutan kolom, serta paginasi.

Tabel tidak punya kolom aksi. Kalau baris punya halaman atau jendela detail, isi prop `row-open`, dan klik pada baris akan membukanya. Aksi lain seperti Edit, Hapus, Setujui, atau Reset password dimasukkan ke `row-menu`, yang mengembalikan grup item `DropdownMenuItem` untuk baris tersebut. Menu ini muncul saat baris diklik kanan, atau ditekan lama di layar sentuh. Grup yang kosong dibuang otomatis, jadi item yang bergantung pada izin cukup dimasukkan secara bersyarat. Baris tanpa aksi sama sekali tetap memunculkan menu bawaan browser. Kalimat petunjuk di bawah tabel berganti sendiri antara versi mouse dan versi sentuh, dan isinya mengikuti prop mana yang diisi.

Input tanggal, jam, dan periode bulan memakai `SharedDatePicker`, `SharedTimeInput`, dan `SharedMonthPicker`. Ketiganya dibangun dari `UInputDate`, `UInputTime`, dan `UCalendar`, dan nilainya tetap berupa teks `YYYY-MM-DD`, `HH:mm`, dan `YYYY-MM` seperti yang diminta API. Jangan memakai `type="date"`, `type="time"`, atau `type="month"` bawaan browser. Tombol Reset di kalender mengembalikan nilai ke bawaannya, yaitu hari ini atau bulan ini untuk filter, dan nilai awal form untuk field di dalam form.

Tautan `/dashboard/leave#ajukan-cuti` dan `/dashboard/attendance#ajukan-koreksi` langsung membuka formulir pengajuan.

## Kontrak REST

Kontrak dari backend ada di [OpenAPI](../backend/api/openapi.yaml). Setelah kontrak berubah, generate ulang tipenya dari `frontend/`.

```powershell
npm.cmd exec --yes --package openapi-typescript@7.13.0 --package typescript@5.9.3 -- openapi-typescript ../backend/api/openapi.yaml -o shared/types/api-schema.ts
```
