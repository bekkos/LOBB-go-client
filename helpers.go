package main

import (
	"fmt"
	"image"
	"log"
	"os"

	"github.com/golang-gui/goui/icon/svg"
	"github.com/golang-gui/goui/ui"
)

func getAlbumCover(albumCoverArtId int) image.Image {
	albumCoverFile, err := os.Open(fmt.Sprintf("./assets/images/%d.png", albumCoverArtId))
	if err != nil {
		log.Fatal(err)
	}
	defer albumCoverFile.Close()

	albumCoverImage, _, err := image.Decode(albumCoverFile)
	if err != nil {
		log.Fatal(err)
	}

	return albumCoverImage
}

func loadIcon(path string) *svg.Source {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	source, err := svg.Parse(file)
	if err != nil {
		log.Fatal(err)
	}
	return source
}

func getControlIcons() (*svg.Source, *svg.Source, *svg.Source, *svg.Source) {
	back := loadIcon("./assets/ui/back.svg")
	pause := loadIcon("./assets/ui/pause.svg")
	play := loadIcon("./assets/ui/play.svg")
	forward := loadIcon("./assets/ui/forward.svg")

	return back, pause, play, forward
}

func incrementQueueIndex(index int, queue []Song) int {
	if len(queue) > 0 {
		return (index + 1) % len(queue)
	}
	return 0
}

func decrementQueueIndex(index int, queue []Song) int {
	n := len(queue)
	if n == 0 {
		return 0
	}
	return (index + n - 1) % n
}

func incrementAndUpdate(currentSongIndex *ui.State[int], currentSong *ui.State[Song], albumCoverImage *ui.State[image.Image], songs []Song) {
	currentSongIndex.Update(func(old int) int {
		return incrementQueueIndex(old, songs)
	})
	updateCurrentSongData(currentSongIndex, currentSong, albumCoverImage, songs)
}

func decrementAndUpdate(currentSongIndex *ui.State[int], currentSong *ui.State[Song], albumCoverImage *ui.State[image.Image], songs []Song) {
	currentSongIndex.Update(func(old int) int {
		return decrementQueueIndex(old, songs)
	})
	updateCurrentSongData(currentSongIndex, currentSong, albumCoverImage, songs)
}

func updateCurrentSongData(currentSongIndex *ui.State[int], currentSong *ui.State[Song], albumCoverImage *ui.State[image.Image], songs []Song) {
	song := songs[currentSongIndex.Get()]
	currentSong.Set(song)
	albumCoverImage.Set(getAlbumCover(song.Album.CoverArtId))
}
