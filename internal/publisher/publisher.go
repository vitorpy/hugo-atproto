package publisher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/vitorpy/hugo-atproto/internal/atproto"
	"github.com/vitorpy/hugo-atproto/internal/config"
	"github.com/vitorpy/hugo-atproto/internal/converter"
	"github.com/vitorpy/hugo-atproto/internal/parser"
	"github.com/vitorpy/hugo-atproto/internal/scanner"
	"github.com/vitorpy/hugo-atproto/internal/state"
	"github.com/vitorpy/hugo-atproto/pkg/leaflet"
)

// Publisher orchestrates the publishing pipeline
type Publisher struct {
	cfg           *config.Config
	scanner       *scanner.Scanner
	mdParser      *parser.MarkdownParser
	converter     *converter.Converter
	atprotoClient *atproto.Client
	stateManager  *state.Manager
}

// New creates a new Publisher instance
func New(cfg *config.Config) (*Publisher, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	// Initialize scanner
	scan, err := scanner.New(cfg.HugoDir, cfg.Content.BlogDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create scanner: %w", err)
	}

	// Initialize ATProto client
	client, err := atproto.NewClient(cfg.ATProto.PDSURL, cfg.ATProto.Handle, cfg.ATProto.AppPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create ATProto client: %w", err)
	}

	// Initialize state manager
	stateFile := cfg.StateFile
	if !filepath.IsAbs(stateFile) {
		stateFile = filepath.Join(cfg.HugoDir, stateFile)
	}
	stateManager := state.New(stateFile)
	if err := stateManager.Load(); err != nil {
		return nil, fmt.Errorf("failed to load state: %w", err)
	}

	p := &Publisher{
		cfg:           cfg,
		scanner:       scan,
		mdParser:      parser.NewMarkdownParser(),
		converter:     converter.New(),
		atprotoClient: client,
		stateManager:  stateManager,
	}

	return p, nil
}

// Publish scans, converts, and publishes all posts to ATProto
func (p *Publisher) Publish() error {
	ctx := context.Background()

	fmt.Println("📚 Scanning for blog posts...")
	posts, err := p.scanner.ScanPosts(true) // Skip drafts
	if err != nil {
		return fmt.Errorf("failed to scan posts: %w", err)
	}

	fmt.Printf("Found %d posts\n\n", len(posts))

	if len(posts) == 0 {
		fmt.Println("No posts to publish.")
		return nil
	}

	published := 0
	updated := 0
	skipped := 0

	for _, post := range posts {
		// Calculate hash
		fullPath := filepath.Join(p.cfg.HugoDir, p.cfg.Content.BlogDir, post.Path)
		hash, err := state.HashFile(fullPath)
		if err != nil {
			fmt.Printf("⚠️  Warning: failed to hash %s: %v\n", post.Path, err)
			continue
		}

		// Check if needs publishing
		if !p.stateManager.NeedsPublish(post.Path, hash) {
			skipped++
			fmt.Printf("⏭️  Skipping %s (unchanged)\n", post.Frontmatter.Title)
			continue
		}

		// Publish or update
		meta, exists := p.stateManager.Get(post.Path)
		if exists {
			fmt.Printf("🔄 Updating: %s\n", post.Frontmatter.Title)
		} else {
			fmt.Printf("📝 Publishing: %s\n", post.Frontmatter.Title)
		}

		// Convert to Leaflet document
		astRoot, err := p.mdParser.ParsePost(post)
		if err != nil {
			fmt.Printf("⚠️  Warning: failed to parse markdown for %s: %v\n", post.Path, err)
			continue
		}

		doc, err := p.converter.Convert(post, astRoot)
		if err != nil {
			fmt.Printf("⚠️  Warning: failed to convert %s: %v\n", post.Path, err)
			continue
		}

		// Upload images (if any)
		if err := p.uploadImages(ctx, doc, post.Path); err != nil {
			fmt.Printf("⚠️  Warning: failed to upload images for %s: %v\n", post.Path, err)
			// Continue anyway - images will be missing but post will still publish
		}

		// Publish or update
		var uri, cid string
		if exists {
			// Update existing
			doc.ModifiedAt = time.Now()
			uri, cid, err = p.atprotoClient.UpdateLeaflet(ctx, meta.URI, meta.CID, doc)
			if err != nil {
				fmt.Printf("❌ Failed to update %s: %v\n", post.Path, err)
				continue
			}
			updated++
		} else {
			// Create new
			uri, cid, err = p.atprotoClient.PublishLeaflet(ctx, doc)
			if err != nil {
				fmt.Printf("❌ Failed to publish %s: %v\n", post.Path, err)
				continue
			}
			published++
		}

		// Update state
		p.stateManager.Set(post.Path, state.PostMeta{
			URI:         uri,
			CID:         cid,
			Hash:        hash,
			PublishedAt: doc.PublishedAt,
			ModifiedAt:  time.Now(),
		})

		fmt.Printf("✅ Success! URI: %s\n\n", uri)

		// Small delay to avoid rate limiting
		time.Sleep(1 * time.Second)
	}

	// Save state
	if err := p.stateManager.Save(); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	// Print summary
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("✨ Publishing complete!\n")
	fmt.Printf("   📝 Published: %d\n", published)
	fmt.Printf("   🔄 Updated: %d\n", updated)
	fmt.Printf("   ⏭️  Skipped: %d\n", skipped)
	fmt.Println("═══════════════════════════════════════")

	return nil
}

// DryRun shows what would be published without making changes
func (p *Publisher) DryRun() error {
	fmt.Println("📚 Scanning for blog posts...")
	posts, err := p.scanner.ScanPosts(true) // Skip drafts
	if err != nil {
		return fmt.Errorf("failed to scan posts: %w", err)
	}

	fmt.Printf("Found %d posts\n\n", len(posts))

	newPosts := 0
	changedPosts := 0
	unchangedPosts := 0

	for _, post := range posts {
		fullPath := filepath.Join(p.cfg.HugoDir, p.cfg.Content.BlogDir, post.Path)
		hash, err := state.HashFile(fullPath)
		if err != nil {
			fmt.Printf("⚠️  Warning: failed to hash %s: %v\n", post.Path, err)
			continue
		}

		meta, exists := p.stateManager.Get(post.Path)
		if !exists {
			newPosts++
			fmt.Printf("🆕 NEW: %s\n", post.Frontmatter.Title)
			fmt.Printf("   Date: %s\n", post.Frontmatter.Date.Format("2006-01-02"))
			fmt.Printf("   Tags: %v\n\n", post.Frontmatter.Tags)
		} else if meta.Hash != hash {
			changedPosts++
			fmt.Printf("🔄 CHANGED: %s\n", post.Frontmatter.Title)
			fmt.Printf("   Current URI: %s\n\n", meta.URI)
		} else {
			unchangedPosts++
		}
	}

	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("📊 Dry Run Summary:\n")
	fmt.Printf("   🆕 New posts: %d\n", newPosts)
	fmt.Printf("   🔄 Changed posts: %d\n", changedPosts)
	fmt.Printf("   ✓ Unchanged posts: %d\n", unchangedPosts)
	fmt.Println("═══════════════════════════════════════")

	return nil
}

// Status displays the current publication status
func (p *Publisher) Status() error {
	total, lastSync := p.stateManager.GetStats()

	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📊 Publication Status")
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("Total published posts: %d\n", total)
	if !lastSync.IsZero() {
		fmt.Printf("Last sync: %s\n", lastSync.Format("2006-01-02 15:04:05"))
	} else {
		fmt.Println("Last sync: never")
	}
	fmt.Println()

	if total > 0 {
		fmt.Println("Published posts:")
		for path, meta := range p.stateManager.GetAllPosts() {
			fmt.Printf("\n  📄 %s\n", path)
			fmt.Printf("     URI: %s\n", meta.URI)
			fmt.Printf("     Published: %s\n", meta.PublishedAt.Format("2006-01-02"))
			if !meta.ModifiedAt.IsZero() {
				fmt.Printf("     Modified: %s\n", meta.ModifiedAt.Format("2006-01-02"))
			}
		}
	}

	fmt.Println("\n═══════════════════════════════════════")

	return nil
}

// uploadImages finds and uploads images in the document
func (p *Publisher) uploadImages(ctx context.Context, doc *leaflet.Document, postPath string) error {
	staticDir := filepath.Join(p.cfg.HugoDir, p.cfg.Content.StaticDir)

	for _, page := range doc.Pages {
		for i, block := range page.Blocks {
			imgBlock, ok := block.(*leaflet.ImageBlock)
			if !ok || imgBlock.Src == "" {
				continue
			}

			// Resolve image path
			var imgPath string
			if filepath.IsAbs(imgBlock.Src) {
				imgPath = filepath.Join(staticDir, imgBlock.Src)
			} else {
				// Relative to post
				postDir := filepath.Dir(filepath.Join(p.cfg.HugoDir, p.cfg.Content.BlogDir, postPath))
				imgPath = filepath.Join(postDir, imgBlock.Src)
			}

			// Check if file exists
			if _, err := os.Stat(imgPath); os.IsNotExist(err) {
				fmt.Printf("⚠️  Warning: image not found: %s\n", imgPath)
				continue
			}

			// Read image
			data, err := os.ReadFile(imgPath)
			if err != nil {
				return fmt.Errorf("failed to read image %s: %w", imgPath, err)
			}

			// Detect MIME type
			mimeType := atproto.DetectMimeType(imgPath)

			// Upload to ATProto
			blobRef, err := p.atprotoClient.UploadBlob(ctx, data, mimeType)
			if err != nil {
				return fmt.Errorf("failed to upload image %s: %w", imgPath, err)
			}

			// Update block with blob reference
			imgBlock.Blob = blobRef
			imgBlock.Src = "" // Clear source path
			page.Blocks[i] = imgBlock
		}
	}

	return nil
}
