package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/vitorpy/hugo-atproto/internal/parser"
)

// Scanner scans the Hugo blog directory for posts
type Scanner struct {
	hugoDir string
	blogDir string
}

// New creates a new Scanner instance
func New(hugoDir, blogDir string) (*Scanner, error) {
	if hugoDir == "" {
		return nil, fmt.Errorf("hugoDir cannot be empty")
	}
	if blogDir == "" {
		return nil, fmt.Errorf("blogDir cannot be empty")
	}

	return &Scanner{
		hugoDir: hugoDir,
		blogDir: blogDir,
	}, nil
}

// ScanPosts recursively scans the blog directory and returns all markdown posts
func (s *Scanner) ScanPosts(skipDrafts bool) ([]*parser.Post, error) {
	fullPath := filepath.Join(s.hugoDir, s.blogDir)

	// Check if directory exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("blog directory does not exist: %s", fullPath)
	}

	var posts []*parser.Post

	// Walk the directory tree
	err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Only process markdown files
		if filepath.Ext(path) != ".md" {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		// Get relative path from blog directory
		relPath, err := filepath.Rel(fullPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Parse post
		post, err := parser.ParsePost(content, relPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to parse %s: %v\n", relPath, err)
			return nil // Continue scanning other files
		}

		// Skip drafts if requested
		if skipDrafts && post.IsDraft() {
			return nil
		}

		// Validate frontmatter
		if err := post.Frontmatter.Validate(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: invalid frontmatter in %s: %v\n", relPath, err)
			return nil // Continue scanning other files
		}

		posts = append(posts, post)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan posts: %w", err)
	}

	// Sort posts by date (newest first)
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Frontmatter.Date.After(posts[j].Frontmatter.Date)
	})

	return posts, nil
}

// GetPost reads and parses a single post by its relative path
func (s *Scanner) GetPost(relPath string) (*parser.Post, error) {
	fullPath := filepath.Join(s.hugoDir, s.blogDir, relPath)

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	post, err := parser.ParsePost(content, relPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse post: %w", err)
	}

	if err := post.Frontmatter.Validate(); err != nil {
		return nil, fmt.Errorf("invalid frontmatter: %w", err)
	}

	return post, nil
}
