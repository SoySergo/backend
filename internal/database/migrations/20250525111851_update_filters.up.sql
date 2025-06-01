
-- Удалить старые таблицы (если существуют)
DROP TABLE IF EXISTS filter_geometry_resident_estate CASCADE;
DROP TABLE IF EXISTS resident_estate_filters CASCADE;

-- Обновить тип ENUM (если ещё не добавлено)
ALTER TYPE marker_from_filter_type_enum ADD VALUE IF NOT EXISTS 'all';

-- Таблица resident_estate_filters
CREATE TABLE resident_estate_filters (
    id BIGSERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    sort sort_enum NOT NULL,
    sort_order order_enum NOT NULL,
    country_ids INTEGER[],
    region_ids INTEGER[],
    province_ids INTEGER[],
    city_ids INTEGER[],
    district_ids INTEGER[],
    neighborhood_ids INTEGER[],
    category_ids INTEGER[],
    min_price INTEGER,
    max_price INTEGER,
    min_rooms INTEGER,
    max_rooms INTEGER,
    lang TEXT DEFAULT 'es',
    marker_type marker_from_filter_type_enum NOT NULL,
    last_used TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
    date_create TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Таблица filter_geometry_resident_estate
CREATE TABLE filter_geometry_resident_estate (
    id BIGSERIAL PRIMARY KEY,
    geometry GEOMETRY(MultiPolygon, 4326) NOT NULL,
    filter_id BIGINT REFERENCES resident_estate_filters(id) ON DELETE CASCADE,
    last_used TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Индексы
CREATE INDEX last_filter_geometry_resident_estate_idx ON filter_geometry_resident_estate(last_used);
CREATE INDEX last_filter_resident_estate_used_idx ON resident_estate_filters(last_used);

