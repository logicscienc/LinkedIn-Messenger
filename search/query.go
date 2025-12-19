package search

// SearchQuery represents a logical search request.
// This is intentionally decoupled from any specific platform.
import (
	"net/url"
	"strings"
)
type SearchQuery struct {
	Title    string
	Company  string
	Location string
	Keywords []string
}



// BuildURL converts a SearchQuery into a mock LinkedIn search URL
func (q *SearchQuery) BuildURL() string {
	base := "https://www.linkedin.com/search/results/people/"

	params := url.Values{}

	if q.Title != "" {
		params.Set("title", q.Title)
	}
	if q.Company != "" {
		params.Set("company", q.Company)
	}
	if q.Location != "" {
		params.Set("location", q.Location)
	}
	if len(q.Keywords) > 0 {
		params.Set("keywords", strings.Join(q.Keywords, ","))
	}

	return base + "?" + params.Encode()
}

