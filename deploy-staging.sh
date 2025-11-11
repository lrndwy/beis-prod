#!/bin/bash

# ============================================
# STAGING DEPLOYMENT SCRIPT
# ============================================
# Script untuk deploy aplikasi ke environment STAGING
# Database credentials sudah hardcoded di docker-compose.staging.yml

set -e

echo "================================================"
echo "🚀 DEPLOY STAGING - Backend Web Imigrasi"
echo "================================================"
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function untuk print dengan warna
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

# 1. Check Docker
print_info "Memeriksa Docker..."
if ! command -v docker &> /dev/null; then
    print_error "Docker tidak terinstall!"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    print_error "Docker Compose tidak terinstall!"
    exit 1
fi
print_success "Docker dan Docker Compose tersedia"

# 2. Check credentials.json
print_info "Memeriksa credentials.json untuk Gmail..."
if [ ! -f "credentials.json" ]; then
    print_warning "credentials.json tidak ditemukan!"
    print_info "Gmail email akan disable. Untuk enable, tambahkan credentials.json"
else
    print_success "credentials.json ditemukan"
fi

# 3. Setup Gmail Token (jika credentials ada)
if [ -f "credentials.json" ]; then
    print_info "Setup Gmail OAuth Token..."
    
    # Check apakah token sudah ada
    if [ -f "gmail/token.json" ]; then
        print_warning "Token sudah ada di gmail/token.json"
        read -p "Generate token baru? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            bash scripts/setup-gmail-auto.sh
        fi
    else
        bash scripts/setup-gmail-auto.sh
    fi
fi

# 4. Stop container yang sedang running (jika ada)
print_info "Menghentikan container yang sedang berjalan..."
docker-compose -f docker-compose.staging.yml down 2>/dev/null || true
print_success "Container dihentikan"

# 5. Pull latest images
print_info "Pull latest base images..."
docker-compose -f docker-compose.staging.yml pull --ignore-buildable 2>/dev/null || true

# 6. Build aplikasi
print_info "Building aplikasi..."
docker-compose -f docker-compose.staging.yml build --no-cache
print_success "Build selesai"

# 7. Start services
print_info "Starting services..."
docker-compose -f docker-compose.staging.yml up -d
print_success "Services started"

# 8. Wait for services to be healthy
print_info "Menunggu services siap..."
sleep 10

# Check health
print_info "Checking service health..."
MAX_ATTEMPTS=30
ATTEMPT=0

while [ $ATTEMPT -lt $MAX_ATTEMPTS ]; do
    if docker-compose -f docker-compose.staging.yml ps | grep -q "healthy"; then
        print_success "Services healthy!"
        break
    fi
    
    ATTEMPT=$((ATTEMPT+1))
    echo -n "."
    sleep 2
done

if [ $ATTEMPT -eq $MAX_ATTEMPTS ]; then
    print_error "Services tidak healthy setelah 60 detik"
    print_info "Cek logs dengan: docker-compose -f docker-compose.staging.yml logs"
    exit 1
fi

# 9. Show running containers
echo ""
print_success "================================================"
print_success "✨ STAGING DEPLOYMENT SELESAI!"
print_success "================================================"
echo ""
print_info "Running containers:"
docker-compose -f docker-compose.staging.yml ps
echo ""

# 10. Show connection info
print_info "📋 STAGING INFORMATION:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🌐 API URL        : http://localhost:8080"
echo "🔍 Health Check   : http://localhost:8080/v2/health"
echo "🗄️  Database       : localhost:5432"
echo "   - Database     : db_kanim_soetta"
echo "   - User         : db_kanim_soetta"
echo "   - Password     : 6Nkgne7jGHcqogSmjbH"
echo "📦 Redis          : localhost:6379"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 11. Useful commands
print_info "📝 USEFUL COMMANDS:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "View logs       : docker-compose -f docker-compose.staging.yml logs -f"
echo "View app logs   : docker-compose -f docker-compose.staging.yml logs -f app"
echo "Stop services   : docker-compose -f docker-compose.staging.yml down"
echo "Restart app     : docker-compose -f docker-compose.staging.yml restart app"
echo "Execute command : docker-compose -f docker-compose.staging.yml exec app [command]"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

print_success "Deployment staging selesai! 🎉"

