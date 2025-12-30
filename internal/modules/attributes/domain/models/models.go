package attributesModels

type Attribute struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type AttributeTypeName struct {
	Type string
	Name string
}

type AttributeTranslation struct {
	ID       *int   `json:"id,omitempty"`
	Language string `json:"language"`
	Name     string `json:"name"`
}

type AttributeTranslationWithType struct {
	ID       *int `json:"id,omitempty"`
	Type     string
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

type AttributesConnectionWithEstate struct {
	EstateID    uint64
	AttributeID int
}
