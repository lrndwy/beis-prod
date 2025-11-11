#!/bin/bash

# ============================================
# GMAIL AUTO SETUP SCRIPT
# ============================================
# Script untuk setup Gmail OAuth Token secara otomatis
# Menggunakan credentials yang sudah ada

set -e

echo "================================================"
echo "📧 Gmail OAuth Token Auto Setup"
echo "================================================"
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# 1. Check credentials.json
print_info "Checking credentials.json..."
if [ ! -f "credentials.json" ]; then
    print_error "credentials.json tidak ditemukan!"
    print_info "Download credentials.json dari Google Cloud Console"
    print_info "https://console.cloud.google.com/apis/credentials"
    exit 1
fi
print_success "credentials.json found"

# 2. Check if Go is installed
print_info "Checking Go installation..."
if ! command -v go &> /dev/null; then
    print_error "Go tidak terinstall!"
    print_info "Install Go dari: https://golang.org/dl/"
    exit 1
fi
print_success "Go installed: $(go version)"

# 3. Create gmail directory
mkdir -p gmail
print_success "Gmail directory created"

# 4. Build token generator
print_info "Building Gmail token generator..."
go build -o bin/gmail-token-generator ./cmd/gmail-token-generator/main.go 2>/dev/null || \
go build -o bin/gmail-token-generator.exe ./cmd/gmail-token-generator/main.go
print_success "Token generator built"

# 5. Check if we can run in non-interactive mode (token already exists)
if [ -f "gmail/token.json" ]; then
    print_info "Existing token found, validating..."
    
    # Try to validate existing token
    if ./bin/gmail-token-generator 2>&1 | grep -q "Token.*valid"; then
        print_success "Existing token is valid!"
        
        # Display token info for Docker
        echo ""
        print_info "Token untuk Docker environment variable:"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        GMAIL_TOKEN_BASE64=$(cat gmail/token.json | base64 -w 0 2>/dev/null || cat gmail/token.json | base64)
        echo "GMAIL_TOKEN_JSON_BASE64=$GMAIL_TOKEN_BASE64"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo ""
        
        read -p "Generate token baru? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_success "Setup selesai!"
            exit 0
        fi
    fi
fi

# 6. Generate new token (Interactive)
print_warning "Token baru akan di-generate (Interactive mode)"
echo ""
print_info "LANGKAH-LANGKAH:"
echo "1. Browser akan terbuka dengan link OAuth"
echo "2. Login dengan email: satu.soetta@gmail.com"
echo "3. Password: 1m1gr4s1@Soetta"
echo "4. Copy kode dari URL (setelah code= sampai sebelum &scope=)"
echo "5. Paste kode ke terminal ini"
echo ""

read -p "Lanjutkan? (Y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Nn]$ ]]; then
    print_info "Setup dibatalkan"
    exit 0
fi

# Run token generator
print_info "Running token generator..."
echo ""

# Run the generator and capture output
if [ -f "bin/gmail-token-generator" ]; then
    ./bin/gmail-token-generator
elif [ -f "bin/gmail-token-generator.exe" ]; then
    ./bin/gmail-token-generator.exe
else
    print_error "Token generator binary not found!"
    exit 1
fi

# 7. Verify token was created
if [ ! -f "gmail/token.json" ]; then
    print_error "Token generation failed!"
    exit 1
fi

print_success "Token berhasil di-generate!"
echo ""

# 8. Display token for Docker/Environment
print_info "📋 TOKEN INFORMATION FOR DOCKER:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Base64 encode for environment variable
GMAIL_TOKEN_BASE64=$(cat gmail/token.json | base64 -w 0 2>/dev/null || cat gmail/token.json | base64)

echo "Tambahkan ke .env file:"
echo ""
echo "GMAIL_TOKEN_JSON_BASE64=$GMAIL_TOKEN_BASE64"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 9. Auto append to .env if exists
if [ -f ".env" ]; then
    read -p "Append token ke .env file? (Y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Nn]$ ]]; then
        # Remove old GMAIL_TOKEN_JSON_BASE64 if exists
        sed -i '/GMAIL_TOKEN_JSON_BASE64=/d' .env 2>/dev/null || \
        sed -i '' '/GMAIL_TOKEN_JSON_BASE64=/d' .env 2>/dev/null || true
        
        # Append new token
        echo "" >> .env
        echo "# Gmail Token (Auto-generated $(date))" >> .env
        echo "GMAIL_TOKEN_JSON_BASE64=$GMAIL_TOKEN_BASE64" >> .env
        
        print_success "Token berhasil ditambahkan ke .env!"
    fi
fi

# 10. Save credentials to .env if not exists
if [ -f ".env" ] && ! grep -q "GMAIL_CREDENTIALS_JSON" .env; then
    read -p "Append credentials.json ke .env? (Y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Nn]$ ]]; then
        GMAIL_CREDS_BASE64=$(cat credentials.json | base64 -w 0 2>/dev/null || cat credentials.json | base64)
        echo "GMAIL_CREDENTIALS_JSON=$GMAIL_CREDS_BASE64" >> .env
        print_success "Credentials berhasil ditambahkan ke .env!"
    fi
fi

echo ""
print_success "================================================"
print_success "✨ Gmail OAuth Setup Selesai!"
print_success "================================================"
echo ""
print_info "File yang dihasilkan:"
echo "  ✓ gmail/token.json"
echo ""
print_info "Untuk testing, gunakan:"
echo "  go run cmd/server/main.go"
echo ""
print_info "Untuk Docker, token sudah siap digunakan!"

