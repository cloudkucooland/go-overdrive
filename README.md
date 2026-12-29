# go-overdrive

`go-overdrive` is a lightweight Go client library for interacting with the OverDrive Thunder API (v2).

## Purpose

This library provides simple and idiomatic access to OverDrive digital library services, allowing applications to resolve library locations, search for media, and check availability.

## API Overview

- **Client Creation**: `New(opts ...Option) *Client`
  - Options: `WithBaseURL`, `WithClientID`, `WithUserAgent`, `WithHTTPClient`
- **Libraries**:
  - `ResolveLibrary(ctx context.Context, key string) (*Library, error)`
- **Media**:
  - `SearchMedia(ctx context.Context, libraryID, query string, opts ...SearchOption) (*SearchResponse, error)`
  - `GetAvailability(ctx context.Context, libraryID string, mediaIDs []string) ([]Availability, error)`

## License

This project is licensed under the terms of the [BSD 2-Clause License](LICENSE).

---
*Note: This project was coded with Gemini assistance.*
