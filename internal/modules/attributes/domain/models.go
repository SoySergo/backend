package domain

type Attribute struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type AttributeTranslation struct {
	ID       *int   `json:"id,omitempty"`
	Language string `json:"language"`
	Name     string `json:"name"`
}

type AttributeTranslated struct {
	Attribute
	Translation AttributeTranslation `json:"translation"`
}

type AttributesTranslated struct {
	Attribute
	Translations []AttributeTranslation `json:"translations"`
}

type AttributeCreateTranslations struct {
	ParentID     int `json:"-"`
	Translations []AttributeTranslation
}
