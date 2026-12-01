# Riwayat migrasi sebelum Goose

Folder ini menyimpan enam migrasi SQL dan metadata PostgreSQL dari masa aplikasi masih memakai Prisma, sebelum backend dipindah ke Go. Berkas di sini tidak lagi dijalankan. Simpan sebagai catatan riwayat skema dan sebagai pembanding saat melakukan restore. Migrasi yang aktif dimulai dari `backend/migrations/00001_legacy_baseline.sql`, lalu versi Goose sesudahnya.

Database lama yang masih memakai ledger Prisma diadopsi dengan `go run ./cmd/migrate baseline`, kemudian `go run ./cmd/migrate up`. Sebelum mencatat apa pun, perintah baseline memeriksa riwayat migrasi Prisma dan sidik jari skema yang ada. [Panduan migrasi](../../README.md#migrasi-database)
