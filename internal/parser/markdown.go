package parser

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// MarkdownParser parses markdown content into an AST
type MarkdownParser struct {
	md goldmark.Markdown
}

// NewMarkdownParser creates a new MarkdownParser with GFM extensions
func NewMarkdownParser() *MarkdownParser {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,              // GitHub Flavored Markdown
			extension.Table,            // Tables
			extension.Strikethrough,    // ~~strikethrough~~
			extension.TaskList,         // - [ ] task lists
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(), // Auto-generate heading IDs
		),
	)

	return &MarkdownParser{
		md: md,
	}
}

// Parse parses markdown content and returns an AST
func (mp *MarkdownParser) Parse(content []byte) (ast.Node, error) {
	doc := mp.md.Parser().Parse(text.NewReader(content))
	return doc, nil
}

// ParsePost parses a post's content and returns the AST
func (mp *MarkdownParser) ParsePost(post *Post) (ast.Node, error) {
	return mp.Parse(post.Content)
}
