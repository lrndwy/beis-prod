# Setup Email Service untuk SATU Application Internship

Email service menggunakan Gmail API untuk mengirim notifikasi otomatis terkait lamaran magang. Berikut adalah langkah-langkah untuk mengatur email service:

## 1. Setup Google Cloud Project dan Gmail API

1. Buka [Google Cloud Console](https://console.cloud.google.com/)
2. Buat project baru atau pilih project yang sudah ada
3. Aktifkan Gmail API:
   - Pilih "APIs & Services" > "Library"
   - Cari "Gmail API" dan klik "Enable"
4. Buat kredensial OAuth2:
   - Pilih "APIs & Services" > "Credentials"
   - Klik "Create Credentials" > "OAuth client ID"
   - Pilih "Desktop app" sebagai application type
   - Beri nama (misal: "SATU Internship Email Service")
   - Klik "Create"
5. Download file JSON kredensial dan simpan sebagai `credentials.json` di root directory project

## 2. Generate Token OAuth2

1. Jalankan file `gmail.go` untuk generate token:
   ```bash
   go run gmail.go
   ```
2. Buka URL yang muncul di browser
3. Login dengan akun Gmail yang akan digunakan untuk mengirim email (satu.soetta@gmail.com)
4. Berikan izin aplikasi
5. Salin kode otorisasi dan paste di terminal
6. Token akan disimpan dalam file `token.json`

## 3. Konfigurasi Environment

Tambahkan variabel berikut di file `.env`:
```env
BASE_URL=http://localhost:3000  # Ganti dengan URL frontend Anda
```

## 4. Fitur Email yang Tersedia

### 1. Notifikasi Lamaran Baru
- **Penerima**: Admin (satu.soetta@gmail.com)
- **Trigger**: Saat user membuat lamaran baru
- **Isi**: Detail lengkap lamaran magang

### 2. Email Penolakan
- **Penerima**: User yang mengajukan lamaran
- **Trigger**: Saat admin menolak lamaran
- **Isi**: Catatan penolakan dan link untuk memperbaiki lamaran

### 3. Notifikasi Pembaruan Lamaran
- **Penerima**: Admin (satu.soetta@gmail.com)
- **Trigger**: Saat user memperbarui lamaran yang ditolak
- **Isi**: Detail lamaran yang diperbarui

### 4. Email Penerimaan
- **Penerima**: User yang lamarannya diterima
- **Trigger**: Saat admin menerima lamaran
- **Isi**: Konfirmasi penerimaan dan lampiran surat penerimaan

## 5. Troubleshooting

### Email tidak terkirim
1. Pastikan file `credentials.json` dan `token.json` ada di root directory
2. Periksa apakah Gmail API sudah diaktifkan
3. Pastikan token OAuth2 masih valid (kadaluarsa setelah 1 jam)
4. Cek log server untuk pesan error

### Token kadaluarsa
Jika token kadaluarsa, jalankan kembali:
```bash
go run gmail.go
```

### Error koneksi Gmail API
1. Pastikan koneksi internet stabil
2. Periksa firewall yang mungkin memblokir akses ke Google API
3. Verifikasi bahwa akun Gmail memiliki izin yang cukup

## 6. Fallback Mode

Jika email service gagal diinisialisasi, server akan menggunakan DummyEmailService yang:
- Mencatat log email seharusnya dikirim
- Tidak memutus proses aplikasi
- Memungkinkan aplikasi berjalan tanpa koneksi Gmail API

Log email akan muncul dengan format:
```
[DUMMY EMAIL] New application notification for: John Doe (john@example.com)
