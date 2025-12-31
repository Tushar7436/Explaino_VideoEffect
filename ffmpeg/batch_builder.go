package ffmpeg

import (
	"explano-video-export/models"
	"explano-video-export/zoom"
	"fmt"
)

// EffectParams holds the computed parameters for a single zoom effect
type EffectParams struct {
	Geometry zoom.Geometry
	Scale    zoom.ScaleParams
	Effect   models.ZoomEffect
}

// BuildBatchZoomCommand constructs the FFmpeg command for multiple zoom effects
// Uses additive composition with symmetric ease-in-ease-out for smooth motion
func BuildBatchZoomCommand(req *models.BatchZoomRequest, effectParams []EffectParams, outputPath string) []string {
	// Build additive scale expression with symmetric easing
	scaleExpr := buildAdditiveScaleExpression(effectParams)

	// Build the filter chain:
	// 1. fps=60 - Force constant 60fps FIRST (fixes VFR jitter)
	// 2. scale with time-based expression
	// 3. crop passthrough
	filterComplex := fmt.Sprintf(
		"[0:v]fps=fps=60,scale=w='iw*(%s)':h='ih*(%s)':eval=frame,crop=w=iw:h=ih:x=0:y=0[v]",
		scaleExpr, scaleExpr,
	)

	// Build the complete FFmpeg command
	args := []string{
		"-i", req.InputVideoPath,
		"-filter_complex", filterComplex,
		"-map", "[v]",
		"-map", "0:a?",    // Include audio if present
		"-c:a", "copy",    // Copy audio codec
		"-c:v", "libx264", // Re-encode video
		"-g", "30",        // Keyframe every 30 frames (0.5s at 60fps)
		"-bf", "0",        // No B-frames (reduces encoding complexity)
		"-preset", "medium",
		"-crf", "18",      // Higher quality (was 23)
		"-y",              // Overwrite output file
		outputPath,
	}

	return args
}

// buildAdditiveScaleExpression creates an additive composition with symmetric ease-in-ease-out
// S(t) = 1 + Z1(t) + Z2(t) + Z3(t) + ...
// Where Zk(t) = between(t, start, end) * sin(PI * p) * (endScale - 1)
// This creates: zoom in → peak → zoom out (bell curve)
func buildAdditiveScaleExpression(effectParams []EffectParams) string {
	if len(effectParams) == 0 {
		return "1"
	}

	// Start with base scale of 1
	expr := "1"

	// Add each effect's contribution
	for _, params := range effectParams {
		startTime := float64(params.Effect.StartTimeMs) / 1000.0
		duration := float64(params.Effect.DurationMs) / 1000.0
		endTime := startTime + duration

		// Normalized progress: p = clamp((t - start) / duration, 0, 1)
		progress := fmt.Sprintf("clip((t-%.3f)/%.3f,0,1)", startTime, duration)

		// Symmetric ease-in-ease-out: sin(PI * p)
		// At p=0: sin(0) = 0 → start at scale 1
		// At p=0.5: sin(PI/2) = 1 → peak at endScale
		// At p=1: sin(PI) = 0 → back to scale 1
		easing := fmt.Sprintf("sin(PI*%s)", progress)

		// Effect contribution: between(t, start, end) * ease(p) * (endScale - 1)
		contribution := fmt.Sprintf(
			"between(t,%.3f,%.3f)*%s*(%.3f-1)",
			startTime, endTime, easing, params.Scale.EndScale,
		)

		// Add to total scale
		expr = fmt.Sprintf("%s+%s", expr, contribution)
	}

	return expr
}
