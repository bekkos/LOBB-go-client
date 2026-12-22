package main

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

type ApplicationState int

const (
	Player ApplicationState = iota
	Songlist
	Albumlist
	Artistlist
)
