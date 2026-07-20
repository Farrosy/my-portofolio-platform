# Portfolio Platform API

REST API backend untuk website portfolio pribadi — mendukung halaman publik (read-only) dan panel admin (CRUD) untuk mengelola profile, CV, sertifikat, dan project.

## Tech Stack

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-008ECF?style=for-the-badge&logo=gin&logoColor=white)
![MySQL](https://img.shields.io/badge/MySQL-4479A1?style=for-the-badge&logo=mysql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![JWT](https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)
![Swagger](https://img.shields.io/badge/Swagger-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)

## What This Project Demonstrates

- **Layered Architecture** (Domain → Repository → Usecase → Delivery), testable tanpa depend langsung ke GORM
- **Go Workspace multi-module** — dua service (`api` & `notification-worker`) berbagi kontrak lewat `shared`
- **Async processing** — contact form diproses lewat Redis queue, bukan blocking request
- **JWT Auth** dengan password hashing (bcrypt)
- **Soft delete** & desain relasi antar entity
- **Auto-generated API docs** (Swagger)

## Quick Start

```bash
# 1. Start MySQL + Redis
docker compose up -d

# 2. Setup & run the API
cd api
cp .env.example .env   # fill in JWT_SECRET & DB credentials
go run ./cmd/api

# 3. Seed the first admin user
go run ./cmd/seed

# 4. Run the worker (in a separate terminal)
cd ../notification-worker
go run ./cmd/worker
```

## API Docs

```
http://localhost:8080/swagger/index.html
```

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
