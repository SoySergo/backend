-- Миграция: create_filter
-- Создана: 2025-04-28 12:10:54
-- Описание: create_filter

-- Ваш SQL-код для миграции вперед

-- Перечисление для sort_enum
CREATE TYPE sort_enum AS ENUM (
    'date_create',
    'date_update',
    'price',
    'area'
);

-- Перечисление для order_enum
CREATE TYPE order_enum AS ENUM (
    'asc',
    'desc'
);

-- Перечисление для marker_from_filter_type_enum
CREATE TYPE marker_from_filter_type_enum AS ENUM (
    'no-view',
    'view',
    'like',
    'dislike'
);



-- Таблица resident_filters
CREATE TABLE resident_estate_filters (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    sort sort_enum NOT NULL,
    sort_order order_enum NOT NULL,
    country_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    region_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    province_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    city_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    district_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    neighborhood_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    category_ids INTEGER[] DEFAULT ARRAY[]::INTEGER[],
    min_price INTEGER DEFAULT -1,
    max_price INTEGER DEFAULT -1,
    min_rooms INTEGER DEFAULT -1,
    max_rooms INTEGER DEFAULT -1,
    lang TEXT DEFAULT 'es',
    marker_type marker_from_filter_type_enum NOT NULL,
    last_used TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Таблица filter_geometry
CREATE TABLE filter_geometry_resident_estate (
    id SERIAL PRIMARY KEY,
    geometry GEOMETRY(MultiPolygon, 4326) NOT NULL,
    filter_id INT REFERENCES resident_estate_filters(id) ON DELETE CASCADE,
    last_used TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Индекс для таблицы filter_geometry
CREATE INDEX last_filter_geometry_resident_estate_idx ON filter_geometry_resident_estate(last_used);

-- Индекс для таблицы resident_filters
CREATE INDEX last_filter_resident_estate_used_idx ON resident_estate_filters(last_used);
