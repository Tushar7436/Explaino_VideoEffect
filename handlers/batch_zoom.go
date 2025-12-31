package handlers

import (
	"explano-video-export/ffmpeg"
	"explano-video-export/models"
	"explano-video-export/validation"
	"explano-video-export/zoom"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

// HandleBatchZoomRender handles the POST /render/zoom/batch endpoint
func HandleBatchZoomRender(c *fiber.Ctx) error {
	// Parse request body
	var req models.BatchZoomRequest
	if err := c.BodyParser(&req); err != nil {
		errMsg := "Invalid request body: " + err.Error()
		log.Printf("❌ ERROR: %s", errMsg)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Status:  "error",
			Message: errMsg,
		})
	}

	log.Printf("📥 Received batch request with %d effects for: %s", len(req.Effects), req.InputVideoPath)

	// Validate request
	if err := validation.ValidateBatchZoomRequest(&req); err != nil {
		errMsg := "Validation failed: " + err.Error()
		log.Printf("❌ ERROR: %s", errMsg)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Status:  "error",
			Message: errMsg,
		})
	}

	// Create outputs directory if it doesn't exist
	outputDir := "outputs"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		errMsg := "Failed to create output directory: " + err.Error()
		log.Printf("❌ ERROR: %s", errMsg)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Status:  "error",
			Message: errMsg,
		})
	}

	// Auto-generate output filename with timestamp
	timestamp := time.Now().Unix()
	outputPath := fmt.Sprintf("%s/output_%d.mp4", outputDir, timestamp)

	// Compute geometry and scale for each effect
	var effectParams []ffmpeg.EffectParams
	var appliedEffects []models.AppliedEffect

	for i, effect := range req.Effects {
		// Compute zoom geometry
		geom := zoom.ComputeGeometry(req.Frame, effect.BoundingBox)

		// Compute scale parameters
		scale := zoom.ComputeScale(req.Frame, effect.BoundingBox)

		// Skip no-op zooms (where endScale ≈ 1.0)
		if math.Abs(scale.EndScale-1.0) < 0.01 {
			log.Printf("  ⏭️  Effect %d: SKIPPED (no-op zoom, scale=%.3f)", i+1, scale.EndScale)
			continue
		}

		// Minimum duration policy to prevent abrupt zooms
		// requiredDuration = (endScale - 1) / (maxDelta * fps)
		// maxDelta = 0.02 (max scale change per frame)
		// fps = 120
		const maxDelta = 0.0005
		const fps = 120.0
		delta := math.Abs(scale.EndScale - 1.0)
		requiredDurationMs := int((delta / (maxDelta * fps)) * 1000)
		
		// Use the longer of original or required duration
		finalDurationMs := effect.DurationMs
		if requiredDurationMs > effect.DurationMs {
			finalDurationMs = requiredDurationMs
			log.Printf("  ⏱️  Effect %d: Duration extended %dms → %dms (smooth motion)", i+1, effect.DurationMs, finalDurationMs)
		}
		
		// Create adjusted effect with final duration
		adjustedEffect := effect
		adjustedEffect.DurationMs = finalDurationMs

		log.Printf("  📍 Effect %d: time=%.2fs-%.2fs, anchor=(%.3f,%.3f), scale=%.3f→%.3f",
			i+1,
			float64(adjustedEffect.StartTimeMs)/1000.0,
			float64(adjustedEffect.StartTimeMs+adjustedEffect.DurationMs)/1000.0,
			geom.AnchorX, geom.AnchorY,
			scale.StartScale, scale.EndScale,
		)

		// Store parameters with adjusted effect
		effectParams = append(effectParams, ffmpeg.EffectParams{
			Geometry: geom,
			Scale:    scale,
			Effect:   adjustedEffect,
		})

		// Build applied effect for response
		appliedEffects = append(appliedEffects, models.AppliedEffect{
			Type:       "zoom",
			AnchorX:    geom.AnchorX,
			AnchorY:    geom.AnchorY,
			StartScale: scale.StartScale,
			EndScale:   scale.EndScale,
		})
	}

	// Build FFmpeg command with all effects
	ffmpegArgs := ffmpeg.BuildBatchZoomCommand(&req, effectParams, outputPath)
	log.Printf("🎬 Executing FFmpeg command...")

	// Execute FFmpeg
	result := ffmpeg.Execute(ffmpegArgs)

	// Check execution result
	if !result.Success {
		errMsg := ffmpeg.FormatError(result)
		log.Printf("❌ FFmpeg ERROR: %s", errMsg)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Status:  "error",
			Message: errMsg,
		})
	}

	log.Printf("✅ SUCCESS: Video rendered to %s", outputPath)

	// Return success response with all applied effects
	response := models.BatchZoomResponse{
		Status:         "success",
		AppliedEffects: appliedEffects,
	}

	log.Printf("📤 Response: %+v", response)

	return c.JSON(response)
}
