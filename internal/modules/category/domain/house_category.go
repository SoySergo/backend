package categoryDomain

type HouseType struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TranslateHouseType struct {
	HouseTypeID int    `json:"house_type_id"`
	Language    string `json:"language"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
