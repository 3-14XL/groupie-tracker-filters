package models

type Relation struct {
	DatesLocations map[string][]string `json:"datesLocations"`
	ID             int                 `json:"id"`
}
