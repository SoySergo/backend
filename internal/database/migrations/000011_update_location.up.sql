-- Миграция: update_location
-- Создана: 2025-05-14 11:05:16
-- Описание: update_location

-- Ваш SQL-код для миграции вперед

CREATE TABLE administrative (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    parent_id INT NOT NULL    
);

CREATE TABLE administrative_boundaries (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    administrative_id INT REFERENCES administrative(id) NOT NULL,
    geometry geometry(GEOMETRY, 4326) NOT NULL
);

CREATE TABLE administrative_point (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    administrative_id INT REFERENCES administrative(id) NOT NULL,
    geometry geometry(GEOMETRY, 4326) NOT NULL
);

CREATE TABLE translate_administrative (
    id SERIAL PRIMARY KEY,
    administrative_id INT REFERENCES administrative(id) NOT NULL,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);


-- Индексы для таблиц геометрий
CREATE INDEX administrative_boundaries_idx ON administrative_boundaries USING gist(geometry);
CREATE INDEX administrative_point_idx ON administrative_point USING gist(geometry);

-- Индексы
CREATE INDEX administrative_idx ON administrative(id);
CREATE INDEX administrative_type_idx ON administrative(type);

CREATE INDEX administrative_translations_idx ON translate_administrative(administrative_id);
CREATE INDEX administrative_translations_lang_idx ON translate_administrative(language);
CREATE INDEX boundaries_administrative_id_idx ON administrative_boundaries(administrative_id);
CREATE INDEX point_administrative_id_idx ON administrative_point(administrative_id);



--Добавить в атрибуты тип
ALTER TABLE attributes
ADD COLUMN type TEXT;

