# OCR Shopping Receipt

A small Go REST API that takes a photo of a shopping receipt and returns structured JSON (store name, date, line items, subtotal, tax, total). Text extraction is done by Google Gemini (`gemini-2.5-flash`) through the official Go GenAI SDK.

## Features

- `POST /ocr-receipt` accepts a receipt image as a multipart upload.
- Gemini reads the image and returns the receipt as JSON.
- Cleans up the model output (strips Markdown code fences, keeps the first `{...}` block) before decoding it into a typed `Receipt` struct.
- If the model output can't be parsed, the error response includes the raw model text to help with debugging.
- Interactive Swagger UI generated with swaggo.

## Tech Stack

- **Language:** Go (module `ocr`, `go 1.25.8`)
- **HTTP framework:** [Gin](https://github.com/gin-gonic/gin)
- **AI / OCR:** [Google GenAI Go SDK](https://pkg.go.dev/google.golang.org/genai), model `gemini-2.5-flash`
- **API docs:** [swaggo/swag](https://github.com/swaggo/swag) + [gin-swagger](https://github.com/swaggo/gin-swagger)

## Architecture

```
ocr-shopping-receipt/
├── main.go          # Server setup, /ocr-receipt handler, Gemini call, JSON cleanup
├── docs/            # Generated Swagger spec (docs.go, swagger.json, swagger.yaml)
├── receipt.jpg      # Sample receipt image
├── go.mod
└── go.sum
```

Request flow:

```
client --multipart(file)--> Gin handler --image + prompt--> Gemini 2.5 Flash
                                 ^                                |
                                 +------ JSON (cleaned + parsed) -+
```

## API

Base URL: `http://localhost:8080`

| Method | Path           | Description                                   |
|--------|----------------|-----------------------------------------------|
| POST   | `/ocr-receipt` | Upload a receipt image (`file` form field) and get structured data back |
| GET    | `/swagger/*any`| Swagger UI (`/swagger/index.html`)            |

### Example

```bash
curl -X POST http://localhost:8080/ocr-receipt \
  -F "file=@receipt.jpg"
```

Response (`200 OK`):

```json
{
  "store_name": "Alfamart",
  "date": "2026-04-26",
  "items": [
    { "name": "Aqua 600ml", "qty": 2, "price": 4000 }
  ],
  "subtotal": 8000,
  "tax": 0,
  "total": 8000
}
```

Errors:

- `400` with `{"error": "file is required"}` when there's no `file` field.
- `500` with `{"error": "...", "raw": "..."}` when the file can't be read, Gemini fails, or the model output isn't valid JSON.

## Getting Started

### Prerequisites

- Go 1.25+
- A Google Gemini API key

### Environment Variables

| Name             | Description                     |
|------------------|---------------------------------|
| `GEMINI_API_KEY` | API key for the Gemini API      |

### Run

```bash
export GEMINI_API_KEY=<your-key>
go run .
```

The server listens on port `8080` (hard-coded). Open `http://localhost:8080/swagger/index.html` for the Swagger UI.

### Regenerate Swagger docs (optional)

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init
```

## Notes

- Images are always sent to Gemini with MIME type `image/jpeg`, so JPEG uploads are the safest choice.
- There are no tests, no Dockerfile, and no persistence. Each request is processed on its own and nothing is stored.
