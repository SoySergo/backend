-- 1. Добавляем новые поля min_area и max_area
ALTER TABLE resident_estate_filters
ADD COLUMN min_area INTEGER,
ADD COLUMN max_area INTEGER;

-- 2. Удаляем старые поля min_rooms и max_rooms
ALTER TABLE resident_estate_filters
DROP COLUMN IF EXISTS min_rooms,
DROP COLUMN IF EXISTS max_rooms;

-- 3. Добавляем новое поле rooms как массив целых чисел
ALTER TABLE resident_estate_filters
ADD COLUMN rooms INTEGER[];


-- 4. Вставка фильтра с id = 0 (если не существует)
INSERT INTO resident_estate_filters (
    id, user_id, sort, sort_order, marker_type, lang, last_used, date_create
) VALUES (
    0, NULL, 'date_create', 'asc', 'all', 'es', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
ON CONFLICT (id) DO NOTHING;


