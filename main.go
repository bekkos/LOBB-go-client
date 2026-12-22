package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/style"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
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
		settings := app.Settings()
		rules := modern.Rules(modern.Options{
			Dark:        settings.ColorScheme() == gui.ColorSchemeDark,
			AccentColor: settings.AccentColor(),
			FontFamily:  settings.FontFamily(),
			FontSize:    settings.FontSize(),
		})

		rules = append(rules,
			style.Name("player-album-title").FontSize(8).ForegroundColor(color.White),
			style.Name("player-song-artist").FontSize(12).ForegroundColor(color.White),
			style.Name("control-button").BackgroundColor(color.Transparent),
			style.Name("control-icon").ForegroundColor(color.White),
			style.Name("control-icon").State(style.Hovered).ForegroundColor(color.RGBA{60, 60, 60, 2}),
		)

		var CONTROL_BUTTON_SIZE float32 = 24.0

		return ui.Root().
			StyleSheet(style.Sheet(rules...)).
			Windows(
				ui.Window("main").
					Title("LOBB - Low Orbit Beat Blaster").
					Size(1280, 720).
					Content(
						ui.Build(func() ui.View {
							return AlbumBackground(albumCoverImage.Get(), isPlaying.Get(),
								ui.VBox(
									ui.Build(func() ui.View {
										return ui.Image(albumCoverImage.Get()).ContentSize(256, 256)
									}),
									ui.Build(func() ui.View {
										return ui.Label(fmt.Sprintf("%s - %s", currentSong.Get().Title, currentSong.Get().Artist.Name)).Style("player-song-artist")
									}),
									ui.Build(func() ui.View {
										return ui.Label(fmt.Sprintf("%s", currentSong.Get().Album.Title)).Style("player-album-title")
									}),
									ui.Label("1:42 / 2:55"),
									ui.HBox(
										ui.Button().Content(ui.Icon(backIcon).Size(CONTROL_BUTTON_SIZE).Style("control-icon")).OnClick(func() {
											decrementAndUpdate(&currentSongIndex, &currentSong, &albumCoverImage, songs)
										}).Style("control-button"),
										ui.Button().Content(
											ui.Build(func() ui.View {
												if isPlaying.Get() {
													return ui.Icon(pauseIcon).Size(CONTROL_BUTTON_SIZE).Style("control-icon")
												} else {
													return ui.Icon(playIcon).Size(CONTROL_BUTTON_SIZE).Style("control-icon")
												}
											})).OnClick(func() {
											isPlaying.Update(func(old bool) bool {
												return !old
											})
										}).Style("control-button"),
										ui.Button().Content(ui.Icon(forwardIcon).Size(CONTROL_BUTTON_SIZE).Style("control-icon")).OnClick(func() {
											incrementAndUpdate(&currentSongIndex, &currentSong, &albumCoverImage, songs)
										}).Style("control-button"),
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
