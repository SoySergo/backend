-- Миграция: create_autosearch
-- Создана: 2025-04-28 12:14:50
-- Описание: create_autosearch

-- Ваш SQL-код для миграции вперед

-- Перечисление для channel_type_auto_search_enum
CREATE TYPE channel_type_auto_search_enum AS ENUM (
    'telegram',
    'ws'
);

-- Перечисление для channel_send_type_auto_search_enum
CREATE TYPE channel_send_type_auto_search_enum AS ENUM (
    'interval',
    'regularly',
    'immediately'
);

-- Таблица auto_search_estate_settings
CREATE TABLE auto_search_estate_settings (
    id SERIAL PRIMARY KEY,
    channel_type channel_type_auto_search_enum NOT NULL,
    send_type channel_send_type_auto_search_enum DEFAULT 'immediately' NOT NULL,
    time TIME WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    date_create TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Таблица auto_search_resident_estate_list
CREATE TABLE auto_search_resident_estate_list (
    id SERIAL PRIMARY KEY,
    settings_id INT REFERENCES auto_search_estate_settings(id) ON DELETE CASCADE NOT NULL,
    filter_id INT REFERENCES resident_estate_filters(id) ON DELETE CASCADE NOT NULL,
    estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE NOT NULL,
    date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);
