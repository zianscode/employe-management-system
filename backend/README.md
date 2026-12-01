# Backend Employee Management System

Backend ditulis dengan Go 1.27.4, Gin, GORM, Goose, dan PostgreSQL. Logika bisnis ada di `internal/modules`, satu folder per fitur: identitas dan sesi, karyawan, organisasi, pengaturan, absensi, cuti, payroll, dashboard, laporan, audit, dan worker notifikasi. `internal/platform` berisi hal yang dipakai bersama, yaitu konfigurasi, routing HTTP, ekspor CSV, kalender kerja zona Jakarta, SMTP, koneksi PostgreSQL, dan migrasi. Daftar endpoint REST ada di `api/openapi.yaml`.

Semua perintah di bawah dijalankan dari folder `backend/`. Untuk membuat database dan akun lokal dari nol, ikuti [panduan di README utama](../README.md#jalankan-dari-awal-di-windows).

```powershell
if (-not (Test-Path -LiteralPath .env)) {
  Copy-Item -LiteralPath .env.example -Destination .env
}
go mod download
```

Isi `DATABASE_URL` di `.env` dengan kredensial PostgreSQL lokal. API, migrasi, dan bootstrap membaca `.env` dari folder tempat perintah dijalankan. Variabel yang sudah ada di environment proses selalu dipakai lebih dulu, termasuk yang nilainya kosong. Di produksi, berikan konfigurasi langsung ke proses dan tidak perlu file `.env`. File ini sudah diabaikan Git. Kalau filenya ada tapi rusak atau tidak bisa dibaca, perintah berhenti dan menampilkan pesan konfigurasi.

`APP_ORIGIN` harus sama persis dengan alamat yang dibuka di browser, termasuk host dan port. Backend menolak request yang mengubah data, termasuk login, dengan 403 jika header `Origin` tidak cocok. Hanya GET, HEAD, dan OPTIONS yang tidak diperiksa. File contoh berisi `http://localhost:3000`. Kalau Anda membuka Nuxt lewat `http://127.0.0.1:3000`, ubah nilainya.

```powershell
go run ./cmd/migrate up
go run ./cmd/migrate status
go run ./cmd/api
```

`GET /healthz` hanya memastikan proses HTTP hidup. `GET /readyz` mengembalikan 200 jika PostgreSQL merespons dan semua migrasi Goose yang dibutuhkan sudah diterapkan. Jika tidak, hasilnya 503 dengan kode `DATABASE_UNAVAILABLE` atau `SCHEMA_NOT_READY`. `GET /openapi.yaml` menyajikan kontrak yang ikut dikompilasi ke dalam binary.

Koneksi baru ke PostgreSQL dibatasi 5 detik, dan koneksi yang menganggur lebih dari 5 menit ditutup. Keduanya diatur di `internal/platform/postgres/postgres.go`. Jadi kalau login gagal dengan 500 setelah sekitar lima detik, cek dulu apakah PostgreSQL atau komputernya sedang lambat sebelum mencurigai kode.

## Migrasi database

Pilih satu pihak yang bertanggung jawab menjalankan migrasi untuk tiap database. Jalankan perintahnya dari `backend/` dengan `DATABASE_URL` yang ditulis jelas. Server API tidak pernah menjalankan migrasi saat start. Di produksi, gunakan role migrasi yang terpisah dari role aplikasi.

Database kosong cukup dibuat dengan `go run ./cmd/migrate up`. Goose membangun skema dari baseline enam migrasi Prisma lama, lalu menerapkan perubahan sesudahnya. Untuk database baru seperti ini, seluruh riwayatnya langsung dikelola Goose.

Database Prisma yang belum diadopsi perlu `go run ./cmd/migrate baseline` satu kali sebelum `up`. Backup dulu database dan folder avatarnya. Perintah baseline memeriksa enam migrasi Prisma yang sudah selesai dan sidik jari katalog PostgreSQL. Kalau semuanya cocok, versi `0` dan `1` dicatat ke tabel metadata Goose dalam satu transaksi. Latih langkah ini pada salinan database terlebih dulu. Untuk database yang sudah diadopsi, cukup jalankan `up` untuk menerapkan migrasi yang tertunda. Versi `3` menambahkan tabel `EMSNotificationOutbox`, dan versi `4` menambahkan indeks periode `Salary_period_idx`.

Status migrasi bisa dilihat dengan `go run ./cmd/migrate status`. Migrasi SQL di sini hanya berjalan maju. Untuk rollback, kembalikan artefak aplikasi versi sebelumnya yang skemanya masih cocok.

Enam migrasi SQL dari masa sebelum Goose disimpan di `migrations/legacy/` sebagai riwayat dan bahan restore. [Arsip SQL lama](migrations/legacy/README.md)

## Build dan tes

```powershell
go build ./...
go vet ./...
go test -count=1 ./...
```

Suite integrasi di bawah otomatis dilewati kalau variabel DSN untuk suite itu kosong. Untuk menjalankannya, buat tiga database sekali pakai dengan nama seperti pada tabel, memakai akun uji PostgreSQL. Arahkan `DATABASE_URL` ke tiap database secara bergantian dan jalankan `go run ./cmd/migrate up` sampai versi 4. Setelah itu setel variabelnya dan jalankan `go test -count=1 ./...`. Ketiga suite REST hanya mau berjalan di host `127.0.0.1` dan mengisi database dengan data uji buatan. Tes reset password memakai pengirim email uji.

| Variabel | Database | Yang diuji |
| --- | --- | --- |
| `EMS_PHASE2_TEST_DATABASE_URL` | `phase2_test` | Sesi, login, reset password, onboarding, otorisasi, dan data HR |
| `EMS_PHASE3_TEST_DATABASE_URL` | `phase3_test` | Absensi dan koreksi, cuti dan kuota, audit, dan outbox |
| `EMS_PAYROLL_TEST_DATABASE_URL` | `phase5_rest` | REST payroll, dashboard, laporan, CSV, slip lama, dan outbox |
| `EMS_GOOSE_TEST_DATABASE_URL` | Database uji yang sudah dimigrasikan, misalnya `phase5_rest` | Pemetaan 14 model lewat metadata skema |

Suite Go juga mencocokkan 43 kasus payroll dengan angka referensi dari kalkulator lama, termasuk nominal, metode PPh 21, serta snapshot tunjangan dan potongan. Worker email hanya aktif jika `SMTP_EMAIL` dan `SMTP_PASSWORD` diisi.

## Admin pertama

Setelah `go run ./cmd/migrate up` pada database baru, jalankan perintah ini dari `backend/`.

```powershell
$adminSecurePassword = Read-Host 'Password sementara' -AsSecureString
$env:BOOTSTRAP_ADMIN_PASSWORD = [System.Net.NetworkCredential]::new('', $adminSecurePassword).Password
Remove-Variable adminSecurePassword
try {
  go run ./cmd/bootstrap -email 'admin@example.com' -name 'Admin EMS'
} finally {
  Remove-Item Env:BOOTSTRAP_ADMIN_PASSWORD
}
```

Bootstrap hanya berjalan jika tabel pengguna dan karyawan masih kosong. Akun yang dibuat berperan `SUPER_ADMIN`. Secara bawaan, admin wajib mengganti password sementara dan melengkapi profil saat login pertama. Database yang sudah punya akun tetap memakai kredensial yang lama.

Tambahkan `-ready` kalau password yang Anda ketik memang password tetap. Admin lalu bisa langsung masuk ke dashboard tanpa ganti password dan tanpa onboarding. Opsi `-avatar` memasang foto profil dari file JPEG, PNG, GIF, atau WebP, dengan batas yang sama seperti unggahan di aplikasi: maksimal 4 MB, 4.096 piksel per sisi, dan 12 megapiksel. Foto disimpan ke `AVATAR_DIR`, jadi jalankan perintahnya dari `backend/` seperti API. Contohnya, ganti baris `go run` di dalam blok `try` di atas dengan baris ini.

```powershell
  go run ./cmd/bootstrap -email 'admin@example.com' -name 'Admin EMS' -avatar '../frontend/public/images/seed/admin-avatar.jpg' -ready
```

## Data contoh

Untuk mencoba aplikasi dengan data yang sudah terisi, jalankan seeder setelah admin pertama dibuat. Seeder hanya mau berjalan di database yang isinya baru admin dari bootstrap, jadi data yang sudah ada tidak akan tertimpa atau tergandakan.

```powershell
$seedSecurePassword = Read-Host 'Password untuk semua akun contoh' -AsSecureString
$env:SEED_PASSWORD = [System.Net.NetworkCredential]::new('', $seedSecurePassword).Password
Remove-Variable seedSecurePassword
try {
  go run ./cmd/seed
} finally {
  Remove-Item Env:SEED_PASSWORD
}
```

Seeder membuat perusahaan contoh, enam divisi, sebelas jabatan, hari libur bertanggal tetap, dan 16 karyawan dengan profil lengkap. Isinya juga absensi tiga bulan terakhir termasuk bulan berjalan, pengajuan cuti dan koreksi absensi dengan status yang berbeda, komponen gaji, serta slip gaji. Slip untuk bulan sebelumnya ditandai sudah dibayar, sedangkan slip bulan berjalan dibiarkan belum dibayar supaya tombol Tandai dibayar bisa dicoba.

Semua akun contoh memakai password yang Anda ketik dan email berakhiran `ems.test`. Seeder tidak memasukkan apa pun ke antrean email, jadi tidak ada email sungguhan yang terkirim. Daftar email beserta perannya tampil setelah seeder selesai. Satu karyawan berstatus Resign sehingga akunnya tidak bisa login, dan satu karyawan masa percobaannya sudah lewat tiga bulan sehingga tombol Aktifkan muncul di daftar karyawan. Admin dari bootstrap ikut mendapat slip Rp 0 karena gaji pokoknya belum diisi. Isi gaji pokoknya lewat Edit data jika perlu.

Gaji dihitung dengan logika yang sama seperti tombol Hitung gaji, dan semua langkah berjalan dalam satu transaksi. Kalau ada yang gagal, tidak ada data yang tersimpan. Tambahkan `-dry-run` untuk mencoba tanpa menyimpan apa pun, atau `-months` untuk mengatur jumlah bulan yang dibuat (1 sampai 6, bawaannya 3).

Panduan deployment, backup, dan rollback ada di [README utama](../README.md#deployment-dan-rollback).
