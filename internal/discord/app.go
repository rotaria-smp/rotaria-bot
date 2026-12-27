package discord

import (
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rotaria-smp/rotaria-bot/internal/discord/blacklist"
	"github.com/rotaria-smp/rotaria-bot/internal/discord/namemc"
	"github.com/rotaria-smp/rotaria-bot/internal/mcbridge"
	"github.com/rotaria-smp/rotaria-bot/internal/shared/config"
	"github.com/rotaria-smp/rotaria-bot/internal/shared/logging"
	"github.com/rotaria-smp/rotaria-bot/internal/whitelist"
)

type App struct {
	Session          *discordgo.Session
	Cfg              config.Config
	Bridge           *mcbridge.Bridge
	WLStore          *whitelist.Store
	Blacklist        *blacklist.List
	NameMC           *namemc.Client
	lastStatusUpdate time.Time
	webhookQ         chan webhookJob
	donatorQ         chan struct{}
}

func NewApp(sess *discordgo.Session, cfg config.Config, bridge *mcbridge.Bridge, wl *whitelist.Store, bl *blacklist.List) *App {
	a := &App{
		Session:   sess,
		Cfg:       cfg,
		Bridge:    bridge,
		WLStore:   wl,
		Blacklist: bl,
		NameMC:    namemc.New(),
		webhookQ:  make(chan webhookJob, 2000),
		donatorQ:  make(chan struct{}, 1),
	}

	go a.webhookWorker()
	go a.donatorWorker()

	return a
}

func (a *App) Register() error {
	log := logging.L().With("component", "discord", "module", "app", "func", "Register")
	a.Session.AddHandler(a.onReady)
	a.Session.AddHandler(a.onMessageCreate)
	a.Session.AddHandler(a.onGuildMemberRemove)
	a.Session.AddHandler(a.onGuildMemberUpdate)
	a.Session.AddHandler(a.onInteraction)

	var lookupPerm int64 = discordgo.PermissionBanMembers
	var adminPerm int64 = discordgo.PermissionAdministrator

	cmds := []*discordgo.ApplicationCommand{
		{Name: "list", Description: "List online players"},
		{Name: "whitelist", Description: "Begin whitelist application"},
		{Name: "report", Description: "Report an issue"},
		newLookupCommand(lookupPerm),
		newForceUpdateCommand(adminPerm),
		newNewCommand(adminPerm),
		newDowntimeCommand(adminPerm),
		newOnlineCommand(adminPerm),
		newDonatorsCommand(adminPerm),
	}

	for _, c := range cmds {
		if _, err := a.Session.ApplicationCommandCreate(a.Session.State.User.ID, "", c); err != nil {
			log.Error("create command failed", "command", c.Name, "err", err)
			return err
		}
	}
	log.Info("registered commands", "count", len(cmds))
	return nil
}
