package converter

import (
	"bytes"
	"fmt"
	"strings"

	gast "github.com/yuin/goldmark/ast"
	"github.com/vitorpy/hugo-atproto/internal/parser"
	"github.com/vitorpy/hugo-atproto/pkg/leaflet"
)

// Converter converts Goldmark AST to Leaflet blocks
type Converter struct {
	source []byte
}

// New creates a new Converter instance
func New() *Converter {
	return &Converter{}
}

// Convert converts a Post with AST to a Leaflet document
func (c *Converter) Convert(post *parser.Post, astRoot gast.Node) (*leaflet.Document, error) {
	c.source = post.Content

	// Create document
	doc := leaflet.NewDocument(
		post.Frontmatter.Title,
		post.Frontmatter.Date,
	)

	// Walk AST and convert nodes to blocks
	err := gast.Walk(astRoot, func(node gast.Node, entering bool) (gast.WalkStatus, error) {
		// Only process nodes when entering (not when leaving)
		if !entering {
			return gast.WalkContinue, nil
		}

		switch n := node.(type) {
		case *gast.Heading:
			block := c.convertHeading(n)
			doc.AddBlock(block)
			return gast.WalkSkipChildren, nil

		case *gast.Paragraph:
			// Skip paragraphs that are inside lists (handled by list converter)
			if _, ok := n.Parent().(*gast.ListItem); ok {
				return gast.WalkContinue, nil
			}
			block := c.convertParagraph(n)
			if block != nil {
				doc.AddBlock(block)
			}
			return gast.WalkSkipChildren, nil

		case *gast.Blockquote:
			block := c.convertBlockquote(n)
			doc.AddBlock(block)
			return gast.WalkSkipChildren, nil

		case *gast.CodeBlock, *gast.FencedCodeBlock:
			block := c.convertCodeBlock(n)
			doc.AddBlock(block)
			return gast.WalkSkipChildren, nil

		case *gast.List:
			block := c.convertList(n)
			doc.AddBlock(block)
			return gast.WalkSkipChildren, nil

		case *gast.ThematicBreak:
			doc.AddBlock(&leaflet.HorizontalRuleBlock{
				Type: leaflet.BlockTypeHorizontalRule,
			})
			return gast.WalkSkipChildren, nil
		}

		return gast.WalkContinue, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to convert AST: %w", err)
	}

	return doc, nil
}

// convertHeading converts a Goldmark heading to a Leaflet HeaderBlock
func (c *Converter) convertHeading(node *gast.Heading) *leaflet.HeaderBlock {
	plaintext, facets := c.extractTextAndFacets(node)

	return &leaflet.HeaderBlock{
		Type:      leaflet.BlockTypeHeader,
		Level:     node.Level,
		Plaintext: plaintext,
		Facets:    facets,
	}
}

// convertParagraph converts a Goldmark paragraph to a Leaflet TextBlock
func (c *Converter) convertParagraph(node *gast.Paragraph) *leaflet.TextBlock {
	plaintext, facets := c.extractTextAndFacets(node)

	// Skip empty paragraphs
	if strings.TrimSpace(plaintext) == "" {
		return nil
	}

	return &leaflet.TextBlock{
		Type:      leaflet.BlockTypeText,
		Plaintext: plaintext,
		Facets:    facets,
	}
}

// convertBlockquote converts a Goldmark blockquote to a Leaflet BlockquoteBlock
func (c *Converter) convertBlockquote(node *gast.Blockquote) *leaflet.BlockquoteBlock {
	plaintext, facets := c.extractTextAndFacets(node)

	return &leaflet.BlockquoteBlock{
		Type:      leaflet.BlockTypeBlockquote,
		Plaintext: plaintext,
		Facets:    facets,
	}
}

// convertCodeBlock converts a Goldmark code block to a Leaflet CodeBlock
func (c *Converter) convertCodeBlock(node gast.Node) *leaflet.CodeBlock {
	var language string
	var code bytes.Buffer

	switch n := node.(type) {
	case *gast.FencedCodeBlock:
		if n.Language(c.source) != nil {
			language = string(n.Language(c.source))
		}
		// Extract code content
		for i := 0; i < n.Lines().Len(); i++ {
			line := n.Lines().At(i)
			code.Write(line.Value(c.source))
		}

	case *gast.CodeBlock:
		// Extract code content
		for i := 0; i < n.Lines().Len(); i++ {
			line := n.Lines().At(i)
			code.Write(line.Value(c.source))
		}
	}

	return &leaflet.CodeBlock{
		Type:     leaflet.BlockTypeCode,
		Language: language,
		Code:     code.String(),
	}
}

// convertList converts a Goldmark list to a Leaflet ListBlock
func (c *Converter) convertList(node *gast.List) *leaflet.ListBlock {
	var items []leaflet.ListItem

	// Iterate through list items
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		if listItem, ok := child.(*gast.ListItem); ok {
			plaintext, facets := c.extractTextAndFacets(listItem)
			items = append(items, leaflet.ListItem{
				Plaintext: plaintext,
				Facets:    facets,
			})
		}
	}

	return &leaflet.ListBlock{
		Type:    leaflet.BlockTypeList,
		Ordered: node.IsOrdered(),
		Items:   items,
	}
}

// extractTextAndFacets extracts plain text and facets from a node
func (c *Converter) extractTextAndFacets(node gast.Node) (string, []leaflet.Facet) {
	var buf bytes.Buffer
	var facets []leaflet.Facet

	// Walk all child nodes to extract text and formatting
	err := gast.Walk(node, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if !entering {
			return gast.WalkContinue, nil
		}

		switch child := n.(type) {
		case *gast.Text:
			segment := child.Segment
			text := segment.Value(c.source)

			startPos := buf.Len()
			buf.Write(text)
			endPos := buf.Len()

			// Check if this text has emphasis formatting from parent
			c.addFacetsForTextNode(child, startPos, endPos, &facets)

		case *gast.Image:
			// For now, represent images as [image: alt text]
			alt := string(child.Title)
			if alt == "" && child.FirstChild() != nil {
				if textNode, ok := child.FirstChild().(*gast.Text); ok {
					alt = string(textNode.Segment.Value(c.source))
				}
			}
			buf.WriteString(fmt.Sprintf("[image: %s]", alt))

		case *gast.CodeSpan:
			// Extract code span text
			startPos := buf.Len()
			for i := 0; i < child.Lines().Len(); i++ {
				line := child.Lines().At(i)
				buf.Write(line.Value(c.source))
			}
			endPos := buf.Len()

			// Add code facet
			facets = append(facets, leaflet.Facet{
				Type: leaflet.FacetTypeCode,
				Index: leaflet.ByteSlice{
					ByteStart: startPos,
					ByteEnd:   endPos,
				},
			})
			return gast.WalkSkipChildren, nil
		}

		return gast.WalkContinue, nil
	})

	if err != nil {
		// Log error but continue
		fmt.Printf("Warning: error extracting text: %v\n", err)
	}

	return buf.String(), facets
}

// addFacetsForTextNode checks if a text node has formatting and adds facets
func (c *Converter) addFacetsForTextNode(textNode *gast.Text, startPos, endPos int, facets *[]leaflet.Facet) {
	// Walk up the parent chain to find emphasis nodes
	for parent := textNode.Parent(); parent != nil; parent = parent.Parent() {
		switch p := parent.(type) {
		case *gast.Emphasis:
			facetType := leaflet.FacetTypeItalic
			if p.Level == 2 {
				// ** or __ = bold
				facetType = leaflet.FacetTypeBold
			}
			*facets = append(*facets, leaflet.Facet{
				Type: facetType,
				Index: leaflet.ByteSlice{
					ByteStart: startPos,
					ByteEnd:   endPos,
				},
			})

		case *gast.Link:
			*facets = append(*facets, leaflet.Facet{
				Type: leaflet.FacetTypeLink,
				URI:  string(p.Destination),
				Index: leaflet.ByteSlice{
					ByteStart: startPos,
					ByteEnd:   endPos,
				},
			})
		}

		// Stop at paragraph/block level
		if _, ok := parent.(*gast.Paragraph); ok {
			break
		}
		if _, ok := parent.(*gast.Heading); ok {
			break
		}
	}
}
