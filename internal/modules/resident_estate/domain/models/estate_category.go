package residentEstateModels

type EstateCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type TranslateCategory struct {
	ID         int    `json:"id"`
	CategoryID int    `json:"category_id"`
	Language   string `json:"language"`
	Name       string `json:"name"`
}
