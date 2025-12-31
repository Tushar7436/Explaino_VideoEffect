package zoom

import "explano-video-export/models"

// Geometry holds the computed zoom geometry parameters
type Geometry struct {
	CenterX float64
	CenterY float64
	AnchorX float64
	AnchorY float64
}

// ComputeGeometry calculates the zoom center and normalized anchors
func ComputeGeometry(frame models.Frame, bbox models.BoundingBox) Geometry {
	// Calculate bounding box center
	cx := float64(bbox.X) + float64(bbox.Width)/2.0
	cy := float64(bbox.Y) + float64(bbox.Height)/2.0

	// Normalize to 0-1 space (anchors)
	anchorX := cx / float64(frame.Width)
	anchorY := cy / float64(frame.Height)

	return Geometry{
		CenterX: cx,
		CenterY: cy,
		AnchorX: anchorX,
		AnchorY: anchorY,
	}
}
