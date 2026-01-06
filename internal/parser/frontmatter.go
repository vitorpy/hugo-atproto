package parser

import (
	"bytes"
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// Frontmatter represents the YAML frontmatter of a Hugo post
type Frontmatter struct {
	Title   string    `yaml:"title"`
	Date    time.Time `yaml:"date"`
	Tags    []string  `yaml:"tags"`
	Latex   bool      `yaml:"latex"`
	Draft   bool      `yaml:"draft"`
}

// Post represents a complete Hugo blog post
type Post struct {
	Path        string       // Relative path from blog directory
	Frontmatter *Frontmatter
	Content     []byte // Markdown content (without frontmatter)
}

// ParsePost parses a markdown file with YAML frontmatter
func ParsePost(content []byte, path string) (*Post, error) {
	// Split frontmatter and content
	parts := bytes.SplitN(content, []byte("---"), 3)
	if len(parts) < 3 {
		// No frontmatter, entire content is markdown
		return &Post{
			Path:        path,
			Frontmatter: &Frontmatter{},
			Content:     content,
		}, nil
	}

	// First part is empty (before first ---), second is frontmatter, third is content
	frontmatterBytes := parts[1]
	markdownContent := parts[2]

	// Parse YAML frontmatter
	var fm Frontmatter
	if err := yaml.Unmarshal(frontmatterBytes, &fm); err != nil {
		return nil, fmt.Errorf("failed to unmarshal frontmatter: %w", err)
	}

	// Trim leading newline from markdown content
	markdownContent = bytes.TrimLeft(markdownContent, "\n\r")

	post := &Post{
		Path:        path,
		Frontmatter: &fm,
		Content:     markdownContent,
	}

	return post, nil
}

// IsDraft returns true if the post is marked as draft
func (p *Post) IsDraft() bool {
	return p.Frontmatter != nil && p.Frontmatter.Draft
}

// Validate checks that all required frontmatter fields are present
func (f *Frontmatter) Validate() error {
	if f.Title == "" {
		return fmt.Errorf("title is required")
	}
	if f.Date.IsZero() {
		return fmt.Errorf("date is required")
	}
	return nil
}
