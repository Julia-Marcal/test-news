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

var apiKey = config.LoadAPIKey()

func FetchRawData(country string) ([]byte, error) {
	url := fmt.Sprintf(urlHeadlines, country, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching headlines: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	return body, nil
}

func ParseResponse(data []byte) ([]Article, error) {
	var response Response
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("error parsing JSON: %w", err)
	}
	return response.Articles, nil
}

func GetHeadlines(country string) ([]Article, error) {
	data, err := FetchRawData(country)

	if err != nil {
		return nil, err
	}

	articles, err := ParseResponse(data)

	if err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	for i, article := range articles {
		if i >= 5 {
			break
		}
		fmt.Printf("%d. %s\n", i+1, article.Title)
	}

	return articles, nil
}
