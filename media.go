package overdrive

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// SearchOption configures media search parameters.
type SearchOption func(url.Values)

// WithPage sets the pagination page number.
func WithPage(page int) SearchOption {
	return func(q url.Values) {
		q.Set("page", strconv.Itoa(page))
	}
}

// WithPerPage sets the number of results per page.
func WithPerPage(perPage int) SearchOption {
	return func(q url.Values) {
		q.Set("perPage", strconv.Itoa(perPage))
	}
}

// WithMediaType filters by media type (e.g. "ebook", "audiobook", "magazine").
func WithMediaType(mediaType string) SearchOption {
	return func(q url.Values) {
		q.Set("mediaType", mediaType)
	}
}

// WithFormat filters by format ID (e.g. "ebook-epub-adobe", "audiobook-mp3").
func WithFormat(format string) SearchOption {
	return func(q url.Values) {
		q.Set("format", format)
	}
}

// SearchMedia searches a specific library's catalog for media.
// It calls GET /v2/libraries/{libraryID}/media.
func (c *Client) SearchMedia(ctx context.Context, libraryID, query string, opts ...SearchOption) (*SearchResponse, error) {
	if libraryID == "" {
		return nil, fmt.Errorf("libraryID cannot be empty")
	}

	path := fmt.Sprintf("/libraries/%s/media", libraryID)
	q := url.Values{}
	if query != "" {
		q.Set("query", query)
	}
	for _, opt := range opts {
		opt(q)
	}

	req, err := c.newRequest(ctx, "GET", path, q, nil)
	if err != nil {
		return nil, err
	}

	var res SearchResponse
	if err := c.do(req, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetAvailability performs a batch availability lookup for multiple media IDs in a library.
// It calls POST /v2/libraries/{libraryID}/media/availability.
func (c *Client) GetAvailability(ctx context.Context, libraryID string, mediaIDs []string) ([]Availability, error) {
	if libraryID == "" {
		return nil, fmt.Errorf("libraryID cannot be empty")
	}
	if len(mediaIDs) == 0 {
		return nil, fmt.Errorf("mediaIDs cannot be empty")
	}

	path := fmt.Sprintf("/libraries/%s/media/availability", libraryID)
	payload := map[string][]string{
		"ids": mediaIDs,
	}

	req, err := c.newRequest(ctx, "POST", path, nil, payload)
	if err != nil {
		return nil, err
	}

	var res AvailabilityResponse
	if err := c.do(req, &res); err != nil {
		return nil, err
	}

	return res.Items, nil
}
