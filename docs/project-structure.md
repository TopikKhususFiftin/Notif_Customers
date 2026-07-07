# Struktur Proyek notification_consumer

Proyek ini bertujuan membuat konsumer notifikasi via berbagai channel (email, SMS, FCM). Struktur folder dan file utama:

- `go.mod`, `vendor/` : konfigurasi modul Go dan dependensi vendored.
- `README.md` : dokumentasi umum tingkat akar.

- `cmd/` : _entrypoint_ aplikasi, ada 3 binari:
  - `cmd/email/main.go` : service notifikasi email.
  - `cmd/sms/main.go` : service notifikasi SMS.
  - `cmd/fcm/main.go` : service notifikasi push FCM.

- `config/`:
  - `config.go` : konfigurasi global seperti envvars, koneksi, dan pengaturan.

- `internal/` : bagian bisnis internal tidak diekspor.
  - `entity/entity.go` : model data notifikasi, field request/respons.
  - `repository/rabbitmq_repo.go` : repository RabbitMQ consumernya.
  - `usecase/message_usecase.go` : logika proses pesan notifikasi.

- `pkg/notification/` : provider notifikasi untuk masing-masing channel:
  - `email.go`, `sms.go`, `fcm.go`.
- `pkg/rabbitmq/connection.go` : koneksi dan helper RabbitMQ.

## Alur eksekusi singkat
1. `cmd/<channel>/main.go` mulai service.
2. Load `config` untuk koneksi.
3. `repository/rabbitmq_repo` subscribe ke queue.
4. `usecase/message_usecase` memproses payload dan memanggil `pkg/notification` sesuai channel.
5. Notifikasi dikirim lewat provider masing-masing.

## Catatan
- Lokasi `internal/` menunjukkan kode hanya internal dan tidak bisa diimport dari module lain.
- `pkg/` lebih mudah di-reuse jika diperlukan.
