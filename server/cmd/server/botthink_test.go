package main

import (
	"io"
	"log/slog"
	"testing"
)

// botthink_test.go: the thinking experiment (#2196) is OFF unless an
// operator turns it on, and loadConfig reads both of its variables.
// A malformed value exits the boot (model.ThinkingFromEnv's error),
// which is the half that cannot be tested in-process.

func TestBotThinkingDefaultsToOff(t *testing.T) {
	t.Setenv("CMDCTRL_ADMIN_TOKEN", "a-sufficiently-long-admin-token")
	t.Setenv("CMDCTRL_DATA_DIR", "")
	t.Setenv("CMDCTRL_BOT_THINK", "")
	t.Setenv("CMDCTRL_BOT_MAX_TOKENS", "")

	cfg := loadConfig(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if cfg.BotThink || cfg.BotMaxTokens != 0 {
		t.Errorf("think %v max tokens %d; both must be off by default", cfg.BotThink, cfg.BotMaxTokens)
	}
}

func TestBotThinkingIsRead(t *testing.T) {
	t.Setenv("CMDCTRL_ADMIN_TOKEN", "a-sufficiently-long-admin-token")
	t.Setenv("CMDCTRL_DATA_DIR", "")
	t.Setenv("CMDCTRL_BOT_THINK", "1")
	t.Setenv("CMDCTRL_BOT_MAX_TOKENS", "6000")

	cfg := loadConfig(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if !cfg.BotThink || cfg.BotMaxTokens != 6000 {
		t.Errorf("think %v max tokens %d, want true / 6000", cfg.BotThink, cfg.BotMaxTokens)
	}
}

// CMDCTRL_BOT_TEMPERATURE is off unless set, and reaches only a
// self-hosted model: the hosted default refuses the field.
func TestBotTemperature(t *testing.T) {
	t.Setenv("CMDCTRL_ADMIN_TOKEN", "a-sufficiently-long-admin-token")
	t.Setenv("CMDCTRL_DATA_DIR", "")
	t.Setenv("CMDCTRL_BOT_TEMPERATURE", "")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if got := loadConfig(log).BotTemperature; got != nil {
		t.Errorf("temperature %v with the variable unset, want none", *got)
	}

	t.Setenv("CMDCTRL_BOT_TEMPERATURE", "0")
	got := loadConfig(log).BotTemperature
	if got == nil || *got != 0 {
		t.Fatalf("temperature %v, want 0", got)
	}
	if local := botTemperature(log, got, true); local == nil || *local != 0 {
		t.Errorf("a self-hosted model got %v, want 0", local)
	}
	if hosted := botTemperature(log, got, false); hosted != nil {
		t.Errorf("the Anthropic transport got %v, want none", *hosted)
	}
	if none := botTemperature(log, nil, true); none != nil {
		t.Errorf("an unset temperature became %v", *none)
	}
}

// CMDCTRL_BOT_CONTEXT_TOKENS is off unless set, and reaches only a
// self-hosted model.
func TestBotContextTokens(t *testing.T) {
	t.Setenv("CMDCTRL_ADMIN_TOKEN", "a-sufficiently-long-admin-token")
	t.Setenv("CMDCTRL_DATA_DIR", "")
	t.Setenv("CMDCTRL_BOT_CONTEXT_TOKENS", "")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if got := loadConfig(log).BotContextTokens; got != 0 {
		t.Errorf("context tokens %d with the variable unset, want 0", got)
	}
	t.Setenv("CMDCTRL_BOT_CONTEXT_TOKENS", "8192")
	got := loadConfig(log).BotContextTokens
	if local := botContextTokens(log, got, true); local != 8192 {
		t.Errorf("a self-hosted model got %d, want 8192", local)
	}
	if hosted := botContextTokens(log, got, false); hosted != 0 {
		t.Errorf("the Anthropic transport got %d, want 0", hosted)
	}
}
