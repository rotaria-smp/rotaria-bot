package discord

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/rotaria-smp/rotaria-bot/internal/shared/logging"
	"github.com/rotaria-smp/rotaria-bot/internal/whitelist"
)

func (a *App) onGuildMemberRemove(_ *discordgo.Session, ev *discordgo.GuildMemberRemove) {
	log := logging.L().With("component", "discord", "module", "guild", "func", "onGuildMemberRemove")
	if ev.GuildID != a.Cfg.GuildID {
		return
	}
	ctx := context.Background()
	entry, _ := a.WLStore.GetByDiscord(ctx, ev.User.ID)
	if entry == nil {
		return
	}
	if a.Bridge.IsConnected() {

		if _, err := a.Bridge.SendCommand(ctx, fmt.Sprintf("unwhitelist %s", entry.Username)); err != nil {
			log.Error("failed to unwhitelist user on bridge", "username", entry.Username, "error", err)
		}
	}
	if a.Cfg.DonatorRoleID != "" {
		// Before the row goes: once unlinked, the regular sync no longer touches this player.
		d := splitDonators(nil, []whitelist.Entry{*entry}, a.Cfg.DonatorRoleID)
		if _, err := a.sendDonators(ctx, d); err != nil {
			log.Error("failed to remove donator group, remove it by hand if they had it", "username", entry.Username, "error", err)
		}
	}
	_ = a.WLStore.Remove(ctx, ev.User.ID)
	log.Info("Removed whitelist for departing member", "username", entry.Username, "discord_id", ev.User.ID)
}
