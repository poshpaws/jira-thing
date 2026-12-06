package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

const confluenceContentEndpoint = "/wiki/rest/api/content"

// validateNumericID checks that an ID string is a valid positive integer,
// preventing path injection via crafted IDs like "../../rest/api/3/myself".
func validateNumericID(id, label string) error {
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		return fmt.Errorf("invalid %s %q: must be a numeric ID", label, id)
	}
	return nil
}

// ConfluencePage holds the metadata needed to identify and update a Confluence page.
type ConfluencePage struct {
	ID      string
	Title   string
	Version int
}

// FetchConfluencePage finds a Confluence page by space key and title.
// Returns an error if the page does not exist.
func FetchConfluencePage(ctx context.Context, conn JiraConnection, space, title string) (ConfluencePage, error) {
	endpoint := conn.BaseURL + confluenceContentEndpoint +
		"?spaceKey=" + url.QueryEscape(space) +
		"&title=" + url.QueryEscape(title) +
		"&expand=version"
	req, err := newAuthRequest(ctx, conn, Request{Method: http.MethodGet, Endpoint: endpoint})
	if err != nil {
		return ConfluencePage{}, err
	}
	var result struct {
		Results []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Version struct {
				Number int `json:"number"`
			} `json:"version"`
		} `json:"results"`
		Size int `json:"size"`
	}
	if err := executeRequest(req, &result); err != nil {
		return ConfluencePage{}, err
	}
	if result.Size == 0 || len(result.Results) == 0 {
		return ConfluencePage{}, fmt.Errorf("confluence page %q not found in space %q; create it manually first", title, space)
	}
	r := result.Results[0]
	return ConfluencePage{ID: r.ID, Title: r.Title, Version: r.Version.Number}, nil
}

// FetchConfluencePageBody retrieves a single Confluence page by its numeric ID,
// including its current storage-format body — used to export the page as markdown.
func FetchConfluencePageBody(ctx context.Context, conn JiraConnection, pageID string) (ConfluencePageWithBody, error) {
	if err := validateNumericID(pageID, "page ID"); err != nil {
		return ConfluencePageWithBody{}, err
	}
	endpoint := fmt.Sprintf("%s%s/%s?expand=body.storage,version", conn.BaseURL, confluenceContentEndpoint, pageID)
	req, err := newAuthRequest(ctx, conn, Request{Method: http.MethodGet, Endpoint: endpoint})
	if err != nil {
		return ConfluencePageWithBody{}, err
	}
	var result struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Version struct {
			Number int `json:"number"`
		} `json:"version"`
		Body struct {
			Storage struct {
				Value string `json:"value"`
			} `json:"storage"`
		} `json:"body"`
	}
	if err := executeRequest(req, &result); err != nil {
		return ConfluencePageWithBody{}, err
	}
	return ConfluencePageWithBody{
		ConfluencePage: ConfluencePage{ID: result.ID, Title: result.Title, Version: result.Version.Number},
		Body:           result.Body.Storage.Value,
	}, nil
}

// FetchConfluencePageByID retrieves a single Confluence page by its numeric ID.
func FetchConfluencePageByID(ctx context.Context, conn JiraConnection, pageID string) (ConfluencePage, error) {
	if err := validateNumericID(pageID, "page ID"); err != nil {
		return ConfluencePage{}, err
	}
	endpoint := fmt.Sprintf("%s%s/%s?expand=version", conn.BaseURL, confluenceContentEndpoint, pageID)
	req, err := newAuthRequest(ctx, conn, Request{Method: http.MethodGet, Endpoint: endpoint})
	if err != nil {
		return ConfluencePage{}, err
	}
	var result struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Version struct {
			Number int `json:"number"`
		} `json:"version"`
	}
	if err := executeRequest(req, &result); err != nil {
		return ConfluencePage{}, err
	}
	return ConfluencePage{ID: result.ID, Title: result.Title, Version: result.Version.Number}, nil
}

// ConfluencePageWithBody extends ConfluencePage with the page's current storage body.
type ConfluencePageWithBody struct {
	ConfluencePage
	Body string
}

// ListChildPages returns all direct child pages of parentID, including their storage body.
func ListChildPages(ctx context.Context, conn JiraConnection, parentID string) ([]ConfluencePageWithBody, error) {
	if err := validateNumericID(parentID, "parent ID"); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("%s%s/%s/child/page?expand=body.storage,version&limit=100",
		conn.BaseURL, confluenceContentEndpoint, parentID)
	req, err := newAuthRequest(ctx, conn, Request{Method: http.MethodGet, Endpoint: endpoint})
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Version struct {
				Number int `json:"number"`
			} `json:"version"`
			Body struct {
				Storage struct {
					Value string `json:"value"`
				} `json:"storage"`
			} `json:"body"`
		} `json:"results"`
	}
	if err := executeRequest(req, &result); err != nil {
		return nil, err
	}
	pages := make([]ConfluencePageWithBody, len(result.Results))
	for i, r := range result.Results {
		pages[i] = ConfluencePageWithBody{
			ConfluencePage: ConfluencePage{ID: r.ID, Title: r.Title, Version: r.Version.Number},
			Body:           r.Body.Storage.Value,
		}
	}
	return pages, nil
}

// ListChildPagesSummary returns direct child pages of parentID without their body content.
// Lighter than ListChildPages — used by the space browser TUI where only titles are needed.
func ListChildPagesSummary(ctx context.Context, conn JiraConnection, parentID string) ([]ConfluencePage, error) {
	if err := validateNumericID(parentID, "parent ID"); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("%s%s/%s/child/page?expand=version&limit=100",
		conn.BaseURL, confluenceContentEndpoint, parentID)
	req, err := newAuthRequest(ctx, conn, Request{Method: http.MethodGet, Endpoint: endpoint})
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Version struct {
				Number int `json:"number"`
			} `json:"version"`
		} `json:"results"`
	}
	if err := executeRequest(req, &result); err != nil {
		return nil, err
	}
	pages := make([]ConfluencePage, len(result.Results))
	for i, r := range result.Results {
		pages[i] = ConfluencePage{ID: r.ID, Title: r.Title, Version: r.Version.Number}
	}
	return pages, nil
}

// CreateConfluencePage creates a new child page under parentID in the given space.
func CreateConfluencePage(ctx context.Context, conn JiraConnection, spaceKey, title, parentID, body string) (ConfluencePage, error) {
	if err := validateNumericID(parentID, "parent ID"); err != nil {
		return ConfluencePage{}, err
	}
	payload, err := json.Marshal(map[string]any{
		"type":      "page",
		"title":     title,
		"space":     map[string]any{"key": spaceKey},
		"ancestors": []map[string]any{{"id": parentID}},
		"body": map[string]any{
			"storage": map[string]any{
				"value":          body,
				"representation": "storage",
			},
		},
	})
	if err != nil {
		return ConfluencePage{}, err
	}
	req, err := newAuthRequest(ctx, conn, Request{
		Method:   http.MethodPost,
		Endpoint: conn.BaseURL + confluenceContentEndpoint,
		Body:     bytes.NewReader(payload),
	})
	if err != nil {
		return ConfluencePage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	var result struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Version struct {
			Number int `json:"number"`
		} `json:"version"`
	}
	if err := executeRequest(req, &result); err != nil {
		return ConfluencePage{}, err
	}
	return ConfluencePage{ID: result.ID, Title: result.Title, Version: result.Version.Number}, nil
}

// UpdateConfluencePage replaces the storage-format body of a Confluence page,
// incrementing its version number.
func UpdateConfluencePage(ctx context.Context, conn JiraConnection, id string, version int, title, body string) error {
	if err := validateNumericID(id, "page ID"); err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]any{
		"version": map[string]any{"number": version + 1},
		"title":   title,
		"type":    "page",
		"body": map[string]any{
			"storage": map[string]any{
				"value":          body,
				"representation": "storage",
			},
		},
	})
	if err != nil {
		return err
	}
	req, err := newAuthRequest(ctx, conn, Request{
		Method:   http.MethodPut,
		Endpoint: fmt.Sprintf("%s%s/%s", conn.BaseURL, confluenceContentEndpoint, id),
		Body:     bytes.NewReader(payload),
	})
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return executeRequest(req, nil)
}
