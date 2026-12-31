# Booking Lapangan API

REST API sederhana untuk memesan lapangan, dibuat dengan Go dan PostgreSQL.

**Aturan:** satu lapangan pada tanggal dan jam yang sama hanya boleh dipesan satu kali.

## Yang dibutuhkan

- Go (versi sesuai `go.mod`)
- Docker Desktop
- Postman atau curl

## Cara menjalankan

1. Clone repositori ini, lalu masuk ke folder proyek.

2. Nyalakan database. Tabel dan dua data lapangan dibuat otomatis dari `schema.sql`.

   ```bash
   docker compose up -d
   ```

3. Tunggu sekitar 10 detik, lalu jalankan server.

   ```bash
   go run .
   ```

4. Server berjalan di `http://localhost:8080`.

Database memakai port `5433` di komputer lokal. Username dan password di `docker-compose.yml` hanya untuk latihan.

## Endpoint

| Metode | Alamat | Kegunaan |
|---|---|---|
| GET | `/courts` | Melihat daftar lapangan |
| POST | `/bookings` | Membuat pesanan |
| GET | `/bookings/{id}` | Melihat detail pesanan |

Contoh body `POST /bookings`:

```json
{
  "court_id": 1,
  "customer_name": "Fidel",
  "booking_date": "2027-01-01",
  "start_hour": 9
}
```

`booking_date` berformat `YYYY-MM-DD`. `start_hour` adalah jam mulai (8 sampai 22), satu pesanan berdurasi satu jam.

## Kode status

| Kode | Arti |
|---|---|
| 200 | Data berhasil ditampilkan |
| 201 | Pesanan berhasil dibuat |
| 400 | Isian tidak valid |
| 404 | Lapangan atau pesanan tidak ditemukan |
| 409 | Jadwal sudah dipesan |
| 500 | Kesalahan di server |

## Struktur kode

- `main.go`: menyambungkan database dan menyalakan server
- `handler/`: menerima permintaan dan mengirim respons
- `service/`: memeriksa isian
- `repository/`: akses database

## Permintaan yang datang bersamaan

Tabel `bookings` memiliki `UNIQUE (court_id, booking_date, start_hour)`. Jika dua permintaan untuk jadwal yang sama datang bersamaan, PostgreSQL hanya menerima satu. Permintaan lainnya ditolak dan API membalas `409 Conflict`.

## Melihat isi database

```bash
docker compose exec db psql -U app -d booking -c "SELECT * FROM bookings;"
```

