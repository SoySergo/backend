-- Миграция: create_markers
-- Создана: 2025-04-28 12:12:53
-- Описание: create_markers

-- Ваш SQL-код для миграции вперед

-- Перечисление для marker_type_enum
CREATE TYPE marker_type_enum AS ENUM (
    'view',
    'like',
    'dislike'
);

-- Таблица markers resident_estate
CREATE TABLE markers_resident_estate (
    id SERIAL PRIMARY KEY,
    type marker_type_enum DEFAULT 'view' NOT NULL,
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    resident_estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE NOT NULL,
    date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    date_update TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Уникальный индекс для сочетания user_id и base_estate_id
CREATE UNIQUE INDEX marker_user_resident_estate_id ON markers_resident_estate(user_id, resident_estate_id);

-- Индекс для поля type
CREATE INDEX marker_resident_estate_type_idx ON markers_resident_estate(type);
