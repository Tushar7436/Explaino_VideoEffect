package validation

import (
	"errors"
	"explano-video-export/models"
)

// ValidateZoomRequest validates the incoming zoom request
func ValidateZoomRequest(req *models.ZoomRequest) error {
	// Check required paths
	if req.InputVideoPath == "" {
		return errors.New("inputVideoPath is required")
	}

	// Validate frame dimensions
	if req.Frame.Width <= 0 {
		return errors.New("frame width must be greater than 0")
	}
	if req.Frame.Height <= 0 {
		return errors.New("frame height must be greater than 0")
	}

	// Validate bounding box dimensions
	if req.BoundingBox.Width <= 0 {
		return errors.New("bounding box width must be greater than 0")
	}
	if req.BoundingBox.Height <= 0 {
		return errors.New("bounding box height must be greater than 0")
	}

	// Validate duration
	if req.DurationMs <= 0 {
		return errors.New("duration must be greater than 0")
	}

	// Check if bounding box is within frame bounds
	if req.BoundingBox.X < 0 || req.BoundingBox.Y < 0 {
		return errors.New("bounding box position cannot be negative")
	}
	if req.BoundingBox.X+req.BoundingBox.Width > req.Frame.Width {
		return errors.New("bounding box exceeds frame width")
	}
	if req.BoundingBox.Y+req.BoundingBox.Height > req.Frame.Height {
		return errors.New("bounding box exceeds frame height")
	}

	return nil
}
