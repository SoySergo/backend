package residentEstateModels

type EstateDescriptionTranslate struct {
	ID               int    `json:"id,omitempty"`
	ResidentEstateID int    `json:"resident_estate_id,omitempty"`
	Language         string `json:"language"`
	Name             string `json:"name"`
}

type SEOEstate struct {
	ID               int    `json:"id,omitempty"`
	ResidentEstateID int    `json:"resident_estate_id,omitempty"`
	Language         string `json:"language"`
	Title            string `json:"title"`
	Description      string `json:"description"`
}
