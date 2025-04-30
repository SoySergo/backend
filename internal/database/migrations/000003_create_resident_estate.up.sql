-- Миграция: create_resident_estate
-- Создана: 2025-04-28 11:40:53
-- Описание: create_resident_estate

-- Ваш SQL-код для миграции вперед

-- Таблица estate_category
CREATE TABLE estate_category (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

-- Таблица translate_categories
CREATE TABLE translate_categories (
    id SERIAL PRIMARY KEY,
    category_id INT REFERENCES estate_category(id) ON DELETE CASCADE NOT NULL,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);

-- Таблица house_type
CREATE TABLE house_type (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL
);

-- Таблица translate_house_type
CREATE TABLE translate_house_type (
    id SERIAL PRIMARY KEY,
    house_type_id INT REFERENCES house_type(id) ON DELETE CASCADE NOT NULL,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);

-- Таблица resident_estate
CREATE TABLE resident_estate (
    id SERIAL PRIMARY KEY,
    owner_id INT REFERENCES estate_owner(id),
    category_id INT REFERENCES estate_category(id) NOT NULL,
    country_id INT REFERENCES country(id) NOT NULL,
    region_id INT REFERENCES region(id) NOT NULL,
    province_id INT REFERENCES province(id) NOT NULL,
    city_id INT REFERENCES city(id) NOT NULL,
    district_id INT REFERENCES district(id),
    neighborhood_id INT REFERENCES neighborhood(id),
    street TEXT,
    house TEXT,
    is_house_visible BOOLEAN DEFAULT FALSE,
    transport JSONB,
    location GEOMETRY(Point, 4326) NOT NULL,
    slug TEXT NOT NULL,
    -- Title содержит переводы в jsonb
    title JSONB NOT NULL, 
    price INT NOT NULL,
    area INT NOT NULL,
    rooms INT NOT NULL,
    floor INT NOT NULL,
    floors INT,
    house_type_id INT REFERENCES house_type(id),
    link TEXT NOT NULL,
    date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    date_update TIMESTAMP WITH TIME ZONE
);

-- Таблица estate_description_translate
CREATE TABLE resident_estate_description_translate (
    id SERIAL PRIMARY KEY,
    resident_estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE NOT NULL,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);

-- Таблица seo_estate
CREATE TABLE seo_estate (
    id SERIAL PRIMARY KEY,
    resident_estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE,
    language TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL
);


-- Индекс для таблицы estate_description_translate
CREATE INDEX testate_description_idx ON resident_estate_description_translate(language);

-- Индексы для resident_estate
CREATE INDEX object_location_idx ON resident_estate USING gist(location);


