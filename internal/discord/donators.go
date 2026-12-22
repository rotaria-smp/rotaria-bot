package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/google/uuid"
	"github.com/rotaria-smp/rotaria-bot/internal/shared/logging"
	"github.com/rotaria-smp/rotaria-bot/internal/whitelist"
)

const donatorSyncInterval = 5 * time.Minute

// donatorSplit's exported fields are the payload of the mod's "donators" command.
type donatorSplit struct {
	Add    []string `json:"add"`
	Remove []string `json:"remove"`

	linked   []string
	unlinked []string
}

func newDonatorsCommand(perm int64) *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:                     "donators",
		Description:              "List donators and who has no linked Minecraft account",
		DefaultMemberPermissions: &perm,
		Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
	}
}

// splitDonators sorts every linked player by whether their Discord account has the role.
func splitDonators(members []*discordgo.Member, entries []whitelist.Entry, roleID string) donatorSplit {
	donators := map[string]bool{}
	for _, m := range members {
		if slices.Contains(m.Roles, roleID) {
			donators[m.User.ID] = true
		}
	}

	out := donatorSplit{Add: []string{}, Remove: []string{}}
	matched := map[string]bool{}
	for _, e := range entries {
		id, err := uuid.Parse(e.MinecraftUUID)
		if err != nil {
			continue
		}
		if !donators[e.DiscordID] {
			out.Remove = append(out.Remove, id.String())
			continue
		}
		matched[e.DiscordID] = true
		out.Add = append(out.Add, id.String())
		out.linked = append(out.linked, fmt.Sprintf("<@%s> => `%s`", e.DiscordID, e.Username))
	}
	for _, m := range members {
		if donators[m.User.ID] && !matched[m.User.ID] {
			out.unlinked = append(out.unlinked, "<@"+m.User.ID+">")
		}
	}
	return out
}

// loadDonators fails rather than return a partial list, because missing donators would lose their group.
func (a *App) loadDonators(ctx context.Context) (donatorSplit, error) {
	if a.Cfg.DonatorRoleID == "" {
		return donatorSplit{}, errors.New("DONATOR_ROLE_ID is not configured")
	}
	roles, err := a.Session.GuildRoles(a.Cfg.GuildID, discordgo.WithContext(ctx))
	if err != nil {
		return donatorSplit{}, fmt.Errorf("fetch roles: %w", err)
	}
	if !slices.ContainsFunc(roles, func(r *discordgo.Role) bool { return r.ID == a.Cfg.DonatorRoleID }) {
		return donatorSplit{}, errors.New("DONATOR_ROLE_ID does not exist in the guild")
	}

	var members []*discordgo.Member
	after := ""
	for {
		page, err := a.Session.GuildMembers(a.Cfg.GuildID, after, 1000, discordgo.WithContext(ctx))
		if err != nil {
			return donatorSplit{}, fmt.Errorf("fetch members: %w", err)
		}
		members = append(members, page...)
		if len(page) < 1000 {
			break
		}
		after = page[len(page)-1].User.ID
	}

	entries, err := a.WLStore.List(ctx)
	if err != nil {
		return donatorSplit{}, fmt.Errorf("list whitelist: %w", err)
	}
	return splitDonators(members, entries, a.Cfg.DonatorRoleID), nil
}

func (a *App) sendDonators(ctx context.Context, d donatorSplit) (string, error) {
	body, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	return a.Bridge.SendCommand(ctx, "donators "+string(body))
}

func (a *App) donatorWorker() {
	log := logging.L().With("component", "discord", "module", "donators", "func", "donatorWorker")
	if a.Cfg.DonatorRoleID == "" {
		log.Info("DONATOR_ROLE_ID is empty; donator sync disabled")
		return
	}
	tick := time.NewTicker(donatorSyncInterval)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
		case <-a.donatorQ:
		}
		if !a.Bridge.IsConnected() {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		d, err := a.loadDonators(ctx)
		if err == nil {
			var res string
			if res, err = a.sendDonators(ctx, d); err == nil {
				log.Info("donators synced", "result", res, "unlinked", len(d.unlinked))
			}
		}
		cancel()
		if err != nil {
			log.Error("donator sync failed", "error", err)
		}
	}
}

func (a *App) onGuildMemberUpdate(_ *discordgo.Session, ev *discordgo.GuildMemberUpdate) {
	role := a.Cfg.DonatorRoleID
	if role == "" || ev.GuildID != a.Cfg.GuildID {
		return
	}
	if ev.BeforeUpdate != nil && slices.Contains(ev.BeforeUpdate.Roles, role) == slices.Contains(ev.Roles, role) {
		return
	}
	select {
	case a.donatorQ <- struct{}{}:
	default: // a sync is already queued
	}
}

func (a *App) handleDonators(i *discordgo.InteractionCreate) {
	log := logging.L().With("component", "discord", "module", "donators", "func", "handleDonators")
	if err := a.Session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		log.Warn("defer failed", "error", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	var out string
	if d, err := a.loadDonators(ctx); err != nil {
		out = "Error: " + err.Error()
	} else {
		lines := []string{fmt.Sprintf("**No linked Minecraft account (%d)**", len(d.unlinked))}
		lines = append(lines, d.unlinked...)
		lines = append(lines, fmt.Sprintf("**Linked donators (%d)**", len(d.linked)))
		lines = append(lines, d.linked...)
		// shortcut: cut at Discord's 2000 character limit, paginate if there are more than ~40 donators
		out = joinLimited(lines, "\n", 1900)
		if len(out) < len(strings.Join(lines, "\n")) {
			out += "\n… list cut off"
		}
	}
	if _, err := a.Session.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &out}); err != nil {
		log.Error("response edit failed", "error", err)
	}
}
