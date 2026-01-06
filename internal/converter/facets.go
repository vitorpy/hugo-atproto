package converter

import (
	"github.com/vitorpy/hugo-atproto/pkg/leaflet"
)

// FacetBuilder helps build facets with proper byte indexing
type FacetBuilder struct {
	text   string
	facets []leaflet.Facet
}

// NewFacetBuilder creates a new FacetBuilder
func NewFacetBuilder(text string) *FacetBuilder {
	return &FacetBuilder{
		text:   text,
		facets: []leaflet.Facet{},
	}
}

// AddBold adds a bold facet
func (fb *FacetBuilder) AddBold(start, end int) {
	fb.facets = append(fb.facets, leaflet.Facet{
		Type: leaflet.FacetTypeBold,
		Index: leaflet.ByteSlice{
			ByteStart: start,
			ByteEnd:   end,
		},
	})
}

// AddItalic adds an italic facet
func (fb *FacetBuilder) AddItalic(start, end int) {
	fb.facets = append(fb.facets, leaflet.Facet{
		Type: leaflet.FacetTypeItalic,
		Index: leaflet.ByteSlice{
			ByteStart: start,
			ByteEnd:   end,
		},
	})
}

// AddLink adds a link facet
func (fb *FacetBuilder) AddLink(start, end int, uri string) {
	fb.facets = append(fb.facets, leaflet.Facet{
		Type: leaflet.FacetTypeLink,
		URI:  uri,
		Index: leaflet.ByteSlice{
			ByteStart: start,
			ByteEnd:   end,
		},
	})
}

// AddCode adds a code facet
func (fb *FacetBuilder) AddCode(start, end int) {
	fb.facets = append(fb.facets, leaflet.Facet{
		Type: leaflet.FacetTypeCode,
		Index: leaflet.ByteSlice{
			ByteStart: start,
			ByteEnd:   end,
		},
	})
}

// AddStrikethrough adds a strikethrough facet
func (fb *FacetBuilder) AddStrikethrough(start, end int) {
	fb.facets = append(fb.facets, leaflet.Facet{
		Type: leaflet.FacetTypeStrikethrough,
		Index: leaflet.ByteSlice{
			ByteStart: start,
			ByteEnd:   end,
		},
	})
}

// Facets returns all facets
func (fb *FacetBuilder) Facets() []leaflet.Facet {
	return fb.facets
}

// CalculateByteIndex converts a character index to byte index
// This is critical for proper UTF-8 handling (emoji, multi-byte chars)
func CalculateByteIndex(text string, charIndex int) int {
	runes := []rune(text)
	if charIndex > len(runes) {
		charIndex = len(runes)
	}
	if charIndex < 0 {
		charIndex = 0
	}

	// Get substring up to charIndex
	substring := string(runes[:charIndex])

	// Return byte length of substring
	return len(substring)
}

// CalculateByteRange converts character indices to byte indices
func CalculateByteRange(text string, charStart, charEnd int) (byteStart, byteEnd int) {
	byteStart = CalculateByteIndex(text, charStart)
	byteEnd = CalculateByteIndex(text, charEnd)
	return
}
