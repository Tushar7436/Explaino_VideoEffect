package models

// Frame represents the video frame dimensions
type Frame struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// BoundingBox represents the target area for zoom effect
type BoundingBox struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ZoomRequest represents the incoming request for zoom effect rendering
type ZoomRequest struct {
	InputVideoPath string      `json:"inputVideoPath"`
	Effect         string      `json:"effect"`
	StartTimeMs    int         `json:"startTimeMs"`
	DurationMs     int         `json:"durationMs"`
	Frame          Frame       `json:"frame"`
	BoundingBox    BoundingBox `json:"boundingBox"`
}
