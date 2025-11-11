# 🚀 Deployment Guide - Backend Web Imigrasi

Panduan lengkap untuk deployment aplikasi Backend Web Imigrasi ke environment **STAGING** dan **PRODUCTION**.

## 📋 Daftar Isi

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Setup Gmail OAuth Token](#setup-gmail-oauth-token)
4. [Deployment Staging](#deployment-staging)
5. [Deployment Production](#deployment-production)
6. [Troubleshooting](#troubleshooting)
7. [Maintenance](#maintenance)

---

## 🎯 Overview

### Environment yang Tersedia

| Environment | Docker Compose File | Database Config | Port |
|------------|-------------------|----------------|------|
| **Staging** | `docker-compose.staging.yml` | Hardcoded di file | 8080 |
| **Production** | `docker-compose.production.yml` | Dari `.env` file | 8080 (configurable) |

### Perbedaan Utama

**STAGING:**
- Database credentials **hardcoded** di docker-compose file
- Tidak perlu file `.env`
- Untuk testing sebelum production
- Database: `db_kanim_soetta` (credentials sama dengan production)

**PRODUCTION:**
- Database credentials dari **file `.env`**
- Lebih secure dan flexible
- Include backup database otomatis
- Support domain dan SSL (Traefik)

---

## 📦 Prerequisites

### 1. Install Docker & Docker Compose

**Linux/Ubuntu:**
```bash
# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

**Windows:**
- Install [Docker Desktop for Windows](https://www.docker.com/products/docker-desktop)

**MacOS:**
- Install [Docker Desktop for Mac](https://www.docker.com/products/docker-desktop)

### 2. Verifikasi Instalasi

```bash
docker --version
docker-compose --version
```

### 3. Clone Repository

```bash
git clone <repository-url>
cd beis-prod
```

---

## 📧 Setup Gmail OAuth Token

### Metode 1: Auto Setup (RECOMMENDED) ⭐

Script ini akan otomatis setup Gmail token dengan lebih mudah:

```bash
bash scripts/setup-gmail-auto.sh
```

**Langkah-langkah:**

1. Pastikan file `credentials.json` ada di root project
2. Jalankan script di atas
3. Browser akan terbuka, login dengan:
   - Email: `satu.soetta@gmail.com`
   - Password: `1m1gr4s1@Soetta`
4. Setelah authorize, akan redirect ke blank page
5. Copy kode dari URL (setelah `code=` sampai sebelum `&scope=`)
6. Paste ke terminal
7. Token akan otomatis tersimpan dan ditambahkan ke `.env`

### Metode 2: Manual

```bash
# 1. Build token generator
go build -o bin/gmail-token-generator ./cmd/gmail-token-generator

# 2. Run generator
./bin/gmail-token-generator

# 3. Follow instruksi di terminal
```

### Untuk Docker

Token akan otomatis di-encode ke base64 dan bisa langsung dipakai di `.env`:

```bash
GMAIL_TOKEN_JSON_BASE64=<base64-encoded-token>
```

---

## 🧪 Deployment Staging

### Quick Start

```bash
bash deploy-staging.sh
```

Script ini akan otomatis:
1. ✅ Check Docker & Docker Compose
2. ✅ Setup Gmail token (jika belum ada)
3. ✅ Build Docker image
4. ✅ Start semua services (app, postgres, redis)
5. ✅ Health check
6. ✅ Show connection info

### Manual Deployment

Jika ingin manual deployment:

```bash
# 1. Stop container lama (jika ada)
docker-compose -f docker-compose.staging.yml down

# 2. Build aplikasi
docker-compose -f docker-compose.staging.yml build --no-cache

# 3. Start services
docker-compose -f docker-compose.staging.yml up -d

# 4. Check logs
docker-compose -f docker-compose.staging.yml logs -f
```

### Connection Info

Setelah deployment, aplikasi bisa diakses di:

- **API URL**: `http://localhost:8080`
- **Health Check**: `http://localhost:8080/v2/health`
- **Database**: `localhost:5432`
  - Database: `db_kanim_soetta`
  - User: `db_kanim_soetta`
  - Password: `6Nkgne7jGHcqogSmjbH`
- **Redis**: `localhost:6379`

### Useful Commands

```bash
# View logs
docker-compose -f docker-compose.staging.yml logs -f

# View app logs only
docker-compose -f docker-compose.staging.yml logs -f app

# Restart app
docker-compose -f docker-compose.staging.yml restart app

# Stop all services
docker-compose -f docker-compose.staging.yml down

# Execute command in container
docker-compose -f docker-compose.staging.yml exec app sh
```

---

## 🚀 Deployment Production

### Setup Environment

1. **Copy file environment example:**

```bash
cp .env.production.example .env
```

2. **Edit file `.env` dan sesuaikan:**

```bash
nano .env
# atau
vim .env
```

**Environment variables yang HARUS diisi:**

```bash
# JWT Secret - Generate random string
JWT_SECRET=your-super-secret-jwt-key-change-this

# Database Configuration
DB_USER=db_kanim_soetta
DB_PASSWORD=6Nkgne7jGHcqogSmjbH
DB_NAME=db_kanim_soetta

# Domain (opsional, untuk SSL)
DOMAIN=api.yourdomain.com
```

3. **Setup Gmail Token:**

```bash
bash scripts/setup-gmail-auto.sh
```

Token akan otomatis ditambahkan ke `.env`

### Deploy ke Production

```bash
bash deploy-production.sh
```

Script ini akan:
1. ✅ Check Docker & Docker Compose
2. ✅ Validate `.env` file
3. ✅ Konfirmasi deployment
4. ⚠️  **Backup database otomatis** (PENTING!)
5. ✅ Build Docker image (fresh build)
6. ✅ Start semua services
7. ✅ Health check
8. ✅ Show connection info

### Manual Production Deployment

```bash
# 1. Backup database (PENTING!)
docker exec backend_web_imigrasi_postgres pg_dump -U db_kanim_soetta db_kanim_soetta > backup_$(date +%Y%m%d).sql

# 2. Stop container lama
docker-compose -f docker-compose.production.yml down

# 3. Build aplikasi
docker-compose -f docker-compose.production.yml build --no-cache

# 4. Start services
docker-compose -f docker-compose.production.yml up -d

# 5. Check logs
docker-compose -f docker-compose.production.yml logs -f
```

### Connection Info

- **API URL**: `http://localhost:8080` (atau domain Anda)
- **Health Check**: `http://localhost:8080/v2/health`
- **Database**: Sesuai dengan `.env`
- **Redis**: `localhost:6379`

### Useful Commands

```bash
# View logs
docker-compose -f docker-compose.production.yml logs -f

# View app logs only
docker-compose -f docker-compose.production.yml logs -f app

# Restart app
docker-compose -f docker-compose.production.yml restart app

# Stop all services
docker-compose -f docker-compose.production.yml down

# Execute command in container
docker-compose -f docker-compose.production.yml exec app sh

# Backup database
docker exec backend_web_imigrasi_postgres pg_dump -U db_kanim_soetta db_kanim_soetta > backup.sql

# Restore database
docker exec -i backend_web_imigrasi_postgres psql -U db_kanim_soetta db_kanim_soetta < backup.sql
```

---

## 🔧 Troubleshooting

### Problem: Container tidak bisa start

**Solution:**
```bash
# Check logs untuk error
docker-compose -f docker-compose.production.yml logs

# Check specific service
docker-compose -f docker-compose.production.yml logs app
docker-compose -f docker-compose.production.yml logs postgres
```

### Problem: Database connection error

**Solution:**
```bash
# Check postgres health
docker-compose -f docker-compose.production.yml ps

# Check postgres logs
docker-compose -f docker-compose.production.yml logs postgres

# Verify database credentials
docker-compose -f docker-compose.production.yml exec postgres psql -U db_kanim_soetta -d db_kanim_soetta
```

### Problem: Gmail email tidak terkirim

**Solution:**
```bash
# 1. Verify credentials.json ada
ls -la credentials.json

# 2. Verify token.json ada
ls -la gmail/token.json

# 3. Re-generate token
bash scripts/setup-gmail-auto.sh

# 4. Restart app
docker-compose -f docker-compose.production.yml restart app
```

### Problem: Port sudah digunakan

**Solution:**
```bash
# Check port usage
sudo netstat -tlnp | grep :8080

# Kill process yang menggunakan port
sudo kill -9 <PID>

# Atau ubah port di .env
APP_PORT=8081
```

### Problem: Out of disk space

**Solution:**
```bash
# Clean up Docker
docker system prune -a --volumes

# Remove old images
docker image prune -a

# Remove unused volumes
docker volume prune
```

---

## 🔄 Maintenance

### Update Aplikasi

```bash
# 1. Pull latest code
git pull origin main

# 2. Backup database
bash scripts/backup-db.sh  # atau manual backup

# 3. Deploy
bash deploy-production.sh
```

### Monitor Logs

```bash
# Real-time logs
docker-compose -f docker-compose.production.yml logs -f

# Last 100 lines
docker-compose -f docker-compose.production.yml logs --tail=100

# Specific service
docker-compose -f docker-compose.production.yml logs -f app
```

### Database Backup Schedule

**Manual Backup:**
```bash
docker exec backend_web_imigrasi_postgres pg_dump -U db_kanim_soetta db_kanim_soetta > backup_$(date +%Y%m%d_%H%M%S).sql
```

**Auto Backup (Cron):**
```bash
# Edit crontab
crontab -e

# Add daily backup at 2 AM
0 2 * * * cd /path/to/beis-prod && docker exec backend_web_imigrasi_postgres pg_dump -U db_kanim_soetta db_kanim_soetta > backups/backup_$(date +\%Y\%m\%d_\%H\%M\%S).sql
```

### Health Monitoring

```bash
# Check service health
curl http://localhost:8080/v2/health

# Auto monitor (setiap 30 detik)
watch -n 30 'curl -s http://localhost:8080/v2/health | jq'
```

---

## 📞 Support

Jika ada masalah, check:
1. Logs: `docker-compose logs -f`
2. Container status: `docker-compose ps`
3. System resources: `docker stats`

---

## 📝 Quick Reference

### File Structure

```
beis-prod/
├── docker-compose.yml              # Default (legacy)
├── docker-compose.staging.yml      # STAGING environment
├── docker-compose.production.yml   # PRODUCTION environment
├── .env.production.example         # Template .env
├── deploy-staging.sh               # Auto deploy staging
├── deploy-production.sh            # Auto deploy production
├── scripts/
│   └── setup-gmail-auto.sh        # Auto setup Gmail token
└── DEPLOYMENT.md                   # This file
```

### Common Workflows

**Test di Staging:**
```bash
bash deploy-staging.sh
# Test API
curl http://localhost:8080/v2/health
```

**Deploy ke Production:**
```bash
bash deploy-production.sh
# Monitor logs
docker-compose -f docker-compose.production.yml logs -f
```

**Update Production:**
```bash
git pull
bash deploy-production.sh
```

---

🎉 **Selamat! Aplikasi Anda sudah ready untuk production!**

