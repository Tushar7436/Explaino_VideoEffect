package zoom

import (
	"explano-video-export/models"
	"math"
)

// ScaleParams holds the start and end scale values
type ScaleParams struct {
	StartScale float64
	EndScale   float64
}

// ComputeScale calculates the zoom scale based on bounding box size
func ComputeScale(frame models.Frame, bbox models.BoundingBox) ScaleParams {
	// Calculate ratios
	areaRatio := (float64(bbox.Width) * float64(bbox.Height)) /
		(float64(frame.Width) * float64(frame.Height))

	widthRatio := float64(bbox.Width) / float64(frame.Width)
	heightRatio := float64(bbox.Height) / float64(frame.Height)

	// Effective ratio is the maximum of all three
	effectiveRatio := math.Max(areaRatio, math.Max(widthRatio, heightRatio))

	// Auto-scale policy based on effective ratio
	var endScale float64

	if effectiveRatio < 0.01 {
		// Map [0, 0.01] -> [2.0, 1.5]
		endScale = mapRange(effectiveRatio, 0, 0.01, 2.0, 1.5)
	} else if effectiveRatio < 0.10 {
		// Map [0.01, 0.10] -> [1.5, 1.2]
		endScale = mapRange(effectiveRatio, 0.01, 0.10, 1.5, 1.2)
	} else if effectiveRatio < 0.50 {
		// Map [0.10, 0.50] -> [1.2, 1.0]
		endScale = mapRange(effectiveRatio, 0.10, 0.50, 1.2, 1.0)
	} else {
		endScale = 1.0
	}

	// Clamp to [1.0, 2.5]
	endScale = clamp(endScale, 1.0, 2.5)

	return ScaleParams{
		StartScale: 1.0,
		EndScale:   endScale,
	}
}

// mapRange linearly maps a value from one range to another
func mapRange(value, fromMin, fromMax, toMin, toMax float64) float64 {
	// Normalize to 0-1
	normalized := (value - fromMin) / (fromMax - fromMin)
	// Map to target range
	return toMin + normalized*(toMax-toMin)
}

// clamp restricts a value to a given range
func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
