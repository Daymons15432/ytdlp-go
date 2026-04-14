package ytdlp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Downloader struct {
	binaryPath string
	ffmpegDir  string
}

func New() (*Downloader, error) {
	ytdlpPath, err := EnsureDependencies()
	if err != nil {
		return nil, err
	}

	var ffmpegDir string
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		fmt.Println("Warning: ffmpeg not found. Muxing and audio conversion will not work.")
	} else {
		ffmpegDir = filepath.Dir(ffmpegPath)
	}

	return &Downloader{
		binaryPath: ytdlpPath,
		ffmpegDir:  ffmpegDir,
	}, nil
}

func (d *Downloader) Download(opts Options) error {
	args, err := buildArgs(opts)
	if err != nil {
		return err
	}

	if d.ffmpegDir != "" {
		args = append([]string{"--ffmpeg-location", d.ffmpegDir}, args...)
	}

	cmd := exec.Command(d.binaryPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func buildArgs(opts Options) ([]string, error) {
	if opts.URL == "" {
		return nil, fmt.Errorf("URL is required")
	}

	outDir := opts.OutputDir
	if outDir == "" {
		outDir = "."
	}

	name := opts.OutputName
	if name == "" {
		name = "%(title)s.%(ext)s"
	}

	args := []string{
		"-o", filepath.Join(outDir, name),
	}

	if opts.Format != "" {
		args = append(args, "-f", string(opts.Format))
	}

	if opts.Format == FormatBestAudio {
		args = append(args,
			"-x",
			"--audio-format", "mp3",
			"--audio-quality", "0",
		)
	} else {
		args = append(args,
			"--postprocessor-args", "ffmpeg:-c:a aac",
			"--merge-output-format", "mp4",
		)
	}

	args = append(args, "--no-playlist")
	args = append(args, opts.ExtraArgs...)
	args = append(args, opts.URL)

	return args, nil
}
