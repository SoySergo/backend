package translator

type TranslationField struct {
	ID       int    `json:"id"`
	Language string `json:"language"`
	Name     string `json:"name"`
}
