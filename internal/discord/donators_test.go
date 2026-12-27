package discord

import (
	"reflect"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/rotaria-smp/rotaria-bot/internal/whitelist"
)

func TestSplitDonators(t *testing.T) {
	const (
		undashed = "069a79f444e94726a5befca90e38aaf5"
		dashed   = "069a79f4-44e9-4726-a5be-fca90e38aaf5"
		other    = "853c80ef-3c37-49fd-aa49-938b674adae6"
		departed = "61699b2e-d327-4a01-9f1e-0ea8c3f06bc6"
	)
	member := func(id string, roles ...string) *discordgo.Member {
		return &discordgo.Member{User: &discordgo.User{ID: id}, Roles: roles}
	}
	members := []*discordgo.Member{
		member("linked", "x", "don"),
		member("plain", "x"),
		member("unlinked", "don"),
		member("badid", "don"),
	}
	entries := []whitelist.Entry{
		{DiscordID: "linked", MinecraftUUID: undashed, Username: "Notch"},
		{DiscordID: "plain", MinecraftUUID: other, Username: "jeb_"},
		{DiscordID: "gone", MinecraftUUID: departed, Username: "Dinnerbone"},
		{DiscordID: "badid", MinecraftUUID: "nope", Username: "Broken"},
	}

	got := splitDonators(members, entries, "don")
	want := donatorSplit{
		Add:      []string{dashed},
		Remove:   []string{other, departed},
		linked:   []string{"<@linked> => `Notch`"},
		unlinked: []string{"<@unlinked>", "<@badid>"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}
