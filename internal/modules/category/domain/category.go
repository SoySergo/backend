package categoryDomain

type CategoryTranslation struct {
	ID       int    `json:"id,omitempty"`
	Language string `json:"language"`
	Name     string `json:"name"`
}

type Category struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
}

type CategoryBaseTranslation struct {
	ID          int                 `json:"id,omitempty"`
	Name        string              `json:"name"`
	Translation CategoryTranslation `json:"translation"`
}
