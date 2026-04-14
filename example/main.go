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

	err = dl.Download(ytdlp.BestVideo("https://www.youtube.com/watch?v=dQw4w9WgXcQ", "./downloads"))
	if err != nil {
		log.Fatal(err)
	}

	err = dl.Download(ytdlp.BestAudio("https://www.youtube.com/watch?v=dQw4w9WgXcQ", "./downloads"))
	if err != nil {
		log.Fatal(err)
	}
}
