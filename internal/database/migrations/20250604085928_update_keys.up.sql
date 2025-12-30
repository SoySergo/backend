
-- Удаляем старый внешний ключ для media_resident_estate → resident_estate
ALTER TABLE media_resident_estate
DROP CONSTRAINT IF EXISTS media_resident_estate_resident_estate_id_fkey;

-- Добавляем с ON DELETE CASCADE
ALTER TABLE media_resident_estate
ADD CONSTRAINT media_resident_estate_resident_estate_id_fkey
FOREIGN KEY (resident_estate_id)
REFERENCES resident_estate(id)
ON DELETE CASCADE;

-- Удаляем старый внешний ключ для attributes_resident_estate → resident_estate
ALTER TABLE attributes_resident_estate
DROP CONSTRAINT IF EXISTS attributes_resident_estate_resident_estate_id_fkey;

-- Добавляем с ON DELETE CASCADE
ALTER TABLE attributes_resident_estate
ADD CONSTRAINT attributes_resident_estate_resident_estate_id_fkey
FOREIGN KEY (resident_estate_id)
REFERENCES resident_estate(id)
ON DELETE CASCADE;


