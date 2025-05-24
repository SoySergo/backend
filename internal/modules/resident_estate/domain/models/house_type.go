package models

type HouseType struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TranslateHouseType struct {
	ID          int    `json:"id"`
	HouseTypeID int    `json:"house_type_id"`
	Language    string `json:"language"`
	Name        string `json:"name"`
}
