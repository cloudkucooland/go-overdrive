package overdrive

import (
	"context"
	"fmt"
)

// ResolveLibrary resolves a library by its preferred key, subdomain, or numeric ID (e.g. "frisco").
// It calls GET /v2/libraries/{key}.
func (c *Client) ResolveLibrary(ctx context.Context, key string) (*Library, error) {
	if key == "" {
		return nil, fmt.Errorf("library key cannot be empty")
	}

	path := fmt.Sprintf("/libraries/%s", key)
	req, err := c.newRequest(ctx, "GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	var lib Library
	if err := c.do(req, &lib); err != nil {
		return nil, err
	}

	return &lib, nil
}
