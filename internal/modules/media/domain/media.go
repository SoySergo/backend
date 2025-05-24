package mediaDomain

type Media struct {
	Type   string `json:"type" validate:"required"`
	Size   string `json:"size" validate:"required"`
	Width  int16  `json:"width" validate:"required"`
	Heigth int16  `json:"heigth" validate:"required"`
	Idx    int8   `json:"idx" validate:"required"`
	Url    string `json:"url" validate:"required"`
	WebUrl string `json:"web_url" validate:"required"`
}
