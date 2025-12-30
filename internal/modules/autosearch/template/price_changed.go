package autoSearchTemplate

import (
	"fmt"

	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
)

func GetPriceChangedTitle(lang string, markerType markerDomain.MarkerType, isMarked bool, oldPrice, newPrice string) string {
	var key string
	if !isMarked {
		key = "unmarked"
	} else {
		switch markerType {
		case markerDomain.MarkerTypeView:
			key = "view"
		case markerDomain.MarkerTypeLike:
			key = "like"
		case markerDomain.MarkerTypeDislike:
			key = "dislike"
		case markerDomain.MarkerTypeNoView:
			key = "unknown"
		default:
			key = "unknown"
		}
	}

	templates := map[string]map[string]string{
		"en-GB": {
			"view":     "The price changed from %s to %s on a property you viewed",
			"like":     "The price changed from %s to %s on a property you liked",
			"dislike":  "The price changed from %s to %s. Maybe now it suits you?",
			"unmarked": "The price changed from %s to %s. Now it matches your preferences",
		},
		"ru": {
			"view":     "Изменилась цена с %s на %s у объекта, который вы видели",
			"like":     "Изменилась цена с %s на %s у объекта, который вам понравился",
			"dislike":  "Изменилась цена с %s на %s. Может теперь подходит?",
			"unmarked": "Изменилась цена с %s на %s. Теперь он подходит вам по параметрам",
		},
		"uk": {
			"view":     "Змінилася ціна з %s на %s на об'єкт, який ви переглядали",
			"like":     "Змінилася ціна з %s на %s на об'єкт, який вам сподобався",
			"dislike":  "Ціна змінилася з %s на %s. Можливо, тепер вам підходить?",
			"unmarked": "Ціна змінилася з %s на %s. Тепер вона відповідає вашим критеріям",
		},
		"es": {
			"view":     "El precio cambió de %s a %s en una propiedad que usted vio",
			"like":     "El precio cambió de %s a %s en una propiedad que le gustó",
			"dislike":  "El precio cambió de %s a %s. ¿Quizás ahora se ajusta a sus criterios?",
			"unmarked": "El precio cambió de %s a %s. Ahora se ajusta a sus preferencias",
		},
		"pt-PT": {
			"view":     "O preço mudou de %s para %s numa propriedade que viu",
			"like":     "O preço mudou de %s para %s numa propriedade de que gostou",
			"dislike":  "O preço mudou de %s para %s. Talvez agora se adeque a si?",
			"unmarked": "O preço mudou de %s para %s. Agora corresponde aos seus critérios",
		},
		"de": {
			"view":     "Der Preis hat sich von %s auf %s für eine Immobilie geändert, die Sie angesehen haben",
			"like":     "Der Preis hat sich von %s auf %s für eine Immobilie geändert, die Ihnen gefallen hat",
			"dislike":  "Der Preis hat sich von %s auf %s geändert. Vielleicht passt es jetzt?",
			"unmarked": "Der Preis hat sich von %s auf %s geändert. Jetzt entspricht sie Ihren Kriterien",
		},
		"fr": {
			"view":     "Le prix est passé de %s à %s pour un bien que vous avez consulté",
			"like":     "Le prix est passé de %s à %s pour un bien que vous avez aimé",
			"dislike":  "Le prix est passé de %s à %s. Peut-être qu’il vous convient maintenant ?",
			"unmarked": "Le prix est passé de %s à %s. Il correspond maintenant à vos critères",
		},
		"it": {
			"view":     "Il prezzo è cambiato da %s a %s per una proprietà che hai visualizzato",
			"like":     "Il prezzo è cambiato da %s a %s per una proprietà che ti è piaciuta",
			"dislike":  "Il prezzo è cambiato da %s a %s. Forse ora fa al caso tuo?",
			"unmarked": "Il prezzo è cambiato da %s a %s. Ora corrisponde alle tue preferenze",
		},
	}

	if langTemplates, ok := templates[lang]; ok {
		if template, ok := langTemplates[key]; ok {
			return fmt.Sprintf(template, oldPrice, newPrice)
		}
	}

	// fallback: English default
	return fmt.Sprintf("Price changed from %s to %s", oldPrice, newPrice)
}
