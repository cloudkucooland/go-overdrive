package overdrive

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestResolveLibrary(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET request, got %s", r.Method)
		}
		if r.URL.Path != "/libraries/frisco" {
			t.Errorf("expected path /libraries/frisco, got %s", r.URL.Path)
		}
		if r.Header.Get("X-Client-ID") != "dewey" {
			t.Errorf("expected X-Client-ID header 'dewey', got %s", r.Header.Get("X-Client-ID"))
		}

		data, err := os.ReadFile("testdata/library_frisco.json")
		if err != nil {
			t.Fatalf("failed to read test fixture: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	defer ts.Close()

	client := New(WithBaseURL(ts.URL), WithClientID("dewey"))
	ctx := context.Background()

	lib, err := client.ResolveLibrary(ctx, "frisco")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if lib.ID != "frisco" {
		t.Errorf("expected library ID 'frisco', got '%s'", lib.ID)
	}
	if lib.Name != "Frisco Public Library" {
		t.Errorf("expected library name 'Frisco Public Library', got '%s'", lib.Name)
	}
}

func TestSearchMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET request, got %s", r.Method)
		}
		if r.URL.Path != "/libraries/frisco/media" {
			t.Errorf("expected path /libraries/frisco/media, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("query") != "python" {
			t.Errorf("expected query param 'python', got %s", r.URL.Query().Get("query"))
		}

		data, err := os.ReadFile("testdata/search_media.json")
		if err != nil {
			t.Fatalf("failed to read test fixture: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	defer ts.Close()

	client := New(WithBaseURL(ts.URL))
	ctx := context.Background()

	res, err := client.SearchMedia(ctx, "frisco", "python", WithPage(1), WithPerPage(10), WithMediaType("ebook"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.TotalItems != 1 {
		t.Errorf("expected 1 total item, got %d", res.TotalItems)
	}
	if len(res.Items) != 1 {
		t.Fatalf("expected 1 item in slice, got %d", len(res.Items))
	}
	if res.Items[0].Title != "JavaScript for Kids" {
		t.Errorf("expected title 'JavaScript for Kids', got '%s'", res.Items[0].Title)
	}
}

func TestGetAvailability(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/libraries/frisco/media/availability" {
			t.Errorf("expected path /libraries/frisco/media/availability, got %s", r.URL.Path)
		}

		data, err := os.ReadFile("testdata/availability.json")
		if err != nil {
			t.Fatalf("failed to read test fixture: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	defer ts.Close()

	client := New(WithBaseURL(ts.URL))
	ctx := context.Background()

	avail, err := client.GetAvailability(ctx, "frisco", []string{"2066713"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(avail) != 1 {
		t.Fatalf("expected 1 availability item, got %d", len(avail))
	}
	if avail[0].ID != "2066713" {
		t.Errorf("expected ID '2066713', got '%s'", avail[0].ID)
	}
	if !avail[0].IsAvailable {
		t.Errorf("expected isAvailable to be true")
	}
}
