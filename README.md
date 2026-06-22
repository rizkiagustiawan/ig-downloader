# Instagram Image Downloader

CLI tool to download all images from a public Instagram profile. Built with Go, zero external dependencies.

## Usage

```bash
./ig-downloader -user strato_nails -out ./images -delay 2
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-user` | `strato_nails` | Instagram username |
| `-out` | `./images` | Output directory |
| `-delay` | `2` | Delay between requests (seconds) |

## Build

```bash
go build -o ig-downloader .
```

## How It Works

1. Fetches profile data via Instagram's public API (`web_profile_info`)
2. Extracts image URLs from posts (including carousel/sidecar posts)
3. Downloads images to local files named `{shortcode}.jpg`
4. Skips video posts automatically

## Limitations

- Only works with **public** profiles (no login required)
- Instagram may rate-limit or block requests
- Pagination may not fetch all posts if profile has 100+ posts
- No video download support (images only)
