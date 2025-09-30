package api

import (
	"fmt"
	"testing"

	"github.com/Julia-Marcal/test-news/internal/config"
)

func TestGetHeadlines(t *testing.T) {
	type testCase struct {
		//Input Values
		country string
		//Expected Values
		expected []Article
		err      error
	}

	config.LoadAPIKey()

	t.Run("validate GetHeadlines function", func(t *testing.T) {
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
