package autoSearchTemplate

var newObjectTemplates = map[string]string{
	"ru":    "Я нашёл новый объект за %s. Посмотрите скорей!",
	"uk":    "Я знайшов новий об'єкт за %s. Швидше перегляньте!",
	"en-GB": "I found a new property for %s. Take a look quickly!",
	"es":    "He encontrado una nueva propiedad por %s. ¡Échale un vistazo!",
	"pt-PT": "Encontrei uma nova propriedade por %s. Veja agora!",
	"de":    "Ich habe eine neue Immobilie für %s gefunden. Schau sie dir schnell an!",
	"fr":    "J'ai trouvé un nouveau bien à %s. Regardez vite !",
	"it":    "Ho trovato una nuova proprietà a %s. Dateci un'occhiata subito!",
}

func GetNewObjectTemplate(lang string) string {
	if t, ok := newObjectTemplates[lang]; ok {
		return t
	}
	return newObjectTemplates["es"]
}
