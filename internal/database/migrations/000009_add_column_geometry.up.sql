-- Миграция: add_column_geometry
-- Создана: 2025-05-03 10:29:11
-- Описание: add_column_geometry

-- Ваш SQL-код для миграции вперед

-- Добавление колонок в таблицу country
ALTER TABLE country
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;

-- Добавление колонок в таблицу region
ALTER TABLE region
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;

-- Добавление колонок в таблицу province
ALTER TABLE province
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;

-- Добавление колонок в таблицу city
ALTER TABLE city
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;

-- Добавление колонок в таблицу district
ALTER TABLE district
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;

-- Добавление колонок в таблицу neighborhood
ALTER TABLE neighborhood
ADD COLUMN boundaries_id INT REFERENCES administrative_boundaries_geometry(id) ON DELETE CASCADE,
ADD COLUMN point_id INT REFERENCES administrative_point_label(id) ON DELETE CASCADE;
