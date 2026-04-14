package ytdlp

type Format string

const (
	FormatBest      Format = "bv*+ba/best"
	FormatBestAudio Format = "bestaudio/best"
)

type Options struct {
	URL        string
	Format     Format
	OutputDir  string
	OutputName string
	ExtraArgs  []string
}

func BestVideo(url, outputDir string) Options {
	return Options{
		URL:        url,
		Format:     FormatBest,
		OutputDir:  outputDir,
		OutputName: "%(title)s.%(ext)s",
	}
}

func BestAudio(url, outputDir string) Options {
	return Options{
		URL:        url,
		Format:     FormatBestAudio,
		OutputDir:  outputDir,
		OutputName: "%(title)s.%(ext)s",
	}
}
