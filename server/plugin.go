package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/pluginapi"
)

type configuration struct {
	EnableRun      bool
	UnicBinaryPath string
	TimeoutSeconds float64
}

type Plugin struct {
	plugin.MattermostPlugin
	client *pluginapi.Client
	botID  string
	mu     sync.RWMutex
	config *configuration
}

func (p *Plugin) getConfig() *configuration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.config == nil {
		return &configuration{TimeoutSeconds: 5}
	}
	c := *p.config
	return &c
}

func (p *Plugin) OnConfigurationChange() error {
	var c configuration
	if err := p.API.LoadPluginConfiguration(&c); err != nil {
		return err
	}
	p.mu.Lock()
	p.config = &c
	p.mu.Unlock()
	return nil
}

func (p *Plugin) OnActivate() error {
	p.client = pluginapi.NewClient(p.API, p.Driver)
	botID, err := p.client.Bot.EnsureBot(&model.Bot{
		Username:    "unic-bot",
		DisplayName: "UniC",
		Description: "Uni language snippets in-channel, by SimoesCTT.",
	}, pluginapi.ProfileImagePath("assets/icon.png"))
	if err != nil {
		return fmt.Errorf("ensure bot: %w", err)
	}
	p.botID = botID
	return p.API.RegisterCommand(&model.Command{
		Trigger:          "unic",
		DisplayName:      "UniC",
		Description:      "Run Uni language snippets (admin-enabled)",
		AutoComplete:     true,
		AutoCompleteDesc: "Run Uni code: /unic run <code>",
		AutoCompleteHint: "run <code> | check <code> | status | help",
	})
}

const unicHelp = "#### UniC\n" +
	"- `/unic run <code>` — run a Uni snippet on the UniC VM (admin-enabled).\n" +
	"- `/unic check <code>` — parse and type-check only.\n" +
	"- `/unic status` — execution state.\n" +
	"- Example: `/unic run fn main() -> int { print(6 * 7); return 0; }`"

func (p *Plugin) ExecuteCommand(_ *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	rest := strings.TrimSpace(strings.TrimPrefix(args.Command, "/unic"))
	sub, payload, _ := strings.Cut(rest, " ")
	cfg := p.getConfig()
	switch strings.ToLower(sub) {
	case "", "help":
		return ephemeral(unicHelp), nil
	case "status":
		binState := "present"
		if err := validateBinary(cfg.UnicBinaryPath); err != nil {
			binState = err.Error()
		}
		return ephemeral(fmt.Sprintf("#### UniC status\n- execution enabled: %v\n- binary: %s\n- timeout: %.0fs (max 30s)",
			cfg.EnableRun, binState, cfg.TimeoutSeconds)), nil
	case "run", "check":
		if !cfg.EnableRun {
			return ephemeral("UniC snippet execution is disabled by the admin."), nil
		}
		source := stripCodeFence(payload)
		if source == "" {
			return ephemeral("Paste Uni code after `/unic " + strings.ToLower(sub) + "`."), nil
		}
		timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
		out, err := runUniC(cfg.UnicBinaryPath, strings.ToLower(sub), source, timeout)
		var b strings.Builder
		fmt.Fprintf(&b, "#### UniC %s\n", strings.ToLower(sub))
		if strings.TrimSpace(out) != "" {
			b.WriteString("```\n" + truncate(out, maxOutputBytes) + "\n```\n")
		}
		if err != nil {
			b.WriteString("⚠️ " + err.Error())
			return inChannel(b.String()), nil
		}
		if strings.TrimSpace(out) == "" {
			b.WriteString("(no output)")
		}
		return inChannel(b.String()), nil
	default:
		return ephemeral(unicHelp), nil
	}
}

func main() { plugin.ClientMain(&Plugin{}) }
