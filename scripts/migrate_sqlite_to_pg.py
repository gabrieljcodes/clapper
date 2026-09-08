#!/usr/bin/env python3
"""
Migrate Clapper database from SQLite (clapper.db) to PostgreSQL / Supabase.
Generates an idempotent SQL dump file that can be executed directly in
Supabase SQL Editor or via psql.

Usage:
    python3 scripts/migrate_sqlite_to_pg.py [sqlite_file] [output_sql_file]
Default:
    python3 scripts/migrate_sqlite_to_pg.py clapper.db clapper_import.sql
"""

import sys
import sqlite3
import os

def escape_sql_str(val):
    if val is None:
        return "NULL"
    return "'" + str(val).replace("'", "''") + "'"

def main():
    sqlite_path = sys.argv[1] if len(sys.argv) > 1 else "clapper.db"
    output_path = sys.argv[2] if len(sys.argv) > 2 else "clapper_import.sql"

    if not os.path.exists(sqlite_path):
        print(f"Erro: Arquivo SQLite '{sqlite_path}' não foi encontrado.")
        sys.exit(1)

    conn = sqlite3.connect(sqlite_path)
    conn.row_factory = sqlite3.Row
    cursor = conn.cursor()

    lines = []
    lines.append("-- ==========================================================")
    lines.append(f"-- Clapper SQLite to PostgreSQL Data Dump")
    lines.append(f"-- Generated from: {sqlite_path}")
    lines.append("-- ==========================================================\n")
    lines.append("BEGIN;\n")

    # 1. Guild Configs
    cursor.execute("SELECT name FROM sqlite_master WHERE type='table' AND name='guild_configs'")
    if cursor.fetchone():
        cursor.execute("SELECT guild_id, suggestion_channel_id, configured_at FROM guild_configs")
        rows = cursor.fetchall()
        if rows:
            lines.append(f"-- 1. Migrando {len(rows)} configurações de servidor")
            for r in rows:
                g_id = escape_sql_str(r["guild_id"])
                c_id = escape_sql_str(r["suggestion_channel_id"])
                c_at = escape_sql_str(r["configured_at"])
                lines.append(f"INSERT INTO guild_configs (guild_id, suggestion_channel_id, configured_at) "
                             f"VALUES ({g_id}, {c_id}, {c_at}) "
                             f"ON CONFLICT (guild_id) DO NOTHING;")
            lines.append("")

    # 2. Suggestions
    cursor.execute("SELECT name FROM sqlite_master WHERE type='table' AND name='suggestions'")
    if cursor.fetchone():
        cursor.execute("SELECT id, guild_id, movie_name, user_id, username, suggested_at, tmdb_id, rating, genres, release_year FROM suggestions")
        rows = cursor.fetchall()
        if rows:
            lines.append(f"-- 2. Migrando {len(rows)} sugestões de filmes")
            for r in rows:
                s_id = r["id"]
                g_id = escape_sql_str(r["guild_id"])
                m_name = escape_sql_str(r["movie_name"])
                u_id = escape_sql_str(r["user_id"])
                u_name = escape_sql_str(r["username"])
                s_at = escape_sql_str(r["suggested_at"])
                tmdb_id = r["tmdb_id"]
                rating = r["rating"] if r["rating"] is not None else 0.0
                genres = escape_sql_str(r["genres"] or "")
                year = escape_sql_str(r["release_year"] or "")
                
                lines.append(
                    f"INSERT INTO suggestions (id, guild_id, movie_name, user_id, username, suggested_at, tmdb_id, rating, genres, release_year) "
                    f"OVERRIDING SYSTEM VALUE VALUES ({s_id}, {g_id}, {m_name}, {u_id}, {u_name}, {s_at}, {tmdb_id}, {rating}, {genres}, {year}) "
                    f"ON CONFLICT (guild_id, tmdb_id) DO NOTHING;"
                )
            lines.append("SELECT setval(pg_get_serial_sequence('suggestions', 'id'), COALESCE((SELECT MAX(id) FROM suggestions), 1));\n")

    # 3. Selected Movies
    cursor.execute("SELECT name FROM sqlite_master WHERE type='table' AND name='selected_movies'")
    if cursor.fetchone():
        cursor.execute("SELECT id, guild_id, suggestion_id, selected_at FROM selected_movies")
        rows = cursor.fetchall()
        if rows:
            lines.append(f"-- 3. Migrando {len(rows)} filmes selecionados")
            for r in rows:
                sm_id = r["id"]
                g_id = escape_sql_str(r["guild_id"])
                sug_id = r["suggestion_id"]
                sel_at = escape_sql_str(r["selected_at"])
                lines.append(
                    f"INSERT INTO selected_movies (id, guild_id, suggestion_id, selected_at) "
                    f"OVERRIDING SYSTEM VALUE VALUES ({sm_id}, {g_id}, {sug_id}, {sel_at}) "
                    f"ON CONFLICT (guild_id, suggestion_id) DO NOTHING;"
                )
            lines.append("SELECT setval(pg_get_serial_sequence('selected_movies', 'id'), COALESCE((SELECT MAX(id) FROM selected_movies), 1));\n")

    # 4. Movie Reviews
    cursor.execute("SELECT name FROM sqlite_master WHERE type='table' AND name='movie_reviews'")
    if cursor.fetchone():
        cursor.execute("SELECT id, suggestion_id, guild_id, user_id, username, rating, review_text, reviewed_at FROM movie_reviews")
        rows = cursor.fetchall()
        if rows:
            lines.append(f"-- 4. Migrando {len(rows)} reviews de filmes")
            for r in rows:
                mr_id = r["id"]
                sug_id = r["suggestion_id"]
                g_id = escape_sql_str(r["guild_id"])
                u_id = escape_sql_str(r["user_id"])
                u_name = escape_sql_str(r["username"])
                rating = r["rating"]
                r_text = escape_sql_str(r["review_text"] or "")
                r_at = escape_sql_str(r["reviewed_at"])
                lines.append(
                    f"INSERT INTO movie_reviews (id, suggestion_id, guild_id, user_id, username, rating, review_text, reviewed_at) "
                    f"OVERRIDING SYSTEM VALUE VALUES ({mr_id}, {sug_id}, {g_id}, {u_id}, {u_name}, {rating}, {r_text}, {r_at}) "
                    f"ON CONFLICT (guild_id, suggestion_id, user_id) DO NOTHING;"
                )
            lines.append("SELECT setval(pg_get_serial_sequence('movie_reviews', 'id'), COALESCE((SELECT MAX(id) FROM movie_reviews), 1));\n")

    lines.append("COMMIT;\n")

    with open(output_path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))

    print(f"Sucesso! Script SQL gerado em: {output_path}")
    print("Para aplicar no Supabase, execute no SQL Editor ou use:")
    print(f"  psql $DATABASE_URL < {output_path}")

if __name__ == "__main__":
    main()
