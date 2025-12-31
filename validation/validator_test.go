package validation

import (
	"explano-video-export/models"
	"testing"
)

func TestValidateZoomRequest_Valid(t *testing.T) {
	req := &models.ZoomRequest{
		InputVideoPath: "/videos/input.mp4",
		Effect:         "zoom",
		StartTimeMs:    16220,
		DurationMs:     1660,
		Frame: models.Frame{
			Width:  1920,
			Height: 1080,
		},
		BoundingBox: models.BoundingBox{
			X:      640,
			Y:      320,
			Width:  240,
			Height: 48,
		},
	}

	err := ValidateZoomRequest(req)
	if err != nil {
		t.Errorf("Expected valid request, got error: %v", err)
	}
}

func TestValidateZoomRequest_MissingInputPath(t *testing.T) {
	req := &models.ZoomRequest{
		DurationMs:  1000,
		Frame:       models.Frame{Width: 1920, Height: 1080},
		BoundingBox: models.BoundingBox{X: 0, Y: 0, Width: 100, Height: 100},
	}

	err := ValidateZoomRequest(req)
	if err == nil {
		t.Error("Expected error for missing input path")
	}
}

func TestValidateZoomRequest_BoundingBoxExceedsFrame(t *testing.T) {
	req := &models.ZoomRequest{
		InputVideoPath: "/videos/input.mp4",
		DurationMs:     1000,
		Frame: models.Frame{
			Width:  1920,
			Height: 1080,
		},
		BoundingBox: models.BoundingBox{
			X:      1800,
			Y:      1000,
			Width:  200,
			Height: 200,
		},
	}

	err := ValidateZoomRequest(req)
	if err == nil {
		t.Error("Expected error for bounding box exceeding frame")
	}
}

func TestValidateZoomRequest_NegativeDimensions(t *testing.T) {
	req := &models.ZoomRequest{
		InputVideoPath: "/videos/input.mp4",
		DurationMs:     1000,
		Frame: models.Frame{
			Width:  -1920,
			Height: 1080,
		},
		BoundingBox: models.BoundingBox{
			X:      100,
			Y:      100,
			Width:  100,
			Height: 100,
		},
	}

	err := ValidateZoomRequest(req)
	if err == nil {
		t.Error("Expected error for negative frame width")
	}
}

func TestValidateZoomRequest_ZeroDuration(t *testing.T) {
	req := &models.ZoomRequest{
		InputVideoPath: "/videos/input.mp4",
		DurationMs:     0,
		Frame:          models.Frame{Width: 1920, Height: 1080},
		BoundingBox:    models.BoundingBox{X: 100, Y: 100, Width: 100, Height: 100},
	}

	err := ValidateZoomRequest(req)
	if err == nil {
		t.Error("Expected error for zero duration")
	}
}
