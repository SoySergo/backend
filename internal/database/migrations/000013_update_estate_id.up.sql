-- Миграция: update_estate_id
-- Создана: 2025-05-24 12:42:11
-- Описание: update_estate_id

-- Ваш SQL-код для миграции вперед

BEGIN;

-- === resident_estate ===
ALTER TABLE resident_estate
    ALTER COLUMN id TYPE BIGINT;

-- === attributes_resident_estate ===
ALTER TABLE attributes_resident_estate
    DROP CONSTRAINT IF EXISTS attributes_resident_estate_resident_estate_id_fkey;

ALTER TABLE attributes_resident_estate
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN resident_estate_id TYPE BIGINT;

ALTER TABLE attributes_resident_estate
    ADD CONSTRAINT attributes_resident_estate_resident_estate_id_fkey
        FOREIGN KEY (resident_estate_id) REFERENCES resident_estate(id);

-- === media_resident_estate ===
ALTER TABLE media_resident_estate
    DROP CONSTRAINT IF EXISTS media_resident_estate_resident_estate_id_fkey;

ALTER TABLE media_resident_estate
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN resident_estate_id TYPE BIGINT;

ALTER TABLE media_resident_estate
    ADD CONSTRAINT media_resident_estate_resident_estate_id_fkey
        FOREIGN KEY (resident_estate_id) REFERENCES resident_estate(id);

-- === resident_estate_description_translate ===
ALTER TABLE resident_estate_description_translate
    DROP CONSTRAINT IF EXISTS resident_estate_description_translate_resident_estate_id_fkey;

ALTER TABLE resident_estate_description_translate
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN resident_estate_id TYPE BIGINT;

ALTER TABLE resident_estate_description_translate
    ADD CONSTRAINT resident_estate_description_translate_resident_estate_id_fkey
        FOREIGN KEY (resident_estate_id) REFERENCES resident_estate(id) ON DELETE CASCADE;

-- === seo_estate ===
ALTER TABLE seo_estate
    DROP CONSTRAINT IF EXISTS seo_estate_resident_estate_id_fkey;

ALTER TABLE seo_estate
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN resident_estate_id TYPE BIGINT;

ALTER TABLE seo_estate
    ADD CONSTRAINT seo_estate_resident_estate_id_fkey
        FOREIGN KEY (resident_estate_id) REFERENCES resident_estate(id) ON DELETE CASCADE;

-- === markers_resident_estate ===
ALTER TABLE markers_resident_estate
    DROP CONSTRAINT IF EXISTS markers_resident_estate_resident_estate_id_fkey;

ALTER TABLE markers_resident_estate
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN resident_estate_id TYPE BIGINT;

ALTER TABLE markers_resident_estate
    ADD CONSTRAINT markers_resident_estate_resident_estate_id_fkey
        FOREIGN KEY (resident_estate_id) REFERENCES resident_estate(id) ON DELETE CASCADE;

-- === auto_search_resident_estate_list ===
ALTER TABLE auto_search_resident_estate_list
    DROP CONSTRAINT IF EXISTS auto_search_resident_estate_list_estate_id_fkey;

ALTER TABLE auto_search_resident_estate_list
    ALTER COLUMN id TYPE BIGINT,
    ALTER COLUMN estate_id TYPE BIGINT;

ALTER TABLE auto_search_resident_estate_list
    ADD CONSTRAINT auto_search_resident_estate_list_estate_id_fkey
        FOREIGN KEY (estate_id) REFERENCES resident_estate(id) ON DELETE CASCADE;

COMMIT;

