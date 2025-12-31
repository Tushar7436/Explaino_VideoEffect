package models

// BatchZoomResponse represents a successful batch rendering response
type BatchZoomResponse struct {
	Status         string          `json:"status"`
	AppliedEffects []AppliedEffect `json:"appliedEffects"`
}
