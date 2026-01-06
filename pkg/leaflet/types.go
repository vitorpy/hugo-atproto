package leaflet

import "time"

// Document represents a pub.leaflet.document record
type Document struct {
	Type        string    `json:"$type"`
	Title       string    `json:"title"`
	PublishedAt time.Time `json:"publishedAt"`
	ModifiedAt  time.Time `json:"modifiedAt,omitempty"`
	Pages       []Page    `json:"pages"`
}

// Page represents a pub.leaflet.pages.linearDocument
type Page struct {
	Type   string  `json:"$type"`
	Blocks []Block `json:"blocks"`
}

// Block is an interface for all Leaflet block types
type Block interface {
	BlockType() string
}

// ByteSlice represents a byte range for facets
type ByteSlice struct {
	ByteStart int `json:"byteStart"`
	ByteEnd   int `json:"byteEnd"`
}

// Facet represents richtext formatting
type Facet struct {
	Type  string    `json:"$type"`
	Index ByteSlice `json:"index"`
	// For link facets
	URI string `json:"uri,omitempty"`
}

// HeaderBlock represents a heading (pub.leaflet.blocks.header)
type HeaderBlock struct {
	Type      string   `json:"$type"`
	Level     int      `json:"level"`
	Plaintext string   `json:"plaintext"`
	Facets    []Facet  `json:"facets,omitempty"`
}

func (h *HeaderBlock) BlockType() string { return h.Type }

// TextBlock represents a paragraph (pub.leaflet.blocks.text)
type TextBlock struct {
	Type      string   `json:"$type"`
	Plaintext string   `json:"plaintext"`
	Facets    []Facet  `json:"facets,omitempty"`
}

func (t *TextBlock) BlockType() string { return t.Type }

// BlockquoteBlock represents a blockquote (pub.leaflet.blocks.blockquote)
type BlockquoteBlock struct {
	Type      string   `json:"$type"`
	Plaintext string   `json:"plaintext"`
	Facets    []Facet  `json:"facets,omitempty"`
}

func (b *BlockquoteBlock) BlockType() string { return b.Type }

// CodeBlock represents a code block (pub.leaflet.blocks.code)
type CodeBlock struct {
	Type     string `json:"$type"`
	Language string `json:"language,omitempty"`
	Code     string `json:"code"`
}

func (c *CodeBlock) BlockType() string { return c.Type }

// ListItem represents a single list item
type ListItem struct {
	Plaintext string  `json:"plaintext"`
	Facets    []Facet `json:"facets,omitempty"`
}

// ListBlock represents a list (pub.leaflet.blocks.list)
type ListBlock struct {
	Type    string     `json:"$type"`
	Ordered bool       `json:"ordered"`
	Items   []ListItem `json:"items"`
}

func (l *ListBlock) BlockType() string { return l.Type }

// ImageBlock represents an image (pub.leaflet.blocks.image)
type ImageBlock struct {
	Type string   `json:"$type"`
	Blob *BlobRef `json:"blob,omitempty"`
	Alt  string   `json:"alt,omitempty"`
	// For temporary storage during conversion
	Src string `json:"-"` // Not serialized to JSON
}

func (i *ImageBlock) BlockType() string { return i.Type }

// BlobRef represents an ATProto blob reference
type BlobRef struct {
	Type     string `json:"$type"`
	Ref      CID    `json:"ref"`
	MimeType string `json:"mimeType"`
	Size     int64  `json:"size"`
}

// CID represents a content identifier
type CID struct {
	Link string `json:"$link"`
}

// HorizontalRuleBlock represents a horizontal rule (pub.leaflet.blocks.hr)
type HorizontalRuleBlock struct {
	Type string `json:"$type"`
}

func (h *HorizontalRuleBlock) BlockType() string { return h.Type }

// NewDocument creates a new Leaflet document
func NewDocument(title string, publishedAt time.Time) *Document {
	return &Document{
		Type:        "pub.leaflet.document",
		Title:       title,
		PublishedAt: publishedAt,
		Pages: []Page{
			{
				Type:   "pub.leaflet.pages.linearDocument",
				Blocks: []Block{},
			},
		},
	}
}

// AddBlock adds a block to the first page
func (d *Document) AddBlock(block Block) {
	if len(d.Pages) == 0 {
		d.Pages = []Page{
			{
				Type:   "pub.leaflet.pages.linearDocument",
				Blocks: []Block{},
			},
		}
	}
	d.Pages[0].Blocks = append(d.Pages[0].Blocks, block)
}

// Block type constants
const (
	BlockTypeHeader         = "pub.leaflet.blocks.header"
	BlockTypeText           = "pub.leaflet.blocks.text"
	BlockTypeBlockquote     = "pub.leaflet.blocks.blockquote"
	BlockTypeCode           = "pub.leaflet.blocks.code"
	BlockTypeList           = "pub.leaflet.blocks.list"
	BlockTypeImage          = "pub.leaflet.blocks.image"
	BlockTypeHorizontalRule = "pub.leaflet.blocks.hr"

	FacetTypeBold          = "pub.leaflet.richtext.facet#bold"
	FacetTypeItalic        = "pub.leaflet.richtext.facet#italic"
	FacetTypeLink          = "pub.leaflet.richtext.facet#link"
	FacetTypeStrikethrough = "pub.leaflet.richtext.facet#strikethrough"
	FacetTypeCode          = "pub.leaflet.richtext.facet#code"
)
