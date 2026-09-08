-- ==============================================================================
-- Migration 001: Initial PostgreSQL / Supabase Schema for Clapper Bot
-- ==============================================================================

-- 1. Extensões
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 2. Tabela de Configurações do Servidor (Multi-guild)
CREATE TABLE IF NOT EXISTS guild_configs (
    guild_id TEXT PRIMARY KEY,
    suggestion_channel_id TEXT NOT NULL,
    configured_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3. Tabela de Sugestões de Filmes
CREATE TABLE IF NOT EXISTS suggestions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guild_id TEXT NOT NULL,
    movie_name TEXT NOT NULL,
    user_id TEXT NOT NULL,
    username TEXT NOT NULL,
    suggested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    tmdb_id INTEGER NOT NULL,
    rating NUMERIC(3, 1) CHECK (rating >= 0 AND rating <= 10),
    genres TEXT NOT NULL DEFAULT '',
    release_year TEXT NOT NULL DEFAULT '',
    CONSTRAINT uq_suggestions_guild_tmdb UNIQUE (guild_id, tmdb_id),
    CONSTRAINT uq_suggestions_guild_id UNIQUE (guild_id, id)
);

-- 4. Tabela de Filmes Selecionados
CREATE TABLE IF NOT EXISTS selected_movies (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guild_id TEXT NOT NULL,
    suggestion_id BIGINT NOT NULL,
    selected_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_selected_movies_guild_suggestion UNIQUE (guild_id, suggestion_id),
    CONSTRAINT fk_selected_movies_suggestion
        FOREIGN KEY (guild_id, suggestion_id)
        REFERENCES suggestions (guild_id, id)
        ON DELETE CASCADE
);

-- 5. Tabela de Avaliações / Reviews
CREATE TABLE IF NOT EXISTS movie_reviews (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guild_id TEXT NOT NULL,
    suggestion_id BIGINT NOT NULL,
    user_id TEXT NOT NULL,
    username TEXT NOT NULL,
    rating NUMERIC(3, 1) NOT NULL CHECK (rating >= 0 AND rating <= 10),
    review_text TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_movie_reviews_guild_suggestion_user UNIQUE (guild_id, suggestion_id, user_id),
    CONSTRAINT fk_movie_reviews_suggestion
        FOREIGN KEY (guild_id, suggestion_id)
        REFERENCES suggestions (guild_id, id)
        ON DELETE CASCADE
);

-- 6. Índices de Alta Performance (Eliminação de duplicatas e busca trigram)
CREATE INDEX IF NOT EXISTS idx_suggestions_guild_suggested_at 
    ON suggestions (guild_id, suggested_at DESC);

CREATE INDEX IF NOT EXISTS idx_suggestions_guild_user 
    ON suggestions (guild_id, user_id);

CREATE INDEX IF NOT EXISTS idx_suggestions_movie_name_trgm 
    ON suggestions USING gin (movie_name gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_selected_movies_guild_selected_at 
    ON selected_movies (guild_id, selected_at DESC);

CREATE INDEX IF NOT EXISTS idx_movie_reviews_guild_suggestion 
    ON movie_reviews (guild_id, suggestion_id) 
    INCLUDE (rating);

-- 7. Row Level Security (RLS) - Padrão Supabase
ALTER TABLE guild_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE suggestions ENABLE ROW LEVEL SECURITY;
ALTER TABLE selected_movies ENABLE ROW LEVEL SECURITY;
ALTER TABLE movie_reviews ENABLE ROW LEVEL SECURITY;

-- 8. Políticas para a service_role do Supabase
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'service_role') THEN
        IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE tablename = 'guild_configs' AND policyname = 'service_role_guild_configs') THEN
            CREATE POLICY service_role_guild_configs ON guild_configs FOR ALL TO service_role USING (true) WITH CHECK (true);
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE tablename = 'suggestions' AND policyname = 'service_role_suggestions') THEN
            CREATE POLICY service_role_suggestions ON suggestions FOR ALL TO service_role USING (true) WITH CHECK (true);
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE tablename = 'selected_movies' AND policyname = 'service_role_selected_movies') THEN
            CREATE POLICY service_role_selected_movies ON selected_movies FOR ALL TO service_role USING (true) WITH CHECK (true);
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE tablename = 'movie_reviews' AND policyname = 'service_role_movie_reviews') THEN
            CREATE POLICY service_role_movie_reviews ON movie_reviews FOR ALL TO service_role USING (true) WITH CHECK (true);
        END IF;
    END IF;
END $$;
