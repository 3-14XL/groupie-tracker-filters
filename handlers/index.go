package handlers

import (
	"groupie-tracker/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

type indexPageData struct {
	Artists           []models.Artist
	Countries         map[string][]string
	DatesLocations    map[string][]string
	MaxMembers        int
	Relations         []models.Relation
	Suggestions       []models.Artist
	SelectedMembers   map[string]bool
	SelectedLocations map[string]bool
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	data := buildIndexPageData(r)
	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"seq": seq,
	}).ParseFiles("./templates/index.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CardsHandler returns only the cards fragment, so filters can update the grid
// without forcing the browser to reload the rest of the page.
func CardsHandler(w http.ResponseWriter, r *http.Request) {
	data := buildIndexPageData(r)
	tmpl := template.Must(template.ParseFiles("./templates/cards.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildIndexPageData(r *http.Request) indexPageData {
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
	creationDateMin, hasCreationDateMin := queryInt(query, "creation-date-min")
	creationDateMax, hasCreationDateMax := queryInt(query, "creation-date-max")

	firstAlbums := query["first-album"]
	firstAlbumMin, hasFirstAlbumMin := queryInt(query, "first-album-min")
	firstAlbumMax, hasFirstAlbumMax := queryInt(query, "first-album-max")

	members := query["members"]

	locationsFilter := query["location"]
	if len(locationsFilter) == 0 {
		locationsFilter = query["location-group"]
	}
	selectedLocations := make(map[string]bool)
	for _, location := range query["location"] {
		selectedLocations[location] = true
	}
	for _, location := range query["location-group"] {
		selectedLocations[location] = true
	}

	value := query.Get("search")
	if value != "" {
		for _, artist := range artists {
			if strings.Contains(strings.ToLower(artist.Name), strings.ToLower(value)) {
				result = append(result, artist)
				continue
			}

			if strings.ToLower(value) == strconv.Itoa(artist.CreationDate) {
				result = append(result, artist)
				continue
			}

			if strings.ToLower(value) == artist.FirstAlbum {
				result = append(result, artist)
				continue
			}

			for _, member := range artist.Members {
				if strings.Contains(strings.ToLower(member), strings.ToLower(value)) {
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
				if strings.Contains(strings.ToLower(location), strings.ToLower(value)) && !isAlreadyHere {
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
		if (hasCreationDateMin && artist.CreationDate < creationDateMin) ||
			(hasCreationDateMax && artist.CreationDate > creationDateMax) {
			continue
		}

		firstAlbumYear, hasFirstAlbumYear := albumYear(artist.FirstAlbum)
		if (hasFirstAlbumMin && (!hasFirstAlbumYear || firstAlbumYear < firstAlbumMin)) ||
			(hasFirstAlbumMax && (!hasFirstAlbumYear || firstAlbumYear > firstAlbumMax)) {
			continue
		}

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
				if firstAlbumYear, ok := albumYear(artist.FirstAlbum); ok {
					if strconv.Itoa(firstAlbumYear) == album {
						match = true
						break
					}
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
					if strings.EqualFold(resolvedLocation, location) || locationPartMatches(resolvedLocation, location) {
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

	if len(filteredResult) == 0 && (len(creationDates) == 0 && len(firstAlbums) == 0 && len(members) == 0 && len(locationsFilter) == 0 && !hasCreationDateMin && !hasCreationDateMax && !hasFirstAlbumMin && !hasFirstAlbumMax) {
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

	return indexPageData{
		Artists:           filteredResult,
		Countries:         countriesMap,
		MaxMembers:        maxMembers,
		Suggestions:       artists,
		SelectedMembers:   selectedValues(members),
		SelectedLocations: selectedLocations,
	}
}

func selectedValues(values []string) map[string]bool {
	selected := make(map[string]bool, len(values))
	for _, value := range values {
		selected[value] = true
	}
	return selected
}

func seq(start, end int) []int {
	result := make([]int, end-start+1)
	for index := range result {
		result[index] = start + index
	}
	return result
}

func queryInt(query map[string][]string, key string) (int, bool) {
	value := query[key]
	if len(value) == 0 {
		return 0, false
	}
	parsed, err := strconv.Atoi(value[0])
	return parsed, err == nil
}

func albumYear(firstAlbum string) (int, bool) {
	parts := strings.Split(firstAlbum, "-")
	if len(parts) != 3 {
		return 0, false
	}
	year, err := strconv.Atoi(parts[2])
	return year, err == nil
}

func locationPartMatches(resolvedLocation, filter string) bool {
	for _, part := range strings.Split(resolvedLocation, ", ") {
		if strings.EqualFold(part, filter) {
			return true
		}
	}
	return false
}

func sliceContains(slice []string, item string) bool {
	for _, sliceElement := range slice {
		if sliceElement == item {
			return true
		}
	}
	return false
}
