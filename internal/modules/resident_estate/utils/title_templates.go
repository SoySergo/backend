package estateUtils

var SeoTitleTemplates = map[int]map[string][]string{
	1: { // Квартира
		"ru": {
			"Аренда квартиры в %s на длительный срок",
			"Снять квартиру в %s без посредников или с профессионалами",
			"Долгосрочная аренда квартиры в %s — актуальные предложения",
		},
		"en-GB": {
			"Rent a flat in %s for long term",
			"Find a flat to rent in %s — trusted listings",
			"Long-term flat rentals in %s",
		},
		"uk": {
			"Оренда квартири у %s на тривалий термін",
			"Зняти квартиру у %s — без посередників",
			"Довгострокова оренда квартири у %s",
		},
		"es": {
			"Alquiler de piso en %s a largo plazo",
			"Rentar un apartamento en %s — sin intermediarios",
			"Ofertas de alquiler de pisos en %s por largo plazo",
		},
		"pt-PT": {
			"Arrendar apartamento em %s por longo prazo",
			"Aluguer de apartamento em %s — diretamente com o proprietário",
			"Ofertas de longa duração para apartamentos em %s",
		},
		"de": {
			"Langzeitmiete einer Wohnung in %s",
			"Wohnung in %s mieten — privat oder professionell",
			"Aktuelle Wohnungsangebote zur Miete in %s",
		},
		"fr": {
			"Location d'un appartement à %s pour longue durée",
			"Louer un appartement à %s — offres vérifiées",
			"Appartements en location longue durée à %s",
		},
		"it": {
			"Affitto di appartamento a %s a lungo termine",
			"Appartamento in affitto a %s — offerte affidabili",
			"Affitti a lungo termine di appartamenti a %s",
		},
	},
	2: { // Дом
		"ru": {
			"Аренда дома в %s на несколько месяцев и на длительный срок",
			"Снять дом в %s — комфортное жильё для всей семьи",
			"Лучшее предложения по аренде домов в %s",
		},
		"en-GB": {
			"Rent a house in %s for families and groups",
			"House rentals in %s — long term or seasonal",
			"Best offers for house rentals in %s",
		},
		"uk": {
			"Оренда будинку у %s на довгий термін",
			"Зняти будинок у %s — комфортне житло",
			"Найкращі пропозиції оренди будинків у %s",
		},
		"es": {
			"Alquiler de casa en %s a largo plazo",
			"Renta de casas en %s para familias",
			"Mejores ofertas de casas en alquiler en %s",
		},
		"pt-PT": {
			"Aluguer de casa em %s — familiar e confortável",
			"Arrendar casa em %s a longo prazo",
			"Melhores ofertas para alugar casas em %s",
		},
		"de": {
			"Haus mieten in %s — langfristige Angebote",
			"Komfortables Haus zur Miete in %s",
			"Beste Hausmietangebote in %s",
		},
		"fr": {
			"Louer une maison à %s — longue durée",
			"Offres de location de maisons à %s",
			"Maisons en location à %s pour familles",
		},
		"it": {
			"Affitto di casa a %s — per famiglie",
			"Case in affitto a %s a lungo termine",
			"Le migliori offerte di affitto case a %s",
		},
	},
	3: { // Комната
		"ru": {
			"Снять комнату в %s без посредников",
			"Аренда комнаты в %s — недорого и удобно",
			"Снять комнату в %s на длительный срок",
		},
		"en-GB": {
			"Room to rent in %s — affordable and direct",
			"Long-term room rental in %s",
			"Find a room in %s without agency fees",
		},
		"uk": {
			"Оренда кімнати у %s — без посередників",
			"Зняти кімнату у %s на тривалий термін",
			"Доступна оренда кімнат у %s",
		},
		"es": {
			"Alquiler de habitación en %s — económico",
			"Habitaciones en alquiler a largo plazo en %s",
			"Rentar habitación en %s sin comisión",
		},
		"pt-PT": {
			"Aluguer de quarto em %s — acessível e direto",
			"Quarto para alugar a longo prazo em %s",
			"Arrendar quarto em %s — sem intermediários",
		},
		"de": {
			"Zimmer mieten in %s — günstig und privat",
			"Längerfristige Zimmervermietung in %s",
			"Zimmerangebote zur Miete in %s",
		},
		"fr": {
			"Location de chambre à %s — économique",
			"Louer une chambre à %s pour longue durée",
			"Offres de location de chambres à %s",
		},
		"it": {
			"Affitto di stanza a %s — economico e diretto",
			"Stanze in affitto a lungo termine a %s",
			"Cerca una stanza in affitto a %s",
		},
	},
}
