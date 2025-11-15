-- Упрощенная таблица приложений
CREATE TABLE apps (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,
    developer_name VARCHAR(255) NOT NULL,
    age_rating INTEGER NOT NULL,
    apk_url TEXT NOT NULL,
    rating DECIMAL(3,2) DEFAULT 0.0,
    created_at BIGINT NOT NULL
);

-- Упрощенная таблица изображений
CREATE TABLE app_images (
    id VARCHAR(255) PRIMARY KEY,
    app_id VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    description TEXT,
    created_at BIGINT NOT NULL
);

-- Упрощенная таблица тегов
CREATE TABLE app_tags (
    id SERIAL PRIMARY KEY,
    app_id VARCHAR(255) NOT NULL,
    tag VARCHAR(50) NOT NULL,
    created_at BIGINT NOT NULL,
    UNIQUE(app_id, tag)
);

-- Упрощенная таблица пользователей
CREATE TABLE users (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL
);

-- Упрощенная таблица embedding'ов
CREATE TABLE user_embeddings (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL,
    value DECIMAL(5,4) NOT NULL DEFAULT 0.0,
    UNIQUE(user_id, category)
);

-- Упрощенная таблица избранного
CREATE TABLE user_favorites (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    app_id VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL,
    UNIQUE(user_id, app_id)
);

-- Упрощенная таблица секций
CREATE TABLE sections (
    id VARCHAR(255) PRIMARY KEY,
    header VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL,
    created_at BIGINT NOT NULL
);

-- Упрощенная таблица приложений в секциях
CREATE TABLE section_apps (
    id SERIAL PRIMARY KEY,
    section_id VARCHAR(255) NOT NULL,
    app_id VARCHAR(255) NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL,
    UNIQUE(section_id, app_id)
);

-- Только самые нужные индексы
CREATE INDEX idx_apps_category ON apps(category);
CREATE INDEX idx_app_tags_tag ON app_tags(tag);

ALTER TABLE apps ADD COLUMN icon_small TEXT;
ALTER TABLE apps ADD COLUMN icon_large TEXT;
ALTER TABLE apps ADD COLUMN embedding JSONB DEFAULT '{}'::jsonb;
