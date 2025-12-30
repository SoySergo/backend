-- =============================================
-- Notifications Module Database Migrations
-- =============================================

-- Создание ENUM типов
CREATE TYPE notification_type_enum AS ENUM (
    'property_added',
    'property_updated', 
    'price_changed',
    'status_changed'
);

CREATE TYPE delivery_timing_enum AS ENUM (
    'immediate',
    'scheduled',
    'batched'
);

CREATE TYPE delivery_method_enum AS ENUM (
    'websocket',
    'telegram',
    'both'
);

CREATE TYPE notification_status_enum AS ENUM (
    'pending',
    'processing',
    'sent',
    'failed',
    'cancelled'
);

CREATE TYPE batch_status_enum AS ENUM (
    'pending',
    'processing',
    'sent',
    'failed'
);

-- =============================================
-- Таблица шаблонов уведомлений
-- =============================================
CREATE TABLE notification_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type notification_type_enum NOT NULL UNIQUE,
    language TEXT NOT NULL,
    title_template TEXT NOT NULL,
    body_template TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Индексы для notification_templates
CREATE INDEX idx_notification_templates_type ON notification_templates(type);
CREATE INDEX idx_notification_templates_language ON notification_templates(language);

-- =============================================
-- Таблица настроек уведомлений пользователей
-- =============================================
CREATE TABLE user_notification_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    notification_type notification_type_enum NOT NULL,
    ws_enabled BOOLEAN DEFAULT true,
    telegram_enabled BOOLEAN DEFAULT false,
    delivery_timing delivery_timing_enum DEFAULT 'immediate',
    batch_interval INTERVAL NULL, -- для batched типа
    scheduled_times TEXT[] DEFAULT '{}', -- массив времени в формате "HH:MM"
    timezone TEXT DEFAULT 'UTC',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Уникальная пара пользователь + тип уведомления
    UNIQUE(user_id, notification_type)
);

-- Индексы для user_notification_settings
CREATE INDEX idx_user_notification_settings_user_id ON user_notification_settings(user_id);
CREATE INDEX idx_user_notification_settings_type ON user_notification_settings(notification_type);
CREATE INDEX idx_user_notification_settings_timing ON user_notification_settings(delivery_timing);

-- =============================================
-- Таблица батчей уведомлений
-- =============================================
CREATE TABLE notification_batches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    notification_type notification_type_enum NOT NULL,
    scheduled_for TIMESTAMP WITH TIME ZONE NOT NULL,
    status batch_status_enum DEFAULT 'pending',
    notifications_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    processed_at TIMESTAMP WITH TIME ZONE NULL
);

-- Индексы для notification_batches
CREATE INDEX idx_notification_batches_user_id ON notification_batches(user_id);
CREATE INDEX idx_notification_batches_scheduled_for ON notification_batches(scheduled_for);
CREATE INDEX idx_notification_batches_status ON notification_batches(status);
CREATE INDEX idx_notification_batches_status_scheduled ON notification_batches(status, scheduled_for) 
    WHERE status IN ('pending', 'processing');

-- =============================================
-- Таблица уведомлений
-- =============================================
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    type notification_type_enum NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    status notification_status_enum DEFAULT 'pending',
    delivery_method delivery_method_enum NOT NULL,
    payload JSONB DEFAULT '{}',
    batch_id UUID NULL REFERENCES notification_batches(id) ON DELETE SET NULL,
    scheduled_for TIMESTAMP WITH TIME ZONE NULL,
    metadata JSONB DEFAULT '{}',
    sent_at TIMESTAMP WITH TIME ZONE NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Индексы для notifications
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_batch_id ON notifications(batch_id);
CREATE INDEX idx_notifications_scheduled_for ON notifications(scheduled_for) 
    WHERE scheduled_for IS NOT NULL;
CREATE INDEX idx_notifications_created_at ON notifications(created_at);
-- Составной индекс для получения истории пользователя
CREATE INDEX idx_notifications_user_created ON notifications(user_id, created_at DESC);
-- Индекс для поиска отложенных уведомлений
CREATE INDEX idx_notifications_scheduled_pending ON notifications(scheduled_for, status) 
    WHERE status = 'pending' AND scheduled_for IS NOT NULL;
-- Индекс для payload поиска по object_id
CREATE INDEX idx_notifications_payload_object_id ON notifications 
    USING GIN ((payload->'object_id'));

-- =============================================
-- Таблица подключений к Telegram
-- =============================================
CREATE TABLE user_telegram_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id INT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    telegram_chat_id BIGINT NOT NULL UNIQUE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Индексы для user_telegram_connections
CREATE INDEX idx_user_telegram_connections_user_id ON user_telegram_connections(user_id);
CREATE INDEX idx_user_telegram_connections_chat_id ON user_telegram_connections(telegram_chat_id);
CREATE INDEX idx_user_telegram_connections_active ON user_telegram_connections(is_active) 
    WHERE is_active = true;

-- =============================================
-- Триггеры для автоматического обновления updated_at
-- =============================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Триггеры для обновления updated_at
CREATE TRIGGER update_notification_templates_updated_at 
    BEFORE UPDATE ON notification_templates 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_notification_settings_updated_at 
    BEFORE UPDATE ON user_notification_settings 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_telegram_connections_updated_at 
    BEFORE UPDATE ON user_telegram_connections 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =============================================
-- Триггер для обновления счетчика уведомлений в батче
-- =============================================
CREATE OR REPLACE FUNCTION update_batch_notifications_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.batch_id IS NOT NULL THEN
        UPDATE notification_batches 
        SET notifications_count = notifications_count + 1
        WHERE id = NEW.batch_id;
    ELSIF TG_OP = 'DELETE' AND OLD.batch_id IS NOT NULL THEN
        UPDATE notification_batches 
        SET notifications_count = notifications_count - 1
        WHERE id = OLD.batch_id;
    ELSIF TG_OP = 'UPDATE' THEN
        -- Если batch_id изменился
        IF OLD.batch_id IS DISTINCT FROM NEW.batch_id THEN
            -- Уменьшаем счетчик в старом батче
            IF OLD.batch_id IS NOT NULL THEN
                UPDATE notification_batches 
                SET notifications_count = notifications_count - 1
                WHERE id = OLD.batch_id;
            END IF;
            -- Увеличиваем счетчик в новом батче
            IF NEW.batch_id IS NOT NULL THEN
                UPDATE notification_batches 
                SET notifications_count = notifications_count + 1
                WHERE id = NEW.batch_id;
            END IF;
        END IF;
    END IF;
    
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    ELSE
        RETURN NEW;
    END IF;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_batch_notifications_count_trigger
    AFTER INSERT OR UPDATE OR DELETE ON notifications
    FOR EACH ROW EXECUTE FUNCTION update_batch_notifications_count();

-- =============================================
-- Вставка базовых шаблонов уведомлений
-- =============================================
INSERT INTO notification_templates (type, language, title_template, body_template) VALUES
('property_added', 'ru', 'Новая недвижимость', 'Добавлен новый объект недвижимости: {{.title}} по цене {{.price}}'),
('property_updated', 'ru', 'Обновление недвижимости', 'Обновлен объект недвижимости: {{.title}}'),
('price_changed', 'ru', 'Изменение цены', 'Цена объекта {{.title}} изменилась с {{.old_price}} на {{.new_price}}'),
('status_changed', 'ru', 'Изменение статуса', 'Статус объекта {{.title}} изменился на {{.new_status}}');

-- =============================================
-- Полезные функции для работы с уведомлениями
-- =============================================

-- Функция для получения активных пользователей с настройками
-- CREATE OR REPLACE FUNCTION get_users_with_notification_settings(
--     p_notification_type notification_type_enum,
--     p_delivery_timing delivery_timing_enum DEFAULT NULL
-- )
-- RETURNS TABLE (
--     user_id int,
--     ws_enabled BOOLEAN,
--     telegram_enabled BOOLEAN,
--     delivery_timing delivery_timing_enum,
--     batch_interval INTERVAL,
--     scheduled_times TEXT[],
--     timezone TEXT
-- ) AS $$
-- BEGIN
--     RETURN QUERY
--     SELECT 
--         uns.user_id,
--         uns.ws_enabled,
--         uns.telegram_enabled,
--         uns.delivery_timing,
--         uns.batch_interval,
--         uns.scheduled_times,
--         uns.timezone
--     FROM user_notification_settings uns
--     WHERE uns.notification_type = p_notification_type
--       AND (p_delivery_timing IS NULL OR uns.delivery_timing = p_delivery_timing)
--       AND (uns.ws_enabled = true OR uns.telegram_enabled = true);
-- END;
-- $$ LANGUAGE plpgsql;

-- Функция для очистки старых уведомлений
-- CREATE OR REPLACE FUNCTION cleanup_old_notifications(
--     p_days_to_keep INTEGER DEFAULT 30
-- )
-- RETURNS INTEGER AS $$
-- DECLARE
--     deleted_count INTEGER;
-- BEGIN
--     DELETE FROM notifications 
--     WHERE created_at < NOW() - INTERVAL '1 day' * p_days_to_keep
--       AND status IN ('sent', 'failed', 'cancelled');
    
--     GET DIAGNOSTICS deleted_count = ROW_COUNT;
--     RETURN deleted_count;
-- END;
-- $$ LANGUAGE plpgsql;

-- Функция для получения статистики уведомлений
-- CREATE OR REPLACE FUNCTION get_notification_stats(
--     p_from_date TIMESTAMP WITH TIME ZONE DEFAULT NOW() - INTERVAL '7 days',
--     p_to_date TIMESTAMP WITH TIME ZONE DEFAULT NOW()
-- )
-- RETURNS TABLE (
--     notification_type notification_type_enum,
--     delivery_method delivery_method_enum,
--     status notification_status_enum,
--     count BIGINT
-- ) AS $$
-- BEGIN
--     RETURN QUERY
--     SELECT 
--         n.type,
--         n.delivery_method,
--         n.status,
--         COUNT(*)::BIGINT
--     FROM notifications n
--     WHERE n.created_at >= p_from_date 
--       AND n.created_at <= p_to_date
--     GROUP BY n.type, n.delivery_method, n.status
--     ORDER BY n.type, n.delivery_method, n.status;
-- END;
-- $$ LANGUAGE plpgsql;

-- =============================================
-- Комментарии к таблицам
-- =============================================
COMMENT ON TABLE notification_templates IS 'Шаблоны уведомлений с поддержкой плейсхолдеров';
COMMENT ON TABLE user_notification_settings IS 'Настройки уведомлений пользователей с гибким тайминговым механизмом';
COMMENT ON TABLE notification_batches IS 'Батчи для группировки уведомлений по времени отправки';
COMMENT ON TABLE notifications IS 'История всех уведомлений с полезной нагрузкой и метаданными';
COMMENT ON TABLE user_telegram_connections IS 'Связи пользователей с Telegram ботом';

COMMENT ON COLUMN user_notification_settings.batch_interval IS 'Интервал для батчевой отправки (например, 1 hour, 4 hours)';
COMMENT ON COLUMN user_notification_settings.scheduled_times IS 'Массив времени для отправки в формате ["10:00", "18:00"]';
COMMENT ON COLUMN notifications.payload IS 'JSONB с object_id, object_ids, object_type и дополнительными данными';
COMMENT ON COLUMN notifications.metadata IS 'Дополнительные метаданные для отладки и аналитики';


-- Нужно апдейт сделать
-- CREATE TABLE auto_search_resident_estate_list (
--     id SERIAL PRIMARY KEY,
--     settings_id UUID NULL REFERENCES user_notification_settings(id) ON DELETE SET NULL,
--     filter_id INT REFERENCES resident_estate_filters(id) ON DELETE CASCADE NOT NULL,
--     estate_id INT REFERENCES resident_estate(id) ON DELETE CASCADE NOT NULL,
--     date_create TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
-- );