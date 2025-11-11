# Gmail Token Setup untuk Docker

Panduan lengkap untuk setup Gmail OAuth2 token dengan Docker.

## 🚀 Cara Cepat (Recommended)

### 1. Generate Token di Host

```bash
# Pastikan credentials.json ada di root directory
./scripts/generate-gmail-token.sh
```

Script ini akan:
- Build Gmail token generator
- Jalankan OAuth2 flow di browser
- Generate token di `gmail/token.json`
- Tampilkan token dalam format base64 untuk copy-paste

### 2. Setup Environment Variable

```bash
# Copy output dari script di atas dan tambahkan ke .env
GMAIL_TOKEN_JSON_BASE64=<paste-base64-output-here>
```

### 3. Jalankan dengan Docker Compose

```bash
docker-compose up -d
```

## 📋 Metode Setup Token

### Metode 1: Base64 (Recommended untuk Docker)

Generate token dan encode ke base64:

```bash
# Generate token
./scripts/generate-gmail-token.sh

# Copy output base64 ke .env
GMAIL_TOKEN_JSON_BASE64=$(cat gmail/token.json | base64 -w 0)
```

### Metode 2: Plain JSON (Development)

Langsung gunakan JSON string:

```bash
# Generate token dulu
./scripts/generate-gmail-token.sh

# Copy JSON content ke .env
GMAIL_TOKEN_JSON=$(cat gmail/token.json)
```

### Metode 3: File Mount (Development)

Mount file token ke container:

```yaml
# docker-compose.yml
services:
  app:
    volumes:
      - ./gmail:/app/gmail
```

## 🔧 Konfigurasi Environment Variables

### Required Variables

```bash
# Email Configuration
EMAIL_ENABLED=true
EMAIL_ADMIN_EMAIL=satu.soetta@gmail.com
EMAIL_TOKEN_PATH=gmail/token.json

# Gmail Token (pilih salah satu)
GMAIL_TOKEN_JSON_BASE64=eyJhY2Nlc3NfdG9rZW4iOiI...
# atau
GMAIL_TOKEN_JSON={"access_token":"...","refresh_token":"..."}
```

### Optional Variables

```bash
# Custom credentials path
EMAIL_CREDENTIALS_PATH=custom-credentials.json

# Disable email health check
EMAIL_HEALTH_CHECK_ENABLED=false
```

## 🐳 Docker Setup

### Build Image

```bash
docker build -t backend-web-imigrasi .
```

### Run Container

```bash
# Dengan environment variable
docker run -e GMAIL_TOKEN_JSON_BASE64=... backend-web-imigrasi

# Dengan file mount
docker run -v $(pwd)/gmail:/app/gmail backend-web-imigrasi
```

### Docker Compose

```yaml
version: '3.8'
services:
  app:
    build: .
    environment:
      - GMAIL_TOKEN_JSON_BASE64=${GMAIL_TOKEN_JSON_BASE64}
      - EMAIL_ENABLED=true
      - EMAIL_ADMIN_EMAIL=satu.soetta@gmail.com
```

## 🛠️ Troubleshooting

### Token tidak ditemukan

```bash
# Check jika token ada di container
docker exec -it <container> ls -la gmail/

# Setup token manual di container
docker exec -it <container> ./scripts/setup-gmail-token.sh
```

### Token expired

```bash
# Generate ulang token
./scripts/generate-gmail-token.sh

# Update environment variable
GMAIL_TOKEN_JSON_BASE64=<new-base64-value>
```

### Permission denied

```bash
# Fix permission di host
chmod 755 gmail/
chmod 644 gmail/token.json
```

## 📁 File Structure

```
project-root/
├── credentials.json          # Gmail API credentials
├── gmail/
│   └── token.json          # Generated OAuth2 token
├── scripts/
│   ├── generate-gmail-token.sh    # Generate token script
│   └── setup-gmail-token.sh       # Container setup script
├── .env                    # Environment variables
└── docker-compose.yml
```

## 🔐 Security Notes

1. **Jangan commit** `gmail/token.json` ke repository
2. **Gunakan base64** untuk environment variables di production
3. **Limit access** ke credentials.json
4. **Rotate token** secara berkala
5. **Use secrets** management untuk production

## 📝 Environment Variables Reference

| Variable | Description | Example |
|----------|-------------|---------|
| `EMAIL_ENABLED` | Enable/disable email service | `true` |
| `EMAIL_ADMIN_EMAIL` | Admin email address | `admin@example.com` |
| `EMAIL_TOKEN_PATH` | Token file path | `gmail/token.json` |
| `GMAIL_TOKEN_JSON` | Plain JSON token | `{"access_token":"..."}` |
| `GMAIL_TOKEN_JSON_BASE64` | Base64 encoded token | `eyJhY2Nlc3NfdG9rZW4iOiI...` |
| `GMAIL_CREDENTIALS_JSON` | Embedded credentials | `{"installed":{...}}` |
| `EMAIL_HEALTH_CHECK_ENABLED` | Enable health check | `true` |

## 🚨 Common Errors

### `read token.json: is a directory`

**Cause**: Token path mengarah ke directory, bukan file
**Solution**: Pastikan `EMAIL_TOKEN_PATH=gmail/token.json`

### `token is expired or invalid`

**Cause**: Token sudah expired
**Solution**: Generate ulang token dengan `./scripts/generate-gmail-token.sh`

### `could not create directory`

**Cause**: Permission issue
**Solution**: Check permission untuk directory gmail/

## 🔄 Auto-Setup Script

Untuk setup otomatis, gunakan script:

```bash
#!/bin/bash
# auto-setup-gmail.sh

echo "🔧 Auto Gmail Setup for Docker"

# Generate token jika belum ada
if [ ! -f "gmail/token.json" ]; then
    echo "📥 Generating new token..."
    ./scripts/generate-gmail-token.sh
fi

# Update .env dengan base64 token
if [ -f "gmail/token.json" ]; then
    echo "📝 Updating .env..."
    TOKEN_BASE64=$(cat gmail/token.json | base64 -w 0)

    if grep -q "GMAIL_TOKEN_JSON_BASE64=" .env; then
        sed -i "s/GMAIL_TOKEN_JSON_BASE64=.*/GMAIL_TOKEN_JSON_BASE64=$TOKEN_BASE64/" .env
    else
        echo "GMAIL_TOKEN_JSON_BASE64=$TOKEN_BASE64" >> .env
    fi

    echo "✅ Setup complete! Run: docker-compose up -d"
else
    echo "❌ Token generation failed!"
    exit 1
fi
