#!/bin/bash

# ============================================
# PRODUCTION DEPLOYMENT SCRIPT - ALL IN ONE
# ============================================
# Auto install dependencies + Deploy + Run migrations

set -e

echo "================================================"
echo "🚀 DEPLOY PRODUCTION - Backend Web Imigrasi"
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

# ===========================================
# STEP 0: AUTO INSTALL DEPENDENCIES
# ===========================================
print_info "Step 0: Checking and installing dependencies..."
echo ""

# Install PostgreSQL client
if ! command -v psql &> /dev/null; then
    print_info "Installing PostgreSQL client..."
    if command -v apt-get &> /dev/null; then
        apt-get update -qq && apt-get install -y postgresql-client &> /dev/null
    elif command -v yum &> /dev/null; then
        yum install -y postgresql &> /dev/null
    fi
    command -v psql &> /dev/null && print_success "PostgreSQL client installed" || print_warning "PostgreSQL client installation skipped"
else
    print_success "PostgreSQL client already installed"
fi

# Install Python3 & pip for pgcli (optional)
if ! command -v python3 &> /dev/null; then
    print_info "Installing Python3..."
    if command -v apt-get &> /dev/null; then
        apt-get install -y python3 python3-pip &> /dev/null
    elif command -v yum &> /dev/null; then
        yum install -y python3 python3-pip &> /dev/null
    fi
fi

# Install pgcli (optional but recommended)
if ! command -v pgcli &> /dev/null && command -v pip3 &> /dev/null; then
    print_info "Installing pgcli (enhanced PostgreSQL CLI)..."
    pip3 install pgcli --quiet 2>/dev/null && print_success "pgcli installed" || print_warning "pgcli installation skipped"
fi

# Install jq for JSON parsing (optional)
if ! command -v jq &> /dev/null; then
    if command -v apt-get &> /dev/null; then
        apt-get install -y jq &> /dev/null
    elif command -v yum &> /dev/null; then
        yum install -y jq &> /dev/null
    fi
fi

# Create useful aliases (will use .env values after loading)
if [ -f "$HOME/.bashrc" ]; then
    if ! grep -q "alias dbprod=" "$HOME/.bashrc" 2>/dev/null; then
        print_info "Creating database aliases..."
        cat >> "$HOME/.bashrc" << 'EOF'

# Database aliases (auto-generated)
alias dbprod='docker exec -it ${APP_NAME:-backend-web-imigrasi}_postgres psql -U ${DB_USER} -d ${DB_NAME}'
alias dblogs='docker-compose -f docker-compose.production.yml logs -f'
alias dbbackup='docker exec ${APP_NAME:-backend-web-imigrasi}_postgres pg_dump -U ${DB_USER} ${DB_NAME} > backup_$(date +%Y%m%d_%H%M%S).sql'
EOF
        print_success "Aliases created! Reload with: source ~/.bashrc"
    fi
fi

echo ""
print_success "Dependencies check complete!"
echo ""

# ===========================================
# STEP 1: CHECK DOCKER
# ===========================================
print_info "Step 1: Checking Docker..."
if ! command -v docker &> /dev/null; then
    print_error "Docker tidak terinstall!"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    print_error "Docker Compose tidak terinstall!"
    exit 1
fi
print_success "Docker dan Docker Compose tersedia"

# 2. Check .env file
print_info "Memeriksa file .env..."
if [ ! -f ".env" ]; then
    print_error ".env file tidak ditemukan!"
    print_info "Copy dari .env.example dan sesuaikan konfigurasi:"
    print_info "cp .env.example .env"
    exit 1
fi
print_success ".env file ditemukan"

# 3. Validate required environment variables
print_info "Validasi environment variables..."
source .env

REQUIRED_VARS=("JWT_SECRET" "DB_USER" "DB_PASSWORD" "DB_NAME")
MISSING_VARS=()

for var in "${REQUIRED_VARS[@]}"; do
    if [ -z "${!var}" ]; then
        MISSING_VARS+=("$var")
    fi
done

if [ ${#MISSING_VARS[@]} -ne 0 ]; then
    print_error "Environment variables berikut belum di-set di .env:"
    for var in "${MISSING_VARS[@]}"; do
        echo "  - $var"
    done
    exit 1
fi
print_success "Environment variables valid"

# 4. Check credentials.json
print_info "Memeriksa credentials.json untuk Gmail..."
if [ ! -f "credentials.json" ]; then
    print_warning "credentials.json tidak ditemukan!"
    print_info "Gmail email akan disable. Untuk enable, tambahkan credentials.json"
else
    print_success "credentials.json ditemukan"
fi

# 5. Setup Gmail Token (jika credentials ada)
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

# 6. Confirmation untuk production
print_warning "⚠️  PRODUCTION DEPLOYMENT ⚠️"
print_warning "Anda akan deploy ke PRODUCTION environment!"
read -p "Lanjutkan? (yes/no): " -r
echo
if [[ ! $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
    print_info "Deployment dibatalkan"
    exit 0
fi

# 7. Backup database (optional tapi recommended)
print_info "Backup database sebelum deployment..."
read -p "Backup database? (Y/n): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Nn]$ ]]; then
    BACKUP_DIR="backups"
    mkdir -p $BACKUP_DIR
    BACKUP_FILE="$BACKUP_DIR/db_backup_$(date +%Y%m%d_%H%M%S).sql"
    
    # Check if postgres container is running
    if docker ps | grep -q "${DB_NAME}_postgres"; then
        print_info "Creating database backup..."
        docker exec ${DB_NAME}_postgres pg_dump -U ${DB_USER} ${DB_NAME} > $BACKUP_FILE 2>/dev/null || true
        
        if [ -f "$BACKUP_FILE" ] && [ -s "$BACKUP_FILE" ]; then
            print_success "Backup tersimpan di: $BACKUP_FILE"
        else
            print_warning "Backup gagal atau container tidak ada (first deployment?)"
            rm -f $BACKUP_FILE
        fi
    else
        print_warning "Container postgres tidak running, skip backup"
    fi
fi

# 8. Stop container yang sedang running (jika ada)
print_info "Menghentikan container yang sedang berjalan..."
docker-compose -f docker-compose.production.yml down 2>/dev/null || true
print_success "Container dihentikan"

# 9. Pull latest images
print_info "Pull latest base images..."
docker-compose -f docker-compose.production.yml pull --ignore-buildable 2>/dev/null || true

# 10. Build aplikasi
print_info "Building aplikasi..."
docker-compose -f docker-compose.production.yml build --no-cache
print_success "Build selesai"

# 11. Start services
print_info "Starting services..."
docker-compose -f docker-compose.production.yml up -d
print_success "Services started"

# 12. Wait for services to be healthy
print_info "Menunggu services siap..."
sleep 10

# Check health
print_info "Checking service health..."
MAX_ATTEMPTS=30
ATTEMPT=0

while [ $ATTEMPT -lt $MAX_ATTEMPTS ]; do
    if docker-compose -f docker-compose.production.yml ps | grep -q "healthy"; then
        print_success "Services healthy!"
        break
    fi
    
    ATTEMPT=$((ATTEMPT+1))
    echo -n "."
    sleep 2
done

if [ $ATTEMPT -eq $MAX_ATTEMPTS ]; then
    print_error "Services tidak healthy setelah 60 detik"
    print_info "Cek logs dengan: docker-compose -f docker-compose.production.yml logs"
    exit 1
fi

# 13. Show running containers
echo ""
print_success "================================================"
print_success "✨ PRODUCTION DEPLOYMENT SELESAI!"
print_success "================================================"
echo ""
print_info "Running containers:"
docker-compose -f docker-compose.production.yml ps
echo ""

# 14. Show connection info
print_info "📋 PRODUCTION INFORMATION:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🌐 API URL        : http://localhost:${APP_PORT:-8080}"
echo "🔍 Health Check   : http://localhost:${APP_PORT:-8080}/v2/health"
echo "🗄️  Database       : ${DB_HOST}:${DB_PORT}"
echo "   - Database     : ${DB_NAME}"
echo "   - User         : ${DB_USER}"
echo "📦 Redis          : localhost:${REDIS_PORT:-6379}"
if [ ! -z "$DOMAIN" ]; then
    echo "🌍 Domain         : ${DOMAIN}"
fi
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# ===========================================
# STEP 15: AUTO RUN MIGRATIONS
# ===========================================
echo ""
print_info "Step 15: Running database migrations..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Wait for database to be ready
print_info "Waiting for database to be ready..."
MAX_WAIT=30
WAIT_COUNT=0
while [ $WAIT_COUNT -lt $MAX_WAIT ]; do
    if docker-compose -f docker-compose.production.yml exec -T postgres pg_isready -U "$DB_USER" -d "$DB_NAME" &> /dev/null; then
        print_success "Database is ready!"
        break
    fi
    WAIT_COUNT=$((WAIT_COUNT+1))
    echo -n "."
    sleep 2
done
echo ""

if [ $WAIT_COUNT -eq $MAX_WAIT ]; then
    print_warning "Database not ready after 60 seconds, skipping migrations"
else
    # Count migration files
    if [ -d "migrations" ]; then
        MIGRATION_COUNT=$(ls -1 migrations/*.sql 2>/dev/null | grep -v "README.md\|template.sql" | wc -l)
        print_info "Found $MIGRATION_COUNT migration files"
        
        # Run migrations via PostgreSQL
        MIGRATED=0
        for migration_file in migrations/*.sql; do
            if [ -f "$migration_file" ]; then
                FILENAME=$(basename "$migration_file")
                
                # Skip non-migration files
                if [[ "$FILENAME" == "README.md" ]] || [[ "$FILENAME" == "template.sql" ]]; then
                    continue
                fi
                
                # Check if migration already executed
                EXECUTED=$(docker-compose -f docker-compose.production.yml exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -tAc "SELECT COUNT(*) FROM migrations WHERE name = '$FILENAME' OR filename = '$FILENAME'" 2>/dev/null || echo "0")
                
                if [ "$EXECUTED" != "0" ]; then
                    continue
                fi
                
                print_info "🔄 Running $FILENAME..."
                
                # Execute migration
                if docker-compose -f docker-compose.production.yml exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -f "/docker-entrypoint-initdb.d/$FILENAME" &> /dev/null; then
                    # Record migration
                    docker-compose -f docker-compose.production.yml exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -c "INSERT INTO migrations (name, filename, executed_at) VALUES ('$FILENAME', '$FILENAME', NOW()) ON CONFLICT (name) DO NOTHING" &> /dev/null || true
                    MIGRATED=$((MIGRATED+1))
                fi
            fi
        done
        
        if [ $MIGRATED -gt 0 ]; then
            print_success "$MIGRATED new migrations executed"
        else
            print_success "All migrations already up to date"
        fi
        
        # Show migration count
        TOTAL_MIGRATED=$(docker-compose -f docker-compose.production.yml exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -tAc "SELECT COUNT(*) FROM migrations" 2>/dev/null || echo "0")
        print_info "Total migrations in database: $TOTAL_MIGRATED"
        
        # Show table count
        TABLE_COUNT=$(docker-compose -f docker-compose.production.yml exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -tAc "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public'" 2>/dev/null || echo "0")
        print_success "Database has $TABLE_COUNT tables"
    else
        print_warning "Migrations folder not found, skipping"
    fi
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# 16. Useful commands
echo ""
print_info "📝 USEFUL COMMANDS:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Connect DB      : docker exec -it ${DB_NAME}_postgres psql -U $DB_USER -d $DB_NAME"
echo "                  atau ketik: dbprod (setelah reload bashrc)"
echo "View logs       : docker-compose -f docker-compose.production.yml logs -f"
echo "View app logs   : docker-compose -f docker-compose.production.yml logs -f app"
echo "View DB logs    : docker-compose -f docker-compose.production.yml logs -f postgres"
echo "Stop services   : docker-compose -f docker-compose.production.yml down"
echo "Restart app     : docker-compose -f docker-compose.production.yml restart app"
echo "Backup DB       : docker exec ${DB_NAME}_postgres pg_dump -U $DB_USER $DB_NAME > backup.sql"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

print_success "Deployment production selesai! 🎉"
print_warning "Jangan lupa monitor logs dan health check!"
print_info "Reload aliases dengan: source ~/.bashrc"

