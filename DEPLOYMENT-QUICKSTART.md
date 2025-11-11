# 🚀 Quick Start Deployment

Panduan cepat untuk deployment Backend Web Imigrasi.

---

## 📦 Prerequisites

1. ✅ Docker & Docker Compose terinstall
2. ✅ File `credentials.json` (untuk Gmail) di root folder
3. ✅ Git Bash atau WSL (untuk Windows)

---

## 🧪 STAGING (Testing)

**1 COMMAND DEPLOYMENT:**

```bash
bash deploy-staging.sh
```

**Info Akses:**
- API: `http://localhost:8080`
- Health: `http://localhost:8080/v2/health`
- Database: 
  - Host: `localhost:5432`
  - DB: `db_kanim_soetta`
  - User: `db_kanim_soetta`
  - Pass: `6Nkgne7jGHcqogSmjbH`

**Database sudah HARDCODED** - tidak perlu file `.env`!

---

## 🚀 PRODUCTION

### Step 1: Setup Environment

```bash
# Copy file environment
cp .env.production.example .env

# Edit sesuai kebutuhan
notepad .env  # Windows
# atau
nano .env     # Linux/Mac
```

### Step 2: Setup Gmail Token

```bash
bash scripts/setup-gmail-auto.sh
```

Login dengan:
- Email: `satu.soetta@gmail.com`
- Password: `1m1gr4s1@Soetta`

### Step 3: Deploy!

```bash
bash deploy-production.sh
```

**SELESAI!** 🎉

---

## 📝 Useful Commands

### Lihat Logs
```bash
# Staging
docker-compose -f docker-compose.staging.yml logs -f

# Production
docker-compose -f docker-compose.production.yml logs -f
```

### Stop Services
```bash
# Staging
docker-compose -f docker-compose.staging.yml down

# Production
docker-compose -f docker-compose.production.yml down
```

### Restart App
```bash
# Staging
docker-compose -f docker-compose.staging.yml restart app

# Production
docker-compose -f docker-compose.production.yml restart app
```

---

## ⚠️ Untuk Windows User

Gunakan **Git Bash** atau **WSL** untuk menjalankan script `.sh`

Atau gunakan PowerShell script:
```powershell
# Staging
.\deploy-staging.ps1

# Production
.\deploy-production.ps1
```

---

## 🆘 Troubleshooting

**Error: "bash: command not found"**
- Install Git Bash: https://git-scm.com/downloads
- Atau gunakan WSL: `wsl --install`

**Error: "Docker not found"**
- Install Docker Desktop: https://www.docker.com/products/docker-desktop

**Error: "Port already in use"**
```bash
# Windows (PowerShell)
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# Linux/Mac
sudo lsof -i :8080
kill -9 <PID>
```

**Error: "gmail token invalid"**
```bash
# Re-generate token
bash scripts/setup-gmail-auto.sh
```

---

## 📚 Dokumentasi Lengkap

Baca: [DEPLOYMENT.md](DEPLOYMENT.md)

---

## 🔄 Workflow Standar

```
1. Test di STAGING:
   bash deploy-staging.sh
   
2. Test semua fitur
   
3. Deploy ke PRODUCTION:
   bash deploy-production.sh
   
4. Monitor:
   docker-compose -f docker-compose.production.yml logs -f
```

---

**Happy Deploying! 🎉**

