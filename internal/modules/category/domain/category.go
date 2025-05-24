package categoryDomain

type CategoryTranslation struct {
	ID       int    `json:"id,omitempty"`
	Language string `json:"language"`
	Name     string `json:"name"`
}
