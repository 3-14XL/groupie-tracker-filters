package handlers

import (
	"groupie-tracker/models"
	"net/http"
	"strconv"
	"strings"
	"text/template"
)

type indexPageData struct {
	Artists     []models.Artist
	Suggestions []models.Artist
	MaxMembers  int
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	artists := GetArtists()
	var result []models.Artist

	locations := GetLocations()
	for i := range artists {
		if artists[i].ID-1 < len(locations) {
			artists[i].ResolvedLocations = locations[artists[i].ID-1].Locations
		}
	}

	maxMembers := 0
	for _, artist := range artists {
		if len(artist.Members) > maxMembers {
			maxMembers = len(artist.Members)
		}
	}

	query := r.URL.Query()

	creationDates := query["creation-date"]
	firstAlbums := query["first-album"]
	members := query["members"]
	locationsFilter := query["location"]

	value, exists := query["search"]
	if exists {
		for _, artist := range artists {
			if strings.Contains(strings.ToLower(artist.Name), strings.ToLower(value[0])) {
				result = append(result, artist)
				continue
			}

			if strings.ToLower(value[0]) == strconv.Itoa(artist.CreationDate) {
				result = append(result, artist)
				continue
			}

			if strings.ToLower(value[0]) == artist.FirstAlbum {
				result = append(result, artist)
				continue
			}

			for _, member := range artist.Members {
				if strings.Contains(strings.ToLower(member), strings.ToLower(value[0])) {
					result = append(result, artist)
					continue
				}
			}

			for _, location := range artist.ResolvedLocations {
				var isAlreadyHere bool
				for _, elem := range result {
					if elem.ID == artist.ID {
						isAlreadyHere = true
					}
				}
				if strings.Contains(strings.ToLower(location), strings.ToLower(value[0])) && !isAlreadyHere {
					result = append(result, artist)
					continue
				}
			}
		}
	} else {
		result = artists
	}

	var filteredResult []models.Artist
	for _, artist := range result {
		if len(creationDates) > 0 {
			match := false
			for _, date := range creationDates {
				if strconv.Itoa(artist.CreationDate) == date {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(firstAlbums) > 0 {
			match := false
			for _, album := range firstAlbums {
				if artist.FirstAlbum == album {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(members) > 0 {
			match := false
			for _, memberCount := range members {
				if strconv.Itoa(len(artist.Members)) == memberCount {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(locationsFilter) > 0 {
			match := false
			for _, location := range locationsFilter {
				for _, resolvedLocation := range artist.ResolvedLocations {
					if resolvedLocation == location {
						match = true
						break
					}
				}
				if match {
					break
				}
			}
			if !match {
				continue
			}
		}

		filteredResult = append(filteredResult, artist)
	}

	if len(filteredResult) == 0 && (len(creationDates) == 0 && len(firstAlbums) == 0 && len(members) == 0 && len(locationsFilter) == 0) {
		filteredResult = result
	}

	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"seq": seq,
	}).ParseFiles("./templates/index.html"))
	tmpl.Execute(w, indexPageData{
		Artists:     filteredResult,
		Suggestions: artists,
		MaxMembers:  maxMembers,
	})
}

func seq(start, end int) []int {
	result := make([]int, end-start+1)
	for i := range result {
		result[i] = start + i
	}
	return result
}
