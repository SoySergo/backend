package models

type ResidentEstateShort struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"` // локализованная версия
	Price    int    `json:"price"`
	Area     int    `json:"area"`
	Rooms    int    `json:"rooms"`
	Location string `json:"location"`
	ImageURL string `json:"image_url,omitempty"` // если есть
}
