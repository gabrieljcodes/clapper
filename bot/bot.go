package bot

import (
	"clapper/bot/commands"
	"clapper/config"
	"clapper/database"
	"clapper/tmdb"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	session *discordgo.Session
	db      *database.Database
	tmdb    *tmdb.Client
	config  *config.Config
}

func New(cfg *config.Config) (*Bot, error) {
	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, fmt.Errorf("error creating Discord session: %w", err)
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not configured in .env or environment")
	}

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("error initializing database: %w", err)
	}

	return &Bot{
		session: session,
		db:      db,
		tmdb:    tmdb.NewClient(cfg.TMDBAPIKey),
		config:  cfg,
	}, nil
}

func (b *Bot) Start() error {
	b.session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("%s is now online!", s.State.User.Username)
		log.Printf("Bot ID: %s", s.State.User.ID)
	})

	if err := b.session.Open(); err != nil {
		return fmt.Errorf("error opening Discord connection: %w", err)
	}

	commandHandlers := commands.NewHandlers(b.db, b.tmdb)

	b.session.AddHandler(commandHandlers.HandleInteraction)

	_, err := b.session.ApplicationCommandBulkOverwrite(b.session.State.User.ID, "", commands.Commands)
	if err != nil {
		return fmt.Errorf("error registering application commands: %w", err)
	}
	log.Printf("Successfully registered %d slash commands via bulk overwrite", len(commands.Commands))

	return nil
}

func (b *Bot) Stop() {
	b.session.Close()
	b.db.Close()
}