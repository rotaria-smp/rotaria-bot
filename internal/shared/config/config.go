package config

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/rotaria-smp/rotaria-bot/internal/shared/logging"
)

type Config struct {
	DiscordToken                       string
	WSAddr                             string
	DBPath                             string
	DiscordWebhookURL                  string
	BlacklistPath                      string
	GuildID                            string
	MemberRoleID                       string
	DonatorRoleID                      string
	ReportChannelID                    string
	WhitelistRequestsChannelID         string
	MinecraftDiscordMessengerChannelID string
	ServerStatusChannelID              string
	UpdatesChannelID                   string
}

func Load() Config {
	loadDotEnv()
	return Config{
		DiscordToken:                       os.Getenv("DISCORD_TOKEN"),
		WSAddr:                             envDefault("WS_ADDR", ":8080"),
		DBPath:                             envDefault("DB_PATH", "./database.db"),
		DiscordWebhookURL:                  os.Getenv("DISCORD_WEBHOOK_URL"),
		BlacklistPath:                      envDefault("BLACKLIST_PATH", "./blacklist.txt"),
		GuildID:                            os.Getenv("GUILD_ID"),
		MemberRoleID:                       os.Getenv("MEMBER_ROLE_ID"),
		DonatorRoleID:                      os.Getenv("DONATOR_ROLE_ID"),
		ReportChannelID:                    os.Getenv("REPORT_CHANNEL_ID"),
		WhitelistRequestsChannelID:         os.Getenv("WHITELIST_REQUESTS_CHANNEL_ID"),
		MinecraftDiscordMessengerChannelID: os.Getenv("MinecraftDiscordMessengerChannelID"),
		ServerStatusChannelID:              os.Getenv("ServerStatusChannelID"),
		UpdatesChannelID:                   os.Getenv("UPDATES_CHANNEL_ID"),
	}
}

func envDefault(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func loadDotEnv() {
	path := os.Getenv("ENV_FILE")
	if path != "" {
		if err := godotenv.Load(path); err != nil {
			logging.L().Error("ENV: could not load file", "path", path, "error", err)
		}
		return
	}
	// Try default .env silently
	_ = godotenv.Load()
}
