# Portfolio Platform API

REST API backend untuk website portfolio pribadi — mendukung halaman publik (read-only) dan panel admin (CRUD) untuk mengelola profile, CV, sertifikat, dan project.

## Tech Stack

`Go` · `Gin` · `GORM` · `MySQL` · `Redis` · `JWT` · `Swagger/OpenAPI` · `Docker`

## What This Project Demonstrates

- **Layered Architecture** — pemisahan Domain → Repository → Usecase → Delivery, sehingga business logic tidak bergantung langsung ke GORM (mudah di-unit-test dengan mock).
- **Go Workspace (multi-module)** — dua service terpisah (`api` dan `notification-worker`) berbagi kontrak data lewat module `shared`.
- **Async Processing dengan Redis** — contact form tidak diproses synchronous; `api` push pesan ke Redis queue, `notification-worker` konsumsi di background, sehingga response ke user tetap instan.
- **JWT Authentication** — endpoint admin terproteksi middleware, dengan password ter-hash (bcrypt).
- **Soft Delete & Relational Design** — GORM `DeletedAt` untuk data historis, relasi antar entity lewat foreign key yang tertata.
- **API Documentation** — Swagger UI live, auto-generate dari anotasi kode.

## Architecture

## Quick Start

```bash
# 1. Jalankan MySQL + Redis
docker compose up -d

# 2. Setup & jalankan API
cd api
cp .env.example .env   # isi JWT_SECRET & kredensial DB
go run ./cmd/api

# 3. Buat admin pertama
go run ./cmd/seed

# 4. Jalankan worker (terminal terpisah)
cd ../notification-worker
go run ./cmd/worker
```

## API Docs
http://localhost:8080/swagger/index.html

## Key Endpoints

| Method | Endpoint | Auth |
|--------|----------|------|
| POST | `/api/v1/auth/login` | - |
| GET | `/api/v1/public/projects` | - |
| POST | `/api/v1/public/contact` | - |
| POST | `/api/v1/admin/projects` | ✅ JWT |
| PUT/DELETE | `/api/v1/admin/projects/:id` | ✅ JWT |

## Roadmap

- [ ] CRUD Certificate & Profile
- [ ] File upload (CV, gambar)
- [ ] Unit testing
- [ ] Dockerize & deploy