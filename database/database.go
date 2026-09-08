package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Database struct {
	db *sql.DB
}

type Suggestion struct {
	ID          int64
	GuildID     string
	MovieName   string
	UserID      string
	Username    string
	SuggestedAt time.Time
	TMDBID      int
	Rating      float64
	Genres      string
	ReleaseYear string
	IsSelected  bool
}

type MovieResult struct {
	ID          int64
	GuildID     string
	MovieName   string
	Username    string
	Rating      float64
	Genres      string
	ReleaseYear string
	TMDBID      int
}

type MovieReview struct {
	ID           int64
	SuggestionID int64
	GuildID      string
	UserID       string
	Username     string
	Rating       float64
	ReviewText   string
	ReviewedAt   time.Time
}

type SelectedMovieWithReviews struct {
	MovieResult
	Reviews      []MovieReview
	AverageScore float64
	ReviewCount  int
}

type GuildConfig struct {
	GuildID             string
	SuggestionChannelID string
	ConfiguredAt        time.Time
}

// New establishes a connection to PostgreSQL/Supabase and initializes the schema
func New(connStr string) (*Database, error) {
	if connStr == "" {
		return nil, errors.New("database connection string (DATABASE_URL) cannot be empty")
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	// Configure connection pool recommended for Supabase / PostgreSQL
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping postgres database: %w", err)
	}

	d := &Database{db: db}
	if err := d.initDatabase(); err != nil {
		d.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return d, nil
}

func (d *Database) initDatabase() error {
	queries := []string{
		// 1. Extensions
		`CREATE EXTENSION IF NOT EXISTS pg_trgm`,

		// 2. Guild Configurations
		`CREATE TABLE IF NOT EXISTS guild_configs (
			guild_id TEXT PRIMARY KEY,
			suggestion_channel_id TEXT NOT NULL,
			configured_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,

		// 3. Suggestions Table
		`CREATE TABLE IF NOT EXISTS suggestions (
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
		)`,

		// 4. Selected Movies Table
		`CREATE TABLE IF NOT EXISTS selected_movies (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			guild_id TEXT NOT NULL,
			suggestion_id BIGINT NOT NULL,
			selected_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			CONSTRAINT uq_selected_movies_guild_suggestion UNIQUE (guild_id, suggestion_id),
			CONSTRAINT fk_selected_movies_suggestion
				FOREIGN KEY (guild_id, suggestion_id)
				REFERENCES suggestions (guild_id, id)
				ON DELETE CASCADE
		)`,

		// 5. Movie Reviews Table
		`CREATE TABLE IF NOT EXISTS movie_reviews (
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
		)`,

		// 6. High-value Composite Indexes
		`CREATE INDEX IF NOT EXISTS idx_suggestions_guild_suggested_at 
			ON suggestions (guild_id, suggested_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_suggestions_guild_user 
			ON suggestions (guild_id, user_id)`,

		`CREATE INDEX IF NOT EXISTS idx_suggestions_movie_name_trgm 
			ON suggestions USING gin (movie_name gin_trgm_ops)`,

		`CREATE INDEX IF NOT EXISTS idx_selected_movies_guild_selected_at 
			ON selected_movies (guild_id, selected_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_movie_reviews_guild_suggestion 
			ON movie_reviews (guild_id, suggestion_id) 
			INCLUDE (rating)`,

		// 7. Enable Row Level Security (RLS)
		`ALTER TABLE guild_configs ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE suggestions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE selected_movies ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE movie_reviews ENABLE ROW LEVEL SECURITY`,

		// 8. Service Role Policies for Supabase (defensive check for role existence)
		`DO $$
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
		END $$;`,
	}

	for _, query := range queries {
		if _, err := d.db.Exec(query); err != nil {
			log.Printf("Erro ao executar DDL PostgreSQL: %s\nErro: %v", query, err)
			return err
		}
	}

	log.Println("PostgreSQL database initialized successfully with multi-guild schema and RLS")
	return nil
}

func (d *Database) MovieAlreadySuggested(guildID string, tmdbID int) (bool, error) {
	var exists bool
	err := d.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM suggestions WHERE guild_id = $1 AND tmdb_id = $2)",
		guildID, tmdbID,
	).Scan(&exists)
	return exists, err
}

func (d *Database) GetMovieSuggester(guildID string, tmdbID int) (string, error) {
	var username string
	err := d.db.QueryRow(
		"SELECT username FROM suggestions WHERE guild_id = $1 AND tmdb_id = $2 LIMIT 1",
		guildID, tmdbID,
	).Scan(&username)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return username, err
}

func (d *Database) SaveSuggestion(s *Suggestion) (int64, error) {
	var id int64
	err := d.db.QueryRow(`
		INSERT INTO suggestions (guild_id, movie_name, user_id, username, suggested_at, tmdb_id, rating, genres, release_year)
		VALUES ($1, $2, $3, $4, now(), $5, $6, $7, $8)
		RETURNING id`,
		s.GuildID, s.MovieName, s.UserID, s.Username, s.TMDBID, s.Rating, s.Genres, s.ReleaseYear,
	).Scan(&id)
	if err != nil {
		log.Printf("Erro ao salvar sugestão: %v", err)
		return 0, err
	}
	s.ID = id
	log.Printf("Sugestão salva com ID: %d para guild: %s", id, s.GuildID)
	return id, nil
}

func (d *Database) GetUserStats(guildID, userID string) (count int, avgRating float64, err error) {
	err = d.db.QueryRow(`
		SELECT COUNT(*), COALESCE(AVG(rating), 0)
		FROM suggestions
		WHERE guild_id = $1 AND user_id = $2`, guildID, userID).Scan(&count, &avgRating)
	return
}

func (d *Database) GetUserSuggestions(guildID, userID string) ([]Suggestion, error) {
	rows, err := d.db.Query(`
		SELECT s.id, s.guild_id, s.movie_name, s.user_id, s.username, s.suggested_at, 
		       s.tmdb_id, COALESCE(s.rating, 0), s.genres, s.release_year,
		       CASE WHEN sm.id IS NOT NULL THEN TRUE ELSE FALSE END as is_selected
		FROM suggestions s
		LEFT JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1 AND s.user_id = $2
		ORDER BY s.suggested_at DESC`, guildID, userID)
	if err != nil {
		log.Printf("Erro na query GetUserSuggestions: %v", err)
		return nil, err
	}
	defer rows.Close()

	var suggestions []Suggestion
	for rows.Next() {
		var s Suggestion
		err := rows.Scan(&s.ID, &s.GuildID, &s.MovieName, &s.UserID, &s.Username, &s.SuggestedAt,
			&s.TMDBID, &s.Rating, &s.Genres, &s.ReleaseYear, &s.IsSelected)
		if err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			return nil, err
		}
		suggestions = append(suggestions, s)
	}

	return suggestions, rows.Err()
}

func (d *Database) GetAllSuggestions(guildID string) ([]Suggestion, error) {
	rows, err := d.db.Query(`
		SELECT s.id, s.guild_id, s.movie_name, s.user_id, s.username, s.suggested_at, 
		       s.tmdb_id, COALESCE(s.rating, 0), s.genres, s.release_year,
		       CASE WHEN sm.id IS NOT NULL THEN TRUE ELSE FALSE END as is_selected
		FROM suggestions s
		LEFT JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1
		ORDER BY s.suggested_at DESC`, guildID)
	if err != nil {
		log.Printf("Erro na query GetAllSuggestions: %v", err)
		return nil, err
	}
	defer rows.Close()

	var suggestions []Suggestion
	for rows.Next() {
		var s Suggestion
		err := rows.Scan(&s.ID, &s.GuildID, &s.MovieName, &s.UserID, &s.Username, &s.SuggestedAt,
			&s.TMDBID, &s.Rating, &s.Genres, &s.ReleaseYear, &s.IsSelected)
		if err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			return nil, err
		}
		suggestions = append(suggestions, s)
	}

	return suggestions, rows.Err()
}

func (d *Database) GetSuggestionsPaginated(guildID string, limit, offset int) ([]Suggestion, error) {
	rows, err := d.db.Query(`
		SELECT s.id, s.guild_id, s.movie_name, s.user_id, s.username, s.suggested_at, 
		       s.tmdb_id, COALESCE(s.rating, 0), s.genres, s.release_year,
		       CASE WHEN sm.id IS NOT NULL THEN TRUE ELSE FALSE END as is_selected
		FROM suggestions s
		LEFT JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1
		ORDER BY s.suggested_at DESC
		LIMIT $2 OFFSET $3`, guildID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []Suggestion
	for rows.Next() {
		var s Suggestion
		err := rows.Scan(&s.ID, &s.GuildID, &s.MovieName, &s.UserID, &s.Username, &s.SuggestedAt,
			&s.TMDBID, &s.Rating, &s.Genres, &s.ReleaseYear, &s.IsSelected)
		if err != nil {
			return nil, err
		}
		suggestions = append(suggestions, s)
	}
	return suggestions, rows.Err()
}

func (d *Database) GetRandomMovie(guildID string) (*MovieResult, error) {
	var m MovieResult
	err := d.db.QueryRow(`
		SELECT s.id, s.guild_id, s.movie_name, s.username, COALESCE(s.rating, 0), s.genres, s.release_year, s.tmdb_id
		FROM suggestions s
		LEFT JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1 AND sm.id IS NULL
		ORDER BY RANDOM()
		LIMIT 1`, guildID).Scan(&m.ID, &m.GuildID, &m.MovieName, &m.Username, &m.Rating, &m.Genres, &m.ReleaseYear, &m.TMDBID)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// GetRandomMovieExcluding fetches a random unselected movie excluding a specific movie ID
func (d *Database) GetRandomMovieExcluding(guildID string, excludeID int64) (*MovieResult, error) {
	var m MovieResult
	err := d.db.QueryRow(`
		SELECT s.id, s.guild_id, s.movie_name, s.username, COALESCE(s.rating, 0), s.genres, s.release_year, s.tmdb_id
		FROM suggestions s
		LEFT JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1 AND sm.id IS NULL AND s.id != $2
		ORDER BY RANDOM()
		LIMIT 1`, guildID, excludeID).Scan(&m.ID, &m.GuildID, &m.MovieName, &m.Username, &m.Rating, &m.Genres, &m.ReleaseYear, &m.TMDBID)

	if err == sql.ErrNoRows {
		// Fallback to any random movie if only 1 remains
		return d.GetRandomMovie(guildID)
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (d *Database) GetMovieByID(suggestionID int64) (*MovieResult, error) {
	var m MovieResult
	err := d.db.QueryRow(`
		SELECT id, guild_id, movie_name, username, COALESCE(rating, 0), genres, release_year, tmdb_id
		FROM suggestions
		WHERE id = $1`, suggestionID).Scan(&m.ID, &m.GuildID, &m.MovieName, &m.Username, &m.Rating, &m.Genres, &m.ReleaseYear, &m.TMDBID)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (d *Database) MarkMovieSelected(guildID string, suggestionID int64) error {
	_, err := d.db.Exec(`
		INSERT INTO selected_movies (guild_id, suggestion_id, selected_at)
		VALUES ($1, $2, now())
		ON CONFLICT (guild_id, suggestion_id) DO NOTHING`, guildID, suggestionID)
	return err
}

func (d *Database) GetAllSuggestionsCount(guildID string) (int, error) {
	var count int
	err := d.db.QueryRow("SELECT COUNT(*) FROM suggestions WHERE guild_id = $1", guildID).Scan(&count)
	return count, err
}

func (d *Database) GetSelectedMoviesCount(guildID string) (int, error) {
	var count int
	err := d.db.QueryRow("SELECT COUNT(*) FROM selected_movies WHERE guild_id = $1", guildID).Scan(&count)
	return count, err
}

func (d *Database) SearchUserSuggestions(guildID, movieName, userID string) (*Suggestion, error) {
	var s Suggestion
	err := d.db.QueryRow(`
		SELECT id, guild_id, movie_name, tmdb_id, user_id, username
		FROM suggestions
		WHERE guild_id = $1 AND movie_name ILIKE $2 AND user_id = $3
		LIMIT 1`, guildID, "%"+movieName+"%", userID).Scan(&s.ID, &s.GuildID, &s.MovieName, &s.TMDBID, &s.UserID, &s.Username)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (d *Database) SearchAnySuggestion(guildID, movieName string) (*Suggestion, error) {
	var s Suggestion
	err := d.db.QueryRow(`
		SELECT id, guild_id, movie_name, tmdb_id, user_id, username
		FROM suggestions
		WHERE guild_id = $1 AND movie_name ILIKE $2
		LIMIT 1`, guildID, "%"+movieName+"%").Scan(&s.ID, &s.GuildID, &s.MovieName, &s.TMDBID, &s.UserID, &s.Username)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// RemoveSuggestion securely deletes a suggestion and cascades to reviews and selections
func (d *Database) RemoveSuggestion(guildID string, suggestionID int64) error {
	result, err := d.db.Exec(`DELETE FROM suggestions WHERE guild_id = $1 AND id = $2`, guildID, suggestionID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (d *Database) IsMovieSelected(guildID string, suggestionID int64) (bool, error) {
	var exists bool
	err := d.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM selected_movies WHERE guild_id = $1 AND suggestion_id = $2)",
		guildID, suggestionID,
	).Scan(&exists)
	return exists, err
}

func (d *Database) SaveMovieReview(review *MovieReview) error {
	_, err := d.db.Exec(`
		INSERT INTO movie_reviews (suggestion_id, guild_id, user_id, username, rating, review_text, reviewed_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT(guild_id, suggestion_id, user_id) 
		DO UPDATE SET rating = EXCLUDED.rating, 
		              review_text = EXCLUDED.review_text, 
		              reviewed_at = EXCLUDED.reviewed_at`,
		review.SuggestionID, review.GuildID, review.UserID, review.Username, review.Rating, review.ReviewText)
	return err
}

func (d *Database) GetMovieReviews(guildID string, suggestionID int64) ([]MovieReview, error) {
	rows, err := d.db.Query(`
		SELECT id, suggestion_id, guild_id, user_id, username, rating, COALESCE(review_text, ''), reviewed_at
		FROM movie_reviews
		WHERE guild_id = $1 AND suggestion_id = $2
		ORDER BY reviewed_at DESC`, guildID, suggestionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []MovieReview
	for rows.Next() {
		var r MovieReview
		err := rows.Scan(&r.ID, &r.SuggestionID, &r.GuildID, &r.UserID, &r.Username, &r.Rating, &r.ReviewText, &r.ReviewedAt)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, r)
	}

	return reviews, rows.Err()
}

func (d *Database) GetUserReview(guildID string, suggestionID int64, userID string) (*MovieReview, error) {
	var r MovieReview
	err := d.db.QueryRow(`
		SELECT id, suggestion_id, guild_id, user_id, username, rating, COALESCE(review_text, ''), reviewed_at
		FROM movie_reviews
		WHERE guild_id = $1 AND suggestion_id = $2 AND user_id = $3`, guildID, suggestionID, userID).Scan(
		&r.ID, &r.SuggestionID, &r.GuildID, &r.UserID, &r.Username, &r.Rating, &r.ReviewText, &r.ReviewedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (d *Database) GetAverageMovieRating(guildID string, suggestionID int64) (float64, int, error) {
	var avg sql.NullFloat64
	var count int
	err := d.db.QueryRow(`
		SELECT AVG(rating), COUNT(*)
		FROM movie_reviews
		WHERE guild_id = $1 AND suggestion_id = $2`, guildID, suggestionID).Scan(&avg, &count)

	if err != nil {
		return 0, 0, err
	}
	if !avg.Valid {
		return 0, 0, nil
	}
	return avg.Float64, count, nil
}

// GetAllSelectedMovies fetches all selected movies with aggregated community score and review count in 1 single query (eliminates N+1 bottleneck)
func (d *Database) GetAllSelectedMovies(guildID string) ([]SelectedMovieWithReviews, error) {
	rows, err := d.db.Query(`
		SELECT 
			s.id, s.guild_id, s.movie_name, s.username, COALESCE(s.rating, 0), s.genres, s.release_year, s.tmdb_id,
			COALESCE(AVG(mr.rating), 0) AS average_score,
			COUNT(mr.id) AS review_count
		FROM suggestions s
		INNER JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		LEFT JOIN movie_reviews mr ON s.id = mr.suggestion_id AND s.guild_id = mr.guild_id
		WHERE s.guild_id = $1
		GROUP BY s.id, sm.selected_at
		ORDER BY sm.selected_at DESC`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []SelectedMovieWithReviews
	for rows.Next() {
		var m SelectedMovieWithReviews
		err := rows.Scan(&m.ID, &m.GuildID, &m.MovieName, &m.Username, &m.Rating, &m.Genres, &m.ReleaseYear, &m.TMDBID,
			&m.AverageScore, &m.ReviewCount)
		if err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}

	return movies, rows.Err()
}

func (d *Database) SearchSelectedMovie(guildID, movieName string) (*MovieResult, error) {
	var m MovieResult
	err := d.db.QueryRow(`
		SELECT s.id, s.guild_id, s.movie_name, s.username, COALESCE(s.rating, 0), s.genres, s.release_year, s.tmdb_id
		FROM suggestions s
		INNER JOIN selected_movies sm ON s.id = sm.suggestion_id AND s.guild_id = sm.guild_id
		WHERE s.guild_id = $1 AND s.movie_name ILIKE $2
		LIMIT 1`, guildID, "%"+movieName+"%").Scan(&m.ID, &m.GuildID, &m.MovieName, &m.Username, &m.Rating, &m.Genres, &m.ReleaseYear, &m.TMDBID)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (d *Database) SaveGuildConfig(guildID, channelID string) error {
	_, err := d.db.Exec(`
		INSERT INTO guild_configs (guild_id, suggestion_channel_id, configured_at)
		VALUES ($1, $2, now())
		ON CONFLICT(guild_id) 
		DO UPDATE SET suggestion_channel_id = EXCLUDED.suggestion_channel_id, 
		              configured_at = EXCLUDED.configured_at`,
		guildID, channelID)
	return err
}

func (d *Database) GetGuildConfig(guildID string) (*GuildConfig, error) {
	var config GuildConfig
	err := d.db.QueryRow(`
		SELECT guild_id, suggestion_channel_id, configured_at
		FROM guild_configs
		WHERE guild_id = $1`, guildID).Scan(
		&config.GuildID, &config.SuggestionChannelID, &config.ConfiguredAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (d *Database) DeleteGuildConfig(guildID string) error {
	_, err := d.db.Exec("DELETE FROM guild_configs WHERE guild_id = $1", guildID)
	return err
}

func (d *Database) Close() error {
	return d.db.Close()
}