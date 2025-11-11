package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// getTokenFromWeb gets token from web browser (interactive)
func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Kunjungi URL ini untuk authorize aplikasi:\n%v\n", authURL)

	var authCode string
	fmt.Print("Masukkan kode dari browser: ")
	fmt.Scan(&authCode)

	tok, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		log.Fatalf("Tidak bisa ambil token: %v", err)
	}
	return tok
}

// getTokenFromEnv creates token from environment variables
func getTokenFromEnv() *oauth2.Token {
	accessToken := os.Getenv("GMAIL_ACCESS_TOKEN")
	refreshToken := os.Getenv("GMAIL_REFRESH_TOKEN")
	tokenType := os.Getenv("GMAIL_TOKEN_TYPE")

	if accessToken == "" || refreshToken == "" || tokenType == "" {
		return nil
	}

	// Parse expiry if provided
	var expiry time.Time
	if expiryStr := os.Getenv("GMAIL_TOKEN_EXPIRY"); expiryStr != "" {
		if parsed, err := time.Parse(time.RFC3339, expiryStr); err == nil {
			expiry = parsed
		}
	}

	return &oauth2.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    tokenType,
		Expiry:       expiry,
	}
}

// saveToken saves token to file
func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("Menyimpan credential ke: %s\n", path)

	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Tidak bisa buat direktori: %v", err)
	}

	f, err := os.Create(path)
	if err != nil {
		log.Fatalf("Tidak bisa buat file token: %v", err)
	}
	defer f.Close()

	tokenData, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		log.Fatalf("Tidak bisa marshal token: %v", err)
	}

	if _, err := f.Write(tokenData); err != nil {
		log.Fatalf("Tidak bisa menulis token: %v", err)
	}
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

// isTokenValid checks if token is valid and not expired
func isTokenValid(tok *oauth2.Token) bool {
	if tok == nil {
		return false
	}

	// Check if token is expired or will expire within 5 minutes
	if tok.Expiry.IsZero() {
		// If no expiry, assume it's valid
		return true
	}

	return tok.Expiry.After(time.Now().Add(5 * time.Minute))
}

// testToken tests if the token works with Gmail API
func testToken(config *oauth2.Config, tok *oauth2.Token) bool {
	ctx := context.Background()
	client := config.Client(ctx, tok)

	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Printf("Gagal membuat Gmail service: %v", err)
		return false
	}

	// Test with a simple API call
	_, err = srv.Users.GetProfile("me").Do()
	if err != nil {
		log.Printf("Token tidak valid: %v", err)
		return false
	}

	return true
}

func main() {

	// Default paths
	credentialsPath := "credentials.json"
	tokenPath := "gmail/token.json"

	// Allow override via environment variables
	if envCreds := os.Getenv("GMAIL_CREDENTIALS_PATH"); envCreds != "" {
		credentialsPath = envCreds
	}
	if envToken := os.Getenv("GMAIL_TOKEN_PATH"); envToken != "" {
		tokenPath = envToken
	}

	// Read credentials from file or environment variable
	var b []byte
	var err error

	if credentialsJSON := os.Getenv("GMAIL_CREDENTIALS_JSON"); credentialsJSON != "" {
		log.Printf("Menggunakan credentials dari environment variable")
		b = []byte(credentialsJSON)
	} else {
		log.Printf("Membaca credentials dari file: %s", credentialsPath)
		b, err = ioutil.ReadFile(credentialsPath)
		if err != nil {
			log.Fatalf("Tidak bisa baca credentials.json: %v", err)
		}
	}

	// Parse OAuth2 config
	config, err := google.ConfigFromJSON(b, gmail.GmailSendScope, gmail.GmailReadonlyScope)
	if err != nil {
		log.Fatalf("Tidak bisa parse credentials.json: %v", err)
	}

	var tok *oauth2.Token

	// Priority 1: Check environment variables for token
	log.Printf("Memeriksa token dari environment variables...")
	tok = getTokenFromEnv()
	if tok != nil {
		log.Printf("Token ditemukan dari environment variables")
		if isTokenValid(tok) && testToken(config, tok) {
			log.Printf("✅ Token dari environment variables valid dan berhasil diuji")
			saveToken(tokenPath, tok)
			log.Printf("Token berhasil disimpan ke %s", tokenPath)
			return
		}
		log.Printf("❌ Token dari environment variables tidak valid atau gagal diuji")
	}

	// Priority 2: Check if token file exists and is valid
	log.Printf("Memeriksa token dari file: %s", tokenPath)
	tok, err = tokenFromFile(tokenPath)
	if err == nil {
		log.Printf("Token file ditemukan")
		if isTokenValid(tok) && testToken(config, tok) {
			log.Printf("✅ Token dari file valid dan berhasil diuji")
			return
		}
		log.Printf("❌ Token dari file tidak valid atau gagal diuji")
	} else {
		log.Printf("Token file tidak ditemukan: %v", err)
	}

	// Priority 3: Check if we're in non-interactive mode
	if os.Getenv("GMAIL_NON_INTERACTIVE") == "true" {
		log.Printf("Mode non-interactive diaktifkan, tidak bisa melakukan autentikasi interaktif")
		log.Printf("Silakan set environment variables berikut:")
		log.Printf("  GMAIL_ACCESS_TOKEN")
		log.Printf("  GMAIL_REFRESH_TOKEN")
		log.Printf("  GMAIL_TOKEN_TYPE")
		log.Printf("  GMAIL_TOKEN_EXPIRY (opsional)")
		log.Printf("Atau jalankan tanpa GMAIL_NON_INTERACTIVE untuk autentikasi interaktif")
		os.Exit(1)
	}

	// Priority 4: Interactive authentication
	log.Printf("Memulai autentikasi interaktif...")
	tok = getTokenFromWeb(config)
	saveToken(tokenPath, tok)
	log.Printf("✅ Token berhasil dibuat dan disimpan ke %s", tokenPath)
}
