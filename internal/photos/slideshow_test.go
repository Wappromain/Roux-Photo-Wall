package photos

import (
	"slices"
	"testing"
)

func ids(ps []Photo) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.ID)
	}
	return out
}

func photosWithIDs(theme string, idList ...string) []Photo {
	out := []Photo{}
	for _, id := range idList {
		out = append(out, samplePhoto(id, theme))
	}
	return out
}

func TestNoThemedPhotosShowsFallbackWithBanner(t *testing.T) {
	fallback := photosWithIDs("new-england", "x", "y")
	show := BuildSlideshow("Christmas", nil, fallback)

	if show.Banner != "Christmas collection coming soon" {
		t.Errorf("banner = %q", show.Banner)
	}
	if got := ids(show.Slides); !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("slides = %v", got)
	}
}

func TestThemedOnlyHasNoBanner(t *testing.T) {
	themed := photosWithIDs("christmas", "a", "b")
	show := BuildSlideshow("Christmas", themed, nil)

	if show.Banner != "" {
		t.Errorf("expected no banner, got %q", show.Banner)
	}
	if got := ids(show.Slides); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("slides = %v", got)
	}
}

func TestInterleavesTwoThemedThenOneFallback(t *testing.T) {
	themed := photosWithIDs("christmas", "a", "b", "c", "d")
	fallback := photosWithIDs("new-england", "x", "y")
	show := BuildSlideshow("Christmas", themed, fallback)

	want := []string{"a", "b", "x", "c", "d", "y"}
	if got := ids(show.Slides); !slices.Equal(got, want) {
		t.Errorf("slides = %v, want %v", got, want)
	}
}

func TestLeftoverFallbackGoesAtEnd(t *testing.T) {
	themed := photosWithIDs("christmas", "a")
	fallback := photosWithIDs("new-england", "x", "y", "z")
	show := BuildSlideshow("Christmas", themed, fallback)

	want := []string{"a", "x", "y", "z"}
	if got := ids(show.Slides); !slices.Equal(got, want) {
		t.Errorf("slides = %v, want %v", got, want)
	}
}

func TestEmptyEverythingReturnsEmptySlides(t *testing.T) {
	show := BuildSlideshow("Christmas", nil, nil)
	if show.Slides == nil || len(show.Slides) != 0 {
		t.Errorf("want empty non-nil slides, got %v", show.Slides)
	}
}