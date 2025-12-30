package translator

type TranslationField struct {
	ID       int    `json:"id,omitempty"`
	Language string `json:"language"`
	Name     string `json:"name"`
}

type TFieldAndOriginal struct {
	ID          int              `json:"id,omitempty"`
	Name        string           `json:"name"`
	Translation TranslationField `json:"translation"`
}
