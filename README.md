<p align="center">
  <img src="assets/logo.svg" alt="Logo do projeto" width="220">
</p>

# Clapper 🎬

A Discord bot for managing movie suggestions with your friends. Suggest movies, pick random selections, rate them, and track statistics across your server.

## Features

- 🎥 **Movie Suggestions**: Suggest movies using names or TMDB links
- 🎲 **Random Picker**: Randomly select from suggested movies
- ⭐ **Reviews & Ratings**: Rate and review watched movies
- 📊 **Statistics**: Track personal and server-wide movie stats
- 🔍 **Search**: Browse all suggestions with pagination
- 🎭 **TMDB Integration**: Automatic movie data and posters from The Movie Database
- 🏢 **Multi-Guild Support**: Works across multiple Discord servers

## Prerequisites

- Go 1.25.1 or higher
- A Discord Bot Token
- A TMDB API Key

## Installation

1. **Clone the repository**
```bash
git clone https://github.com/gabrieljcodes/clapper
cd clapper
```

2. **Install dependencies**
```bash
go mod download
```

3. **Configure environment variables**

Copy the example environment file:
```bash
cp .env.example .env
```

Edit `.env` and add your credentials:
```env
DISCORD_TOKEN=your_discord_bot_token_here
TMDB_API_KEY=your_tmdb_api_key_here
```

4. **Run the bot**
```bash
go run main.go
```

## Getting API Keys

### Discord Bot Token
1. Go to the [Discord Developer Portal](https://discord.com/developers/applications)
2. Create a new application
3. Navigate to the "Bot" section
4. Create a bot and copy the token
5. Enable necessary intents (Server Members Intent, Message Content Intent)
6. Invite the bot to your server with proper permissions (Administrator recommended)

### TMDB API Key
1. Create an account at [The Movie Database](https://www.themoviedb.org/)
2. Go to Settings → API
3. Request an API key (choose "Developer" option)
4. Copy your API Key (v3 auth)

## Commands

### Setup
- `/setup` - Configure the bot for your server (Admin only)
- `/config` - View current bot configuration

### Movie Suggestions
- `/suggestion <movie_name>` - Suggest a movie (supports TMDB links)
- `/suggestions` - Browse all server suggestions
- `/mysuggestions` - View your personal suggestions
- `/removesuggestion <movie_name>` - Remove a suggestion

### Movie Selection
- `/pickmovie` - Randomly pick a movie from suggestions
- `/selectedmovies` - View all movies that have been selected

### Reviews & Ratings
- `/ratemovie <movie_name> <rating> [review]` - Rate a selected movie (0-10)
- `/moviereviews <movie_name>` - View all reviews for a movie

### Statistics
- `/mystats` - View your personal statistics
- `/moviestats` - View server-wide statistics

## Tech Stack

- **Language**: Go 1.25.1
- **Discord Library**: [discordgo](https://github.com/bwmarrin/discordgo)
- **Database**: SQLite3
- **External API**: TMDB (The Movie Database)

## Project Structure
```
clapper/
├── bot/
│   ├── commands/      # Command handlers
│   └── bot.go         # Bot initialization
├── config/            # Configuration management
├── database/          # Database operations
├── tmdb/              # TMDB API client
├── main.go            # Entry point
└── .env               # Environment variables (not in repo)
```

## Database

The bot uses SQLite with the following main tables:
- `guild_configs` - Server configurations
- `suggestions` - Movie suggestions
- `selected_movies` - Movies that have been picked
- `movie_reviews` - User ratings and reviews

## Contributing

Contributions are welcome! Feel free to submit issues or pull requests.

## License

This project is open source and available under the GPL-3.0 License.