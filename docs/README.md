# 🚀 Backend Web Imigrasi API v2 - Postman Collection

Collection Postman yang komprehensif untuk Backend Web Imigrasi API v2 dengan sistem external authentication dan integrasi social media cronjobs.

## 📋 **Perubahan Mayor dari Versi Sebelumnya**

### 🔄 **URL Structure Changes**
- **Sebelumnya**: `/api/v2/...`
- **Sekarang**: `/v2/...` (langsung tanpa `/api` prefix)

### 🔐 **Authentication System Changes**
- **Sebelumnya**: Internal authentication dengan register/login
- **Sekarang**: **External Authentication Only**
- Tidak ada endpoint register/login internal
- Semua endpoint yang memerlukan autentikasi menggunakan external token

### 🆕 **New Features**
- **Cronjob System**: Manual trigger endpoints untuk social media scraping
- **Social Media Integration**: Instagram, Twitter, Facebook, TikTok posts
- **External Auth Testing**: Dedicated endpoints untuk testing external auth

## 📁 **Collection Structure**

### 1. 🏥 **Health & System**
- `GET /` - API Root Information
- `GET /v2/version` - API Version Information  
- `GET /v2/health` - Health Check
- `HEAD /v2/health` - Health Check (HEAD method)

### 2. 🔐 **External Authentication**
- `GET /v2/external-auth-test` - Public auth test (tidak perlu token)
- `GET /v2/external-auth-test` - Protected auth test (perlu external token)
- Unauthorized access tests
- Invalid token tests

### 3. 📱 **Social Media Integration** ⭐ **NEW**
#### **Social Posts (Public)**
- `GET /v2/instagram-posts` - Get Instagram posts
- `GET /v2/twitter-posts` - Get Twitter posts  
- `GET /v2/facebook-posts` - Get Facebook posts
- `GET /v2/tiktok-posts` - Get TikTok posts

#### **Manual Update (Cronjob Triggers)** ⭐ **NEW**
- `GET /v2/admin/manual-update-facebook-posts` - Trigger Facebook scraping
- `GET /v2/admin/manual-update-twitter-posts` - Trigger Twitter scraping
- `GET /v2/admin/manual-update-instagram-posts` - Trigger Instagram scraping
- `GET /v2/admin/manual-update-tiktok-posts` - Trigger TikTok scraping

### 4. 🎨 **Branding Settings**
- `GET /v2/branding` - Get branding settings (public)
- `POST /v2/admin/branding` - Update branding settings (admin)

### 5. 🛂 **Passport API Settings**
- `GET /v2/pasport` - Get passport API settings (public)
- `PUT /v2/admin/pasport` - Update passport API settings (admin)

### 6. 🔧 **Service Applications**
- `GET /v2/services` - Get active services (public)
- `POST /v2/admin/services` - Create service (admin)

### 7. 📰 **Press Releases**
- `GET /v2/press-releases` - Get press releases (public)
- `GET /v2/press-releases/{id}` - Get press release by ID (public)

### 8. 📄 **Page Sections**
- `GET /v2/page-sections` - Get active page sections (public)

### 9. 🧪 **Edge Cases & Error Handling**
- Non-existent endpoint test
- Unauthorized access test
- Rate limit test

## 🔧 **Setup Instructions**

### 1. **Import Collection**
```bash
# Import file berikut ke Postman:
docs/postman/POSTMAN.json
```

### 2. **Environment Variables**
Set up environment variables berikut:

| Variable | Value | Description |
|----------|-------|-------------|
| `baseUrl` | `http://localhost:8080` | Base URL server |
| `externalAccessToken` | `your_external_token` | External authentication token |

### 3. **Getting External Token**
Aplikasi ini menggunakan external authentication system. Anda perlu:
1. Mendapatkan token dari external auth provider
2. Set token tersebut di variable `externalAccessToken`
3. Token ini akan digunakan untuk semua protected endpoints

## 🎯 **Testing Strategy**

### **Public Endpoints**
Test tanpa authentication token:
- Health checks
- Branding settings
- Passport API settings  
- Service applications
- Press releases
- Page sections
- Social media posts

### **Protected Endpoints (Admin)**
Perlu external token dengan role ADMIN:
- Manual cronjob triggers
- Admin branding updates
- Admin passport settings
- Service creation/management

### **Authentication Tests**
- External auth test (public vs protected)
- Unauthorized access handling
- Invalid token handling

## 📊 **Global Test Scripts**

Collection ini dilengkapi dengan global test scripts yang secara otomatis:

### **Pre-request Scripts**
- Log request URL untuk debugging
- Tracking response time
- Menambahkan X-API-Version header

### **Test Scripts**
- Validasi content-type header
- Validasi struktur response standard
- Performance monitoring (response time < 5s)
- Security headers validation

## 🚦 **Rate Limiting**

API ini memiliki rate limiting:
- **100 requests per minute per IP**
- Test "Rate Limit Test" dapat digunakan untuk monitoring

## 🔍 **Error Handling**

Collection mencakup test untuk:
- HTTP 404 (endpoint tidak ada)
- HTTP 401 (unauthorized) 
- HTTP 403 (forbidden)
- HTTP 405 (method not allowed)
- Malformed JSON handling

## 📝 **Response Structure**

Semua successful responses mengikuti struktur standard:
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {
    // Response data
  }
}
```

Error responses:
```json
{
  "success": false,
  "message": "Error description",
  "error": "Error details"
}
```

## 🆕 **Cronjob System**

### **Manual Triggers**
Endpoint baru untuk manual trigger social media scraping:
- Facebook: `/v2/admin/manual-update-facebook-posts`
- Twitter: `/v2/admin/manual-update-twitter-posts`  
- Instagram: `/v2/admin/manual-update-instagram-posts`
- TikTok: `/v2/admin/manual-update-tiktok-posts`

### **Response Format**
```json
{
  "message": "Facebook scraping job triggered successfully",
  "status": "triggered"
}
```

## 🔒 **Security Notes**

1. **External Authentication**: Pastikan external token valid dan memiliki role yang sesuai
2. **Rate Limiting**: Monitor usage untuk menghindari rate limit
3. **HTTPS**: Untuk production, gunakan HTTPS
4. **Token Security**: Jangan commit token ke version control

## 🐛 **Troubleshooting**

### **Common Issues**

**401 Unauthorized**
- Pastikan external token valid
- Check token expiry
- Verify token format (Bearer token)

**403 Forbidden**  
- Check user role (admin required untuk protected endpoints)
- Verify token permissions

**404 Not Found**
- Check endpoint URL (pastikan menggunakan `/v2/` bukan `/api/v2/`)
- Verify HTTP method

**Rate Limited**
- Wait atau gunakan different IP
- Implement retry with backoff

## 📚 **Documentation**

Untuk detail lebih lanjut:
- [CRONJOB.md](../CRONJOB.md) - Dokumentasi sistem cronjob
- [README.md](../../README.md) - Dokumentasi utama project

## 🤝 **Contributing**

Untuk menambah test cases baru:
1. Follow struktur folder yang ada
2. Tambahkan appropriate test scripts
3. Update documentation ini
