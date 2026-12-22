package main

import (
	"fmt"
	"log"

	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
)

type ApplicationState int
type Artist struct {
	Name   string
	Genres []string
}
type Album struct {
	Title      string
	Artist     Artist
	Genre      string
	CoverArtId int
}
type Song struct {
	Title    string
	Artist   Artist
	Duration int
	Album    Album
}

const (
	Player ApplicationState = iota
	Songlist
	Albumlist
	Artistlist
)

func main() {
	currentView := ui.MakeState(ApplicationState(Player))
	isPlaying := ui.MakeState(false)
	_, _, songs := sampleData()

	currentSongIndex := ui.MakeState(0)
	currentSong := ui.MakeState(songs[currentSongIndex.Get()])
	albumCoverImage := ui.MakeState(getAlbumCover(currentSong.Get().Album.CoverArtId))

	backIcon, pauseIcon, playIcon, forwardIcon := getControlIcons()

	if currentView.Get() == ApplicationState(Artistlist) {
		log.Fatal("MMM")
	}

	err := ui.Run("no.bekko.musigo", func(app ui.App) ui.RootView {
		return ui.Root().
			StyleSheet(modern.FromSettings(app.Settings())).
			Windows(
				ui.Window("main").
					Title("Musigo").
					Size(1280, 720).
					Content(
						ui.Build(func() ui.View {
							return AlbumBackground(albumCoverImage.Get(), isPlaying.Get(),
								ui.VBox(
									ui.Build(func() ui.View {
										return ui.Image(albumCoverImage.Get()).ContentSize(256, 256)
									}),
									ui.Build(func() ui.View {
										return ui.Label(fmt.Sprintf("%s - %s", currentSong.Get().Title, currentSong.Get().Artist.Name))
									}),
									ui.Label("1:42 / 2:55"),
									ui.HBox(
										ui.Button().Content(ui.Icon(backIcon).Size(32)).OnClick(func() {
											decrementAndUpdate(&currentSongIndex, &currentSong, &albumCoverImage, songs)
										}),
										ui.Button().Content(
											ui.Build(func() ui.View {
												if isPlaying.Get() {
													return ui.Icon(pauseIcon).Size(32)
												} else {
													return ui.Icon(playIcon).Size(32)
												}
											})).OnClick(func() {
											isPlaying.Update(func(old bool) bool {
												return !old
											})
										}).Padding(6),
										ui.Button().Content(ui.Icon(forwardIcon).Size(32)).OnClick(func() {
											incrementAndUpdate(&currentSongIndex, &currentSong, &albumCoverImage, songs)
										}),
									).Spacing(6).MainAlign(layout.MainCenter).CrossAlign(layout.CrossCenter),
								).Spacing(6).MainAlign(layout.MainCenter).
									CrossAlign(layout.CrossCenter),
							)
						}),
					).
					Center(true),
			)
	})

	if err != nil {
		log.Fatal(err)
	}
}
