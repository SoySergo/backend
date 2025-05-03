-- Миграция: update_id
-- Создана: 2025-05-03 10:44:09
-- Описание: update_id

-- Ваш SQL-код для миграции вперед

-- Миграция для изменения колонки id в таблице country
ALTER TABLE country
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;

-- Миграция для изменения колонки id в таблице region
ALTER TABLE region
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;

-- Миграция для изменения колонки id в таблице province
ALTER TABLE province
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;

-- Миграция для изменения колонки id в таблице city
ALTER TABLE city
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;

-- Миграция для изменения колонки id в таблице district
ALTER TABLE district
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;

-- Миграция для изменения колонки id в таблице neighborhood
ALTER TABLE neighborhood
    ALTER COLUMN id SET DATA TYPE INTEGER,
    ALTER COLUMN id DROP DEFAULT;
