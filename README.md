# Order & Stock Management App

Aplikasi order management sederhana secara end-to-end: REST API **Go + PostgreSQL**
dengan stock handling yang transactional dan aman terhadap concurrency, serta web UI
**Vue 3 + TypeScript** untuk membuat order, melihat order history, membatalkan order, dan
mengelola produk.

![Catalog dan pembuatan order](docs/screenshots/catalog.png)

| Order history | Order detail |
|---|---|
| ![Order history](docs/screenshots/orders.png) | ![Order detail](docs/screenshots/order-detail.png) |

## Daftar isi

- [Tech stack](#tech-stack)
- [Quick start (Docker)](#quick-start-docker)
- [Menjalankan test](#menjalankan-test)
- [API](#api)
- [Bagaimana stock tetap akurat](#bagaimana-stock-tetap-akurat)
- [Frontend](#frontend)
- [Struktur project](#struktur-project)
- [Design decision & trade-off](#design-decision--trade-off)

## Tech stack

| Layer | Pilihan |
|---|---|
| Backend | Go 1.24, Gin, pgx/v5 (raw SQL, tanpa ORM), golang-migrate (migration di-embed ke dalam binary) |
| Database | PostgreSQL 18 |
| Frontend | Vue 3, TypeScript (strict), Vite, Pinia, Vue Router, Tailwind CSS v4 |
| Infra | Docker Compose (db → backend → frontend, masing-masing menunggu healthcheck), nginx |
| Test | Unit test + HTTP test Go, integration test dengan PostgreSQL sungguhan, Postman/Newman collection |

## Quick start (Docker)

Kebutuhan: Docker dengan Compose v2.

```bash
docker compose up -d --build --wait
```

| Service | URL |
|---|---|
| Web app | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| PostgreSQL | `localhost:5433` (user `postgres`, password `postgres`, db `order_stock`) |

Backend otomatis menjalankan migration dan **seed data** saat startup, jadi aplikasi
langsung siap dipakai: 3 user dan 5 produk. Salah satu produk, *USB-C Cable*, sengaja
hanya punya stock 2 supaya kasus insufficient stock mudah dicoba.

```bash
docker compose down        # stop
docker compose down -v     # stop dan hapus database (seed ulang saat start berikutnya)
```

> PostgreSQL memakai port 5433 supaya tidak bentrok dengan PostgreSQL lokal di port 5432.

## Menjalankan test

### Backend

Unit test dan HTTP test tidak butuh apa-apa lagi. Integration test (aturan stock dan
concurrency) berjalan di PostgreSQL sementara dengan storage in-memory di port 5434:

```bash
docker compose -f docker-compose.test.yml up -d --wait

cd backend
# bash
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5434/order_stock_test?sslmode=disable" go test ./...
# PowerShell
$env:TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5434/order_stock_test?sslmode=disable"; go test ./...

docker compose -f docker-compose.test.yml down
```

Tanpa `TEST_DATABASE_URL`, integration test akan di-skip dan test lainnya tetap berjalan.

| Test | Yang dibuktikan |
|---|---|
| `TestCreateOrder_DeductsStock` | Stock 10, order 3 → 7 |
| `TestCreateOrder_InsufficientStock_DeductsNothing` | Stock 2, order 5 → gagal, stock tetap 2 |
| `TestCreateOrder_MultiItem_IsAllOrNothing` | Satu item kurang membuat seluruh order gagal; tidak ada item yang terpotong |
| `TestCancelOrder_RestoresStock` | 7 → cancel order berisi 3 → 10 |
| `TestCancelOrder_IsIdempotent` | Cancel kedua ditolak; stock tidak dikembalikan dua kali |
| `TestConcurrentOrders_NeverOversell` | 20 pembeli paralel untuk 10 unit → tepat 10 yang berhasil, stock 0 |
| `TestConcurrentCancels_RestoreStockOnce` | 10 cancel paralel untuk satu order → tepat 1 yang berhasil |
| `TestConcurrentOrders_OppositeItemOrder_NoDeadlock` | Order dengan urutan produk terbalik tidak pernah deadlock |
| `TestConcurrentMixedWorkload_StockStaysConsistent` | Order, cancel, dan restock bersamaan tetap menjaga `stock = awal + restock − yang masih dipesan` |
| `TestOrderItems_SnapshotPrice` | Perubahan harga produk tidak mengubah order lama |
| `router_test.go` | Validation error, mapping error code → HTTP status, internal error tidak bocor, CORS |

### API collection

[docs/order-stock-api.postman_collection.json](docs/order-stock-api.postman_collection.json)
berisi semua endpoint, termasuk kasus error, lengkap dengan contoh response dan test di
setiap request. Bisa di-import ke Postman, atau dijalankan lewat command line di
database yang masih fresh:

```bash
docker compose down -v && docker compose up -d --wait
npx newman run docs/order-stock-api.postman_collection.json
```

## API

Base URL: `http://localhost:8080/api/v1`

| Method | Path | Keterangan |
|---|---|---|
| `GET` | `/health` | Liveness + ping database |
| `GET` | `/users` | Daftar user (untuk dropdown customer) |
| `GET` | `/products` | Daftar produk |
| `GET` | `/products/:id` | Detail produk |
| `POST` | `/products` | Buat produk `{ sku, name, price, stock }` |
| `PATCH` | `/products/:id` | Update `{ name, price, stock }` (hanya field yang dikirim yang berubah) |
| `POST` | `/products/:id/restock` | Tambah stock secara atomic `{ quantity }` |
| `GET` | `/orders` | Daftar order, terbaru di atas. Query: `user_id`, `status`, `limit` (≤100, default 50), `offset` |
| `GET` | `/orders/:id` | Detail order beserta item-nya |
| `POST` | `/orders` | Buat order `{ user_id, items: [{ product_id, quantity }] }` |
| `POST` | `/orders/:id/cancel` | Cancel order dan kembalikan stock-nya |

Harga berupa bilangan bulat dalam Rupiah (IDR).

**Format response**: success berbentuk `{ "data": ... }`; error berbentuk

```json
{
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "message": "Insufficient stock for USB-C Cable",
    "details": [{ "product_id": 5, "product_name": "USB-C Cable", "requested": 5, "available": 2 }]
  }
}
```

| Status | Code |
|---|---|
| 400 | `VALIDATION_ERROR` (dengan `details` per field bila ada) |
| 404 | `USER_NOT_FOUND`, `PRODUCT_NOT_FOUND`, `ORDER_NOT_FOUND`, `ROUTE_NOT_FOUND` |
| 409 | `INSUFFICIENT_STOCK`, `ORDER_ALREADY_CANCELLED`, `SKU_ALREADY_EXISTS` |
| 500 | `INTERNAL_ERROR` (detail hanya di-log, tidak pernah dikirim ke client) |

Endpoint create dan cancel mengembalikan `{ "order": ..., "products": [...] }`. `products`
berisi stock terbaru dari setiap produk yang terdampak, jadi client bisa langsung meng-update
tampilan tanpa request tambahan.

### Contoh cURL

```bash
API=http://localhost:8080/api/v1

curl $API/products

# Buat order: stock Keyboard 10 -> 7
curl -X POST $API/orders -H 'Content-Type: application/json' \
  -d '{"user_id":1,"items":[{"product_id":1,"quantity":3}]}'

# Insufficient stock: USB-C Cable hanya 2 -> 409, tidak ada stock yang terpotong
curl -X POST $API/orders -H 'Content-Type: application/json' \
  -d '{"user_id":2,"items":[{"product_id":5,"quantity":5}]}'

# Cancel: stock 7 -> 10. Kalau dijalankan lagi akan mengembalikan 409 ORDER_ALREADY_CANCELLED.
curl -X POST $API/orders/1/cancel

curl -X POST $API/products -H 'Content-Type: application/json' \
  -d '{"sku":"WC-001","name":"HD Webcam","price":400000,"stock":15}'

curl -X POST $API/products/6/restock -H 'Content-Type: application/json' -d '{"quantity":5}'

curl "$API/orders?user_id=1&status=CANCELLED"
```

## Bagaimana stock tetap akurat

Semua perubahan stock terjadi di dalam transaction PostgreSQL. Setiap transaction
berhasil sepenuhnya atau tidak mengubah apa pun.

**Membuat order**
([order_service.go](backend/internal/service/order_service.go)):

1. Baris produk yang duplikat digabung, lalu diurutkan berdasarkan product id.
2. `SELECT … FROM products WHERE id = ANY($1) ORDER BY id FOR UPDATE` melakukan row lock
   pada setiap produk di order tersebut. Order yang berjalan bersamaan untuk produk yang
   sama akan saling menunggu, sehingga masing-masing melihat sisa stock yang ditinggalkan
   order sebelumnya. Dua order tidak mungkin sama-sama membaca "sisa 1".
3. Setiap baris dicek terhadap stock yang sudah di-lock. Kalau **ada satu saja** yang
   kurang, transaction di-rollback dan response 409 mencantumkan **semua** kekurangan.
   Tidak ada stock yang terpotong.
4. Stock dipotong, lalu order dan item-nya disimpan. Harga diambil dari row produk yang
   sudah di-lock (bukan dari client) dan disimpan di setiap item sebagai snapshot.

Lock selalu diambil berurutan dari product id terkecil. Karena itu, dua order yang berisi
produk yang sama dengan urutan terbalik tidak bisa deadlock.

**Cancel order** (idempotent):

```sql
UPDATE orders SET status = 'CANCELLED', cancelled_at = now()
WHERE id = $1 AND status = 'COMPLETED'
```

Perubahan status dan pengembalian stock berjalan dalam transaction yang sama. Kalau dua
request cancel berjalan bersamaan (race), request kedua akan tertahan oleh row lock. Setelah
itu ia mengecek ulang kondisi `WHERE` terhadap row yang sudah di-commit, tidak menemukan
apa pun, dan mendapat `ORDER_ALREADY_CANCELLED`. Jadi stock hanya bisa dikembalikan satu kali.

**Restock** memakai `UPDATE products SET stock = stock + $n`. Perhitungannya terjadi di SQL,
sehingga restock tidak akan menimpa pemotongan stock dari order yang terjadi di saat yang sama.

**Pertahanan terakhir:** `CHECK (stock >= 0)` di schema, dan statement pemotongan stock juga
punya guard `WHERE stock >= qty`. Bahkan jika ada bug di logic, stock negatif tidak akan
pernah tersimpan.

## Frontend

- **Satu source of truth untuk stock.** Pinia store `products` menyimpan semua produk.
  Response dari order dan cancel berisi produk yang sudah ter-update dan langsung di-merge
  ke store. Setelah itu ada silent refresh di background untuk mengambil perubahan dari
  user lain. Tidak pernah perlu reload halaman.
- **Loading dan disabled state.** Setiap tombol aksi menampilkan spinner dan di-disable
  selama request-nya berjalan. Submit order dan cancel per order juga dijaga di store,
  sehingga klik berulang tetap hanya mengirim satu request. Cancel dilacak per order,
  jadi hanya baris order tersebut yang terkunci.
- **Error yang jelas dan bisa ditindaklanjuti.** API client mengubah setiap kegagalan menjadi
  `ApiError` yang membawa error `code` dari backend:
  - Kekurangan `INSUFFICIENT_STOCK` ditampilkan di baris cart yang bersangkutan ("Requested 2, only 1 available").
  - Validation error ditampilkan di bawah field form.
  - `ORDER_ALREADY_CANCELLED` membuat order di-sync ulang dan menjelaskan apa yang terjadi.
  - Kalau API tidak bisa dihubungi, muncul pesan "Cannot reach the server".
- **Pengecekan lokal untuk kenyamanan.** Baris cart yang melebihi stock saat ini diberi
  tanda dan tombol perbaikan satu klik, tetapi keputusan akhir tetap di backend.
- **Setiap list menangani semua state:** skeleton saat pertama kali load, error dengan
  tombol retry, dan empty state. Cancel order selalu meminta konfirmasi terlebih dahulu.

UI sudah dicek secara end-to-end di headless Chrome dengan koneksi yang diperlambat.
Pengecekannya meliputi loading state, proteksi double-click, update stock tanpa reload,
error dari backend, dan pemulihan setelah network gagal.

## Struktur project

```
.
├── backend/
│   ├── cmd/api/              # entry point: config, DB, migration, HTTP server, graceful shutdown
│   ├── internal/
│   │   ├── config/           # konfigurasi dari environment
│   │   ├── database/         # connection pool, helper WithTx, migration runner
│   │   ├── domain/           # entity dan typed business error (tanpa dependency HTTP/DB)
│   │   ├── repository/       # semua SQL; bisa jalan di pool maupun di dalam transaction
│   │   ├── service/          # business rule dan batas transaction
│   │   └── http/             # router, handler, middleware, response envelope
│   ├── migrations/           # SQL schema + seed (di-embed ke binary)
│   └── tests/integration/    # test terhadap PostgreSQL sungguhan
├── frontend/
│   └── src/
│       ├── api/              # typed fetch client + modul per endpoint
│       ├── stores/           # Pinia: products, cart, orders, users, toast
│       ├── views/            # CatalogView, OrdersView
│       ├── components/       # table, cart, modal, badge, toast
│       ├── types/            # type untuk API
│       └── utils/            # format Rupiah dan tanggal
├── docs/                     # Postman collection, screenshot
├── docker-compose.yml        # db + backend + frontend
└── docker-compose.test.yml   # database sementara untuk integration test
```

Dependency antar layer backend hanya satu arah: **handler → service → repository**.
Handler tidak tahu apa pun soal SQL, dan repository tidak berisi business rule. Handler
bergantung pada interface kecil, sehingga HTTP test bisa berjalan tanpa database.

## Design decision & trade-off

- **Pessimistic row lock, bukan optimistic versioning.** Untuk transaction singkat pada
  beberapa row, `SELECT … FOR UPDATE` sederhana, benar, dan menghasilkan pesan error yang
  jelas. Kalau satu produk diserbu request dalam jumlah sangat besar, request akan antre di
  lock. Jika itu menjadi masalah, langkah berikutnya adalah satu conditional
  `UPDATE … WHERE stock >= qty` per baris (sudah dipakai sebagai guard) atau reservation table.
- **"Cancel dua kali" mengembalikan 409, bukan 200.** Stock tetap tidak akan dikembalikan
  dua kali di kedua pilihan. Error yang eksplisit memberi tahu client bahwa order sudah
  di-cancel sebelumnya, dan UI memakai informasi ini untuk sync ulang.
- **Status order** hanya dua sesuai brief: `COMPLETED` dan `CANCELLED`. Toko sungguhan akan
  menambah status seperti pending, paid, dan shipped.
- **Uang** disimpan sebagai `BIGINT` dalam Rupiah untuk menghindari pembulatan floating-point.
- **`PATCH /products/:id` dengan `stock` menetapkan nilai absolut.** Endpoint ini ditujukan
  untuk koreksi manual dan sifatnya atomic, tetapi pada dasarnya menimpa perubahan yang
  terjadi bersamaan. Karena itu UI memakai `/restock`, yang menambah stock dengan aman.
- **SKU tidak bisa diubah** setelah produk dibuat, karena berfungsi sebagai identifier produk.

**Yang tidak termasuk (di luar scope brief):**
- Authentication: user dipilih dari dropdown, sesuai yang diizinkan brief.
- Header `Idempotency-Key` untuk pembuatan order. Double submit sudah dicegah di UI, tetapi
  client yang melakukan retry setelah network timeout masih bisa membuat order duplikat.
  Ini yang pertama akan saya tambahkan untuk production.
- Kontrol pagination di UI (API sudah mendukung `limit` dan `offset`).
- Menghapus produk.
- Browser test otomatis di CI (UI diverifikasi dengan skrip headless Chrome).
