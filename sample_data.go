package main

var sampleData = func() ([]Artist, []Album, []Song) {
	artists := []Artist{
		{Name: "MF DOOM", Genres: []string{"rap", "hiphop", "jazzrap"}},
		{Name: "King Geedorah", Genres: []string{"rap", "hiphop", "jazzrap"}},
		{Name: "Nehruviandoom", Genres: []string{"rap", "hiphop", "jazzrap"}},
	}
	albums := []Album{
		{Title: "MM..FOOD", Genre: "rap", CoverArtId: 1},
		{Title: "Take Me To Your Leader", Genre: "rap", CoverArtId: 2},
		{Title: "BORN LIKE THIS", Genre: "rap", CoverArtId: 3},
		{Title: "NEHRUVIANDOOM", Genre: "rap", CoverArtId: 4},
	}
	songs := []Song{
		{Title: "Kon Karne", Artist: artists[0], Album: albums[0], Duration: 233},
		{Title: "Fazers", Artist: artists[1], Album: albums[1], Duration: 233},
		{Title: "THAT'S THAT", Artist: artists[0], Album: albums[2], Duration: 233},
		{Title: "Om", Artist: artists[2], Album: albums[3], Duration: 233},
	}

	return artists, albums, songs
}
