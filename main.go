package main

import (
	"image/color"
	"log"

	"github.com/golang-gui/goui/gui"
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

		return ui.Root().
			StyleSheet(style.Sheet(rules...)).
			Windows(
				ui.Window("main").
					Title("LOBB - Low Orbit Beat Blaster").
					Size(1280, 720).
					Content(
						ui.Build(func() ui.View {
							if currentView.Get() == ApplicationState(Player) {
								return AlbumBackground(albumCoverImage.Get(), isPlaying.Get(),
									PlayerComponent(&albumCoverImage, &currentSong, &currentSongIndex, &isPlaying, songs))
							}
							return nil
						}),
					).
					Center(true),
			)
	})

	if err != nil {
		log.Fatal(err)
	}
}
