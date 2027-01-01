package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"math/rand"
	"os"

	"github.com/gofiber/fiber/v3"
)

//go:embed quotes.json
var quotesFile []byte

type Quote struct {
	ID     int    `json:"id"`
	Author string `json:"author"`
	Text   string `json:"text"`
	Source string `json:"source"`
	Year   string `json:"year"`
}

type quoteData struct {
	Quotes []Quote `json:"quotes"`
}

var quotes []Quote

func init() {
	var data quoteData
	if err := json.Unmarshal(quotesFile, &data); err != nil {
		log.Fatalf("failed to parse embedded quotes: %v", err)
	}
	quotes = data.Quotes
}

func randomQuote() Quote {
	return quotes[rand.Intn(len(quotes))]
}

func rootHandler(c fiber.Ctx) error {
	q := randomQuote()
	c.Set(fiber.HeaderContentType, fiber.MIMETextPlainCharsetUTF8)
	return c.SendString(q.Text + " - " + q.Author)
}

func quoteJSONHandler(c fiber.Ctx) error {
	return c.JSON(randomQuote())
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	app := fiber.New()
	app.Get("/", rootHandler)
	app.Get("/getquotejson", quoteJSONHandler)

	log.Printf("listening on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
