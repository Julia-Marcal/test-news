package main

import (
	"fmt"

	"github.com/Julia-Marcal/test-news/internal/api"
)

func main() {
	fmt.Println("Fetching news headlines...")
	api.GetHeadlines()
}
