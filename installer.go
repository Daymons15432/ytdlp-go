package ytdlp

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

func getBinDir() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".my-ytdlp-app", "bin")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func isCommandAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func downloadFile(dst string, url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func EnsureDependencies() (string, error) {
	binDir := getBinDir()
	path := os.Getenv("PATH")
	os.Setenv("PATH", binDir+string(os.PathListSeparator)+path)

	const binaryName = "yt-dlp.exe"
	const downloadURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"

	if !isCommandAvailable("yt-dlp") {
		fmt.Println("Downloading yt-dlp...")
		dst := filepath.Join(binDir, binaryName)
		if err := downloadFile(dst, downloadURL); err != nil {
			return "", fmt.Errorf("failed to download yt-dlp: %w", err)
		}
	}

	if !isCommandAvailable("ffmpeg") {
		fmt.Println("FFmpeg not found. Please install FFmpeg and add it to PATH for best results.")
	}

	ytdlpPath, err := exec.LookPath("yt-dlp")
	if err != nil {
		return "", fmt.Errorf("yt-dlp not found after installation: %w", err)
	}
	return ytdlpPath, nil
}
