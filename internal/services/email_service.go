package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	"backend-go-chi/internal/models"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// EmailServiceInterface defines email service methods
type EmailServiceInterface interface {
	SendNewApplicationNotification(application *models.SatuApplicationInternship) error
	SendRejectionEmail(application *models.SatuApplicationInternship, baseUrl string) error
	SendUpdatedApplicationNotification(application *models.SatuApplicationInternship) error
	SendAcceptanceEmail(application *models.SatuApplicationInternship) error
	SendApplicationConfirmationEmail(application *models.SatuApplicationInternship) error

	// SATU KAIN email methods
	SendKainCreationNotification(kain *models.SatuKain) error
	SendKainCreationConfirmation(kain *models.SatuKain) error
	SendKainUpdateWithLetter(kain *models.SatuKain) error

	// SATU BUTTON email methods
	SendButtonCreationNotification(button *models.SatuButton) error
	SendButtonCreationConfirmation(button *models.SatuButton) error

	// Health check method
	HealthCheck() error
}

// EmailService implements EmailServiceInterface
type EmailService struct {
	gmailService *gmail.Service
	adminEmail   string
}

// NewEmailService creates a new email service
func NewEmailService(credentialsPath, tokenPath, adminEmail string) (EmailServiceInterface, error) {
	ctx := context.Background()

	// Baca kredensial dari file JSON
	b, err := ioutil.ReadFile(credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("tidak bisa baca credentials.json: %v", err)
	}

	// Konfigurasi OAuth2 Gmail
	config, err := google.ConfigFromJSON(b, gmail.GmailSendScope, gmail.GmailReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("tidak bisa parse credentials.json: %v", err)
	}

	// Coba ambil token dari file
	tok, err := tokenFromFile(tokenPath)
	if err != nil {
		return nil, fmt.Errorf("tidak bisa ambil token dari file, jalankan gmail.go terlebih dahulu untuk generate token: %v", err)
	}

	client := config.Client(ctx, tok)

	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("tidak bisa buat Gmail client: %v", err)
	}

	return &EmailService{
		gmailService: srv,
		adminEmail:   adminEmail,
	}, nil
}

// SendNewApplicationNotification sends email to admin when user creates new application
func (s *EmailService) SendNewApplicationNotification(application *models.SatuApplicationInternship) error {
	subject := "Lamaran Magang Baru - SATU Application Internship"

	body := fmt.Sprintf(`
		<h2>Lamaran Magang Baru</h2>
		<p>Berikut adalah detail lamaran magang baru yang telah diajukan:</p>

		<h3>Informasi Pemohon:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
			<li><strong>Nomor KTP:</strong> %s</li>
		</ul>

		<h3>Informasi Pendidikan:</h3>
		<ul>
			<li><strong>Universitas:</strong> %s</li>
			<li><strong>Jurusan:</strong> %s</li>
			<li><strong>Posisi yang Dilamar:</strong> %s</li>
		</ul>

		<h3>Periode Magang:</h3>
		<ul>
			<li><strong>Tanggal Mulai:</strong> %s</li>
			<li><strong>Tanggal Selesai:</strong> %s</li>
			<li><strong>Tanggal Lamaran:</strong> %s</li>
		</ul>

		<p>Silakan login ke dashboard admin untuk melihat detail lengkap dan mengelola lamaran ini.</p>
	`,
		application.FullName,
		application.Email,
		application.WhatsAppNumber,
		application.IDCardNumber,
		application.UniversityName,
		application.Major,
		application.AppliedPosition,
		application.InternshipStartDate.Format("02 January 2006"),
		application.InternshipEndDate.Format("02 January 2006"),
		application.ApplicationDate.Format("02 January 2006"),
	)

	return s.sendEmail(s.adminEmail, s.adminEmail, subject, body)
}

// SendRejectionEmail sends rejection email to user with notes and review link
func (s *EmailService) SendRejectionEmail(application *models.SatuApplicationInternship, baseUrl string) error {
	subject := "Status Lamaran Magang - SATU Application Internship"

	notes := ""
	if application.Notes != nil {
		notes = *application.Notes
	}

	reviewLink := fmt.Sprintf("%s/v2/internship-applications/%d", baseUrl, application.ID)

	body := fmt.Sprintf(`
		<h2>Status Lamaran Magang</h2>
		<p>Terima kasih telah mengajukan lamaran magang di Kantor Imigrasi Soekarno-Hatta.</p>

		<p><strong>Status:</strong> <span style="color: #dc3545;">Ditolak</span></p>

		<h3>Catatan:</h3>
		<p>%s</p>

		<h3>Tindakan yang Diperlukan:</h3>
		<p>Anda dapat memperbaiki dan mengajukan kembali lamaran Anda dengan mengklik link di bawah ini:</p>
		<p><a href="%s" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Perbaiki Lamaran</a></p>

		<h3>Informasi Lamaran:</h3>
		<ul>
			<li><strong>Nama:</strong> %s</li>
			<li><strong>Universitas:</strong> %s</li>
			<li><strong>Jurusan:</strong> %s</li>
			<li><strong>Posisi yang Dilamar:</strong> %s</li>
		</ul>

		<p>Jika Anda memiliki pertanyaan, jangan ragu untuk menghubungi kami.</p>
	`,
		notes,
		reviewLink,
		application.FullName,
		application.UniversityName,
		application.Major,
		application.AppliedPosition,
	)

	return s.sendEmail(s.adminEmail, application.Email, subject, body)
}

// SendUpdatedApplicationNotification sends email to admin when user updates rejected application
func (s *EmailService) SendUpdatedApplicationNotification(application *models.SatuApplicationInternship) error {
	subject := "Lamaran Magang Diperbarui - SATU Application Internship"

	body := fmt.Sprintf(`
		<h2>Lamaran Magang Diperbarui</h2>
		<p>Lamaran magang yang sebelumnya ditolak telah diperbarui oleh pemohon:</p>

		<h3>Informasi Pemohon:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
			<li><strong>Nomor KTP:</strong> %s</li>
		</ul>

		<h3>Informasi Pendidikan:</h3>
		<ul>
			<li><strong>Universitas:</strong> %s</li>
			<li><strong>Jurusan:</strong> %s</li>
			<li><strong>Posisi yang Dilamar:</strong> %s</li>
		</ul>

		<h3>Periode Magang:</h3>
		<ul>
			<li><strong>Tanggal Mulai:</strong> %s</li>
			<li><strong>Tanggal Selesai:</strong> %s</li>
		</ul>

		<h3>Catatan Penolakan Sebelumnya:</h3>
		<p>%s</p>

		<p>Silakan login ke dashboard admin untuk meninjau kembali lamaran yang telah diperbarui.</p>
	`,
		application.FullName,
		application.Email,
		application.WhatsAppNumber,
		application.IDCardNumber,
		application.UniversityName,
		application.Major,
		application.AppliedPosition,
		application.InternshipStartDate.Format("02 January 2006"),
		application.InternshipEndDate.Format("02 January 2006"),
		func() string {
			if application.Notes != nil {
				return *application.Notes
			}
			return "Tidak ada catatan"
		}(),
	)

	return s.sendEmail(s.adminEmail, s.adminEmail, subject, body)
}

// SendAcceptanceEmail sends acceptance email to user with attachment
func (s *EmailService) SendAcceptanceEmail(application *models.SatuApplicationInternship) error {
	subject := "Selamat! Lamaran Magang Diterima - SATU Application Internship"

	body := fmt.Sprintf(`
		<h2>Selamat! Lamaran Magang Diterima</h2>
		<p>Selamat kepada %s, lamaran magang Anda di Kantor Imigrasi Soekarno-Hatta telah <span style="color: #28a745;"><strong>DITERIMA</strong></span>.</p>

		<h3>Detail Magang:</h3>
		<ul>
			<li><strong>Posisi:</strong> %s</li>
			<li><strong>Periode:</strong> %s - %s</li>
			<li><strong>Universitas:</strong> %s</li>
			<li><strong>Jurusan:</strong> %s</li>
		</ul>

		<p>Surat penerimaan magang telah terlampir dalam email ini. Harap membaca dan mengikuti instruksi yang terdapat dalam surat tersebut.</p>

		<h3>Lanjutan:</h3>
		<ul>
			<li>Simpan surat penerimaan sebagai bukti</li>
			<li>Ikuti semua prosedur yang tertera dalam surat</li>
			<li>Hubungi kami jika ada pertanyaan</li>
		</ul>

		<p>Kami sangat antusias menyambut Anda bergabung dengan kami!</p>

		<p>Salam,<br>Tim SDM Kantor Imigrasi Soekarno-Hatta</p>
	`,
		application.FullName,
		application.AppliedPosition,
		application.InternshipStartDate.Format("02 January 2006"),
		application.InternshipEndDate.Format("02 January 2006"),
		application.UniversityName,
		application.Major,
	)

	// Send email with attachment if acceptance letter exists
	if application.InternshipAcceptanceLetterPath != nil && *application.InternshipAcceptanceLetterPath != "" {
		return s.sendEmailWithAttachment(s.adminEmail, application.Email, subject, body, *application.InternshipAcceptanceLetterPath)
	}

	return s.sendEmail(s.adminEmail, application.Email, subject, body)
}

// SendApplicationConfirmationEmail sends confirmation email to user when they create or update application
func (s *EmailService) SendApplicationConfirmationEmail(application *models.SatuApplicationInternship) error {
	subject := "Terima Kasih! Lamaran Magang Anda Telah Diterima - SATU Application Internship"

	body := fmt.Sprintf(`
		<h2>Terima Kasih atas Lamaran Anda</h2>
		<p>Terima kasih telah mengajukan lamaran magang di Kantor Imigrasi Soekarno-Hatta. Kami sangat menghargai minat Anda untuk bergabung dengan kami.</p>

		<h3>Detail Lamaran Anda:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
			<li><strong>Universitas:</strong> %s</li>
			<li><strong>Jurusan:</strong> %s</li>
			<li><strong>Posisi yang Dilamar:</strong> %s</li>
			<li><strong>Periode Magang:</strong> %s - %s</li>
		</ul>

		<h3>Lanjutan:</h3>
		<p>Tim kami akan meninjau lamaran Anda dengan cermat. Anda akan menerima email pemberitahuan mengenai status lamaran Anda dalam waktu dekat.</p>

		<p>Proses review biasanya memakan waktu 3-5 hari kerja. Jika Anda memiliki pertanyaan atau perlu informasi lebih lanjut, jangan ragu untuk menghubungi kami.</p>

		<p>Kami sangat antusias menyambut Anda bergabung dengan kami!</p>

		<p>Salam,<br>Tim SDM Kantor Imigrasi Soekarno-Hatta</p>

		<hr>
		<p style="font-size: 12px; color: #666;">Email ini dikirimkan otomatis. Mohon tidak membalas email ini.</p>
	`,
		application.FullName,
		application.Email,
		application.WhatsAppNumber,
		application.UniversityName,
		application.Major,
		application.AppliedPosition,
		application.InternshipStartDate.Format("02 January 2006"),
		application.InternshipEndDate.Format("02 January 2006"),
	)

	return s.sendEmail(s.adminEmail, application.Email, subject, body)
}

// SendKainCreationNotification sends email to admin when user creates new KAIN request
func (s *EmailService) SendKainCreationNotification(kain *models.SatuKain) error {
	subject := "Permohonan KAIN Baru - SATU KAIN"

	body := fmt.Sprintf(`
		<h2>Permohonan KAIN Baru</h2>
		<p>Berikut adalah detail permohonan KAIN baru yang telah diajukan:</p>

		<h3>Informasi Pemohon:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Perusahaan:</strong> %s</li>
			<li><strong>Jabatan:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
		</ul>

		<h3>Detail Permohonan:</h3>
		<ul>
			<li><strong>Alasan Permohonan:</strong> %s</li>
			<li><strong>Alamat Perusahaan:</strong> %s</li>
			<li><strong>Tanggal Permohonan:</strong> %s</li>
		</ul>

		<p>Silakan login ke dashboard admin untuk melihat detail lengkap dan mengelola permohonan ini.</p>
	`,
		kain.FullName,
		kain.Company,
		kain.Position,
		kain.Email,
		kain.WhatsAppNumber,
		kain.Reason,
		kain.CompanyAddress,
		kain.CreatedAt.Format("02 January 2006"),
	)

	return s.sendEmail(s.adminEmail, s.adminEmail, subject, body)
}

// SendKainCreationConfirmation sends confirmation email to user when they create KAIN request
func (s *EmailService) SendKainCreationConfirmation(kain *models.SatuKain) error {
	subject := "Terima Kasih! Permohonan KAIN Anda Telah Diterima - SATU KAIN"

	body := fmt.Sprintf(`
		<h2>Terima Kasih atas Permohonan Anda</h2>
		<p>Terima kasih telah mengajukan permohonan Kode Area Internasional (KAIN) di Kantor Imigrasi Soekarno-Hatta. Kami sangat menghargai kepercayaan Anda.</p>

		<h3>Detail Permohonan Anda:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Perusahaan:</strong> %s</li>
			<li><strong>Jabatan:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
			<li><strong>Alasan Permohonan:</strong> %s</li>
			<li><strong>Alamat Perusahaan:</strong> %s</li>
			<li><strong>Tanggal Permohonan:</strong> %s</li>
		</ul>

		<h3>Lanjutan:</h3>
		<p>Tim kami akan memproses permohonan Anda dengan cermat. Anda akan menerima email pemberitahuan mengenai status permohonan Anda dalam waktu dekat.</p>

		<p>Proses review biasanya memakan waktu 3-5 hari kerja. Jika Anda memiliki pertanyaan atau perlu informasi lebih lanjut, jangan ragu untuk menghubungi kami.</p>

		<p>Harap menunggu informasi selanjutnya dari kami.</p>

		<p>Salam,<br>Tim Kode Area Internasional Kantor Imigrasi Soekarno-Hatta</p>

		<hr>
		<p style="font-size: 12px; color: #666;">Email ini dikirimkan otomatis. Mohon tidak membalas email ini.</p>
	`,
		kain.FullName,
		kain.Company,
		kain.Position,
		kain.Email,
		kain.WhatsAppNumber,
		kain.Reason,
		kain.CompanyAddress,
		kain.CreatedAt.Format("02 January 2006"),
	)

	return s.sendEmail(s.adminEmail, kain.Email, subject, body)
}

// SendKainUpdateWithLetter sends email to user with KAIN letter attachment
func (s *EmailService) SendKainUpdateWithLetter(kain *models.SatuKain) error {
	subject := "Permohonan KAIN Telah Disetujui - SATU KAIN"

	body := fmt.Sprintf(`
		<h2>Permohonan KAIN Telah Disetujui</h2>
		<p>Selamat kepada %s, permohonan Kode Area Internasional (KAIN) Anda di Kantor Imigrasi Soekarno-Hatta telah <span style="color: #28a745;"><strong>DISETUJUI</strong></span>.</p>

		<h3>Detail Permohonan:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Perusahaan:</strong> %s</li>
			<li><strong>Jabatan:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>Alasan Permohonan:</strong> %s</li>
		</ul>

		<p>Surat KAIN telah terlampir dalam email ini. Harap membaca dan mengikuti instruksi yang terdapat dalam surat tersebut.</p>

		<h3>Lanjutan:</h3>
		<ul>
			<li>Simpan surat KAIN sebagai bukti</li>
			<li>Ikuti semua prosedur yang tertera dalam surat</li>
			<li>Hubungi kami jika ada pertanyaan</li>
		</ul>

		<p>Salam,<br>Tim Kode Area Internasional Kantor Imigrasi Soekarno-Hatta</p>
	`,
		kain.FullName,
		kain.FullName,
		kain.Company,
		kain.Position,
		kain.Email,
		kain.Reason,
	)

	// Send email with attachment if KAIN letter exists
	if kain.KainLetterFilePath != nil && *kain.KainLetterFilePath != "" {
		return s.sendEmailWithAttachment(s.adminEmail, kain.Email, subject, body, *kain.KainLetterFilePath)
	}

	return s.sendEmail(s.adminEmail, kain.Email, subject, body)
}

// SendButtonCreationNotification sends email to admin when user creates new BUTTON request
func (s *EmailService) SendButtonCreationNotification(button *models.SatuButton) error {
	subject := "Pengunjung Baru Buku Tamu Soetta Online (BUTTON)"

	body := fmt.Sprintf(`
		<h2>Pengunjung Baru Buku Tamu Soetta Online</h2>
		<p>Berikut adalah detail pengunjung baru yang telah mendaftar di Buku Tamu Soetta Online (BUTTON):</p>

		<h3>Informasi Pengunjung:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
		</ul>

		<h3>Detail Kunjungan:</h3>
		<ul>
			<li><strong>Tanggal Kunjungan:</strong> %s</li>
			<li><strong>Tujuan Kunjungan:</strong> %s</li>
			<li><strong>Asal:</strong> %s</li>
			<li><strong>Alamat:</strong> %s</li>
			<li><strong>Catatan/Kebutuhan:</strong> %s</li>
		</ul>

		<p>Silakan login ke dashboard admin untuk melihat detail lengkap dan mengelola data pengunjung ini.</p>
	`,
		button.Nama,
		button.Email,
		button.WhatsAppNumber,
		button.ApplicationDate.Format("02 January 2006"),
		button.IntendedRecipient,
		button.Origin,
		button.Address,
		button.NeedsNotes,
	)

	return s.sendEmail(s.adminEmail, s.adminEmail, subject, body)
}

// SendButtonCreationConfirmation sends confirmation email to user when they create BUTTON request
func (s *EmailService) SendButtonCreationConfirmation(button *models.SatuButton) error {
	subject := "Terima Kasih! Pendaftaran Buku Tamu Soetta Online Berhasil"

	body := fmt.Sprintf(`
		<h2>Selamat Datang di Buku Tamu Soetta Online</h2>
		<p>Terima kasih telah mendaftar di Buku Tamu Soetta Online (BUTTON) Kantor Imigrasi Soekarno-Hatta. Kami sangat menghargai kunjungan Anda.</p>

		<h3>Detail Pendaftaran Anda:</h3>
		<ul>
			<li><strong>Nama Lengkap:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>No. WhatsApp:</strong> %s</li>
			<li><strong>Tanggal Kunjungan:</strong> %s</li>
			<li><strong>Tujuan Kunjungan:</strong> %s</li>
			<li><strong>Asal:</strong> %s</li>
			<li><strong>Alamat:</strong> %s</li>
			<li><strong>Catatan/Kebutuhan:</strong> %s</li>
		</ul>

		<h3>Informasi Selanjutnya:</h3>
		<p>Data kunjungan Anda telah tersimpan dalam sistem kami. Jika ada kebutuhan khusus yang Anda sampaikan, tim kami akan segera menghubungi Anda untuk tindak lanjut lebih lanjut.</p>

		<p>Jika Anda memiliki pertanyaan atau membutuhkan bantuan selama kunjungan, jangan ragu untuk menghubungi kami.</p>

		<p>Kami berharap Anda mendapatkan pengalaman terbaik selama di Kantor Imigrasi Soekarno-Hatta.</p>

		<p>Salam,<br>Tim Layanan Kantor Imigrasi Soekarno-Hatta</p>

		<hr>
		<p style="font-size: 12px; color: #666;">Email ini dikirimkan otomatis. Mohon tidak membalas email ini.</p>
	`,
		button.Nama,
		button.Email,
		button.WhatsAppNumber,
		button.ApplicationDate.Format("02 January 2006"),
		button.IntendedRecipient,
		button.Origin,
		button.Address,
		button.NeedsNotes,
	)

	return s.sendEmail(s.adminEmail, button.Email, subject, body)
}

// sendEmail sends a basic email without attachment
func (s *EmailService) sendEmail(from, to, subject, body string) error {
	// Create email message
	message := []byte(fmt.Sprintf(
		"From: \"Kantor Imigrasi Soekarno-Hatta\" <%s>\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n\r\n"+
			"%s",
		from, to, subject, body,
	))

	// Create Gmail message
	var gMessage gmail.Message
	gMessage.Raw = base64.URLEncoding.EncodeToString(message)

	// Send email
	_, err := s.gmailService.Users.Messages.Send("me", &gMessage).Do()
	if err != nil {
		return fmt.Errorf("gagal kirim email: %v", err)
	}

	log.Printf("✅ Email berhasil dikirim ke %s dengan subject: %s", to, subject)
	return nil
}

// sendEmailWithAttachment sends email with attachment
func (s *EmailService) sendEmailWithAttachment(from, to, subject, body, attachmentPath string) error {
	// Log the original path for debugging
	log.Printf("DEBUG: Attempting to send attachment with path: %s", attachmentPath)

	// Handle different path formats
	var pathsToTry []string

	// If path starts with /, it's already an absolute path from root
	if strings.HasPrefix(attachmentPath, "/") {
		// Try both with and without leading slash
		pathsToTry = append(pathsToTry, attachmentPath)           // Try with leading slash
		pathsToTry = append(pathsToTry, attachmentPath[1:])      // Try without leading slash
	} else {
		// If it's a relative path, try different formats
		pathsToTry = append(pathsToTry, "./"+attachmentPath)    // Try with ./
		pathsToTry = append(pathsToTry, attachmentPath)         // Try as-is
	}

	// Try to read the file from each possible path
	var attachmentData []byte
	var err error
	var successfulPath string

	for _, path := range pathsToTry {
		log.Printf("DEBUG: Trying to read file from path: %s", path)
		attachmentData, err = ioutil.ReadFile(path)
		if err == nil {
			successfulPath = path
			log.Printf("DEBUG: Successfully read file from path: %s", successfulPath)
			break
		}
	}

	// If still can't read the file, log and fallback
	if err != nil {
		log.Printf("Warning: Tidak bisa baca file lampiran %s (tried paths: %v): %v", attachmentPath, pathsToTry, err)
		// Fallback to send email without attachment
		return s.sendEmail(from, to, subject, body)
	}

	filename := filepath.Base(successfulPath)
	mimeType := getMimeType(filename)

	// Create boundary for multipart message
	boundary := "boundary_" + fmt.Sprintf("%d", len(body))

	// Create multipart message with attachment
	message := []byte(fmt.Sprintf(
		"From: \"Kantor Imigrasi Soekarno-Hatta\" <%s>\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: multipart/mixed; boundary=\"%s\"\r\n\r\n"+
			"--%s\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n\r\n"+
			"%s\r\n\r\n"+
			"--%s\r\n"+
			"Content-Type: %s; name=\"%s\"\r\n"+
			"Content-Transfer-Encoding: base64\r\n"+
			"Content-Disposition: attachment; filename=\"%s\"\r\n\r\n"+
			"%s\r\n\r\n"+
			"--%s--",
		from, to, subject, boundary, boundary, body, boundary, mimeType, filename, filename,
			base64.StdEncoding.EncodeToString(attachmentData), boundary,
	))

	// Create Gmail message
	var gMessage gmail.Message
	gMessage.Raw = base64.URLEncoding.EncodeToString(message)

	// Send email
	_, err = s.gmailService.Users.Messages.Send("me", &gMessage).Do()
	if err != nil {
		return fmt.Errorf("gagal kirim email dengan lampiran: %v", err)
	}

	log.Printf("✅ Email dengan lampiran berhasil dikirim ke %s dengan subject: %s", to, subject)
	return nil
}

// tokenFromFile gets token from file
func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}


// getMimeType returns MIME type based on file extension
func getMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".doc", ".docx":
		return "application/msword"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

// HealthCheck checks if the Gmail service is working properly
func (s *EmailService) HealthCheck() error {
	log.Printf("🔍 [EMAIL HEALTH CHECK] Starting email service health check...")

	if s.gmailService == nil {
		log.Printf("❌ [EMAIL HEALTH CHECK] Gmail service is not initialized")
		return fmt.Errorf("gmail service is not initialized")
	}

	log.Printf("🔍 [EMAIL HEALTH CHECK] Testing Gmail API connection...")
	// Test the service by getting user profile
	profile, err := s.gmailService.Users.GetProfile("me").Do()
	if err != nil {
		log.Printf("❌ [EMAIL HEALTH CHECK] Gmail API health check failed: %v", err)
		return fmt.Errorf("gmail service health check failed: %v", err)
	}

	log.Printf("✅ [EMAIL HEALTH CHECK] Gmail API health check passed")
	log.Printf("✅ [EMAIL HEALTH CHECK] Connected as: %s (%s)", profile.EmailAddress, profile.MessagesTotal)
	return nil
}

// DummyEmailService is a fallback email service that logs instead of sending emails
type DummyEmailService struct{}

// NewDummyEmailService creates a new dummy email service
func NewDummyEmailService() *DummyEmailService {
	return &DummyEmailService{}
}

// SendNewApplicationNotification logs instead of sending email
func (s *DummyEmailService) SendNewApplicationNotification(application *models.SatuApplicationInternship) error {
	log.Printf("[DUMMY EMAIL] New application notification for: %s (%s)", application.FullName, application.Email)
	return nil
}

// SendRejectionEmail logs instead of sending email
func (s *DummyEmailService) SendRejectionEmail(application *models.SatuApplicationInternship, baseUrl string) error {
	log.Printf("[DUMMY EMAIL] Rejection email sent to: %s with review link: %s/v2/internship-applications/%d", application.Email, baseUrl, application.ID)
	return nil
}

// SendUpdatedApplicationNotification logs instead of sending email
func (s *DummyEmailService) SendUpdatedApplicationNotification(application *models.SatuApplicationInternship) error {
	log.Printf("[DUMMY EMAIL] Updated application notification for: %s (%s)", application.FullName, application.Email)
	return nil
}

// SendAcceptanceEmail logs instead of sending email
func (s *DummyEmailService) SendAcceptanceEmail(application *models.SatuApplicationInternship) error {
	log.Printf("[DUMMY EMAIL] Acceptance email sent to: %s", application.Email)
	return nil
}

// SendApplicationConfirmationEmail logs instead of sending email
func (s *DummyEmailService) SendApplicationConfirmationEmail(application *models.SatuApplicationInternship) error {
	log.Printf("[DUMMY EMAIL] Application confirmation email sent to: %s", application.Email)
	return nil
}

// SendKainCreationNotification logs instead of sending email
func (s *DummyEmailService) SendKainCreationNotification(kain *models.SatuKain) error {
	log.Printf("[DUMMY EMAIL] KAIN creation notification for: %s (%s)", kain.FullName, kain.Email)
	return nil
}

// SendKainCreationConfirmation logs instead of sending email
func (s *DummyEmailService) SendKainCreationConfirmation(kain *models.SatuKain) error {
	log.Printf("[DUMMY EMAIL] KAIN creation confirmation email sent to: %s", kain.Email)
	return nil
}

// SendKainUpdateWithLetter logs instead of sending email
func (s *DummyEmailService) SendKainUpdateWithLetter(kain *models.SatuKain) error {
	log.Printf("[DUMMY EMAIL] KAIN update with letter email sent to: %s", kain.Email)
	return nil
}

// SendButtonCreationNotification logs instead of sending email
func (s *DummyEmailService) SendButtonCreationNotification(button *models.SatuButton) error {
	log.Printf("[DUMMY EMAIL] Buku Tamu Soetta Online (BUTTON) visitor notification for: %s (%s)", button.Nama, button.Email)
	return nil
}

// SendButtonCreationConfirmation logs instead of sending email
func (s *DummyEmailService) SendButtonCreationConfirmation(button *models.SatuButton) error {
	log.Printf("[DUMMY EMAIL] Buku Tamu Soetta Online (BUTTON) registration confirmation email sent to: %s", button.Email)
	return nil
}

// HealthCheck for dummy email service always returns an error indicating it's not a real service
func (s *DummyEmailService) HealthCheck() error {
	return fmt.Errorf("dummy email service is active - no real email functionality")
}
