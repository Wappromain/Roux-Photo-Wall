package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wappromain/roux-photo-wall/internal/photos"
)

var testTheme = ThemeConfig{Key: "christmas", Label: "Christmas"}

var quietLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func photo(id, theme string) photos.Photo {
	return photos.Photo{ID: id, Theme: theme, Photographer: "Patrick",
		Location: "Old Port", Caption: "Evening light", ImageKey: "photos/" + id + ".jpg"}
}

func newTestServer(t *testing.T, seed ...photos.Photo) *Server {
	t.Helper()
	store := photos.NewMemoryStore()
	for _, p := range seed {
		if err := store.Create(context.Background(), p); err != nil {
			t.Fatal(err)
		}
	}
	return NewServer(store, testTheme, quietLogger)
}

// do sends a request to the server and returns the recorded response.
func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s) // raw body, used for invalid JSON
	} else if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, &buf))
	return rec
}

func TestHealth(t *testing.T) {
	if rec := do(t, newTestServer(t), "GET", "/healthz", nil); rec.Code != 200 {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestSlideshowUsesAllOtherThemesAsFallback(t *testing.T) {
	s := newTestServer(t, photo("v1", "Views of the City"), photo("h1", "Halloween in Maine"))
	rec := do(t, s, "GET", "/api/slideshow", nil)
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var show photos.Slideshow
	_ = json.NewDecoder(rec.Body).Decode(&show)
	if show.Banner != "Christmas collection coming soon" {
		t.Errorf("banner = %q", show.Banner)
	}
	if len(show.Slides) != 2 {
		t.Errorf("got %d slides, want 2", len(show.Slides))
	}
}

func TestSlideshowThemeMatchIgnoresCase(t *testing.T) {
	s := newTestServer(t, photo("c1", "Christmas"))
	var show photos.Slideshow
	_ = json.NewDecoder(do(t, s, "GET", "/api/slideshow", nil).Body).Decode(&show)
	if show.Banner != "" {
		t.Errorf("expected no banner, got %q", show.Banner)
	}
}

func TestCreateThenGet(t *testing.T) {
	s := newTestServer(t)
	if rec := do(t, s, "POST", "/api/photos", photo("p1", "christmas")); rec.Code != 201 {
		t.Fatalf("create status = %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/photos/p1", nil); rec.Code != 200 {
		t.Errorf("get status = %d", rec.Code)
	}
}

func TestCreateDuplicateReturns409(t *testing.T) {
	s := newTestServer(t, photo("p1", "christmas"))
	if rec := do(t, s, "POST", "/api/photos", photo("p1", "christmas")); rec.Code != 409 {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}

func TestCreateBadInputReturns400(t *testing.T) {
	s := newTestServer(t)
	missingImage := photo("p1", "christmas")
	missingImage.ImageKey = ""

	cases := map[string]any{
		"invalid json":  "{not json",
		"missing image": missingImage,
		"missing id":    photo("", "christmas"),
		"missing theme": photo("p1", ""),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := do(t, s, "POST", "/api/photos", body); rec.Code != 400 {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestGetMissingReturns404(t *testing.T) {
	if rec := do(t, newTestServer(t), "GET", "/api/photos/nope", nil); rec.Code != 404 {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestListFiltersByTheme(t *testing.T) {
	s := newTestServer(t, photo("c1", "christmas"), photo("n1", "new-england"))
	rec := do(t, s, "GET", "/api/photos?theme=christmas", nil)
	var got []photos.Photo
	_ = json.NewDecoder(rec.Body).Decode(&got)
	if len(got) != 1 || got[0].ID != "c1" {
		t.Errorf("got %+v", got)
	}
}

func TestUpdate(t *testing.T) {
	s := newTestServer(t, photo("p1", "christmas"))
	edited := photo("p1", "christmas")
	edited.Caption = "Lights on Exchange St"
	if rec := do(t, s, "PUT", "/api/photos/p1", edited); rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var got photos.Photo
	_ = json.NewDecoder(do(t, s, "GET", "/api/photos/p1", nil).Body).Decode(&got)
	if got.Caption != "Lights on Exchange St" {
		t.Errorf("caption = %q", got.Caption)
	}
}

func TestUpdateMissingReturns404(t *testing.T) {
	if rec := do(t, newTestServer(t), "PUT", "/api/photos/x", photo("x", "christmas")); rec.Code != 404 {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestDelete(t *testing.T) {
	s := newTestServer(t, photo("p1", "christmas"))
	if rec := do(t, s, "DELETE", "/api/photos/p1", nil); rec.Code != 204 {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec := do(t, s, "DELETE", "/api/photos/p1", nil); rec.Code != 404 {
		t.Errorf("second delete status = %d, want 404", rec.Code)
	}
}

// brokenStore fails every call, so we can test 500 handling.
type brokenStore struct{}

var errDown = errors.New("database down")

func (brokenStore) List(context.Context, string) ([]photos.Photo, error) { return nil, errDown }
func (brokenStore) Get(context.Context, string) (photos.Photo, error)    { return photos.Photo{}, errDown }
func (brokenStore) Create(context.Context, photos.Photo) error           { return errDown }
func (brokenStore) Update(context.Context, photos.Photo) error           { return errDown }
func (brokenStore) Delete(context.Context, string) error                 { return errDown }

func TestStoreFailuresReturn500(t *testing.T) {
	s := NewServer(brokenStore{}, testTheme, quietLogger)
	reqs := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/slideshow", nil},
		{"GET", "/api/photos", nil},
		{"GET", "/api/photos/p1", nil},
		{"POST", "/api/photos", photo("p1", "christmas")},
		{"PUT", "/api/photos/p1", photo("p1", "christmas")},
		{"DELETE", "/api/photos/p1", nil},
	}
	for _, r := range reqs {
		if rec := do(t, s, r.method, r.path, r.body); rec.Code != 500 {
			t.Errorf("%s %s: status = %d, want 500", r.method, r.path, rec.Code)
		}
	}
}
