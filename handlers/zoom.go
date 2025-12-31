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

// HandleZoomRender handles the POST /render/zoom endpoint
func HandleZoomRender(c *fiber.Ctx) error {
	// Parse request body
	var req models.ZoomRequest
	if err := c.BodyParser(&req); err != nil {
		errMsg := "Invalid request body: " + err.Error()
		log.Printf("❌ ERROR: %s", errMsg)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Status:  "error",
			Message: errMsg,
		})
	}

	log.Printf("📥 Received single zoom request for: %s", req.InputVideoPath)

	// Validate request
	if err := validation.ValidateZoomRequest(&req); err != nil {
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

	// Compute zoom geometry
	geom := zoom.ComputeGeometry(req.Frame, req.BoundingBox)

	// Compute scale parameters
	scale := zoom.ComputeScale(req.Frame, req.BoundingBox)

	// Minimum duration policy to prevent abrupt zooms
	const maxDelta = 0.02
	const fps = 120.0
	delta := math.Abs(scale.EndScale - 1.0)
	requiredDurationMs := int((delta / (maxDelta * fps)) * 1000)
	
	if requiredDurationMs > req.DurationMs {
		log.Printf("  ⏱️  Duration extended %dms → %dms (smooth motion)", req.DurationMs, requiredDurationMs)
		req.DurationMs = requiredDurationMs
	}

	log.Printf("  📍 Effect: time=%.2fs-%.2fs, anchor=(%.3f,%.3f), scale=%.3f→%.3f",
		float64(req.StartTimeMs)/1000.0,
		float64(req.StartTimeMs+req.DurationMs)/1000.0,
		geom.AnchorX, geom.AnchorY,
		scale.StartScale, scale.EndScale,
	)

	// Build FFmpeg command with generated output path
	ffmpegArgs := ffmpeg.BuildZoomCommand(&req, geom, scale, outputPath)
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

	// Return success response (no output path, just status and effect details)
	response := models.ZoomResponse{
		Status: "success",
		AppliedEffect: models.AppliedEffect{
			Type:       "zoom",
			AnchorX:    geom.AnchorX,
			AnchorY:    geom.AnchorY,
			StartScale: scale.StartScale,
			EndScale:   scale.EndScale,
		},
	}

	log.Printf("📤 Response: %+v", response)

	return c.JSON(response)
}
