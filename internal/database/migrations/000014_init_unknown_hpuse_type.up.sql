-- Миграция: init_unknown_hpuse_type
-- Создана: 2025-05-24 12:55:02
-- Описание: init_unknown_hpuse_type

-- Ваш SQL-код для миграции вперед

INSERT INTO house_type (id, name, description) VALUES
(0, 'Unknown', 'Unknown') ON CONFLICT (id) DO NOTHING;