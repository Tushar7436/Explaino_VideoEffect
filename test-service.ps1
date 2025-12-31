# Test the service with curl

# 1. Start the service
.\video-export-service.exe

# 2. In another terminal, send a request
curl -X POST http://localhost:3000/render/zoom `
    -H "Content-Type: application/json" `
    -d "@example-request.json"

# Or with inline JSON
curl -X POST http://localhost:3000/render/zoom `
    -H "Content-Type: application/json" `
    -d '{
    "inputVideoPath": "video.webm",
    "effect": "zoom",
    "startTimeMs": 1000,
    "durationMs": 2000,
    "frame": {"width": 1920, "height": 1080},
    "boundingBox": {"x": 500, "y": 300, "width": 200, "height": 100}
  }'

# Test batch processing (multiple zoom effects)
curl -X POST http://localhost:3000/render/zoom/batch `
    -H "Content-Type: application/json" `
    -d "@example-batch-request.json"

# Or batch with inline JSON
curl -X POST http://localhost:3000/render/zoom/batch `
    -H "Content-Type: application/json" `
    -d '{
    "inputVideoPath": "video.webm",
    "frame": {"width": 1920, "height": 1080},
    "effects": [
      {
        "startTimeMs": 1000,
        "durationMs": 2000,
        "boundingBox": {"x": 640, "y": 320, "width": 240, "height": 48}
      },
      {
        "startTimeMs": 5000,
        "durationMs": 1500,
        "boundingBox": {"x": 800, "y": 400, "width": 300, "height": 60}
      }
    ]
  }'

