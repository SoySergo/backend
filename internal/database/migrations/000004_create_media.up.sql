-- Миграция: create_media
-- Создана: 2025-04-28 11:55:51
-- Описание: create_media

-- Ваш SQL-код для миграции вперед
-- Таблица media
CREATE TABLE media_resident_estate (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    size TEXT NOT NULL,
    width SMALLINT NOT NULL,
    heigth SMALLINT NOT NULL,
    idx SMALLINT NOT NULL,
    url TEXT NOT NULL,
    web_url TEXT NOT NULL,
    resident_estate_id INT REFERENCES resident_estate(id) NOT NULL
);

-- Индексы для таблицы media
CREATE INDEX media_type_idx ON media_resident_estate(type);
CREATE INDEX media_size_idx ON media_resident_estate(size);