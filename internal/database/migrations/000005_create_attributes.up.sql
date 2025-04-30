-- Миграция: create_attributes
-- Создана: 2025-04-28 11:50:12
-- Описание: create_attributes

-- Ваш SQL-код для миграции вперед


CREATE TABLE attributes (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE translate_attributes (
    id SERIAL PRIMARY KEY,
    attributes_id INT REFERENCES attributes(id) NOT NULL,
    language TEXT NOT NULL,
    name TEXT NOT NULL
);

CREATE TABLE attributes_resident_estate (
    id SERIAL PRIMARY KEY,
    attributes_id INT REFERENCES attributes(id) NOT NULL,
    resident_estate_id INT REFERENCES resident_estate(id) NOT NULL
);