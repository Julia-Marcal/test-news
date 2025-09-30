package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Julia-Marcal/test-news/internal/config"
)

type Response struct {
	Status       string    `json:"status"`
	TotalResults int       `json:"totalResults"`
	Articles     []Article `json:"articles"`
}

type Article struct {
	Source struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"source"`
	Author      string `json:"author"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	URLToImage  string `json:"urlToImage"`
}

const urlBase = "https://newsapi.org/v2/"
const urlHeadlines = urlBase + "top-headlines?country=%s&apiKey=%s"
const country = "us"

var apiKey = config.LoadAPIKey()

func GetHeadlines() {
	url := fmt.Sprintf(urlHeadlines, country, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching headlines:", err)
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}

	var newsResponse Response
	if err := json.Unmarshal(body, &newsResponse); err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
		return
	}

	fmt.Println(newsResponse.Articles)
}
