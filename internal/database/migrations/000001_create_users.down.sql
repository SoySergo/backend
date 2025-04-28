-- Миграция: create_users_table (откат)
-- Создана: 2025-04-28 09:12:21
-- Описание: create_users_table

-- Ваш SQL-код для отката миграции
DROP TABLE IF EXISTS users;
