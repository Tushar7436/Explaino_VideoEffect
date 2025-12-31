package validation

import (
	"errors"
	"explano-video-export/models"
	"fmt"
)

// ValidateBatchZoomRequest validates the incoming batch zoom request
func ValidateBatchZoomRequest(req *models.BatchZoomRequest) error {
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

	// Check if effects array is empty
	if len(req.Effects) == 0 {
		return errors.New("effects array cannot be empty")
	}

	// Validate each effect
	for i, effect := range req.Effects {
		// Validate bounding box dimensions
		if effect.BoundingBox.Width <= 0 {
			return fmt.Errorf("effect %d: bounding box width must be greater than 0", i)
		}
		if effect.BoundingBox.Height <= 0 {
			return fmt.Errorf("effect %d: bounding box height must be greater than 0", i)
		}

		// Validate duration
		if effect.DurationMs <= 0 {
			return fmt.Errorf("effect %d: duration must be greater than 0", i)
		}

		// Check if bounding box is within frame bounds
		if effect.BoundingBox.X < 0 || effect.BoundingBox.Y < 0 {
			return fmt.Errorf("effect %d: bounding box position cannot be negative", i)
		}
		if effect.BoundingBox.X+effect.BoundingBox.Width > req.Frame.Width {
			return fmt.Errorf("effect %d: bounding box exceeds frame width", i)
		}
		if effect.BoundingBox.Y+effect.BoundingBox.Height > req.Frame.Height {
			return fmt.Errorf("effect %d: bounding box exceeds frame height", i)
		}
	}

	return nil
}
