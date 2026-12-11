package urls

// CreateRequest is the JSON body accepted by POST /urls.
type CreateRequest struct {
	URL string `json:"url"`
}

// Response is the API representation of a shortened URL.
type Response struct {
	ID        string `json:"id"`
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	URL       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

// ListResponse is the JSON envelope returned by GET /urls.
type ListResponse struct {
	Code       int        `json:"code"`
	Message    string     `json:"message"`
	Data       []Response `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// CreateResponse is the JSON envelope returned by POST /urls.
type CreateResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Data    Response `json:"data"`
}

// Pagination describes the cursor state of a list response.
type Pagination struct {
	Limit      int     `json:"limit"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
