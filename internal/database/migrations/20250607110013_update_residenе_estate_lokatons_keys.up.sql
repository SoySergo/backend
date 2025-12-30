-- Шаг 1: Удаляем старые внешние ключи

ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_country_id_fkey;
ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_region_id_fkey;
ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_province_id_fkey;
ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_city_id_fkey;
ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_district_id_fkey;
ALTER TABLE resident_estate DROP CONSTRAINT IF EXISTS resident_estate_neighborhood_id_fkey;

-- Шаг 2: Добавляем внешние ключи на administrative

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_country_id_fkey
FOREIGN KEY (country_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_region_id_fkey
FOREIGN KEY (region_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_province_id_fkey
FOREIGN KEY (province_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_city_id_fkey
FOREIGN KEY (city_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_district_id_fkey
FOREIGN KEY (district_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;

ALTER TABLE resident_estate
ADD CONSTRAINT resident_estate_neighborhood_id_fkey
FOREIGN KEY (neighborhood_id)
REFERENCES administrative(id)
ON DELETE RESTRICT;
