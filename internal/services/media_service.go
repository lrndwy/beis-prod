package services

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MediaService handles downloading and storing media files
type MediaService struct {
	staticDir string
}

// NewMediaService creates a new media service
func NewMediaService(staticDir string) *MediaService {
	return &MediaService{
		staticDir: staticDir,
	}
}

// DownloadAndStoreImage downloads an image from URL and stores it locally
func (m *MediaService) DownloadAndStoreImage(imageURL, platform string) (string, error) {
	if imageURL == "" {
		return "", nil
	}

	// Create platform directory if not exists
	platformDir := filepath.Join(m.staticDir, "social-media", platform, "images")
	if err := os.MkdirAll(platformDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %v", err)
	}

	// Generate unique filename
	filename := m.generateFilename(imageURL, "image")
	filePath := filepath.Join(platformDir, filename)

	// Check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		// File exists, return existing URL
		return m.generateURL(platform, "images", filename), nil
	}

	// Download the image
	if err := m.downloadFile(imageURL, filePath); err != nil {
		return "", fmt.Errorf("failed to download image: %v", err)
	}

	// Return the new local URL
	return m.generateURL(platform, "images", filename), nil
}

// DownloadAndStoreVideo downloads a video from URL and stores it locally
func (m *MediaService) DownloadAndStoreVideo(videoURL, platform string) (string, error) {
	if videoURL == "" {
		return "", nil
	}

	// Create platform directory if not exists
	platformDir := filepath.Join(m.staticDir, "social-media", platform, "videos")
	if err := os.MkdirAll(platformDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %v", err)
	}

	// Generate unique filename
	filename := m.generateFilename(videoURL, "video")
	filePath := filepath.Join(platformDir, filename)

	// Check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		// File exists, return existing URL
		return m.generateURL(platform, "videos", filename), nil
	}

	// Download the video
	if err := m.downloadFile(videoURL, filePath); err != nil {
		return "", fmt.Errorf("failed to download video: %v", err)
	}

	// Return the new local URL
	return m.generateURL(platform, "videos", filename), nil
}

// DownloadAndStoreImages downloads multiple images and returns local URLs
func (m *MediaService) DownloadAndStoreImages(imageURLs []string, platform string) ([]string, error) {
	var localURLs []string
	var failedCount int

	for _, imageURL := range imageURLs {
		localURL, err := m.DownloadAndStoreImage(imageURL, platform)
		if err != nil {
			// Log error but continue with other images
			fmt.Printf("Failed to download image %s: %v\n", imageURL, err)
			failedCount++
			continue
		}
		if localURL != "" {
			localURLs = append(localURLs, localURL)
		}
	}

	// Log summary
	if failedCount > 0 {
		fmt.Printf("Download summary: %d succeeded, %d failed out of %d total images\n",
			len(localURLs), failedCount, len(imageURLs))
	}

	return localURLs, nil
}

// downloadFile downloads a file from URL and saves it to local path with retry mechanism
func (m *MediaService) downloadFile(url, filepath string) error {
	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := m.downloadFileAttempt(url, filepath)
		if err == nil {
			return nil
		}

		lastErr = err
		fmt.Printf("Download attempt %d failed for %s: %v\n", attempt, url, err)

		if attempt < maxRetries {
			// Wait before retry with exponential backoff
			waitTime := time.Duration(attempt) * 2 * time.Second
			fmt.Printf("Retrying in %v...\n", waitTime)
			time.Sleep(waitTime)
		}
	}

	return fmt.Errorf("failed after %d attempts: %v", maxRetries, lastErr)
}

// downloadFileAttempt performs a single download attempt
func (m *MediaService) downloadFileAttempt(url, filepath string) error {
	// Create custom resolver with fallback DNS servers
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			// Try multiple DNS servers
			dnsServers := []string{
				"8.8.8.8:53",        // Google DNS
				"1.1.1.1:53",        // Cloudflare DNS
				"208.67.222.222:53", // OpenDNS
			}

			var lastErr error
			for _, dnsServer := range dnsServers {
				dialer := net.Dialer{
					Timeout: 5 * time.Second,
				}
				conn, err := dialer.DialContext(ctx, network, dnsServer)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, fmt.Errorf("all DNS servers failed: %v", lastErr)
		},
	}

	// Create custom dialer with custom DNS resolver
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
		Resolver:  resolver,
	}

	// Custom dial function that uses our custom resolver and forces IPv4
	dialWithCustomDNS := func(ctx context.Context, network, addr string) (net.Conn, error) {
		// Force IPv4
		if network == "tcp" {
			network = "tcp4"
		}
		return dialer.DialContext(ctx, network, addr)
	}

	// Create HTTP client with custom DNS and retry logic
	transport := &http.Transport{
		DialContext:           dialWithCustomDNS,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		IdleConnTimeout:       30 * time.Second,
		DisableKeepAlives:     false,
	}

	client := &http.Client{
		Timeout:   60 * time.Second, // Increased timeout for large files
		Transport: transport,
	}

	// Create request with context
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	// Add user agent to avoid blocking
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	// Get the data
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download: %v", err)
	}
	defer resp.Body.Close()

	// Check server response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer out.Close()

	// Write the body to file
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}

	return nil
}

// generateFilename generates a unique filename based on URL and type
func (m *MediaService) generateFilename(url, mediaType string) string {
	// Create hash from URL
	hasher := md5.New()
	hasher.Write([]byte(url))
	hash := fmt.Sprintf("%x", hasher.Sum(nil))

	// Get file extension from URL
	ext := m.getExtensionFromURL(url, mediaType)

	// Add timestamp to ensure uniqueness
	timestamp := time.Now().Unix()

	return fmt.Sprintf("%s_%d%s", hash[:12], timestamp, ext)
}

// getExtensionFromURL extracts file extension from URL
func (m *MediaService) getExtensionFromURL(url, mediaType string) string {
	// First try to get extension from URL
	if idx := strings.LastIndex(url, "."); idx != -1 {
		// Find end of extension (before query params)
		ext := url[idx:]
		if queryIdx := strings.Index(ext, "?"); queryIdx != -1 {
			ext = ext[:queryIdx]
		}

		// Validate extension length
		if len(ext) <= 5 && len(ext) > 1 {
			return strings.ToLower(ext)
		}
	}

	// Default extensions based on media type
	switch mediaType {
	case "image":
		return ".jpg"
	case "video":
		return ".mp4"
	default:
		return ".jpg"
	}
}

// generateURL generates the local URL for accessing the media
func (m *MediaService) generateURL(platform, mediaType, filename string) string {
	return fmt.Sprintf("/static/social-media/%s/%s/%s", platform, mediaType, filename)
}

// CleanupOldMedia removes media files older than specified days
func (m *MediaService) CleanupOldMedia(days int) error {
	socialMediaDir := filepath.Join(m.staticDir, "social-media")

	cutoffTime := time.Now().AddDate(0, 0, -days)

	return filepath.Walk(socialMediaDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Check if file is older than cutoff time
		if info.ModTime().Before(cutoffTime) {
			fmt.Printf("Removing old media file: %s\n", path)
			return os.Remove(path)
		}

		return nil
	})
}

// GetMediaInfo returns information about stored media
func (m *MediaService) GetMediaInfo() (map[string]interface{}, error) {
	socialMediaDir := filepath.Join(m.staticDir, "social-media")

	info := map[string]interface{}{
		"total_files": 0,
		"total_size":  int64(0),
		"platforms":   make(map[string]map[string]interface{}),
	}

	if _, err := os.Stat(socialMediaDir); os.IsNotExist(err) {
		return info, nil
	}

	err := filepath.Walk(socialMediaDir, func(path string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !fileInfo.IsDir() {
			info["total_files"] = info["total_files"].(int) + 1
			info["total_size"] = info["total_size"].(int64) + fileInfo.Size()
		}

		return nil
	})

	return info, err
}
