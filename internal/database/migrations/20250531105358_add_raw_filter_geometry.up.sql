
-- Таблица filter_geometry_resident_estate
CREATE TABLE raw_filter_geometry(
    id BIGSERIAL PRIMARY KEY,
    geometry GEOMETRY(MultiPolygon, 4326) NOT NULL,
    filter_id BIGINT REFERENCES resident_estate_filters(id) ON DELETE CASCADE,
    last_used TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX last_raw_filter_geometry_idx ON raw_filter_geometry(last_used);
CREATE INDEX raw_filter_geometry_id_idx ON raw_filter_geometry(id);
