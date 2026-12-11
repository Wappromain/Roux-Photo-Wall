package main

import (
	"context"
	"log/slog"

	"github.com/Wappromain/roux-photo-wall/internal/photos"
)

func seedLocal(store photos.Store, logger *slog.Logger) {
	seed := []photos.Photo{
		{ID: "ne-1", Theme: "Views of the City", Photographer: "Kai Tse Yang", Location: "Portland Head Light", Caption: "Late Morning Lighthouse Views", ImageKey: "photos/ne-1.jpg"},
		{ID: "ne-2", Theme: "Views of the City", Photographer: "Patrick", Location: "Bug Light Park", Caption: "A bench to sit away your worries", ImageKey: "photos/ne-2.jpg"},
		{ID: "ne-3", Theme: "Halloween in Maine", Photographer: "Patrick", Location: "A Spooky day in Westbrook", Caption: "The Creatures Coming Out At Night", ImageKey: "photos/ne-3.jpg"},
		{ID: "ne-4", Theme: "Maine Fall-iage", Photographer: "Sid", Location: "Sugarloaf Mountain Trail", Caption: "A beautiful morning", ImageKey: "photos/ne-4.jpg"},
		{ID: "ne-5", Theme: "Halloween in Maine", Photographer: "Aryaan", Location: "You don't wanna know", Caption: "Walk. If you dare!", ImageKey: "photos/ne-5.jpg"},
	}
	for _, p := range seed {
		if err := store.Create(context.Background(), p); err != nil {
			logger.Warn("seed failed", "id", p.ID, "error", err)
		}
	}
}
