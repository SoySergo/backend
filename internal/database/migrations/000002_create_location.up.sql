-- Миграция: create_location
-- Создана: 2025-04-28 12:06:29
-- Описание: create_location

-- Ваш SQL-код для миграции вперед

-- Таблица переводов
CREATE TABLE administrative_translations (
    id SERIAL PRIMARY KEY,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);

-- Таблица country
CREATE TABLE country (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    translate_id INT REFERENCES administrative_translations(id) ON DELETE CASCADE
);

-- Таблица region
CREATE TABLE region (
    id SERIAL PRIMARY KEY,
    country_id INT REFERENCES country(id) NOT NULL,
    name TEXT NOT NULL,
    translate_id INT REFERENCES administrative_translations(id) ON DELETE CASCADE
);

-- Таблица province
CREATE TABLE province (
    id SERIAL PRIMARY KEY,
    region_id INT REFERENCES region(id) NOT NULL,
    name TEXT NOT NULL,
    translate_id INT REFERENCES administrative_translations(id) ON DELETE CASCADE
);

-- Таблица city
CREATE TABLE city (
    id SERIAL PRIMARY KEY,
    province_id INT REFERENCES province(id) NOT NULL,
    name TEXT NOT NULL,
    translate_id INT REFERENCES administrative_translations(id) ON DELETE CASCADE
);

-- Таблица district
CREATE TABLE district (
    id SERIAL PRIMARY KEY,
    city_id INT REFERENCES city(id) NOT NULL,
    name TEXT NOT NULL
);

-- Таблица neighborhood
CREATE TABLE neighborhood (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

-- Таблица геометрии для административных границ
CREATE TABLE administrative_boundaries_geometry (
    id SERIAL PRIMARY KEY,
    boundary_type TEXT NOT NULL,  -- Например, 'country', 'region', 'province', 'city', 'district', 'neighborhood'
    geometry GEOMETRY(MultiPolygon, 4326) NOT NULL
);

-- Таблица геометрии для точек
CREATE TABLE administrative_point_label (
    id SERIAL PRIMARY KEY,
    label_type TEXT NOT NULL,  -- Например, 'country', 'region', 'province', 'city', 'district', 'neighborhood'
    geometry GEOMETRY(Point, 4326) NOT NULL
);

-- Индексы для таблиц геометрий
CREATE INDEX admin_boundaries_geometry_idx ON administrative_boundaries_geometry USING gist(geometry);
CREATE INDEX admin_point_label_idx ON administrative_point_label USING gist(geometry);

-- Индексы для переводов
CREATE INDEX country_translate_idx ON country(translate_id);
CREATE INDEX region_translate_idx ON region(translate_id);
CREATE INDEX province_translate_idx ON province(translate_id);
CREATE INDEX city_translate_idx ON city(translate_id);
