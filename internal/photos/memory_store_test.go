package photos

import (
	"context"
	"errors"
	"testing"
)

func samplePhoto(id, theme string) Photo {
	return Photo{ID: id, Theme: theme, Photographer: "Patrick",
		Location: "Old Port", Caption: "Evening light", ImageKey: "photos/" + id + ".jpg"}
}

func TestCreateAndGet(t *testing.T) {
	s, ctx := NewMemoryStore(), context.Background()
	p := samplePhoto("p1", "new-england")
	if err := s.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(ctx, "p1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != p {
		t.Errorf("got %+v, want %+v", got, p)
	}
}

func TestGetMissingReturnsNotFound(t *testing.T) {
	_, err := NewMemoryStore().Get(context.Background(), "nope")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestCreateDuplicateFails(t *testing.T) {
	s, ctx := NewMemoryStore(), context.Background()
	_ = s.Create(ctx, samplePhoto("p1", "new-england"))
	if err := s.Create(ctx, samplePhoto("p1", "new-england")); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("got %v, want ErrAlreadyExists", err)
	}
}

func TestListFiltersByTheme(t *testing.T) {
	s, ctx := NewMemoryStore(), context.Background()
	_ = s.Create(ctx, samplePhoto("a", "christmas"))
	_ = s.Create(ctx, samplePhoto("b", "new-england"))
	_ = s.Create(ctx, samplePhoto("c", "new-england"))

	got, _ := s.List(ctx, "new-england")
	if len(got) != 2 {
		t.Fatalf("got %d photos, want 2", len(got))
	}
	all, _ := s.List(ctx, "")
	if len(all) != 3 {
		t.Errorf("got %d photos, want 3", len(all))
	}
}

func TestUpdate(t *testing.T) {
	s, ctx := NewMemoryStore(), context.Background()
	p := samplePhoto("p1", "new-england")
	_ = s.Create(ctx, p)
	p.Caption = "Fog over the wharf"
	if err := s.Update(ctx, p); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ := s.Get(ctx, "p1")
	if got.Caption != "Fog over the wharf" {
		t.Errorf("caption not updated: %q", got.Caption)
	}
}

func TestUpdateMissingReturnsNotFound(t *testing.T) {
	err := NewMemoryStore().Update(context.Background(), samplePhoto("x", "christmas"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	s, ctx := NewMemoryStore(), context.Background()
	_ = s.Create(ctx, samplePhoto("p1", "new-england"))
	if err := s.Delete(ctx, "p1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(ctx, "p1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("photo still present after delete")
	}
	if err := s.Delete(ctx, "p1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: got %v, want ErrNotFound", err)
	}
}
