package handlers

import (
	"fmt"
	"groupie-tracker/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

type indexPageData struct {
	Artists        []models.Artist
	Countries      map[string][]string
	DatesLocations map[string][]string
	MaxMembers     int
	Relations      []models.Relation
	Suggestions    []models.Artist
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	artists := GetArtists()
	var result []models.Artist

	locations := GetLocations()
	for i := range artists {
		for _, location := range locations {
			if artists[i].ID == location.ID {
				artistRelation, status := GetArtistRelationsByID(strconv.Itoa(artists[i].ID))
				if status == 200 {
					artists[i].ResolvedRelations.DatesLocations = ClearedLocations(artistRelation, &artists[i])
				}
			}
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
	locationsFilter := query["location, location-group"]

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
				splittedAlbumDate := strings.Split(artist.FirstAlbum, "-")
				if len(splittedAlbumDate) == 3 {
					albumYear := splittedAlbumDate[2]
					if albumYear == album {
						match = true
						break
					}
				} else {
					fmt.Println("Invalid date format:", artist.FirstAlbum)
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
					if strings.EqualFold(resolvedLocation, location) {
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

	countriesMap := make(map[string][]string)

	// Run artists to extract and regroup data
	for _, suggestions := range artists {
		for _, locations := range suggestions.ResolvedLocations {
			parts := strings.Split(locations, ", ")
			if len(parts) == 2 {
				city := parts[0]
				country := parts[1]

				// Add city to the country if it not already exist
				if !sliceContains(countriesMap[country], city) {
					countriesMap[country] = append(countriesMap[country], city)
				}
			}
		}
	}

	// Sort cities alphabetical ascendant
	for country := range countriesMap {
		sort.Strings(countriesMap[country])
	}

	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"seq": seq,
	}).ParseFiles("./templates/index.html"))
	tmpl.Execute(w, indexPageData{
		Artists:     filteredResult,
		Countries:   countriesMap,
		MaxMembers:  maxMembers,
		Suggestions: artists,
	})
}

func seq(start, end int) []int {
	result := make([]int, end-start+1)
	for index := range result {
		result[index] = start + index
	}
	return result
}

func sliceContains(slice []string, item string) bool {
	for _, sliceElement := range slice {
		if sliceElement == item {
			return true
		}
	}
	return false
}
