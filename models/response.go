package models

// AppliedEffect represents the zoom effect parameters that were applied
type AppliedEffect struct {
	Type       string  `json:"type"`
	AnchorX    float64 `json:"anchorX"`
	AnchorY    float64 `json:"anchorY"`
	StartScale float64 `json:"startScale"`
	EndScale   float64 `json:"endScale"`
}

// ZoomResponse represents a successful rendering response
type ZoomResponse struct {
	Status        string        `json:"status"`
	AppliedEffect AppliedEffect `json:"appliedEffect"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
