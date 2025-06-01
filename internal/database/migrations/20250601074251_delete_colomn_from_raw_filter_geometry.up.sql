

-- Сначала удаляем внешнее ограничение
ALTER TABLE raw_filter_geometry DROP CONSTRAINT IF EXISTS raw_filter_geometry_filter_id_fkey;

-- Затем удаляем сам столбец
ALTER TABLE raw_filter_geometry DROP COLUMN IF EXISTS filter_id;