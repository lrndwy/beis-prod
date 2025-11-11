# Backend Go Chi Framework

Sebuah framework backend REST API yang dibangun dengan Go Chi router, PostgreSQL, dan JWT authentication. Framework ini dirancang untuk menyediakan foundation yang solid untuk membangun aplikasi backend modern dengan fitur-fitur enterprise-grade

## 🚀 Fitur Utama

### 🔐 **Autentikasi & Keamanan**
- **JWT Authentication** dengan access token (15 menit) dan refresh token (7 hari)
- **Role-based access control** (RBAC) dengan middleware
- **Password hashing** menggunakan bcrypt
- **Account lockout protection** setelah percobaan login gagal
- **Security headers** lengkap (XSS, CSRF, CSP, dll.)
- **Input validation & sanitization**
- **Content-Type validation**
- **Rate limiting** (100 req/menit per IP)

### 🛠️ **CLI Management Tools**
- **Interactive Admin Creation** (mirip Django's `createsuperuser`)
- **Database Seeding System** yang fleksibel dan extensible
- **Force seeding** untuk development dan testing
- **Seeder management** dengan conditional execution

### 📊 **Database & ORM**
- **PostgreSQL** sebagai database utama
- **GORM** untuk ORM dengan auto-migration
- **Database triggers** untuk auto-update timestamps
- **Connection pooling** dan health checks
- **Soft deletes** support
- **Comprehensive indexes** untuk performa optimal

### 🏗️ **Arsitektur & Development**
- **Clean Architecture** dengan separation of concerns
- **Repository Pattern** untuk data access layer
- **Service Layer** untuk business logic
- **Dependency Injection** pattern
- **Middleware-based** request processing
- **Health check endpoints**
- **CORS** konfigurasi lengkap

### 📦 **DevOps & Deployment**
- **Docker & Docker Compose** ready
- **Multi-stage Docker build** untuk optimasi size
- **Non-root container** untuk security
- **Health checks** built-in
- **Environment-based configuration**
- **Production-ready** dengan nginx, redis, pgAdmin

### 🔧 **Developer Experience**
- **Comprehensive validation** dengan custom validators
- **Standardized API responses** format
- **Error handling** yang konsisten
- **Logging** dengan structured format
- **Development scripts** dan helper tools
- **Postman collection** untuk API testing

## ⚡ Quick Start

### Prerequisites
- **Go 1.21+**
- **PostgreSQL 15+**
- **Docker & Docker Compose** (untuk setup Docker)

## 🐳 Instalasi dengan Docker (Recommended)

### 1. Clone Repository
```bash
git clone <repository-url>
cd Backend-Go-Chi
```

### 2. Setup Environment
```bash
# Copy environment template
cp .env.example .env

# Edit konfigurasi database dan JWT secret
nano .env
```

### 3. Build dan Jalankan dengan Docker Compose
```bash
# Build dan start semua services
docker-compose up -d

# Lihat logs
docker-compose logs -f app

# Stop services
docker-compose down
```

**Services yang tersedia:**
- **Backend API**: `http://localhost:8080`
- **PostgreSQL**: `localhost:5432`
- **pgAdmin**: `http://localhost:5050` (admin@example.com / admin)
- **Redis**: `localhost:6379` (optional)
- **Nginx**: `http://localhost` (optional)

### 4. Setup Data Awal
```bash
# Jalankan database migration dan seeding
docker-compose exec app ./main seed

# Atau buat admin user secara interaktif
docker-compose exec app ./main create-admin
```

## 🔧 Instalasi Manual (Development)

### 1. Setup Database
```bash
# Install PostgreSQL
# Ubuntu/Debian:
sudo apt install postgresql postgresql-contrib

# macOS:
brew install postgresql

# Start PostgreSQL service
sudo systemctl start postgresql  # Linux
brew services start postgresql   # macOS

# Create database
sudo -u postgres createdb your_app_db
```

### 2. Clone dan Setup Project
```bash
# Clone repository
git clone <repository-url>
cd Backend-Go-Chi

# Install dependencies
go mod tidy

# Setup environment variables
cp .env.example .env
```

### 3. Konfigurasi Environment (.env)
```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=your_app_db
DB_SSLMODE=disable

# JWT Configuration (CHANGE IN PRODUCTION!)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production-make-it-at-least-32-characters-long

# Server Configuration
PORT=8080
ENVIRONMENT=development

# CORS Configuration
CORS_ORIGINS=http://localhost:3000,http://localhost:8080

# Optional Redis (for caching)
# REDIS_URL=redis://localhost:6379
```

### 4. Database Setup
```bash
# Jalankan migrations (otomatis saat startup)
go run cmd/server/main.go

# Atau setup data awal
go run cmd/server/main.go seed

# Buat admin user
go run cmd/server/main.go create-admin
```

### 5. Jalankan Application
```bash
# Development mode
go run cmd/server/main.go

# Atau build dan jalankan
go build -o app cmd/server/main.go
./app
```

## 🏗️ Struktur Project

```
Backend-Go-Chi/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── cli/
│   │   └── admin.go            # CLI commands (create-admin)
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── handlers/
│   │   └── handlers.go         # HTTP handlers/controllers
│   ├── middleware/
│   │   ├── auth/               # JWT & authentication middleware
│   │   └── security/           # Security headers & validation
│   ├── models/
│   │   └── models.go           # Database models (GORM)
│   ├── repository/
│   │   └── repository.go       # Data access layer
│   ├── seeds/
│   │   ├── manager.go          # Seeding system manager
│   │   ├── user_seeder.go      # User data seeder

│   ├── services/
│   │   └── services.go         # Business logic layer
│   └── utils/
│       └── validator.go        # Custom validators & utilities
├── migrations/
│   └── migrate.sql             # Database schema & initial data
├── docs/
│   ├── CREATE_ADMIN_GUIDE.md   # Admin creation guide
│   ├── SEEDING_GUIDE.md        # Database seeding guide
│   └── postman/                # Postman collection & environment
├── scripts/
│   └── seed.sh                 # Seeding helper script
├── static/                     # Static files (optional)
├── docker-compose.yml          # Multi-service Docker setup
├── Dockerfile                  # Application container
└── .env.example               # Environment template
```

## 📋 Ikhtisar API

- **Base URL**: `http://{host}:{port}` (default `:8080`)
- **Base path**: `/api/v1`
- **Format**: `application/json`
- **Rate limit**: 100 request/menit per IP
- **CORS**: Dikonfigurasi via `CORS_ORIGINS` environment

### Format Respons Baku
```json
{
  "success": true,
  "message": "...",
  "data": {},
  "error": null
}
```

### Autentikasi
- Skema: Bearer JWT pada header `Authorization: Bearer {access_token}`.
- Mendapatkan token: melalui `POST /api/v1/auth/login` atau `POST /api/v1/auth/register`.
- Refresh token: `POST /api/v1/auth/refresh` (kirim `refresh_token`).
- Logout: `POST /api/v1/auth/logout` (membatalkan `refresh_token`).
- Masa berlaku: `access_token` 15 menit, `refresh_token` 7 hari.

### Peran & Akses
- Endpoint bertanda "Protected" memerlukan JWT valid.
- Endpoint bertanda "Admin" memerlukan peran `admin` (middleware `RequireRole("admin")`).

### Header Keamanan & Validasi
- Wajib `Content-Type: application/json` untuk `POST/PUT/PATCH` (kecuali `multipart/form-data`).
- Security headers aktif: X-Frame-Options, X-Content-Type-Options, X-XSS-Protection, CSP, Referrer-Policy, Permissions-Policy.

## 🔧 CLI Management Tools

Framework ini menyediakan berbagai CLI tools untuk memudahkan development dan deployment, mirip dengan Django management commands.

### 🔐 Create Admin User

Mirip dengan Django's `createsuperuser`, command ini memungkinkan Anda membuat admin user secara interaktif:

```bash
# Method 1: Direct command
go run cmd/server/main.go create-admin

# Method 2: Docker environment
docker-compose exec app ./main create-admin

# Method 3: Using built binary
./app create-admin
```

**Interactive Prompts:**
- ✅ **Email validation** - Format email yang valid
- ✅ **Username validation** - 3-50 karakter, alphanumeric + underscore
- ✅ **Password strength** - Minimal 8 karakter dengan kompleksitas
- ✅ **Hidden input** - Password tidak terlihat saat diketik
- ✅ **Confirmation** - Memastikan password benar
- ✅ **Duplicate checking** - Mengecek email/username yang sudah ada

**Password Requirements:**
- Minimal 8 karakter, maksimal 128 karakter
- Minimal 1 huruf besar (A-Z)
- Minimal 1 huruf kecil (a-z)
- Minimal 1 angka (0-9)
- Minimal 1 karakter khusus (!@#$%^&*()_+-=[]{}|;':"\\,.<>/?~)

📖 **Detail lengkap:** [CREATE_ADMIN_GUIDE.md](docs/CREATE_ADMIN_GUIDE.md)

### 🌱 Database Seeding System

Sistem seeding yang fleksibel dan extensible untuk mengisi database dengan data awal:

```bash
# Lihat semua commands available
go run cmd/server/main.go seed list

# Jalankan semua seeders
go run cmd/server/main.go seed
go run cmd/server/main.go seed all

# Jalankan seeder spesifik


```

**Seeders Available:**

| Seeder | Command | Description | Default Data |
|--------|---------|-------------|-------------|


**Fitur Seeding:**
- ✅ **Conditional execution** - Hanya jalan jika data belum ada
- ✅ **Force mode** - Bypass kondisi untuk development
- ✅ **Extensible** - Mudah tambah seeder baru
- ✅ **Transaction safe** - Rollback jika ada error
- ✅ **Logging** - Progress tracking yang jelas
- ✅ **Environment aware** - Aman untuk production

📖 **Detail lengkap:** [SEEDING_GUIDE.md](docs/SEEDING_GUIDE.md)

### 🏃‍♂️ Development Commands

```bash
# Server management
go run cmd/server/main.go              # Start server
go build -o app cmd/server/main.go     # Build binary
./app                                  # Run built binary

# Database management
go run cmd/server/main.go seed         # Run all seeders
go run cmd/server/main.go create-admin # Create admin interactively

# Docker development
docker-compose up -d                   # Start all services
docker-compose exec app ./main seed   # Run seeders in container
docker-compose logs -f app             # Follow app logs
docker-compose down                    # Stop all services

```

### 🔍 Health Check & Monitoring

```bash
# Health check endpoint
curl http://localhost:8080/api/v1/health

# Response format:
{
  "success": true,
  "message": "System is healthy",
  "data": {
    "status": "healthy",
    "database": "connected",
    "timestamp": "2024-01-01T00:00:00Z"
  }
}
```

## 🏛️ Arsitektur Framework

### 📐 Design Pattern

Framework ini menggunakan **Clean Architecture** dengan beberapa pattern enterprise:

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Layer                           │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│  │   Router    │ │ Middleware  │ │    Handlers     │   │
│  │   (Chi)     │ │  (Auth,     │ │ (Controllers)   │   │
│  │             │ │ Security,   │ │                 │   │
│  │             │ │ Logging)    │ │                 │   │
│  └─────────────┘ └─────────────┘ └─────────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────┐
│                 Business Layer                          │
│  ┌─────────────────────────────────────────────────────┐ │
│  │               Services                              │ │
│  │          (Business Logic)                           │ │
│  └─────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────┐
│                  Data Layer                             │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│  │ Repository  │ │   Models    │ │   Database      │   │
│  │  (GORM)     │ │   (GORM)    │ │ (PostgreSQL)    │   │
│  └─────────────┘ └─────────────┘ └─────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### 🔧 Tech Stack

| Layer | Technology | Purpose |
|-------|------------|---------|
| **HTTP Router** | Chi v5 | Lightweight, fast HTTP router |
| **Authentication** | JWT (HS256) | Stateless authentication |
| **Database** | PostgreSQL 15+ | Primary data store |
| **ORM** | GORM v2 | Database abstraction |
| **Validation** | go-playground/validator | Input validation |
| **Password** | bcrypt | Secure password hashing |
| **Logging** | Chi middleware | Request/response logging |
| **CORS** | Chi CORS | Cross-origin resource sharing |
| **Rate Limiting** | httprate | API rate limiting |
| **Security** | Custom middleware | Security headers, validation |
| **Configuration** | godotenv | Environment management |
| **Containerization** | Docker | Application packaging |
| **Orchestration** | Docker Compose | Multi-service deployment |

### 🔐 Security Architecture

```
┌─────────────────────────────────────────────────────────┐
│                Security Layers                          │
│                                                         │
│ ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│ │Rate Limiting│ │   CORS      │ │Security Headers │   │
│ │100 req/min  │ │Configurable │ │XSS, CSP, etc    │   │
│ └─────────────┘ └─────────────┘ └─────────────────┘   │
│                                                         │
│ ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│ │ Content-Type│ │    JWT      │ │  Input Validation│  │
│ │ Validation  │ │Auth + RBAC  │ │ & Sanitization  │   │
│ └─────────────┘ └─────────────┘ └─────────────────┘   │
│                                                         │
│ ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│ │Password     │ │Account      │ │  Non-root       │   │
│ │ Hashing     │ │ Lockout     │ │  Container      │   │
│ │ (bcrypt)    │ │Protection   │ │                 │   │
│ └─────────────┘ └─────────────┘ └─────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### 🔄 Request Flow

```
1. HTTP Request
   ↓
2. Rate Limiting Middleware
   ↓
3. CORS Middleware
   ↓
4. Security Headers Middleware
   ↓
5. Content-Type Validation Middleware
   ↓
6. Authentication Middleware (if protected)
   ↓
7. Authorization Middleware (if role-based)
   ↓
8. Request Handler
   ↓
9. Service Layer (Business Logic)
   ↓
10. Repository Layer (Data Access)
    ↓
11. Database (PostgreSQL)
    ↓
12. Response Formation
    ↓
13. JSON Response
```

### 📦 Dependency Management

```go
// Core dependencies
github.com/go-chi/chi/v5          // HTTP router
github.com/golang-jwt/jwt/v5      // JWT authentication
gorm.io/gorm                      // ORM
gorm.io/driver/postgres           // PostgreSQL driver
github.com/go-playground/validator/v10 // Validation
golang.org/x/crypto               // Password hashing
github.com/joho/godotenv          // Environment variables

// Middleware dependencies
github.com/go-chi/cors            // CORS handling
github.com/go-chi/httprate        // Rate limiting
golang.org/x/term                 // Terminal input (for CLI)
```

### 🌐 Environment Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `ENVIRONMENT` | `development` | Runtime environment |
| `JWT_SECRET` | - | JWT signing secret (required) |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | - | Database password |
| `DB_NAME` | `your_app_db` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode for database |
| `CORS_ORIGINS` | `http://localhost:3000,http://localhost:8080` | Allowed CORS origins |

## 🧪 Testing & Development

### 🔍 Testing API dengan Postman

Framework ini dilengkapi dengan Postman collection yang lengkap:

```bash
# Import Postman files
docs/postman/Complete_API_Testing.postman_collection.json
docs/postman/Backend_Go_Chi.postman_environment.json
```

**Postman Collection mencakup:**
- ✅ Semua endpoint authentication
- ✅ User management endpoints
- ✅ Admin management endpoints
- ✅ Environment variables untuk development/production
- ✅ Pre-request scripts untuk token management
- ✅ Test assertions untuk validasi response

### 🛠️ Development Workflow

```bash
# 1. Setup development environment
git clone <repository-url>
cd Backend-Go-Chi
cp .env.example .env
# Edit .env dengan konfigurasi development

# 2. Start database (Docker)
docker-compose up -d postgres

# 3. Run application in development mode
go run cmd/server/main.go

# 4. Setup initial data
go run cmd/server/main.go seed
go run cmd/server/main.go create-admin

# 5. Test dengan Postman atau curl
curl http://localhost:8080/api/v1/health
```

### 🐛 Debugging & Monitoring

```bash
# Logging level berdasarkan environment
ENVIRONMENT=development  # Verbose logging
ENVIRONMENT=production   # Minimal logging

# Database connection debugging
# Enable GORM logging in development

# Health monitoring
curl http://localhost:8080/api/v1/health

# Docker logs monitoring
docker-compose logs -f app
docker-compose logs -f postgres
```

## 🚀 Production Deployment

### 🐳 Docker Production Setup

```bash
# 1. Clone dan setup
git clone <repository-url>
cd Backend-Go-Chi

# 2. Create production environment
cp .env.example .env.production
# Edit dengan konfigurasi production (strong JWT secret, dll)

# 3. Build production images
docker-compose -f docker-compose.yml build

# 4. Deploy dengan production config
ENVIRONMENT=production docker-compose up -d

# 5. Setup data production
docker-compose exec app ./main create-admin
# Jangan gunakan default seeders di production
```

### 🔒 Production Security Checklist

- [ ] **JWT Secret**: Ganti dengan secret yang kuat (minimal 32 karakter)
- [ ] **Database Password**: Gunakan password yang kompleks
- [ ] **CORS Origins**: Set origin yang spesifik untuk frontend
- [ ] **SSL/TLS**: Enable HTTPS dengan reverse proxy (nginx)
- [ ] **Rate Limiting**: Sesuaikan dengan kebutuhan traffic
- [ ] **Firewall**: Restrict database port access
- [ ] **Backup**: Setup automated database backup
- [ ] **Monitoring**: Setup health check monitoring
- [ ] **Logging**: Configure centralized logging

### 🌐 Reverse Proxy dengan Nginx

```nginx
# /etc/nginx/sites-available/backend-go-chi
server {
    listen 80;
    listen [::]:80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}
```

## 📚 Resources & Documentation

### 📖 Detailed Guides

- **[Create Admin Guide](docs/CREATE_ADMIN_GUIDE.md)** - Interactive admin user creation
- **[Seeding Guide](docs/SEEDING_GUIDE.md)** - Database seeding system
- **[Postman Collection](docs/postman/)** - API testing resources

### 🛠️ Development Tools

| Tool | Purpose | Location |
|------|---------|----------|
| **Postman Collection** | API testing | `docs/postman/` |
| **Database Migrations** | Schema management | `migrations/migrate.sql` |
| **Seeding Scripts** | Data initialization | `internal/seeds/` |
| **Helper Scripts** | Development automation | `scripts/` |
| **Docker Setup** | Containerization | `docker-compose.yml` |

### 🏷️ Framework Versions

- **Go**: 1.21+
- **Chi Router**: v5.0.10
- **GORM**: v1.25.5
- **PostgreSQL**: 15-alpine
- **JWT**: v5.0.0
- **Validator**: v10.15.5

### 🤝 Contributing

Untuk berkontribusi pada framework ini:

1. Fork repository
2. Buat feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

### 📝 License

Distributed under the MIT License. See `LICENSE` for more information.

---

# 📋 API Documentation

## Endpoints

### Kesehatan Sistem
- GET `/api/v1/health` — Public
  - 200: sistem sehat
  - 503: masalah koneksi database
  - Contoh respons:
  ```json
  {
    "success": true,
    "message": "System is healthy",
    "data": {
      "status": "healthy",
      "database": "connected",
      "timestamp": "2024-01-01T00:00:00Z"
    }
  }
  ```

### Autentikasi
- POST `/api/v1/auth/register` — Public
  - Body:
  ```json
  {
    "email": "user@example.com",
    "username": "johndoe",
    "password": "P@ssw0rd123",
    "first_name": "John",
    "last_name": "Doe"
  }
  ```
  - 201: berhasil, mengembalikan `AuthResponse`
  - 400: validasi gagal
  - 409: email/username sudah digunakan
  - 500: kegagalan pembuatan user
  - Contoh respons sukses:
  ```json
  {
    "success": true,
    "message": "User registered successfully",
    "data": {
      "user": {
        "id": 1,
        "email": "user@example.com",
        "username": "johndoe",
        "first_name": "John",
        "last_name": "Doe",
        "role": "user",
        "is_active": true,
        "email_verified": false,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      },
      "access_token": "<jwt>",
      "refresh_token": "<jwt>",
      "expires_in": 900
    }
  }
  ```

- POST `/api/v1/auth/login` — Public
  - Body:
  ```json
  { "email": "user@example.com", "password": "P@ssw0rd123" }
  ```
  - 200: sukses (kembalikan `AuthResponse`)
  - 400: validasi gagal
  - 401: kredensial tidak valid
  - 403: akun terkunci sementara atau dinonaktifkan

- POST `/api/v1/auth/refresh` — Public
  - Body:
  ```json
  { "refresh_token": "<jwt>" }
  ```
  - 200: sukses (kembalikan `AuthResponse` baru, refresh sebelumnya dibatalkan)
  - 400: validasi gagal
  - 401: refresh token tidak valid/kedaluwarsa

- POST `/api/v1/auth/logout` — Public
  - Body:
  ```json
  { "refresh_token": "<jwt>" }
  ```
  - 200: logout sukses, refresh token dihapus
  - 400: body tidak valid
  - 500: kegagalan server

### Profil Pengguna (Protected)
- GET `/api/v1/users/profile`
  - Header: `Authorization: Bearer <access_token>`
  - 200: profil pengguna saat ini
  - 401: tidak terautentik

- PUT `/api/v1/users/profile`
  - Header: `Authorization: Bearer <access_token>`
  - Body (opsional tiap field):
  ```json
  {
    "first_name": "Jane",
    "last_name": "Doe",
    "username": "janedoe"
  }
  ```
  - 200: profil diperbarui
  - 400: validasi gagal
  - 401: tidak terautentik
  - 409: `username` sudah dipakai

- POST `/api/v1/users/change-password`
  - Header: `Authorization: Bearer <access_token>`
  - Body:
  ```json
  { "current_password": "old", "new_password": "NewP@ssw0rd!" }
  ```
  - 200: kata sandi diperbarui
  - 400: current password salah / validasi gagal
  - 401: tidak terautentik

- DELETE `/api/v1/users/profile`
  - Header: `Authorization: Bearer <access_token>`
  - 200: akun dinonaktifkan
  - 401: tidak terautentik

### Manajemen Pengguna (Admin)
- GET `/api/v1/users`
  - Header: `Authorization: Bearer <admin_access_token>`
  - Query: `page` (default 1), `limit` (default 10, max 100)
  - 200: daftar pengguna aktif
  - 403: tidak memiliki peran admin
  - Data:
  ```json
  {
    "users": [ { "id": 1, "email": "...", "username": "..." } ],
    "total": 123,
    "page": 1,
    "limit": 10,
    "total_pages": 13
  }
  ```

- GET `/api/v1/users/{id}`
  - Header: `Authorization: Bearer <admin_access_token>`
  - 200: detail pengguna
  - 400: `id` tidak valid
  - 403: tidak memiliki peran admin
  - 404: pengguna tidak ditemukan

- DELETE `/api/v1/users/{id}`
  - Header: `Authorization: Bearer <admin_access_token>`
  - 200: pengguna dihapus (soft delete)
  - 400: `id` tidak valid
  - 403: tidak memiliki peran admin
  - 500: kegagalan penghapusan

---

## Model Data

### User
```json
{
  "id": 1,
  "email": "user@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "role": "user",
  "is_active": true,
  "email_verified": false,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### AuthResponse
```json
{
  "user": { "id": 1, "email": "user@example.com", "username": "johndoe" },
  "access_token": "<jwt>",
  "refresh_token": "<jwt>",
  "expires_in": 900
}
```

---

## Contoh cURL

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "johndoe",
    "password": "P@ssw0rd123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "P@ssw0rd123"}'
```

### Get Profile
```bash
curl http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <access_token>"
```

### Update Profile
```bash
curl -X PUT http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"first_name": "Jane", "last_name": "Doe", "username": "janedoe"}'
```

### Change Password
```bash
curl -X POST http://localhost:8080/api/v1/users/change-password \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"current_password": "old", "new_password": "NewP@ssw0rd!"}'
```

### Admin: List Users
```bash
curl "http://localhost:8080/api/v1/users?page=1&limit=10" \
  -H "Authorization: Bearer <admin_access_token>"
```

---

## Status Kode Umum
- 200 OK: Operasi berhasil
- 201 Created: Sumber daya dibuat (register)
- 400 Bad Request: Body/validasi tidak valid
- 401 Unauthorized: Token tidak ada/tidak valid/kedaluwarsa
- 403 Forbidden: Tidak memiliki izin, akun terkunci/nonaktif
- 404 Not Found: Sumber daya tidak ditemukan
- 409 Conflict: Duplikasi data (email/username)
- 415 Unsupported Media Type: `Content-Type` bukan `application/json`
- 429 Too Many Requests: Melebihi rate limit
- 500 Internal Server Error: Kesalahan server
- 503 Service Unavailable: Kesehatan DB bermasalah

---

## Konfigurasi Lingkungan (ENV)
- `PORT` (default `8080`)
- `JWT_SECRET` (wajib diubah di produksi)
- `DATABASE_URL` atau `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`
- `CORS_ORIGINS` (dipisah koma)

---

## Catatan
- Endpoint statik tersedia di `/static/*` bila direktori `./static` digunakan.
- Password di-hash otomatis melalui hook model saat dibuat/diubah.
- Mekanisme penguncian akun: setelah beberapa kali percobaan login gagal, akun dapat dikunci sementara (default 30 menit, 5 percobaan).
