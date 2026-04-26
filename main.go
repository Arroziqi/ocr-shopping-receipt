package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	_ "ocr/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"google.golang.org/genai"
)

type Item struct {
	Name  string  `json:"name" example:"Aqua 600ml"`
	Qty   int     `json:"qty" example:"2"`
	Price float64 `json:"price" example:"4000"`
}

type Receipt struct {
	StoreName string  `json:"store_name" example:"Alfamart"`
	Date      string  `json:"date" example:"2026-04-26"`
	Items     []Item  `json:"items"`
	Subtotal  float64 `json:"subtotal" example:"8000"`
	Tax       float64 `json:"tax" example:"0"`
	Total     float64 `json:"total" example:"8000"`
}

var geminiClient *genai.Client

// @title OCR Receipt API
// @version 1.0
// @description OCR Receipt Scanner using Gemini + Golang
// @host localhost:8080
// @BasePath /
func main() {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	
	if err != nil {
		log.Fatal(err)
	}

	geminiClient = client

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/ocr-receipt", handleOCR)

	r.Run(":8080")
}

// handleOCR godoc
// @Summary OCR receipt image
// @Description Upload image receipt and extract shopping data
// @Tags OCR
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Receipt image"
// @Success 200 {object} Receipt
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /ocr-receipt [post]
func handleOCR(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "file is required",
		})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed open file",
		})
		return
	}
	defer f.Close()

	imgBytes := make([]byte, file.Size)
	_, err = f.Read(imgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed read file",
		})
		return
	}

	result, raw, err := processReceipt(imgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
			"raw":   raw,
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func processReceipt(img []byte) (Receipt, string, error) {
	ctx := context.Background()

	prompt := `
You are OCR receipt extractor.

Analyze this image and return ONLY valid JSON.
No markdown.
No explanation.
No triple backticks.

{
  "store_name": "",
  "date": "",
  "items": [
    {
      "name": "",
      "qty": 1,
      "price": 0
    }
  ],
  "subtotal": 0,
  "tax": 0,
  "total": 0
}
`

	resp, err := geminiClient.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		[]*genai.Content{
			genai.NewContentFromText(prompt, genai.RoleUser),
			genai.NewContentFromBytes(img, "image/jpeg", genai.RoleUser),
		},
		nil,
	)

	if err != nil {
		return Receipt{}, "", err
	}

	raw := resp.Text()

	clean := cleanJSON(raw)

	var receipt Receipt
	err = json.Unmarshal([]byte(clean), &receipt)
	if err != nil {
		return Receipt{}, raw, err
	}

	return receipt, raw, nil
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)

	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")

	re := regexp.MustCompile(`(?s)\{.*\}`)
	match := re.FindString(s)
	if match != "" {
		return match
	}

	return s
}
