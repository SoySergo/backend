-- Миграция: create_users_table
-- Создана: 2025-04-28 09:12:21
-- Описание: create_users_table

-- Ваш SQL-код для миграции вперед
-- Create users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email TEXT NOT NULL,
    password TEXT NOT NULL,
    google_id TEXT UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create unique index on users.email
CREATE UNIQUE INDEX unique_email_idx ON users (email);

-- Create refresh_tokens table
CREATE TABLE refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id SERIAL NOT NULL REFERENCES users(id),
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create estate_owner table
CREATE TABLE estate_owner (
    id SERIAL PRIMARY KEY,
    user_id SERIAL REFERENCES users(id),
    name TEXT NOT NULL,
    is_owner BOOLEAN NOT NULL DEFAULT FALSE,
    company_name TEXT,
    phone TEXT
);
