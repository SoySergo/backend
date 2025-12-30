package mediaDomain

type Media struct {
	Type   string `json:"type" validate:"required"`
	Size   string `json:"size" validate:"required"`
	Width  int16  `json:"width" validate:"required"`
	Height int16  `json:"heigth" validate:"required"`
	Idx    int8   `json:"idx" validate:"required"`
	Url    string `json:"url" validate:"required"`
	WebUrl string `json:"web_url" validate:"required"`
}

type AllMedia struct {
	Photos []Media `json:"photos,omitempty"`
	Plans  []Media `json:"plans,omitempty"`
	Videos []Media `json:"videos,omitempty"`
}
