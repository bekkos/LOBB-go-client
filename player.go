package main

import (
	"fmt"
	"image"

	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/ui"
)

func PlayerComponent(albumCoverImage *ui.State[image.Image], currentSong *ui.State[Song], currentSongIndex *ui.State[int], isPlaying *ui.State[bool], songs []Song) ui.View {
	backIcon, pauseIcon, playIcon, forwardIcon := getControlIcons()
	var CONTROL_BUTTON_SIZE float32 = 24.0

	return ui.VBox(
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
				decrementAndUpdate(currentSongIndex, currentSong, albumCoverImage, songs)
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
				incrementAndUpdate(currentSongIndex, currentSong, albumCoverImage, songs)
			}).Style("control-button"),
		).Spacing(6).MainAlign(layout.MainCenter).CrossAlign(layout.CrossCenter),
	).Spacing(6).MainAlign(layout.MainCenter).
		CrossAlign(layout.CrossCenter)
}
