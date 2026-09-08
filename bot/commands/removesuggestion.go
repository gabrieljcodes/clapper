package commands

import (
	"clapper/database"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func (h *Handlers) HandleRemoveSuggestion(s *discordgo.Session, i *discordgo.InteractionCreate) {
	guildID := i.GuildID
	if guildID == "" {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ This command can only be used in a server.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
		},
	})

	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return
	}
	movieName := strings.TrimSpace(options[0].StringValue())

	isAdmin := false
	if i.Member != nil {
		isAdmin = IsUserAdmin(s, guildID, i.Member.User.ID, i.ChannelID)
	}

	var movie *database.Suggestion
	var err error

	if isAdmin {
		movie, err = h.db.SearchAnySuggestion(guildID, movieName)
	} else {
		movie, err = h.db.SearchUserSuggestions(guildID, movieName, i.Member.User.ID)
	}

	if err != nil || movie == nil {
		msg := fmt.Sprintf("❌ Could not find a movie suggestion matching \"%s\".", movieName)
		if !isAdmin {
			msg = fmt.Sprintf("❌ Could not find a movie named \"%s\" in your suggestions.\nYou can only remove movies that you suggested.", movieName)
		}
		s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: ptrString(msg)})
		return
	}

	// Não permitir que membros comuns removam filmes já selecionados
	if !isAdmin {
		isSelected, _ := h.db.IsMovieSelected(guildID, movie.ID)
		if isSelected {
			s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: ptrString(fmt.Sprintf("❌ **%s** has already been selected by the server and cannot be removed by regular members. Please ask an administrator.", movie.MovieName)),
			})
			return
		}
	}

	if err := h.db.RemoveSuggestion(guildID, movie.ID); err != nil {
		s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: ptrString("❌ An error occurred while removing the movie. Please try again."),
		})
		return
	}

	suggesterInfo := ""
	if isAdmin && movie.UserID != i.Member.User.ID {
		suggesterInfo = fmt.Sprintf(" (suggested by %s)", movie.Username)
	}

	s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: ptrString(fmt.Sprintf("✅ Successfully removed **%s**%s from suggestions.", movie.MovieName, suggesterInfo)),
	})
}