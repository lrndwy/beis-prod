package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"backend-go-chi/internal/config"
)

// ApifyService handles Apify API interactions
type ApifyService struct {
	apiToken               string
	baseURL                string
	facebookScrapingLimit  int
	instagramScrapingLimit int
	twitterScrapingLimit   int
	tikTokScrapingLimit    int
}

// ApifyRequest represents the request structure for Apify Facebook scraper
type ApifyRequest struct {
	StartUrls    []ApifyStartURL `json:"startUrls"`
	ResultsLimit int             `json:"resultsLimit"`
	CaptionText  bool            `json:"captionText"`
}

// ApifyStartURL represents a start URL for Apify
type ApifyStartURL struct {
	URL string `json:"url"`
}

// ApifyResponse represents the response from Apify
type ApifyResponse []ApifyFacebookPost

// ApifyFacebookPost represents a Facebook post from Apify
type ApifyFacebookPost struct {
	FacebookURL       string               `json:"facebookUrl"`
	PostID            string               `json:"postId"`
	PageName          string               `json:"pageName"`
	URL               string               `json:"url"`
	Time              string               `json:"time"`
	Timestamp         int64                `json:"timestamp"`
	User              ApifyUser            `json:"user"`
	Text              string               `json:"text"`
	TextReferences    []ApifyTextReference `json:"textReferences"`
	Likes             int                  `json:"likes"`
	Shares            int                  `json:"shares"`
	TopReactionsCount int                  `json:"topReactionsCount"`
	IsVideo           bool                 `json:"isVideo"`
	ViewsCount        int                  `json:"viewsCount"`
	Media             []ApifyMedia         `json:"media"`
	Link              string               `json:"link,omitempty"`
}

// ApifyUser represents user information from Apify
type ApifyUser struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
	ProfilePic string `json:"profilePic"`
}

// ApifyTextReference represents text references (hashtags, mentions)
type ApifyTextReference struct {
	URL       string `json:"url"`
	MobileURL string `json:"mobileUrl"`
	ID        string `json:"id"`
}

// ApifyMedia represents media content from Apify
type ApifyMedia struct {
	Thumbnail          string           `json:"thumbnail,omitempty"`
	TypeName           string           `json:"__typename"`
	PhotoImage         *ApifyPhotoImage `json:"photo_image,omitempty"`
	Image              *ApifyImage      `json:"image,omitempty"`
	URL                string           `json:"url,omitempty"`
	ID                 string           `json:"id,omitempty"`
	VideoID            string           `json:"videoId,omitempty"`
	IsPlayable         bool             `json:"is_playable,omitempty"`
	Owner              *ApifyMediaOwner `json:"owner,omitempty"`
	OCRText            string           `json:"ocrText,omitempty"`
	BrowserNativeHDURL string           `json:"browser_native_hd_url,omitempty"`
	BrowserNativeSDURL string           `json:"browser_native_sd_url,omitempty"`
}

// ApifyPhotoImage represents photo image data
type ApifyPhotoImage struct {
	URI    string `json:"uri"`
	Height int    `json:"height"`
	Width  int    `json:"width"`
}

// ApifyImage represents image data
type ApifyImage struct {
	URI    string `json:"uri"`
	Height int    `json:"height"`
	Width  int    `json:"width"`
}

// ApifyMediaOwner represents media owner
type ApifyMediaOwner struct {
	TypeName string `json:"__typename"`
	ID       string `json:"id"`
}

// Instagram-specific structures

// ApifyInstagramResponse represents the response from Apify Instagram scraper
type ApifyInstagramResponse []ApifyInstagramPost

// ApifyInstagramPost represents an Instagram post from Apify
type ApifyInstagramPost struct {
	ID               string               `json:"id"`
	Type             string               `json:"type"`
	ShortCode        string               `json:"shortCode"`
	Caption          string               `json:"caption"`
	Hashtags         []string             `json:"hashtags"`
	Mentions         []string             `json:"mentions"`
	URL              string               `json:"url"`
	CommentsCount    int                  `json:"commentsCount"`
	LikesCount       int                  `json:"likesCount"`
	Images           []string             `json:"images"`
	VideoURL         string               `json:"videoUrl,omitempty"`
	DisplayURL       string               `json:"displayUrl"`
	Timestamp        string               `json:"timestamp"`
	ChildPosts       []ApifyInstagramPost `json:"childPosts,omitempty"`
	DimensionsHeight int                  `json:"dimensionsHeight,omitempty"`
	DimensionsWidth  int                  `json:"dimensionsWidth,omitempty"`
}

// ApifyInstagramRequest represents the request structure for Apify Instagram scraper
type ApifyInstagramRequest struct {
	AddParentData                     bool     `json:"addParentData"`
	DirectUrls                        []string `json:"directUrls"`
	EnhanceUserSearchWithFacebookPage bool     `json:"enhanceUserSearchWithFacebookPage"`
	IsUserReelFeedURL                 bool     `json:"isUserReelFeedURL"`
	IsUserTaggedFeedURL               bool     `json:"isUserTaggedFeedURL"`
	ResultsLimit                      int      `json:"resultsLimit"`
	ResultsType                       string   `json:"resultsType"`
	SearchLimit                       int      `json:"searchLimit"`
	SearchType                        string   `json:"searchType"`
}

// TikTok-specific structures

// ApifyTikTokResponse represents the response from Apify TikTok scraper
type ApifyTikTokResponse []ApifyTikTokPost

// ApifyTikTokPost represents a TikTok post from Apify
type ApifyTikTokPost struct {
	ID                  string               `json:"id"`
	Text                string               `json:"text"`
	CreateTimeISO       string               `json:"createTimeISO"`
	WebVideoURL         string               `json:"webVideoUrl"`
	DiggCount           int                  `json:"diggCount"`
	ShareCount          int                  `json:"shareCount"`
	PlayCount           int                  `json:"playCount"`
	CommentCount        int                  `json:"commentCount"`
	CollectCount        int                  `json:"collectCount"`
	IsSlideshow         bool                 `json:"isSlideshow"`
	SlideshowImageLinks []SlideshowImageLink `json:"slideshowImageLinks"`
	VideoMeta           VideoMeta            `json:"videoMeta"`
	AuthorMeta          AuthorMeta           `json:"authorMeta"`
	MusicMeta           MusicMeta            `json:"musicMeta"`
	Hashtags            []Hashtag            `json:"hashtags"`
}

// SlideshowImageLink represents a slideshow image link
type SlideshowImageLink struct {
	TikTokLink   string `json:"tiktokLink"`
	DownloadLink string `json:"downloadLink"`
}

// VideoMeta represents video metadata
type VideoMeta struct {
	Height           int    `json:"height"`
	Width            int    `json:"width"`
	Duration         int    `json:"duration"`
	CoverURL         string `json:"coverUrl"`
	OriginalCoverURL string `json:"originalCoverUrl"`
	Definition       string `json:"definition"`
	Format           string `json:"format"`
}

// AuthorMeta represents author metadata
type AuthorMeta struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	NickName  string `json:"nickName"`
	Avatar    string `json:"avatar"`
	Verified  bool   `json:"verified"`
	Fans      int    `json:"fans"`
	Following int    `json:"following"`
	Friends   int    `json:"friends"`
	Heart     int    `json:"heart"`
	Video     int    `json:"video"`
}

// MusicMeta represents music metadata
type MusicMeta struct {
	MusicName      string `json:"musicName"`
	MusicAuthor    string `json:"musicAuthor"`
	MusicOriginal  bool   `json:"musicOriginal"`
	PlayURL        string `json:"playUrl"`
	CoverMediumURL string `json:"coverMediumUrl"`
	MusicID        string `json:"musicId"`
}

// Hashtag represents a hashtag
type Hashtag struct {
	Name string `json:"name"`
}

// Twitter-specific structures

// ApifyTwitterResponse represents the response from Apify Twitter scraper
type ApifyTwitterResponse []ApifyTwitterPost

// ApifyTwitterPost represents a Twitter post from Apify
type ApifyTwitterPost struct {
	TweetID        string            `json:"tweet_id"`
	Bookmarks      int               `json:"bookmarks"`
	CreatedAt      string            `json:"created_at"`
	Favorites      int               `json:"favorites"`
	Text           string            `json:"text"`
	Lang           string            `json:"lang"`
	Source         string            `json:"source"`
	Views          string            `json:"views"`
	Quotes         int               `json:"quotes"`
	Entities       TwitterEntities   `json:"entities"`
	Replies        int               `json:"replies"`
	Retweets       int               `json:"retweets"`
	ConversationID string            `json:"conversation_id"`
	Media          interface{}      `json:"media"` // Use interface{} for flexible parsing
	Place          TwitterPlace      `json:"place"`
	Author         TwitterAuthorNew  `json:"author"`
}

// TwitterAuthor represents Twitter author information
type TwitterAuthor struct {
	Type           string `json:"type"`
	UserName       string `json:"userName"`
	URL            string `json:"url"`
	TwitterURL     string `json:"twitterUrl"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	IsVerified     bool   `json:"isVerified"`
	IsBlueVerified bool   `json:"isBlueVerified"`
	ProfilePicture string `json:"profilePicture"`
	CoverPicture   string `json:"coverPicture"`
	Description    string `json:"description"`
	Location       string `json:"location"`
	Followers      int    `json:"followers"`
	Following      int    `json:"following"`
	Status         string `json:"status"`
	CanDm          bool   `json:"canDm"`
	CanMediaTag    bool   `json:"canMediaTag"`
	CreatedAt      string `json:"createdAt"`
	MediaCount     int    `json:"mediaCount"`
	StatusesCount  int    `json:"statusesCount"`
}

// TwitterExtendedEntities represents extended media entities
type TwitterExtendedEntities struct {
	Media []TwitterMedia `json:"media"`
}

// TwitterMedia represents media information
type TwitterMedia struct {
	DisplayURL           string                      `json:"display_url"`
	ExpandedURL          string                      `json:"expanded_url"`
	IDStr                string                      `json:"id_str"`
	Indices              []int                       `json:"indices"`
	MediaKey             string                      `json:"media_key"`
	MediaURLHTTPS        string                      `json:"media_url_https"`
	Type                 string                      `json:"type"`
	URL                  string                      `json:"url"`
	ExtMediaAvailability TwitterExtMediaAvailability `json:"ext_media_availability"`
	Sizes                TwitterSizes                `json:"sizes"`
	OriginalInfo         TwitterOriginalInfo         `json:"original_info"`
	AllowDownloadStatus  TwitterAllowDownload        `json:"allow_download_status"`
	VideoInfo            *TwitterVideoInfo           `json:"video_info,omitempty"`
	MediaResults         TwitterMediaResults         `json:"media_results"`
}

// TwitterExtMediaAvailability represents media availability
type TwitterExtMediaAvailability struct {
	Status string `json:"status"`
}

// TwitterSizes represents different media sizes
type TwitterSizes struct {
	Large  TwitterSize `json:"large"`
	Medium TwitterSize `json:"medium"`
	Small  TwitterSize `json:"small"`
	Thumb  TwitterSize `json:"thumb"`
}

// TwitterSize represents a specific media size
type TwitterSize struct {
	H      int    `json:"h"`
	W      int    `json:"w"`
	Resize string `json:"resize"`
}

// TwitterOriginalInfo represents original media info
type TwitterOriginalInfo struct {
	Height     int                `json:"height"`
	Width      int                `json:"width"`
	FocusRects []TwitterFocusRect `json:"focus_rects"`
}

// TwitterFocusRect represents focus rectangle
type TwitterFocusRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// TwitterAllowDownload represents download permission
type TwitterAllowDownload struct {
	AllowDownload bool `json:"allow_download"`
}

// TwitterVideoInfo represents video information
type TwitterVideoInfo struct {
	AspectRatio    []int                 `json:"aspect_ratio"`
	DurationMillis int                   `json:"duration_millis"`
	Variants       []TwitterVideoVariant `json:"variants"`
}

// TwitterVideoVariant represents video variant
type TwitterVideoVariant struct {
	ContentType string `json:"content_type"`
	URL         string `json:"url"`
	Bitrate     int    `json:"bitrate,omitempty"`
}

// TwitterMediaResults represents media results
type TwitterMediaResults struct {
	Result TwitterMediaResult `json:"result"`
}

// TwitterMediaResult represents media result
type TwitterMediaResult struct {
	MediaKey string `json:"media_key"`
}

// TwitterEntities represents tweet entities
type TwitterEntities struct {
	Hashtags     []TwitterHashtag `json:"hashtags"`
	Media        []TwitterMedia   `json:"media"`
	Symbols      []interface{}    `json:"symbols"`
	Timestamps   []interface{}    `json:"timestamps"`
	URLs         []TwitterURL     `json:"urls"`
	UserMentions []interface{}    `json:"user_mentions"`
}

// TwitterHashtag represents a hashtag
type TwitterHashtag struct {
	Indices []int  `json:"indices"`
	Text    string `json:"text"`
}

// TwitterURL represents a URL
type TwitterURL struct {
	DisplayURL  string `json:"display_url"`
	ExpandedURL string `json:"expanded_url"`
	URL         string `json:"url"`
	Indices     []int  `json:"indices"`
}

// ApifyTwitterRequest represents the request structure for Apify Twitter scraper
type ApifyTwitterRequest struct {
	MaxPosts int    `json:"max_posts"`
	Username string `json:"username"`
}

// TwitterMediaNew represents the new media structure
type TwitterMediaNew struct {
	Photo []TwitterPhoto `json:"photo,omitempty"`
	Video []TwitterVideo `json:"video,omitempty"`
}

// TwitterPhoto represents photo media
type TwitterPhoto struct {
	MediaURLHTTPS string `json:"media_url_https"`
	ID            string `json:"id"`
	Sizes         struct {
		H int `json:"h"`
		W int `json:"w"`
	} `json:"sizes"`
}

// TwitterVideo represents video media
type TwitterVideo struct {
	MediaURLHTTPS string                `json:"media_url_https"`
	Variants      []TwitterVideoVariant `json:"variants"`
	AspectRatio   []int                 `json:"aspect_ratio"`
	Duration      int                   `json:"duration"`
	OriginalInfo  struct {
		Height     int        `json:"height"`
		Width      int        `json:"width"`
		FocusRects []struct{} `json:"focus_rects"`
	} `json:"original_info"`
	ID string `json:"id"`
}

// TwitterPlace represents place information
type TwitterPlace struct {
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Name        string `json:"name"`
	FullName    string `json:"full_name"`
	PlaceType   string `json:"place_type"`
	MoreDataURL string `json:"more_data_url"`
}

// TwitterAuthorNew represents the new author structure
type TwitterAuthorNew struct {
	RestID       string `json:"rest_id"`
	Name         string `json:"name"`
	ScreenName   string `json:"screen_name"`
	Avatar       string `json:"avatar"`
	BlueVerified bool   `json:"blue_verified"`
}

// ApifyTikTokRequest represents the request structure for Apify TikTok scraper
type ApifyTikTokRequest struct {
	ExcludePinnedPosts            bool     `json:"excludePinnedPosts"`
	ProfileScrapeSections         []string `json:"profileScrapeSections"`
	ProfileSorting                string   `json:"profileSorting"`
	Profiles                      []string `json:"profiles"`
	ProxyCountryCode              string   `json:"proxyCountryCode"`
	ResultsPerPage                int      `json:"resultsPerPage"`
	ScrapeRelatedVideos           bool     `json:"scrapeRelatedVideos"`
	ShouldDownloadAvatars         bool     `json:"shouldDownloadAvatars"`
	ShouldDownloadCovers          bool     `json:"shouldDownloadCovers"`
	ShouldDownloadMusicCovers     bool     `json:"shouldDownloadMusicCovers"`
	ShouldDownloadSlideshowImages bool     `json:"shouldDownloadSlideshowImages"`
	ShouldDownloadSubtitles       bool     `json:"shouldDownloadSubtitles"`
	ShouldDownloadVideos          bool     `json:"shouldDownloadVideos"`
}

// NewApifyService creates a new Apify service
func NewApifyService(apiToken string) *ApifyService {
	return &ApifyService{
		apiToken:               apiToken,
		baseURL:                "https://api.apify.com/v2/acts",
		facebookScrapingLimit:  20, // default
		instagramScrapingLimit: 20, // default
		twitterScrapingLimit:   20, // default
		tikTokScrapingLimit:    20, // default
	}
}

// NewApifyServiceWithLimits creates a new Apify service with scraping limits from config
func NewApifyServiceWithLimits(apifyConfig config.ApifyConfig) *ApifyService {
	return &ApifyService{
		apiToken:               apifyConfig.APIToken,
		baseURL:                "https://api.apify.com/v2/acts",
		facebookScrapingLimit:  apifyConfig.FacebookScrapingLimit,
		instagramScrapingLimit: apifyConfig.InstagramScrapingLimit,
		twitterScrapingLimit:   apifyConfig.TwitterScrapingLimit,
		tikTokScrapingLimit:    apifyConfig.TikTokScrapingLimit,
	}
}

// ScrapeFacebookPosts scrapes Facebook posts using Apify
func (s *ApifyService) ScrapeFacebookPosts(pageURL string, resultsLimit int) (*ApifyResponse, error) {
	// Facebook actor ID from the documentation
	actorID := "KoJrdxJCTtpon81KY"

	// Use configured limit instead of parameter
	if resultsLimit <= 0 {
		resultsLimit = s.facebookScrapingLimit
	}

	// Prepare request
	request := ApifyRequest{
		StartUrls: []ApifyStartURL{
			{URL: pageURL},
		},
		ResultsLimit: resultsLimit,
		CaptionText:  true,
	}

	// Convert to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request to start the run
	url := fmt.Sprintf("%s/%s/runs?token=%s", s.baseURL, actorID, s.apiToken)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Execute request to start the run
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("apify request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse run response to get run ID
	var runResponse struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &runResponse); err != nil {
		return nil, fmt.Errorf("failed to parse run response: %w", err)
	}

	runID := runResponse.Data.ID
	if runID == "" {
		return nil, fmt.Errorf("no run ID returned from Apify")
	}

	fmt.Printf("[Apify Service] Started Apify run with ID: %s\n", runID)

	// Wait for run to complete and get results
	return s.waitForRunAndGetResults(runID)
}

// waitForRunAndGetResults waits for Apify run to complete and gets the results
func (s *ApifyService) waitForRunAndGetResults(runID string) (*ApifyResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	// Wait for run to complete (check every 5 seconds, max 5 minutes)
	maxWaitTime := 5 * time.Minute
	checkInterval := 5 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		// Check run status
		statusURL := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s?token=%s", runID, s.apiToken)
		resp, err := client.Get(statusURL)
		if err != nil {
			fmt.Printf("[Apify Service] Error checking run status: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Printf("[Apify Service] Error reading status response: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		var statusResponse struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &statusResponse); err != nil {
			fmt.Printf("[Apify Service] Error parsing status response: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		fmt.Printf("[Apify Service] Run status: %s\n", statusResponse.Data.Status)

		switch statusResponse.Data.Status {
		case "SUCCEEDED":
			// Get results
			return s.GetRunResults(runID)
		case "FAILED", "ABORTED", "TIMED-OUT":
			return nil, fmt.Errorf("run %s failed with status: %s", runID, statusResponse.Data.Status)
		case "READY", "RUNNING":
			// Continue waiting
			time.Sleep(checkInterval)
		default:
			fmt.Printf("[Apify Service] Unknown status: %s, continuing to wait...\n", statusResponse.Data.Status)
			time.Sleep(checkInterval)
		}
	}

	return nil, fmt.Errorf("run %s timed out after %v", runID, maxWaitTime)
}

// GetRunResults gets the results from a completed Apify run
func (s *ApifyService) GetRunResults(runID string) (*ApifyResponse, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s/dataset/items?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get run results: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get run results with status %d: %s", resp.StatusCode, string(body))
	}

	var apifyResp ApifyResponse
	if err := json.Unmarshal(body, &apifyResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &apifyResp, nil
}

// ScrapeInstagramPosts scrapes Instagram posts using Apify
func (s *ApifyService) ScrapeInstagramPosts(pageURL string, resultsLimit int) (*ApifyInstagramResponse, error) {
	// Instagram actor ID from the documentation
	actorID := "shu8hvrXbJbY3Eb9W"

	// Use configured limit instead of parameter
	if resultsLimit <= 0 {
		resultsLimit = s.instagramScrapingLimit
	}

	// Prepare request
	request := ApifyInstagramRequest{
		AddParentData:                     false,
		DirectUrls:                        []string{pageURL},
		EnhanceUserSearchWithFacebookPage: false,
		IsUserReelFeedURL:                 false,
		IsUserTaggedFeedURL:               false,
		ResultsLimit:                      resultsLimit,
		ResultsType:                       "posts",
		SearchLimit:                       1,
		SearchType:                        "hashtag",
	}

	// Convert to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request to start the run
	url := fmt.Sprintf("%s/%s/runs?token=%s", s.baseURL, actorID, s.apiToken)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Execute request to start the run
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("apify request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse run response to get run ID
	var runResponse struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &runResponse); err != nil {
		return nil, fmt.Errorf("failed to parse run response: %w", err)
	}

	runID := runResponse.Data.ID
	if runID == "" {
		return nil, fmt.Errorf("no run ID returned from Apify")
	}

	fmt.Printf("[Apify Service] Started Instagram Apify run with ID: %s\n", runID)

	// Wait for run to complete and get results
	return s.waitForInstagramRunAndGetResults(runID)
}

// waitForInstagramRunAndGetResults waits for Instagram Apify run to complete and gets the results
func (s *ApifyService) waitForInstagramRunAndGetResults(runID string) (*ApifyInstagramResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	// Wait for run to complete (check every 5 seconds, max 5 minutes)
	maxWaitTime := 5 * time.Minute
	checkInterval := 5 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		// Check run status
		statusURL := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s?token=%s", runID, s.apiToken)
		resp, err := client.Get(statusURL)
		if err != nil {
			fmt.Printf("[Apify Service] Error checking Instagram run status: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Printf("[Apify Service] Error reading Instagram status response: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		var statusResponse struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &statusResponse); err != nil {
			fmt.Printf("[Apify Service] Error parsing Instagram status response: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		fmt.Printf("[Apify Service] Instagram run status: %s\n", statusResponse.Data.Status)

		switch statusResponse.Data.Status {
		case "SUCCEEDED":
			// Get results
			return s.GetInstagramRunResults(runID)
		case "FAILED", "ABORTED", "TIMED-OUT":
			return nil, fmt.Errorf("instagram run %s failed with status: %s", runID, statusResponse.Data.Status)
		case "READY", "RUNNING":
			// Continue waiting
			time.Sleep(checkInterval)
		default:
			fmt.Printf("[Apify Service] Unknown Instagram status: %s, continuing to wait...\n", statusResponse.Data.Status)
			time.Sleep(checkInterval)
		}
	}

	return nil, fmt.Errorf("instagram run %s timed out after %v", runID, maxWaitTime)
}

// GetInstagramRunResults gets the results from a completed Instagram Apify run
func (s *ApifyService) GetInstagramRunResults(runID string) (*ApifyInstagramResponse, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s/dataset/items?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get instagram run results: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read instagram response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get Instagram run results with status %d: %s", resp.StatusCode, string(body))
	}

	var apifyResp ApifyInstagramResponse
	if err := json.Unmarshal(body, &apifyResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Instagram response: %w", err)
	}

	return &apifyResp, nil
}

// ScrapeTikTokPosts scrapes TikTok posts using Apify
func (s *ApifyService) ScrapeTikTokPosts(profile string, resultsLimit int) (*ApifyTikTokResponse, error) {
	// TikTok actor ID from the documentation
	actorID := "GdWCkxBtKWOsKjdch"

	// Use configured limit instead of parameter
	if resultsLimit <= 0 {
		resultsLimit = s.tikTokScrapingLimit
	}

	// Prepare request
	request := ApifyTikTokRequest{
		ExcludePinnedPosts:            false,
		ProfileScrapeSections:         []string{"videos"},
		ProfileSorting:                "latest",
		Profiles:                      []string{profile},
		ProxyCountryCode:              "None",
		ResultsPerPage:                resultsLimit,
		ScrapeRelatedVideos:           false,
		ShouldDownloadAvatars:         false,
		ShouldDownloadCovers:          false,
		ShouldDownloadMusicCovers:     false,
		ShouldDownloadSlideshowImages: false,
		ShouldDownloadSubtitles:       false,
		ShouldDownloadVideos:          false,
	}

	// Convert to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal TikTok request: %w", err)
	}

	// Create HTTP request to start the run
	url := fmt.Sprintf("%s/%s/runs?token=%s", s.baseURL, actorID, s.apiToken)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create TikTok request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Execute request to start the run
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute TikTok request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read TikTok response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("TikTok apify request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse run response to get run ID
	var runResponse struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &runResponse); err != nil {
		return nil, fmt.Errorf("failed to parse TikTok run response: %w", err)
	}

	runID := runResponse.Data.ID
	if runID == "" {
		return nil, fmt.Errorf("no TikTok run ID returned from Apify")
	}

	fmt.Printf("[Apify Service] TikTok run started with ID: %s\n", runID)

	// Wait for completion and get results
	return s.waitForTikTokRunAndGetResults(runID)
}

// waitForTikTokRunAndGetResults waits for TikTok run completion and returns results
func (s *ApifyService) waitForTikTokRunAndGetResults(runID string) (*ApifyTikTokResponse, error) {
	maxWaitTime := 10 * time.Minute
	checkInterval := 30 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		statusResponse, err := s.getTikTokRunStatus(runID)
		if err != nil {
			fmt.Printf("[Apify Service] Error checking TikTok run status: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		fmt.Printf("[Apify Service] TikTok run status: %s\n", statusResponse.Data.Status)

		switch statusResponse.Data.Status {
		case "SUCCEEDED":
			// Get results
			return s.GetTikTokRunResults(runID)
		case "FAILED", "ABORTED", "TIMED-OUT":
			return nil, fmt.Errorf("tiktok run %s failed with status: %s", runID, statusResponse.Data.Status)
		case "READY", "RUNNING":
			// Continue waiting
			time.Sleep(checkInterval)
		default:
			fmt.Printf("[Apify Service] Unknown TikTok status: %s, continuing to wait...\n", statusResponse.Data.Status)
			time.Sleep(checkInterval)
		}
	}

	return nil, fmt.Errorf("tiktok run %s timed out after %v", runID, maxWaitTime)
}

// getTikTokRunStatus gets the status of a TikTok Apify run
func (s *ApifyService) getTikTokRunStatus(runID string) (*struct {
	Data struct {
		Status string `json:"status"`
	} `json:"data"`
}, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get TikTok run status: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read TikTok status response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get TikTok run status with status %d: %s", resp.StatusCode, string(body))
	}

	var statusResponse struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &statusResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TikTok status response: %w", err)
	}

	return &statusResponse, nil
}

// GetTikTokRunResults gets the results from a completed TikTok Apify run
func (s *ApifyService) GetTikTokRunResults(runID string) (*ApifyTikTokResponse, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s/dataset/items?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get TikTok run results: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read TikTok response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get TikTok run results with status %d: %s", resp.StatusCode, string(body))
	}

	var apifyResp ApifyTikTokResponse
	if err := json.Unmarshal(body, &apifyResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TikTok response: %w", err)
	}

	return &apifyResp, nil
}

// ScrapeTwitterPosts scrapes Twitter posts using Apify
func (s *ApifyService) ScrapeTwitterPosts(profile string, resultsLimit int) (*ApifyTwitterResponse, error) {
	// Twitter actor ID from the documentation
	actorID := "ghSpYIW3L1RvT57NT"

	// Use configured limit instead of parameter
	if resultsLimit <= 0 {
		resultsLimit = s.twitterScrapingLimit
	}

	// Prepare request
	request := ApifyTwitterRequest{
		MaxPosts: resultsLimit,
		Username: "imigrasi_soetta",
	}

	// Convert to JSON
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Twitter request: %w", err)
	}

	// Create HTTP request to start the run
	url := fmt.Sprintf("%s/%s/runs?token=%s", s.baseURL, actorID, s.apiToken)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create Twitter request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Execute request to start the run
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute Twitter request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Twitter response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("twitter apify request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse run response to get run ID
	var runResponse struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &runResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Twitter run response: %w", err)
	}

	runID := runResponse.Data.ID
	if runID == "" {
		return nil, fmt.Errorf("no twitter run ID returned from Apify")
	}

	fmt.Printf("[Apify Service] Twitter run started with ID: %s\n", runID)

	// Wait for completion and get results
	return s.waitForTwitterRunAndGetResults(runID)
}

// waitForTwitterRunAndGetResults waits for Twitter run completion and returns results
func (s *ApifyService) waitForTwitterRunAndGetResults(runID string) (*ApifyTwitterResponse, error) {
	maxWaitTime := 10 * time.Minute
	checkInterval := 30 * time.Second
	startTime := time.Now()

	for time.Since(startTime) < maxWaitTime {
		statusResponse, err := s.getTwitterRunStatus(runID)
		if err != nil {
			fmt.Printf("[Apify Service] Error checking Twitter run status: %v\n", err)
			time.Sleep(checkInterval)
			continue
		}

		fmt.Printf("[Apify Service] Twitter run status: %s\n", statusResponse.Data.Status)

		switch statusResponse.Data.Status {
		case "SUCCEEDED":
			// Get results
			return s.GetTwitterRunResults(runID)
		case "FAILED", "ABORTED", "TIMED-OUT":
			return nil, fmt.Errorf("twitter run %s failed with status: %s", runID, statusResponse.Data.Status)
		case "READY", "RUNNING":
			// Continue waiting
			time.Sleep(checkInterval)
		default:
			fmt.Printf("[Apify Service] Unknown Twitter status: %s, continuing to wait...\n", statusResponse.Data.Status)
			time.Sleep(checkInterval)
		}
	}

	return nil, fmt.Errorf("twitter run %s timed out after %v", runID, maxWaitTime)
}

// getTwitterRunStatus gets the status of a Twitter Apify run
func (s *ApifyService) getTwitterRunStatus(runID string) (*struct {
	Data struct {
		Status string `json:"status"`
	} `json:"data"`
}, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get Twitter run status: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Twitter status response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get Twitter run status with status %d: %s", resp.StatusCode, string(body))
	}

	var statusResponse struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &statusResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Twitter status response: %w", err)
	}

	return &statusResponse, nil
}

// GetTwitterRunResults gets the results from a completed Twitter Apify run
func (s *ApifyService) GetTwitterRunResults(runID string) (*ApifyTwitterResponse, error) {
	url := fmt.Sprintf("https://api.apify.com/v2/actor-runs/%s/dataset/items?token=%s", runID, s.apiToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get Twitter run results: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Twitter response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get Twitter run results with status %d: %s", resp.StatusCode, string(body))
	}

	var apifyResp ApifyTwitterResponse
	if err := json.Unmarshal(body, &apifyResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Twitter response: %w", err)
	}

	return &apifyResp, nil
}
