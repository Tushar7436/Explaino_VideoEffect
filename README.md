# Explano Video Export Service

A Go-based video rendering service that receives zoom effect instructions via HTTP and produces rendered videos using FFmpeg.

## Features

- **HTTP API** using Fiber framework
- **Single zoom effect** processing
- **Batch zoom processing** - multiple effects in one request
- **Deterministic FFmpeg execution** for zoom effects
- **Intelligent auto-scaling** based on bounding box size
- **Time-based zoom interpolation** (not frame-based)
- **Input validation** to prevent invalid FFmpeg execution

## Architecture

```
Frontend → HTTP POST → Go Server → FFmpeg → Rendered Video
```

## Prerequisites

- **Go 1.21+**
- **FFmpeg** installed and available in PATH

## Installation

```bash
# Clone or navigate to the project directory
cd Explano_videoExport

# Install dependencies
go mod download

# Run the service
go run main.go
```

The service will start on `http://localhost:3000`

---

## API Endpoints

### 1. Single Zoom Effect

**Endpoint:** `POST /render/zoom`

Apply one zoom effect to a video.

**Request Body:**
```json
{
  "inputVideoPath": "video.webm",
  "effect": "zoom",
  "startTimeMs": 1000,
  "durationMs": 2000,
  "frame": {
    "width": 1920,
    "height": 1080
  },
  "boundingBox": {
    "x": 640,
    "y": 320,
    "width": 240,
    "height": 48
  }
}
```

**Success Response:**
```json
{
  "status": "success",
  "appliedEffect": {
    "type": "zoom",
    "anchorX": 0.3958,
    "anchorY": 0.3185,
    "startScale": 1.0,
    "endScale": 1.62
  }
}
```

---

### 2. Batch Zoom Processing (Multiple Effects)

**Endpoint:** `POST /render/zoom/batch`

Apply multiple zoom effects to a video in one request.

**Request Body:**
```json
{
  "inputVideoPath": "video.webm",
  "frame": {
    "width": 1920,
    "height": 1080
  },
  "effects": [
    {
      "startTimeMs": 1000,
      "durationMs": 2000,
      "boundingBox": {
        "x": 640,
        "y": 320,
        "width": 240,
        "height": 48
      }
    },
    {
      "startTimeMs": 5000,
      "durationMs": 1500,
      "boundingBox": {
        "x": 800,
        "y": 400,
        "width": 300,
        "height": 60
      }
    }
  ]
}
```

**Success Response:**
```json
{
  "status": "success",
  "appliedEffects": [
    {
      "type": "zoom",
      "anchorX": 0.3958,
      "anchorY": 0.3185,
      "startScale": 1.0,
      "endScale": 1.62
    },
    {
      "type": "zoom",
      "anchorX": 0.4479,
      "anchorY": 0.3981,
      "startScale": 1.0,
      "endScale": 1.45
    }
  ]
}
```

**Benefits of Batch Processing:**
- ✅ One HTTP request instead of multiple
- ✅ One FFmpeg execution (faster)
- ✅ One output video with all effects
- ✅ Guaranteed synchronization

---

### 3. Health Check

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "ok",
  "service": "explano-video-export"
}
```

---

## Error Response

All endpoints return errors in this format:

```json
{
  "status": "error",
  "message": "Validation failed: bounding box exceeds frame width"
}
```

---

## How It Works

### 1. Input Validation
- Validates bounding box is within frame bounds
- Ensures positive dimensions and duration
- Checks required paths are present

### 2. Geometry Derivation
- Computes bounding box center: `(cx, cy)`
- Calculates normalized anchors: `(anchorX, anchorY)` in 0-1 space

### 3. Auto-Scale Calculation
- Computes area ratio, width ratio, and height ratio
- Selects effective ratio (max of three)
- Maps to scale based on thresholds:
  - `< 1%`: scale 1.5-2.0 (high zoom)
  - `1-10%`: scale 1.2-1.5 (medium zoom)
  - `10-50%`: scale 1.0-1.2 (low zoom)
  - `> 50%`: scale 1.0 (no zoom)
- Clamps to [1.0, 2.5]

### 4. FFmpeg Execution
- Builds time-based filter with scale interpolation
- Applies zoom only between `startTime` and `endTime`
- Uses bilinear interpolation for smooth scaling
- Centers crop around anchor point
- For batch: chains multiple filters in one execution

### 5. Output
- Auto-generates unique filename: `outputs/output_<timestamp>.mp4`
- Returns success status with applied effect parameters
- No file path in response (just 200 OK)

---

## Testing

```bash
# Run all tests
go test ./... -v

# Run specific package tests
go test ./validation/... -v
go test ./zoom/... -v
```

---

## Example Usage

### Single Zoom
```bash
curl -X POST http://localhost:3000/render/zoom \
  -H "Content-Type: application/json" \
  -d @example-request.json
```

### Batch Zoom
```bash
curl -X POST http://localhost:3000/render/zoom/batch \
  -H "Content-Type: application/json" \
  -d @example-batch-request.json
```

---

## Project Structure

```
.
├── main.go                      # Application entry point
├── models/
│   ├── request.go              # Single zoom request
│   ├── response.go             # Single zoom response
│   ├── batch_request.go        # Batch zoom request
│   └── batch_response.go       # Batch zoom response
├── validation/
│   ├── validator.go            # Single zoom validation
│   ├── validator_test.go       # Validation tests
│   └── batch_validator.go      # Batch zoom validation
├── zoom/
│   ├── geometry.go             # Geometry calculations
│   ├── geometry_test.go        # Geometry tests
│   ├── scale.go                # Scale calculations
│   └── scale_test.go           # Scale tests
├── ffmpeg/
│   ├── builder.go              # Single zoom FFmpeg command
│   ├── batch_builder.go        # Batch zoom FFmpeg command
│   └── executor.go             # FFmpeg executor
├── handlers/
│   ├── zoom.go                 # Single zoom handler
│   └── batch_zoom.go           # Batch zoom handler
└── outputs/                     # Generated videos (auto-created)
```

---

## Design Principles

- **No guessing**: All behavior is deterministic
- **No CSS dependencies**: Pure pixel-based calculations
- **Fact-based**: Only processes provided data
- **Time-based**: Zoom is time-based, not frame-based
- **Validation first**: Prevents invalid FFmpeg execution
- **Efficient**: Batch processing uses one FFmpeg execution

---

## Frontend Integration

### For Single Zoom Effect
Use: `POST /render/zoom`

### For Multiple Zoom Effects (Recommended)
Use: `POST /render/zoom/batch`

**Frontend sends:**
- Input video path
- Frame dimensions
- Array of effects (timing + bounding box)

**Backend returns:**
- Success status
- Array of applied effects with computed parameters
- Video saved to `outputs/` directory

---

## License

MIT
