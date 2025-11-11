package models

// APIResponse represents standard API response
type APIResponse struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	Error      interface{} `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Total      *int64      `json:"total,omitempty"`
}

// Pagination represents pagination information
type Pagination struct {
	Prev string `json:"prev"`
	Next string `json:"next"`
}
