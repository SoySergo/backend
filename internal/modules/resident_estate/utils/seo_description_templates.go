package estateUtils

var SeoDescriptionTemplates = map[int]map[string][]string{
	1: { // Квартира
		"ru": {
			"Сдается квартира в %s площадью %d м² с %d комнатами на %d этаже. В наличии: %s. Подходит для долгосрочной аренды. Удобное расположение и развитая инфраструктура.",
			"Аренда квартиры в %s: %d м², %d комнат(ы), этаж %d. В квартире есть: %s. Отличный вариант для тех, кто ищет комфорт и удобство в хорошем районе.",
			"Предлагается квартира в аренду в %s. Общая площадь — %d м², %d комнат(ы), этаж %d. Дополнительно: %s. Подходит для длительного проживания, возможен переезд сразу.",
		},
		"en-GB": {
			"An apartment for rent in %s: %d m², %d rooms, floor %d. Includes: %s. Perfect for long-term stays in a well-developed area.",
			"Spacious apartment for rent in %s. %d m², %d rooms, floor %d. Features include: %s. Ideal for comfortable city living.",
			"Long-term apartment rental in %s. Area: %d m², %d rooms, floor %d. Amenities: %s. Convenient location, ready to move in.",
		},
		"uk": {
			"Оренда квартири в %s: %d м², %d кімнат(и), %d поверх. Є: %s. Ідеально для довгострокового проживання.",
			"Простора квартира в оренду у %s. Площа %d м², %d кімнат(и), %d поверх. У наявності: %s.",
			"Довгострокова оренда квартири у %s. Площа — %d м², %d кімнат(и), %d поверх. Зручне розташування, %s.",
		},
		"es": {
			"Se alquila piso en %s: %d m², %d habitaciones, planta %d. Incluye: %s. Ideal para estancias largas.",
			"Piso en alquiler en %s con %d m², %d habitaciones, planta %d. Equipamiento: %s.",
			"Alquiler de larga duración en %s. Piso de %d m² con %d habitaciones. Comodidades: %s.",
		},
		"pt-PT": {
			"Apartamento para arrendar em %s: %d m², %d quartos, andar %d. Inclui: %s. Ideal para estadias longas.",
			"Arrendamento de apartamento em %s. Área: %d m², %d quartos, andar %d. Comodidades: %s.",
			"Aluguer de apartamento em %s para longo prazo. %d m², %d quartos, %dº andar. %s.",
		},
		"de": {
			"Wohnung in %s zu vermieten: %d m², %d Zimmer, Etage %d. Ausstattung: %s. Ideal für langfristige Miete.",
			"Mietwohnung in %s mit %d m², %d Zimmer, Etage %d. Merkmale: %s.",
			"Langfristige Vermietung einer Wohnung in %s. Größe: %d m², %d Zimmer. Extras: %s.",
		},
		"fr": {
			"Appartement à louer à %s : %d m², %d pièces, étage %d. Comprend : %s. Idéal pour une location longue durée.",
			"Location d’un appartement à %s. Superficie : %d m², %d pièces, étage %d. Équipements : %s.",
			"Louer un appartement à %s pour une longue durée. %d m², %d pièces, étage %d. Avantages : %s.",
		},
		"it": {
			"Appartamento in affitto a %s: %d m², %d stanze, piano %d. Dotazioni: %s. Ideale per soggiorni lunghi.",
			"Affitto a lungo termine a %s. Appartamento di %d m², %d stanze, piano %d. Servizi: %s.",
			"Affittasi appartamento a %s. %d m², %d stanze, piano %d. Incluso: %s.",
		},
	},
	2: { // Дом
		"ru": {
			"В аренду дом в %s площадью %d м². %d комнат(ы). %s. Отличный выбор для семьи или тех, кто ценит пространство и комфорт.",
			"Сдается дом в %s: %d м², %d комнат(ы), все удобства. Дополнительно: %s. Подходит для проживания на длительный срок.",
			"Долгосрочная аренда дома в %s. Площадь: %d м², %d комнат(ы). В наличии: %s. Уютный вариант с возможностью проживания круглый год.",
		},
		"en-GB": {
			"House for rent in %s: %d m², %d rooms. Includes: %s. Ideal for families or those seeking space and comfort.",
			"Spacious house in %s available for long-term rental. Features: %s. Area: %d m², %d rooms.",
			"Long-term rental of a house in %s. Living area: %d m², rooms: %d. Amenities: %s.",
		},
		"uk": {
			"Будинок в оренду у %s: %d м², %d кімнат(и). Є: %s. Чудово підходить для сімей.",
			"Просторий будинок в %s. Оренда на тривалий термін. У наявності: %s.",
			"Оренда будинку у %s на довгий термін. Площа: %d м², кімнат: %d. %s.",
		},
		"es": {
			"Casa en alquiler en %s: %d m², %d habitaciones. Incluye: %s. Perfecta para familias.",
			"Alquiler de casa a largo plazo en %s. %d m², %d habitaciones, %s.",
			"Casa disponible para arrendar en %s. Espaciosa y cómoda. Características: %s.",
		},
		"pt-PT": {
			"Moradia para alugar em %s: %d m², %d quartos. Inclui: %s. Ideal para famílias.",
			"Arrendamento de moradia em %s. Área: %d m², %d quartos. Comodidades: %s.",
			"Casa espaçosa em %s para arrendamento de longa duração. %s.",
		},
		"de": {
			"Haus zur Miete in %s: %d m², %d Zimmer. Ausstattung: %s. Perfekt für Familien.",
			"Langfristige Vermietung eines Hauses in %s. Fläche: %d m², Zimmer: %d. %s.",
			"Gemütliches Haus zur Miete in %s. Extras: %s.",
		},
		"fr": {
			"Maison à louer à %s : %d m², %d pièces. Équipements : %s. Parfait pour les familles.",
			"Location de maison à long terme à %s. Superficie : %d m², %d pièces. %s.",
			"Grande maison en location à %s avec %s.",
		},
		"it": {
			"Casa in affitto a %s: %d m², %d stanze. Dotazioni: %s. Ideale per famiglie.",
			"Affitto a lungo termine di una casa a %s. %d m², %d stanze. %s.",
			"Affittasi casa in %s. Confortevole e spaziosa. Include: %s.",
		},
	},
	3: { // Комната
		"ru": {
			"Аренда комнаты в %s. Уютная, светлая, доступ к кухне и санузлу. Удобный этаж — %d, в наличии: %s. Идеально для студентов и одиночек.",
			"Сдается комната в %s, на %d этаже. %s. Подходит для длительного проживания, рядом остановки и магазины.",
			"Комната в аренду в %s. Этаж: %d. Условия: %s. Недорого, удобно, все включено.",
		},
		"en-GB": {
			"Room for rent in %s. Located on floor %d. Includes: %s. Great for students or single professionals.",
			"Affordable room in %s for long-term rent. Floor: %d. Features: %s.",
			"A cozy room in %s, floor %d. With amenities: %s. Ideal for one person.",
		},
		"uk": {
			"Кімната в оренду в %s. Поверх: %d. Є: %s. Добре підходить для студента.",
			"Оренда кімнати в %s на тривалий термін. Поверх: %d. %s.",
			"Недорога кімната в %s. Поверх %d. Зручності: %s.",
		},
		"es": {
			"Habitación en alquiler en %s. Planta %d. Incluye: %s. Ideal para una persona.",
			"Alquiler económico de habitación en %s. Planta %d. Características: %s.",
			"Cuarto acogedor en %s, %d planta. Con: %s.",
		},
		"pt-PT": {
			"Quarto para alugar em %s. Andar %d. Inclui: %s. Ótimo para estudantes.",
			"Arrendamento de quarto em %s. Andar %d. Comodidades: %s.",
			"Quarto económico em %s. Piso %d. Com %s. ",
		},
		"de": {
			"Zimmer zur Miete in %s. Etage %d. Ausstattung: %s. Ideal für Einzelpersonen.",
			"Günstiges Zimmer in %s, Etage %d. Merkmale: %s.",
			"Zimmer in %s zur langfristigen Miete. Etage %d. Extras: %s.",
		},
		"fr": {
			"Chambre à louer à %s. Étage %d. Équipements : %s. Idéale pour une personne seule.",
			"Chambre disponible à %s. Située au %dᵉ étage. %s.",
			"Location longue durée à %s. Étage %d. Chambre avec : %s.",
		},
		"it": {
			"Stanza in affitto a %s. Piano %d. Dotazioni: %s. Perfetta per una persona.",
			"Affitto stanza a lungo termine a %s. Piano %d. Servizi: %s.",
			"Camera accogliente in %s, %dº piano. Include: %s.",
		},
	},
}
