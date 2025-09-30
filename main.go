package main

import (
	"fmt"

	"github.com/Julia-Marcal/test-news/internal/api"
)

const country = "us"

func main() {
	fmt.Println("Fetching news headlines...")
	api.GetHeadlines(country)
}
