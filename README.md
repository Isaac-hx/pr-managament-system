# 🚀 Production-Ready Go URL Shortener REST API

Boilerplate backend REST API berstandar produksi bertema **URL Shortener** yang dibangun menggunakan bahasa pemrograman **Go (Golang)**, menerapkan prinsip **Domain-Driven Design (DDD)** dan **Clean Architecture**.

---

## 📑 Daftar Isi

- [Arsitektur & Konsep Desain](#-arsitektur--konsep-desain)
  - [Pohon Struktur Direktori](#-pohon-struktur-direktori)
  - [Diagram Alur Request (Request Flow)](#-diagram-alur-request)
  - [Mengapa Chi Router?](#-mengapa-chi-router)
- [Fitur Utama](#-fitur-utama)
- [Konsep Penting Backend](#-konsep-penting-backend-bahan-belajar)
  - [1. Graceful Shutdown](#1-graceful-shutdown)
  - [2. Cache-Aside Pattern & Cache Penetration Mitigation](#2-cache-aside-pattern--mitigasi-cache-penetration)
  - [3. Sliding Window Rate Limiter (Redis)](#3-sliding-window-rate-limiter-redis)
  - [4. Centralized Error Handling](#4-centralized-error-handling)
  - [5. Unit Testing & Mocking](#5-unit-testing--mocking)
- [Panduan Menjalankan Aplikasi](#-panduan-menjalankan-aplikasi)
  - [A. Menggunakan Docker Compose (Direkomendasikan)](#a-menggunakan-docker-compose-direkomendasikan)
  - [B. Menjalankan Secara Lokal (Bare Metal)](#b-menjalankan-secara-lokal-bare-metal)
- [Panduan Pengujian API (cURL)](#-panduan-pengujian-api-curl)
- [Dokumentasi Swagger](#-dokumentasi-swagger)

---

## 🏛 Arsitektur & Konsep Desain

Proyek ini menerapkan **Hexagonal / Clean Architecture** dengan pembagian layer DDD (_Domain-Driven Design_):

1. **Layer Domain (`internal/domain`)**:
   - Inti bisnis aplikasi (_Core Business Logic_).
   - Berisi Entity (`URL`), Value Object, Repository Interface (`URLRepository`, `CacheRepository`), dan Sentinel Errors.
   - **Aturan Emas:** Layer ini **100% murni Go**, tanpa ketergantungan pada framework HTTP, library database (`pgx`), atau Redis.
2. **Layer Application (`internal/application`)**:
   - Use Cases / Application Services (`URLService`).
   - Mengorkestrasi aturan bisnis, memanggil repository port, menangani collision retries, dan cache warming.
3. **Layer Infrastructure (`internal/infrastructure`)**:
   - Implementasi teknis adapter: PostgreSQL via `pgxpool`, Redis client via `go-redis/v9`, Sliding Window Rate Limiter, `log/slog` structured logger, dan config loader.
4. **Layer Interface / Presentation (`internal/interfaces/http`)**:
   - HTTP Handlers, DTO (Data Transfer Objects), Middlewares (Request Logger, Recovery, Rate Limiter), dan Chi Router.

### 🌳 Pohon Struktur Direktori

```text
project-go/
├── cmd/
│   └── api/
│       └── main.go                  # Entry point: config loader, manual DI wiring, server & graceful shutdown
├── internal/
│   ├── domain/                      # DOMAIN LAYER (Pure Go, 0 external framework dependencies)
│   │   ├── errors.go                # Domain Sentinel Errors (ErrURLNotFound, ErrAliasAlreadyExists, dll)
│   │   ├── url.go                   # Core Entity & Invariants (validation, expiration check)
│   │   ├── url_test.go              # Unit test invariant domain
│   │   └── repository.go            # Repository & Cache Interfaces (Ports)
│   ├── application/                 # APPLICATION / USE CASE LAYER
│   │   ├── url_service.go           # Orchestrator: ShortenURL, GetOriginalURL, GetURLStats
│   │   └── url_service_test.go      # Unit test terisolasi menggunakan mock repository
│   ├── infrastructure/              # INFRASTRUCTURE LAYER (Technical Adapters)
│   │   ├── config/
│   │   │   └── config.go            # Environment variable loader
│   │   ├── logger/
│   │   │   └── logger.go            # JSON structured logger via log/slog
│   │   ├── postgres/
│   │   │   └── url_repository.go    # Implementasi PostgreSQL via pgxpool
│   │   └── redis/
│   │       ├── cache_repository.go  # Implementasi Cache-Aside & Cache Penetration defense
│   │       └── rate_limiter.go      # Algoritma Redis Sliding Window (ZSET)
│   └── interfaces/
│       └── http/                    # INTERFACE ADAPTER LAYER (Web / REST)
│           ├── dto/
│           │   └── url_dto.go       # Request/Response DTOs & Validation
│           ├── handler/
│           │   ├── url_handler.go   # HTTP handler endpoints & Swagger annotations
│           │   └── error_mapper.go  # Centralized Domain Error -> HTTP status mapping
│           ├── middleware/
│           │   ├── logger.go        # HTTP request logging via slog (latency, IP, status)
│           │   ├── recovery.go      # Panic recovery middleware
│           │   └── rate_limiter.go  # HTTP middleware penyemat header rate limit
│           └── router.go            # Chi router configuration & route registration
├── pkg/                             # REUSABLE PACKAGES (Dapat digunakan lintas service)
│   ├── base62/
│   │   ├── base62.go                # Base62 encoder & crypto-safe random generator
│   │   └── base62_test.go           # Unit test algoritma Base62
│   └── response/
│       └── json.go                  # Standard JSON API response envelope
├── migrations/                      # DATABASE MIGRATIONS
│   ├── 000001_create_urls_table.up.sql
│   └── 000001_create_urls_table.down.sql
├── docs/                            # SWAGGER / OPENAPI DOCUMENTATION
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── Dockerfile                       # Multi-stage production build (< 25MB)
├── docker-compose.yml               # Go App + PostgreSQL + Redis
├── .env.example                     # Environment template
└── README.md                        # Dokumentasi komprehensif
```

---

### 🔄 Diagram Alur Request

```text
[ Client Request ]
       │
       ▼
[ Chi Router & Middlewares ] (Recovery -> Logger -> Rate Limiter)
       │
       ▼
[ HTTP Handler ] (Decode & Validasi DTO)
       │
       ▼
[ Application Service ] (URLService: Collision Check / Orchestration)
       │
       ├───► [ Domain Entity ] (Enforce Invariants & Business Rules)
       │
       ├───► [ Cache Port (Redis) ] ── (Cache-Aside: Hit / Miss / Sentinel)
       │
       └───► [ Repository Port (PostgreSQL) ] ── (Query / Insert / Update Click)
```

---

### 💡 Mengapa Chi Router?

Dalam ekosistem Go, terdapat dua router yang sangat populer: **Gin** dan **Chi**. Pada arsitektur Clean Architecture / DDD ini, **Chi** dipilih dengan pertimbangan senior backend engineer:

1. **100% Standar Library (`net/http`)**: Chi tidak menggunakan konteks proprietary (`*gin.Context`). Handler Chi menggunakan signature standar Go: `func(w http.ResponseWriter, r *http.Request)`.
2. **Zero Vendor Lock-in**: Handler dan middleware Anda dapat dipindahkan ke router lain (seperti `net/http` bawaan Go 1.22+, Echo, atau Gorilla Mux) tanpa perlu merombak signature fungsi.
3. **Ringan & Mengurangi Alokasi Memori**: Chi murni dibangun di atas routing radix tree tanpa alokasi memori berlebih atau refleksi rumit saat runtime.

---

## ⚡ Fitur Utama

1. **Shorten URL (`POST /api/v1/shorten`)**:
   - Mendukung pemendekan URL panjang dengan Base62 generator (7 karakter acak, ~3,5 triliun kombinasi).
   - Mekanisme **Collision Retries** otomatis jika kode acak bertabrakan.
   - Mendukung **Custom Alias** unik dengan validasi regex (`^[a-zA-Z0-9_-]{3,30}$`).
   - Mendukung masa kedaluwarsa dinamis (**TTL**) menggunakan format durasi Go (contoh: `24h`, `720h`).
2. **Redirect URL (`GET /:code`)**:
   - Menggunakan HTTP `302 Found` (Temporary Redirect) agar pencatatan statistik klik tetap terekam pada setiap kunjungan.
   - Menggunakan pola **Cache-Aside (Lazy Loading)** di Redis.
   - Dilengkapi proteksi **Cache Penetration** (menyimpan sentinel `__NOT_FOUND__` di Redis dengan TTL pendek).
   - Menghitung penambahan jumlah klik secara asynchronous (_background worker_) agar tidak menambah latency redirect.
3. **URL Analytics (`GET /api/v1/urls/:code/stats`)**:
   - Memberikan informasi statistik performa tautan: total klik, URL tujuan, short link lengkap, status masa aktif, dan timestamp.
4. **Sliding Window Rate Limiter (Redis)**:
   - Dihitung per alamat IP client menggunakan Redis Sorted Sets (ZSET).
   - Menghindari lonjakan lalu lintas mendadak pada perbatasan menit yang kerap lolos pada algoritma Fixed Window.
   - Menyertakan header RFC: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, dan `Retry-After` (saat `429 Too Many Requests`).

---

## 🧠 Konsep Penting Backend (Bahan Belajar)

### 1. Graceful Shutdown

Ketika aplikasi menerima sinyal terminate (`SIGINT` / `SIGTERM`) dari sistem operasi atau orkestrator (seperti Docker / Kubernetes):

- Server tidak langsung dimatikan secara paksa (_hard kill_).
- Server berhenti menerima request baru dan memberikan waktu batas (_timeout deadline_, misalnya 10 detik) untuk menyelesaikan request HTTP yang sedang berjalan.
- Seluruh koneksi pool database PostgreSQL (`pgxpool.Close()`) dan Redis (`redisClient.Close()`) ditutup secara tertib, mencegah terjadinya kebocoran memori (_resource leak_) atau transaksi gantung (_dangling transaction_).

### 2. Cache-Aside Pattern & Mitigasi Cache Penetration

- **Cache-Aside:** Aplikasi pertama kali memeriksa keberadaan data di Redis. Jika ada (_cache hit_), data langsung dikembalikan. Jika tidak ada (_cache miss_), data diambil dari PostgreSQL, kemudian disimpan ke Redis dengan TTL tertentu sebelum dikembalikan ke client.
- **Cache Penetration:** Terjadi saat attacker sengaja meminta jutaan _short code_ acak yang tidak pernah ada di database. Karena tidak pernah ada di cache, semua request akan menghujani database PostgreSQL dan berpotensi menyebabkan database down (_DDoS/outage_).
- **Solusi Kami:** Jika kode tidak ditemukan di DB, simpan penanda kosong (`__NOT_FOUND__`) di Redis dengan TTL pendek (misal: 3 menit). Request berikutnya untuk kode bodong yang sama akan langsung tertahan di Redis (_cache penetration hit_) tanpa pernah menyentuh database PostgreSQL!

### 3. Sliding Window Rate Limiter (Redis)

Algoritma ini menggunakan Redis `ZSET` dengan operasi atomik (_Pipeline_):

1. `ZREMRANGEBYSCORE key -inf (now - window)`: Menghapus log request yang sudah kedaluwarsa.
2. `ZCARD key`: Menghitung total request yang tersisa di dalam rentang sliding window aktif.
3. Jika `count < limit`: `ZADD key now unique_id` lalu izinkan request.
4. Jika `count >= limit`: Tolak request dengan HTTP `429 Too Many Requests` dan hitung estimasi detik `Retry-After`.

### 4. Centralized Error Handling

Di Clean Architecture, layer Domain tidak boleh mengetahui HTTP Status Code. Oleh karena itu, kita mendefinisikan sentinel errors di domain (`ErrURLNotFound`, `ErrAliasAlreadyExists`, dll.), kemudian dibuat file mapper khusus `error_mapper.go` di layer interface HTTP yang memetakan error bisnis tersebut ke status code yang sesuai (`404`, `409`, `400`, `410`, `500`).

### 5. Unit Testing & Mocking

File `internal/application/url_service_test.go` mendemonstrasikan keunggulan nyata Dependency Inversion Principle (DIP). Karena `URLService` hanya bergantung pada interface `domain.URLRepository` dan `domain.CacheRepository`, kita dapat membuat objek _Mock_ untuk menguji seluruh skenario bisnis (termasuk collision, cache hit/miss, dan penetration) dalam hitungan milidetik tanpa perlu menyalakan Docker, PostgreSQL, atau Redis asli.

---

## 🚀 Panduan Menjalankan Aplikasi

### A. Menggunakan Docker Compose (Direkomendasikan)

Pastikan Docker Desktop sudah aktif di komputer Anda:

```bash
# 1. Jalankan seluruh container (Go App, PostgreSQL, Redis)
docker compose up -d --build

# 2. Periksa status container
docker compose ps

# 3. Pantau log aplikasi secara real-time
docker compose logs -f app
```

Layanan akan aktif di:

- **API URL:** `http://localhost:8080`
- **Swagger Documentation:** `http://localhost:8080/swagger/index.html`

Untuk menghentikan layanan:

```bash
docker compose down
```

---

### B. Menjalankan Secara Lokal (Bare Metal)

Jika Anda ingin menjalankan aplikasi langsung menggunakan Go di host mesin:

1. **Pastikan PostgreSQL dan Redis lokal aktif**, atau jalankan databasenya saja via docker:

   ```bash
   docker run -d --name local-postgres -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=url_shortener_db postgres:16-alpine
   docker run -d --name local-redis -p 6379:6379 redis:7-alpine
   ```

2. **Eksekusi file migrasi database ke PostgreSQL:**

   ```bash
   # Menggunakan psql
   psql -U postgres -h localhost -d url_shortener_db -f migrations/000001_create_urls_table.up.sql
   ```

3. **Salin template konfigurasi:**

   ```bash
   cp .env.example .env
   ```

4. **Jalankan unit tests:**

   ```bash
   go test -v ./...
   ```

5. **Jalankan aplikasi:**
   ```bash
   go run ./cmd/api
   ```

---

## 🧪 Panduan Pengujian API (cURL)

### 1. Health Check

```bash
curl -i -X GET http://localhost:8080/health
```

---

### 2. Shorten URL (Auto-generated Base62)

```bash
curl -i -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{
    "original_url": "https://github.com/golang/go",
    "expires_in": "24h"
  }'
```

_Respon (201 Created):_

```json
{
  "success": true,
  "message": "Short URL created successfully",
  "data": {
    "short_code": "k8X2aQ1",
    "original_url": "https://github.com/golang/go",
    "short_url": "http://localhost:8080/k8X2aQ1",
    "expires_at": "2026-11-24T14:00:00Z",
    "created_at": "2026-11-23T14:00:00Z"
  }
}
```

---

### 3. Shorten URL dengan Custom Alias

```bash
curl -i -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{
    "original_url": "https://go.dev/doc/",
    "custom_alias": "go-docs"
  }'
```

_Jika alias sudah digunakan (409 Conflict):_

```json
{
  "success": false,
  "message": "custom alias is already in use",
  "error": {
    "code": "ALIAS_ALREADY_EXISTS"
  }
}
```

---

### 4. Redirect URL (Cache-Aside Demonstration)

Lakukan pengujian redirect ke short code yang telah dibuat:

```bash
curl -i -X GET http://localhost:8080/go-docs
```

_Respon (302 Found):_

```text
HTTP/1.1 302 Found
Location: https://go.dev/doc/
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 59
Date: Mon, 23 Nov 2026 14:00:00 GMT
```

> **Cara Membuktikan Cache Hit / Miss:**
>
> - Request **pertama**: Cek log aplikasi. Anda akan melihat log `cache miss for short code` diikuti query DB dan penulisan cache ke Redis.
> - Request **kedua**: Log aplikasi akan mencatat `cache hit for short code` dan redirect dilayani dalam < 1 milidetik langsung dari memori Redis tanpa menyentuh PostgreSQL!

---

### 5. URL Statistics & Analytics

```bash
curl -i -X GET http://localhost:8080/api/v1/urls/go-docs/stats
```

_Respon (200 OK):_

```json
{
  "success": true,
  "message": "URL stats retrieved successfully",
  "data": {
    "short_code": "go-docs",
    "original_url": "https://go.dev/doc/",
    "short_url": "http://localhost:8080/go-docs",
    "click_count": 1,
    "is_expired": false,
    "created_at": "2026-11-23T14:00:00Z",
    "updated_at": "2026-11-23T14:01:00Z"
  }
}
```

---

### 6. Pengujian Cache Penetration Mitigation

Cobalah meminta short code yang tidak ada secara berulang-ulang:

```bash
curl -i -X GET http://localhost:8080/kode-yang-tidak-ada
```

- Request pertama: Mengembalikan `404 Not Found`, lalu menyimpan sentinel `__NOT_FOUND__` di Redis.
- Request kedua: Log aplikasi akan mencatat `cache penetration hit: code marked as not found in redis`. Permintaan langsung diblokir di Redis tanpa membebani PostgreSQL.

---

### 7. Pengujian Rate Limiting (Redis Sliding Window)

Jalankan loop request cepat untuk memicu kuota (default limit: 60 request/menit):

```bash
# Di Bash / Linux / macOS
for i in {1..70}; do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/health; done

# Di Windows PowerShell
1..70 | ForEach-Object { (Invoke-WebRequest -Uri "http://localhost:8080/api/v1/urls/go-docs/stats" -UseBasicParsing).StatusCode }
```

Setelah request ke-61, server akan mengembalikan status `429 Too Many Requests`:

```text
HTTP/1.1 429 Too Many Requests
Content-Type: application/json
Retry-After: 48
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 0

{
  "success": false,
  "message": "Too many requests. Please retry after 48 seconds.",
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "details": {
      "retry_after_seconds": 48
    }
  }
}
```

---

## 📖 Dokumentasi Swagger

Dokumentasi OpenAPI / Swagger UI interaktif tersedia langsung saat aplikasi berjalan:

- Buka di browser: **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**
- Anda dapat menguji langsung (_Try it out_) semua endpoint, melihat skema DTO request/response, dan mengamati format JSON error yang dikembalikan.
