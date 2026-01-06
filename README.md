# hugo-atproto

Publish Hugo blog posts to ATProto via the Leaflet schema.

## Status

🚧 **Work in Progress** 🚧

This project is under active development. Check back soon!

## Overview

`hugo-atproto` is a CLI tool that automatically publishes your Hugo blog posts to the ATProto network using the Leaflet schema (`pub.leaflet.document`) for long-form publishing.

## Features (Planned)

- 🚀 Automatic syncing of Hugo posts to ATProto
- 📝 Full Markdown → Leaflet conversion
- 🖼️ Image upload to ATProto blob storage
- 🔄 Incremental updates (only changed posts)
- ⚙️ GitHub Actions integration
- 🧮 LaTeX math support

## Installation

```bash
# From source
go install github.com/vitorpy/hugo-atproto/cmd/hugo-atproto@latest
```

## Usage

```bash
# Publish all posts
hugo-atproto publish --config hugo-atproto.yaml

# Check status
hugo-atproto status --config hugo-atproto.yaml

# Dry run (preview what would be published)
hugo-atproto publish --dry-run --config hugo-atproto.yaml
```

## Configuration

Create `hugo-atproto.yaml`:

```yaml
hugo_dir: /path/to/your/hugo/site

atproto:
  pds_url: https://bsky.social
  handle: your-handle.bsky.social

content:
  blog_dir: content/blog
  static_dir: static

state_file: .hugo-atproto-state.json
```

Set environment variables:

```bash
export ATPROTO_HANDLE="your-handle.bsky.social"
export ATPROTO_APP_PASSWORD="your-app-password"
```

## License

MIT
