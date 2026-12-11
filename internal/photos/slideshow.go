package photos

// Slideshow is what the display screen receives.
type Slideshow struct {
	Theme  string  `json:"theme"`
	Banner string  `json:"banner,omitempty"`
	Slides []Photo `json:"slides"`
}

// BuildSlideshow orders photos: 2 themed, then 1 fallback, repeating.
// If there are no themed photos, it shows fallback with a "coming soon" banner.
func BuildSlideshow(themeLabel string, themed, fallback []Photo) Slideshow {
	show := Slideshow{Theme: themeLabel, Slides: []Photo{}}

	if len(themed) == 0 {
		show.Banner = themeLabel + " collection coming soon"
		show.Slides = append(show.Slides, fallback...)
		return show
	}

	i, j := 0, 0
	for i < len(themed) || j < len(fallback) {
		for k := 0; k < 2 && i < len(themed); k++ {
			show.Slides = append(show.Slides, themed[i])
			i++
		}
		if j < len(fallback) {
			show.Slides = append(show.Slides, fallback[j])
			j++
		}
	}
	return show
}
