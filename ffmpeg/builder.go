package ffmpeg

import (
	"explano-video-export/models"
	"explano-video-export/zoom"
	"fmt"
)

// BuildZoomCommand constructs the FFmpeg command for a single zoom effect
// Uses symmetric ease-in-ease-out for smooth zoom in and out
func BuildZoomCommand(req *models.ZoomRequest, geom zoom.Geometry, scale zoom.ScaleParams, outputPath string) []string {
	// Convert milliseconds to seconds
	startTime := float64(req.StartTimeMs) / 1000.0
	duration := float64(req.DurationMs) / 1000.0
	endTime := startTime + duration

	// Normalized progress: p = clamp((t - start) / duration, 0, 1)
	progress := fmt.Sprintf("clip((t-%.3f)/%.3f,0,1)", startTime, duration)

	// Symmetric ease-in-ease-out: sin(PI * p)
	easing := fmt.Sprintf("sin(PI*%s)", progress)

	// Scale expression: 1 + between(t, start, end) * sin(PI*p) * (endScale - 1)
	scaleExpr := fmt.Sprintf(
		"1+between(t,%.3f,%.3f)*%s*(%.3f-1)",
		startTime, endTime, easing, scale.EndScale,
	)

	// Build filter chain:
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
		"-bf", "0",        // No B-frames
		"-preset", "medium",
		"-crf", "18",      // Higher quality
		"-y",              // Overwrite output file
		outputPath,
	}

	return args
}
