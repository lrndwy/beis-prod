package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// Ambil token dari web browser (pertama kali)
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

// Simpan token ke file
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
	tokenData, _ := json.Marshal(token)
	f.Write(tokenData)
}

// Ambil token dari file (jika sudah pernah authorize)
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

func main() {
	ctx := context.Background()

	// Baca kredensial dari file JSON
	b, err := ioutil.ReadFile("credentials.json")
	if err != nil {
		log.Fatalf("Tidak bisa baca credentials.json: %v", err)
	}

	// Konfigurasi OAuth2 Gmail
	config, err := google.ConfigFromJSON(b, gmail.GmailSendScope, gmail.GmailReadonlyScope)
	if err != nil {
		log.Fatalf("Tidak bisa parse credentials.json: %v", err)
	}

	tokenFile := "gmail/token.json"
	tok, err := tokenFromFile(tokenFile)
	if err != nil {
		tok = getTokenFromWeb(config)
		saveToken(tokenFile, tok)
	}

	client := config.Client(ctx, tok)

	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Tidak bisa buat Gmail client: %v", err)
	}

	// Buat email mentah
	message := []byte(
		"From: \"Hafiz\" satu.soetta@gmail.com\r\n" +
			"To: satu.soetta@gmail.com\r\n" +
			"Subject: Test Gmail API dari Go\r\n\r\n" +
			"Halo! Ini email dikirim pakai Gmail API + OAuth2 Golang.\r\n")

	var gMessage gmail.Message
	gMessage.Raw = base64.URLEncoding.EncodeToString(message)

	_, err = srv.Users.Messages.Send("me", &gMessage).Do()
	if err != nil {
		log.Fatalf("Gagal kirim email: %v", err)
	}

	fmt.Println("✅ Email berhasil dikirim!")
}
