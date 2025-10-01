package api

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Julia-Marcal/test-news/internal/config"
)

func createSampleResponseJSON(articles []Article) []byte {
	response := Response{
		Status:       "ok",
		TotalResults: len(articles),
		Articles:     articles,
	}
	data, _ := json.Marshal(response)
	return data
}

func createSampleArticle(title, author string) Article {
	return Article{
		Source: struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{
			ID:   "test-source",
			Name: "Test Source",
		},
		Author:      author,
		Title:       title,
		Description: "Test description",
		URL:         "https://example.com",
		URLToImage:  "https://example.com/image.jpg",
	}
}

func TestParseResponse(t *testing.T) {
	t.Run("valid JSON with articles", func(t *testing.T) {
		expectedArticles := []Article{
			createSampleArticle("Test Article 1", "Author 1"),
			createSampleArticle("Test Article 2", "Author 2"),
		}
		jsonData := createSampleResponseJSON(expectedArticles)

		articles, err := ParseResponse(jsonData)

		if err != nil {
			t.Errorf("ParseResponse() returned unexpected error: %v", err)
		}

		if len(articles) != 2 {
			t.Errorf("ParseResponse() returned %d articles, expected 2", len(articles))
		}

		if articles[0].Title != "Test Article 1" {
			t.Errorf("ParseResponse() first article title = %s, expected 'Test Article 1'", articles[0].Title)
		}

		if articles == nil {
			t.Error("ParseResponse() returned nil articles slice")
		}

		var _ []Article = articles

		for i, article := range articles {
			if article.Source.ID == "" && article.Source.Name == "" {
				t.Errorf("Article %d has empty source information", i)
			}
			if article.Title == "" {
				t.Errorf("Article %d has empty title", i)
			}
		}

	})

	t.Run("empty response", func(t *testing.T) {
		jsonData := createSampleResponseJSON([]Article{})
		articles, err := ParseResponse(jsonData)

		if err != nil {
			t.Errorf("ParseResponse() returned unexpected error: %v", err)
		}

		if len(articles) != 0 {
			t.Errorf("ParseResponse() returned %d articles, expected 0", len(articles))
		}
	})
}

func TestGetHeadlines(t *testing.T) {
	type testCase struct {
		//Input Values
		country string
		//Expected Values
		expected []Article
		err      error
	}

	config.LoadAPIKey()

	t.Run("validate integration of GetHeadlines function", func(t *testing.T) {
		testCases := []testCase{
			{
				country:  "us",
				expected: []Article{},
				err:      nil,
			},
		}

		for _, test := range testCases {
			t.Run(fmt.Sprintf("testing case: %v", test), func(t *testing.T) {
				got, err := GetHeadlines(test.country)

				if err != nil {
					t.Errorf("GetHeadlines() returned error: %v", err)
					return
				}

				if len(got) == 0 {
					t.Errorf("GetHeadlines() returned empty slice, expected some articles")
				}

				t.Logf("Got %d articles for country %s", len(got), test.country)
			})
		}
	})

}
