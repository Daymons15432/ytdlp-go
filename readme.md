# ytdlp

A simple Go wrapper around [yt-dlp](https://github.com/yt-dlp/yt-dlp) for downloading videos and audio programmatically. Automatically downloads the `yt-dlp` binary on first use — no manual setup required.

> **Platform:** Windows only (current build).

---

## Requirements

- Go 1.18+
- [FFmpeg](https://ffmpeg.org/download.html) required for muxing video to MP4 and converting audio to MP3. Install and add to `PATH` for full functionality.

`yt-dlp` itself is downloaded automatically to `%USERPROFILE%\.my-ytdlp-app\bin\` on first run.

---

## Installation

```bash
go get github.com/Daymons15432/ytdlp-go
```

---

## Quick start

```go
package main

import (
    "log"

    "github.com/Daymons15432/ytdlp-go"
)

func main() {
    dl, err := ytdlp.New()
    if err != nil {
        log.Fatal(err)
    }

    // Download best quality video → saves as MP4 in ./downloads/
    err = dl.Download(ytdlp.BestVideo("https://www.youtube.com/watch?v=dQw4w9WgXcQ", "./downloads"))
    if err != nil {
        log.Fatal(err)
    }
}
```

---

## Usage

### Creating a downloader

```go
dl, err := ytdlp.New()
```

`New()` calls `EnsureDependencies()` internally — it checks if `yt-dlp` is available on `PATH` and downloads it if not. A warning is printed if `ffmpeg` is missing.

---

### Downloading video

```go
opts := ytdlp.BestVideo("https://...", "./output")
err := dl.Download(opts)
```

Downloads the best available video + audio stream, re-encodes audio to AAC, and muxes everything into an MP4 file. Requires FFmpeg.

---

### Downloading audio only

```go
opts := ytdlp.BestAudio("https://...", "./output")
err := dl.Download(opts)
```

Extracts audio and saves it as an MP3 file at the highest available quality. Requires FFmpeg.

---

### Custom options

Use the `Options` struct directly for full control:

```go
opts := ytdlp.Options{
    URL:        "https://...",
    Format:     ytdlp.FormatBest,
    OutputDir:  "./output",
    OutputName: "%(uploader)s - %(title)s.%(ext)s", // yt-dlp output template
    ExtraArgs:  []string{"--write-subs", "--sub-lang", "en"},
}
err := dl.Download(opts)
```

`ExtraArgs` accepts any flags that `yt-dlp` supports and are appended as-is before the URL.

---

## API reference

### `ytdlp.New() (*Downloader, error)`

Creates a new `Downloader`. Downloads `yt-dlp` binary automatically if not found on `PATH`. Returns an error if the binary cannot be located or downloaded.

### `(*Downloader).Download(opts Options) error`

Runs `yt-dlp` with the given options. Progress and errors are streamed directly to `stdout`/`stderr`.

### `ytdlp.BestVideo(url, outputDir string) Options`

Returns a pre-configured `Options` for best quality video download (output: MP4).

### `ytdlp.BestAudio(url, outputDir string) Options`

Returns a pre-configured `Options` for best quality audio extraction (output: MP3).

### `Options` fields

| Field | Type | Description |
|---|---|---|
| `URL` | `string` | **(required)** URL to download |
| `Format` | `Format` | yt-dlp format selector (default: best) |
| `OutputDir` | `string` | Output directory (default: current directory) |
| `OutputName` | `string` | yt-dlp output template (default: `%(title)s.%(ext)s`) |
| `ExtraArgs` | `[]string` | Additional raw yt-dlp flags |

### Format constants

| Constant | Value | Description |
|---|---|---|
| `FormatBest` | `bv*+ba/best` | Best video + audio stream |
| `FormatBestAudio` | `bestaudio/best` | Best audio stream only |

---

## How it works

On first call to `New()`, the package:

1. Prepends `%USERPROFILE%\.my-ytdlp-app\bin` to the process `PATH`.
2. Checks if `yt-dlp` is resolvable via `exec.LookPath`.
3. If not found, downloads `yt-dlp.exe` from the [official GitHub releases](https://github.com/yt-dlp/yt-dlp/releases/latest).
4. Checks for `ffmpeg` and warns if missing.

Subsequent calls skip the download entirely.

---

## Notes

- Playlist downloads are disabled by default (`--no-playlist`). Pass a playlist URL with `ExtraArgs: []string{"--yes-playlist"}` to override.
- Output filenames use [yt-dlp output templates](https://github.com/yt-dlp/yt-dlp#output-template). Refer to yt-dlp's documentation for available fields like `%(uploader)s`, `%(upload_date)s`, etc.
- `yt-dlp` is not vendored — it is downloaded at runtime and is subject to yt-dlp's own license (The Unlicense).
