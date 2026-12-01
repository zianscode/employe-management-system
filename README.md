# Employee Management System

Aplikasi HR untuk mengurus data karyawan dan akunnya, struktur organisasi, absensi beserta koreksinya, cuti dan kuota, penggajian sampai slip gaji, laporan CSV, riwayat aktivitas, dan notifikasi email.

## Arsitektur

Repository ini berisi dua proyek. Folder `frontend/` memakai Node.js, Nuxt 4, Vue 3, TypeScript, Tailwind CSS 4, dan Nuxt UI. Halaman dirender di server, lalu Nitro meneruskan request REST ke backend. Folder `backend/` memakai Go 1.27.4, Gin, GORM, Goose, dan PostgreSQL 18. Backend disusun per modul bisnis dan menangani autentikasi, otorisasi, validasi, aturan bisnis, penyimpanan, serta pengiriman notifikasi.

```text
frontend/
  app/                   Halaman, layout, komponen per fitur, dan composable
  server/                Proxy REST dan foto profil di Nitro
  shared/                Tipe OpenAPI, aturan tampilan, dan utilitas
  tests/                 Tes API dan aturan antarmuka
backend/
  cmd/{api,migrate,bootstrap,seed}/  Proses API, perintah operasional, dan data contoh
  internal/modules/      Modul bisnis dan worker notifikasi
  internal/platform/     HTTP, PostgreSQL, migrasi, SMTP, dan kalender kerja
  api/openapi.yaml       Kontrak REST
  migrations/            SQL Goose, dengan arsip SQL lama di legacy/
```

Browser hanya berbicara dengan Nuxt. Nitro meneruskan `/api/v1/*` ke Go bersama cookie `ems_session`, header yang diizinkan, dan body request. Go yang memutuskan siapa boleh melihat apa berdasarkan sesi, role, dan cakupan data. `MANAGER` bekerja dengan datanya sendiri dan data bawahan langsung. `EMPLOYEE` hanya melihat datanya sendiri. [Kontrak OpenAPI](backend/api/openapi.yaml)

Semua tanggal operasional memakai zona `Asia/Jakarta`. Payroll menyimpan nominal dalam rupiah utuh, dan slip yang sudah dibayar tidak dihitung ulang. [Aturan payroll](backend/internal/modules/payroll/rules.go)

## Jalankan dari awal di Windows

Siapkan Windows PowerShell 5.1 atau PowerShell 7, Node.js 24 (minimal 24.15) dengan npm, Go 1.27.4, dan PostgreSQL 18 yang layanannya sudah berjalan. Folder `bin` PostgreSQL harus ada di `PATH`, atau panggil `psql.exe` dengan path lengkap. Semua terminal di bawah dibuka dari root repository.

```powershell
node --version
npm.cmd --version
go version
psql --version
```

### 1. Siapkan PostgreSQL lokal

Untuk instalasi baru, masuk ke `psql` dengan akun administrator PostgreSQL yang dibuat saat instalasi. Sesuaikan host dan port bila berbeda.

```powershell
psql -h 127.0.0.1 -p 5432 -U postgres -d postgres -W
```

Jalankan perintah ini di prompt `psql`. Anda akan diminta membuat password untuk akun aplikasi.

```sql
CREATE ROLE ems_dev LOGIN;
\password ems_dev
CREATE DATABASE ems_dev OWNER ems_dev;
\q
```

Kalau sudah punya database EMS yang berisi data, pakai nama database dan akun yang lama. Untuk latihan migrasi, gunakan salinan hasil restore dari backup, bukan database yang sedang dipakai. [Referensi psql](https://www.postgresql.org/docs/18/app-psql.html)

### 2. Jalankan backend di terminal pertama

```powershell
Set-Location backend
go mod download
if (-not (Test-Path -LiteralPath .env)) {
  Copy-Item -LiteralPath .env.example -Destination .env
}
```

Buka `backend/.env`, lalu ganti `replace-me` pada `DATABASE_URL` dengan password PostgreSQL lokal. Kalau password berisi karakter khusus URL, tulis karakter itu dalam bentuk percent encoding. API, perintah migrasi, dan bootstrap membaca `.env` dari folder tempat perintah dijalankan. Variabel yang sudah disetel di environment proses selalu menang, termasuk yang nilainya kosong.

Ubah `APP_ORIGIN` menjadi `http://127.0.0.1:3000`. File contoh berisi `http://localhost:3000`, padahal panduan ini membuka Nuxt di `127.0.0.1`. Bagi browser keduanya origin yang berbeda, dan backend akan menolak login dengan 403 kalau nilainya tidak sama persis. Isi `SMTP_EMAIL` dan `SMTP_PASSWORD` jika ingin memakai reset password dan notifikasi email. Biarkan `TRUSTED_PROXY_CIDRS` kosong untuk setup lokal ini. [Contoh konfigurasi backend](backend/.env.example)

Langkah migrasi tergantung keadaan database. Untuk database kosong, jalankan `go run ./cmd/migrate up` lalu `go run ./cmd/migrate status`, dan versi 1 sampai 4 akan tercatat sebagai `applied`. Database yang sudah dikelola Goose cukup diperiksa dengan `status`, lalu jalankan `up` untuk versi yang belum diterapkan. Database lama yang masih memakai ledger Prisma perlu dicadangkan dulu bersama folder avatar, kemudian diuji dengan `go run ./cmd/migrate baseline` pada salinan terpisah sebelum database aslinya diadopsi. Setelah adopsi berhasil, jalankan `go run ./cmd/migrate up`. [Panduan migrasi backend](backend/README.md#migrasi-database)

Database baru belum punya pengguna. Buat satu akun `SUPER_ADMIN` dengan perintah di bawah. Password sementaranya minimal 8 karakter dan harus berisi huruf serta angka. Saat login pertama, admin diminta mengganti password dan melengkapi profil.

```powershell
$adminSecurePassword = Read-Host 'Password sementara admin EMS' -AsSecureString
$env:BOOTSTRAP_ADMIN_PASSWORD = [System.Net.NetworkCredential]::new('', $adminSecurePassword).Password
Remove-Variable adminSecurePassword
try {
  go run ./cmd/bootstrap -email 'admin@example.com' -name 'Admin EMS'
} finally {
  Remove-Item Env:BOOTSTRAP_ADMIN_PASSWORD
}
```

Kalau admin tidak perlu mengganti password dan mengisi onboarding, tambahkan `-ready`, dan pakai `-avatar` untuk memasang foto profil. [Penjelasan opsi bootstrap](backend/README.md#admin-pertama). Untuk mengisi database dengan karyawan, absensi, cuti, dan gaji contoh, jalankan [seeder](backend/README.md#data-contoh) setelah bootstrap.

Setelah migrasi dan bootstrap selesai, jalankan API dan biarkan terminal ini tetap terbuka.

```powershell
go run ./cmd/api
```

### 3. Jalankan Nuxt di terminal kedua

```powershell
Set-Location frontend
if (-not (Test-Path -LiteralPath .env)) {
  Copy-Item -LiteralPath .env.example -Destination .env
}
npm.cmd ci
npm.cmd run dev
```

`frontend/.env` sudah berisi `NUXT_BACKEND_URL=http://127.0.0.1:8080`. Alamat ini hanya dibaca Nitro dan tidak pernah dikirim ke browser. Di shell selain PowerShell, `npm` biasa juga bisa dipakai. [Panduan frontend](frontend/README.md)

Dengan kedua terminal berjalan, buka [http://127.0.0.1:3000](http://127.0.0.1:3000) lalu login. Tekan Ctrl+C di tiap terminal untuk berhenti.

### 4. Cek koneksi lokal

Jalankan dari terminal ketiga selagi kedua server hidup.

```powershell
Invoke-RestMethod http://127.0.0.1:8080/healthz
Invoke-RestMethod http://127.0.0.1:8080/readyz
(Invoke-WebRequest http://127.0.0.1:3000/login).StatusCode
```

Jika `/readyz` mengembalikan 503, PostgreSQL belum bisa dijangkau atau migrasi yang dibutuhkan belum diterapkan. Periksa `DATABASE_URL` di terminal pertama dan jalankan `go run ./cmd/migrate status`.

Jika muncul `502 BACKEND_UNAVAILABLE`, periksa `NUXT_BACKEND_URL` dan pastikan proses Go masih jalan. Restart Nuxt setelah mengubah environment.

Login yang gagal dengan 403 hampir selalu disebabkan origin browser yang berbeda dengan `APP_ORIGIN`. Bandingkan alamat di address bar dengan isi `backend/.env`, termasuk host dan port.

Login yang gagal dengan 500 setelah sekitar lima detik berarti backend tidak berhasil membuka koneksi baru ke PostgreSQL dalam batas waktunya. Di laptop, ini biasanya terjadi saat RAM hampir habis dan Windows sibuk memindahkan memori ke disk. Tutup aplikasi yang tidak dipakai, lalu cek lagi `/readyz`.

## Pengujian dan build produksi

Di `frontend/`, jalankan `npm.cmd test`, `npm.cmd run lint`, `npm.cmd run typecheck`, dan `npm.cmd run build`. Hasil build Nitro ada di `.output/`. Di `backend/`, jalankan `go test -count=1 ./...`, `go vet ./...`, dan `go build ./...`. Suite integrasi PostgreSQL baru ikut berjalan setelah database uji dan variabelnya disiapkan, lihat [panduan backend](backend/README.md#build-dan-tes).

Untuk mencoba build produksi di komputer sendiri, pakai environment yang sama dengan terminal pertama.

```powershell
$emsApi = Join-Path $env:TEMP 'ems-api.exe'
go build -o $emsApi ./cmd/api
if ($LASTEXITCODE -eq 0) { & $emsApi }
```

Di terminal kedua, jalankan `npm.cmd run build`, setel `NITRO_HOST=127.0.0.1`, `NITRO_PORT=3000`, dan `NUXT_BACKEND_URL` di environment proses, lalu jalankan `npm.cmd start`.

## Deployment dan rollback

Pasang TLS di ingress, buat koneksi privat dari Nuxt ke Go dan dari Go ke PostgreSQL, dan siapkan volume privat yang persisten untuk `AVATAR_DIR`. Samakan `APP_ORIGIN` dengan origin HTTPS yang dibuka pengguna, lalu setel `NUXT_BACKEND_URL` di proses Nitro. Migrasi dijalankan terpisah memakai role migrasi. Role aplikasi cukup diberi akses baca ke `goose_db_version` supaya `/readyz` bisa bekerja.

1. Sebelum deploy, simpan artefak rilis yang sedang berjalan, backup PostgreSQL dengan `pg_dump -Fc`, dan salin volume avatar. Coba restore ke database terpisah, lalu cocokkan data dan hash file avatar.
2. Hentikan sementara operasi tulis selama pergantian versi. Periksa status Goose, terapkan migrasi yang dibutuhkan, lalu cek `/readyz` di Go. Sebelum membuka trafik, coba login, buka slip lama, lihat avatar, dan unduh CSV lewat Nuxt. Kalau reset password dan notifikasi email dipakai, cek juga SMTP.
3. Kalau harus rollback, hentikan lagi operasi tulis dan kembalikan artefak aplikasi yang masih cocok dengan skema aktif. Database dan volume tetap sama. Ulangi pemeriksaan langkah 2 sebelum trafik dibuka.

## Yang belum didukung

THR dan bonus, karyawan harian, pajak untuk karyawan yang berhenti di tengah tahun, dan perlakuan PPh 21 DTP belum ditangani.
