-- Удаление таблиц в правильном порядке (сначала дочерние, затем родительские)
DROP TABLE IF EXISTS section_apps;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS user_favorites;
DROP TABLE IF EXISTS user_embeddings;
DROP TABLE IF EXISTS app_embeddings;
DROP TABLE IF EXISTS app_tags;
DROP TABLE IF EXISTS app_images;
DROP TABLE IF EXISTS apps;
DROP TABLE IF EXISTS users;

-- Удаление индексов
DROP INDEX IF EXISTS idx_apps_category;
DROP INDEX IF EXISTS idx_apps_rating;
DROP INDEX IF EXISTS idx_app_tags_tag;
DROP INDEX IF EXISTS idx_app_embeddings_category;
DROP INDEX IF EXISTS idx_user_embeddings_user_id;
DROP INDEX IF EXISTS idx_user_favorites_user_id;
DROP INDEX IF EXISTS idx_section_apps_section_id;
DROP INDEX IF EXISTS idx_section_apps_position;