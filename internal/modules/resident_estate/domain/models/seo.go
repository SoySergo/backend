package models

type EstateDescriptionTranslate struct {
	ID               int    `json:"id"`
	ResidentEstateID int    `json:"resident_estate_id"`
	Language         string `json:"language"`
	Name             string `json:"name"`
}

type SEOEstate struct {
	ID               int    `json:"id"`
	ResidentEstateID int    `json:"resident_estate_id"`
	Language         string `json:"language"`
	Title            string `json:"title"`
	Description      string `json:"description"`
}
