# Database Migration Guide - Final Mapping

## Overview
Dokumentasi final untuk migrasi database setelah cross-check mendalam. Menggunakan pendekatan hybrid: table existing yang sesuai + table baru untuk design khusus.

## 🎯 **Final Mapping Strategy**

### ✅ **Table Existing yang Digunakan:**

#### 1. **`users`** → **Authentication System**
- **Status**: ✅ DIGUNAKAN LANGSUNG untuk authentication (tidak diubah)
- **Field Existing**: `id`, `role`, `name`, `email`, `phone`, `image`, `password`, `status`, `last_login`, `created_date`, `updated_date`, `reset_password_token`
- **Field Baru**: TIDAK ADA (table existing sudah lengkap)
- **Model Go**: `User` → `users` table

#### 2. **`press_conferences`** → **Press Releases**
- **Status**: ✅ DIGUNAKAN sebagai `press_releases`
- **Field Existing**: `id`, `news_category_id`, `title`, `slug`, `content`, `file_name`, `file_url`, `file_path`, `is_publish`, `publish_date`, `created_date`, `created_by`, `updated_date`, `updated_by`
- **Field Baru**: `image_url`, `updated_at`, `deleted_at`
- **Kategorisasi**: Menggunakan `news_category_id` existing (relasi ke table `news_categories`)
- **Status/Date**: Menggunakan `is_publish` dan `publish_date` existing (tidak menambahkan field baru)
- **PDF Files**: Menggunakan `file_name`, `file_url`, `file_path` existing (tidak menambahkan field baru)
- **Model Go**: `PressRelease` → `press_conferences` table

### 🆕 **Table Baru (Design Khusus):**

#### 1. **`service_applications`** → **Service Applications**
- **Alasan**: Design khusus lebih sesuai dari pada menggunakan `announcements`
- **Field**: `id`, `title`, `description`, `type`, `service_icon`, `is_active`, `publish_at`, `created_by`, `updated_by`, `created_at`, `updated_at`, `deleted_at`
- **Model Go**: `ServiceApplication` → `service_applications` table

#### 2. **`service_application_links`** → **Service Application Links**
- **Alasan**: Design khusus lebih sesuai dari pada menggunakan `related_links`
- **Field**: `id`, `service_application_id`, `url`, `position`, `created_at`, `updated_at`
- **Model Go**: `ServiceApplicationLink` → `service_application_links` table

#### 3. **`branding_settings`** → **Branding Settings**
- **Alasan**: Design khusus lebih sesuai dari pada menggunakan `sliders`
- **Field**: `id`, `logo_file1`, `logo_file2`, `header_color`, `footer_color1`, `footer_color2`, `created_at`, `updated_at`, `deleted_at`
- **Model Go**: `BrandingSettings` → `branding_settings` table

#### 4. **Table Baru Lainnya:**
- `service_application_images` - Multiple images untuk service applications
- `cek_pasport_api` - Pengaturan API passport
- `page_sections` - Bagian halaman website
- `social_accounts` - Akun media sosial
- `social_posts` - Post media sosial (JSONB optimized)
- `social_posts_settings` - Pengaturan sync social media

## 🔄 **Authentication Strategy - FINAL**

### Direct Database Authentication (Primary):
```go
// User model mapped to existing users table
type User struct {
    ID                 uint       `json:"id" gorm:"primaryKey"`
    Role               string     `json:"role" gorm:"not null"`
    Name               string     `json:"name" gorm:"not null;size:50"`
    Email              string     `json:"email" gorm:"not null;uniqueIndex;size:100"`
    Phone              string     `json:"phone,omitempty" gorm:"uniqueIndex;size:15"`
    Image              string     `json:"image,omitempty"`
    Password           string     `json:"-" gorm:"not null;size:100"`
    Status             int        `json:"status" gorm:"not null"`
    LastLogin          *time.Time `json:"last_login,omitempty"`
    CreatedDate        time.Time  `json:"created_date" gorm:"not null"`
    UpdatedDate        *time.Time `json:"updated_date,omitempty"`
    ResetPasswordToken string     `json:"-" gorm:"size:255"`
}

func (User) TableName() string {
    return "users" // existing table
}
```

### Authentication Flow:
1. **Login**: `POST /auth/login` dengan email & password dari table `users`
2. **Session/Token Management**: Menggunakan sistem yang sudah ada di backend existing
3. **User Data**: Ambil data user langsung dari table `users`
4. **External Auth**: Tetap tersedia sebagai additional feature

**Note**: Table `users` tidak diubah sama sekali, menggunakan authentication system yang sudah ada di backend existing.

## 📊 **Model Mapping Summary**

### Table yang Menggunakan Existing:
```go
// PressRelease maps to press_conferences
func (PressRelease) TableName() string {
    return "press_conferences"
}

// User maps to users
func (User) TableName() string {
    return "users"
}
```

### Table yang Menggunakan Design Baru:
```go
// ServiceApplication maps to service_applications (new table)
func (ServiceApplication) TableName() string {
    return "service_applications"
}

// ServiceApplicationLink maps to service_application_links (new table)
func (ServiceApplicationLink) TableName() string {
    return "service_application_links"
}

// BrandingSettings maps to branding_settings (new table)
func (BrandingSettings) TableName() string {
    return "branding_settings"
}
```

## 🛡️ **Migration Safety Features**

### Backward Compatibility:
- **100% compatible** dengan data existing
- Field existing di `users` dan `press_conferences` tetap utuh
- Hanya menambahkan field baru yang bersifat nullable/optional
- UPDATE statement memastikan data consistency

### Data Migration Example:
```sql
-- press_conferences compatibility
UPDATE public.press_conferences
SET
    category = 'government' WHERE category IS NULL,
    is_active = is_publish WHERE is_active IS NULL,
    release_date = publish_date WHERE release_date IS NULL,
    updated_at = COALESCE(updated_date, created_date) WHERE updated_at IS NULL;
```

## 🚀 **Keuntungan Final Mapping**

### 1. **Best of Both Worlds**
- Menggunakan table existing yang sesuai (`users`, `press_conferences`)
- Table baru untuk design yang lebih tepat (`service_applications`, `branding_settings`)
- Tidak memaksakan mapping yang tidak sesuai

### 2. **Authentication Simplified**
- Direct database authentication dengan table `users` existing
- Menggunakan authentication system yang sudah ada
- External auth sebagai optional feature
- No complex user management needed

### 3. **Clean Design**
- ServiceApplication dengan design yang tepat untuk kebutuhan
- BrandingSettings dengan field yang sesuai untuk branding
- No forced mapping ke table yang tidak cocok

### 4. **Performance Optimized**
- Indexes pada semua field yang sering di-query
- JSONB untuk social posts (efficient)
- Triggers untuk auto-update `updated_at`

## 📝 **Implementation Notes**

### Request Models:
```go
// PressReleaseRequest - include news_category_id (existing table requirement)
type PressReleaseRequest struct {
    NewsCategoryID uint      `json:"news_category_id" validate:"required"`
    Title          string    `json:"title" validate:"required,min=1,max=255"`
    Slug           string    `json:"slug" validate:"required,min=1,max=255"`
    Category       string    `json:"category" validate:"required,oneof=business technology government event other"`
    Content        string    `json:"content" validate:"required,min=1"`
    // ... other fields
}

// ServiceApplicationRequest - clean design untuk table baru
type ServiceApplicationRequest struct {
    Title       string     `json:"title" validate:"required,min=1,max=255"`
    Description string     `json:"description" validate:"omitempty"`
    Type        string     `json:"type" validate:"required,oneof=single multiple"`
    // ... other fields
}
```

### API Token Strategy:
```go
// Login endpoint
POST /auth/login
{
    "email": "user@example.com",
    "password": "password123"
}

// Response
{
    "success": true,
    "data": {
        "user": {
            "id": 1,
            "name": "User Name",
            "email": "user@example.com",
            "role": "admin"
        },
        "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
    }
}

// Subsequent requests
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## 🔧 **Migration Steps**

### 1. Backup Database
```bash
pg_dump -h localhost -U username -d database_name > backup_$(date +%Y%m%d_%H%M%S).sql
```

### 2. Run Migration
```bash
psql -h localhost -U username -d database_name -f migrations/migrate.sql
```

### 3. Verify
- Check table structures
- Verify data integrity
- Test authentication flow
- Test API endpoints

## ⚠️ **Important Notes**

### Field Priority:
- **PressRelease**: Gunakan field baru (`image_url`) untuk development baru
- **PressRelease**: Field existing (`news_category_id`, `file_url`, `file_path`, `file_name`, `is_publish`, `publish_date`) untuk compatibility
- **PressRelease**: Kategorisasi menggunakan `news_category_id` (relasi ke table `news_categories`)
- **PressRelease**: Status menggunakan `is_publish` existing, Date menggunakan `publish_date` existing
- **PressRelease**: PDF files menggunakan `file_name`, `file_url`, `file_path` existing
- **ServiceApplication**: Pure new design, no legacy field considerations

### Authentication Strategy:
- **Primary**: Direct database auth dengan table `users` (tidak diubah)
- **Secondary**: External auth sebagai optional feature
- **Session Management**: Menggunakan sistem existing backend
- **User Management**: Built-in dengan table existing (tidak diubah)

### Development Guidelines:
- Always test migration di development environment
- Monitor performance setelah migration
- Use appropriate field berdasarkan context (new vs existing)
- Document API changes jika ada
