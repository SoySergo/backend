-- Миграция: init_categories
-- Создана: 2025-05-18 10:10:06
-- Описание: init_categories

-- Ваш SQL-код для миграции вперед
-- Добавление категорий
INSERT INTO estate_category (id, name) VALUES
(1, 'apartment'),
(2, 'house'),
(3, 'room')
ON CONFLICT (id) DO NOTHING;

-- Добавление переводов
INSERT INTO translate_categories (category_id, language, name) VALUES
-- Apartment
(1, 'en', 'Apartment'),
(1, 'en-GB', 'Flat'),
(1, 'ru', 'Квартира'),
(1, 'uk', 'Квартира'),
(1, 'es', 'Apartamento'),
(1, 'pt-PT', 'Apartamento'),
(1, 'de', 'Wohnung'),
(1, 'fr', 'Appartement'),
(1, 'it', 'Appartamento'),

-- House
(2, 'en', 'House'),
(2, 'en-GB', 'House'),
(2, 'ru', 'Дом'),
(2, 'uk', 'Будинок'),
(2, 'es', 'Casa'),
(2, 'pt-PT', 'Casa'),
(2, 'de', 'Haus'),
(2, 'fr', 'Maison'),
(2, 'it', 'Casa'),

-- Room
(3, 'en', 'Room'),
(3, 'en-GB', 'Room'),
(3, 'ru', 'Комната'),
(3, 'uk', 'Кімната'),
(3, 'es', 'Habitación'),
(3, 'pt-PT', 'Quarto'),
(3, 'de', 'Zimmer'),
(3, 'fr', 'Chambre'),
(3, 'it', 'Stanza')
ON CONFLICT DO NOTHING;
