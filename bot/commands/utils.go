package commands

import "github.com/bwmarrin/discordgo"

func ptrString(s string) *string {
	return &s
}

// TruncateRunes safely truncates a string by rune count, preventing invalid UTF-8 byte cuts
func TruncateRunes(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "..."
	}
	return s
}

// IsUserAdmin checks if a user is an administrator or the owner of the guild
func IsUserAdmin(s *discordgo.Session, guildID, userID, channelID string) bool {
	if guildID == "" || userID == "" {
		return false
	}

	// Check if user is the server owner
	guild, err := s.State.Guild(guildID)
	if err == nil && guild.OwnerID == userID {
		return true
	} else if err != nil {
		if g, err := s.Guild(guildID); err == nil && g.OwnerID == userID {
			return true
		}
	}

	// Check channel/guild administrator permissions
	perms, err := s.UserChannelPermissions(userID, channelID)
	if err == nil && perms&discordgo.PermissionAdministrator != 0 {
		return true
	}

	return false
}
