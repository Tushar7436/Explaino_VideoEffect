package models

// ZoomEffect represents a single zoom effect with timing and bounding box
type ZoomEffect struct {
	StartTimeMs int         `json:"startTimeMs"`
	DurationMs  int         `json:"durationMs"`
	BoundingBox BoundingBox `json:"boundingBox"`
}

// BatchZoomRequest represents a request with multiple zoom effects
type BatchZoomRequest struct {
	InputVideoPath string       `json:"inputVideoPath"`
	Frame          Frame        `json:"frame"`
	Effects        []ZoomEffect `json:"effects"`
}
