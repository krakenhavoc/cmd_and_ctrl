package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
)

// thinkingFlags resolves the thinking experiment (#2196) the same way
// for probe, suite run and arena: --think or CMDCTRL_BOT_THINK turns
// it on, --max-tokens or CMDCTRL_BOT_MAX_TOKENS sets the reply budget,
// and a thinking run that named no budget gets
// model.DefaultThinkingMaxTokens — written back into the result so the
// report records the number that was sent rather than a zero.
//
// A malformed environment value is an error, not a default: a run that
// silently fell back to thinking off would report the baseline under
// the experiment's name.
func thinkingFlags(think bool, maxTokens int) (bool, int, error) {
	envThink, envTokens, err := model.ThinkingFromEnv()
	if err != nil {
		return false, 0, err
	}
	think = think || envThink
	if maxTokens <= 0 {
		maxTokens = envTokens
	}
	if think && maxTokens <= 0 {
		maxTokens = model.DefaultThinkingMaxTokens
	}
	return think, maxTokens, nil
}

// thinkingNote is the line a report header carries about the reply
// budget and thinking. Empty on a default run.
func thinkingNote(think bool, maxTokens int) string {
	switch {
	case think:
		return fmt.Sprintf("thinking on, max tokens %d", maxTokens)
	case maxTokens > 0:
		return fmt.Sprintf("thinking off, max tokens %d", maxTokens)
	}
	return ""
}

// temperatureFlag resolves --temperature, falling back to
// CMDCTRL_BOT_TEMPERATURE. Nil sends none.
func temperatureFlag(raw string) (*float64, error) {
	if strings.TrimSpace(raw) == "" {
		return model.TemperatureFromEnv()
	}
	t, err := model.ParseTemperature(raw)
	if err != nil {
		return nil, fmt.Errorf("--%w", err)
	}
	return t, nil
}

// temperatureNote is what a report says about it. Empty when none was
// sent, so a default report is what it always was.
func temperatureNote(t *float64) string {
	if t == nil {
		return ""
	}
	return fmt.Sprintf("temperature %g", *t)
}

// contextTokensNote tells a run that asks a model that the guard's
// variable does nothing here: boteval always sends the whole prompt, so
// a number never comes from a prompt that was quietly shrunk.
func contextTokensNote() string {
	if v := strings.TrimSpace(os.Getenv(model.EnvBotContextTokens)); v == "" || v == "0" {
		return ""
	}
	return "boteval does not read " + model.EnvBotContextTokens + "; it always sends the whole prompt"
}

// arenaTemperatureNote tells an arena run that the variable does nothing
// there: only probe and suite run read it.
func arenaTemperatureNote() string {
	if strings.TrimSpace(os.Getenv(model.EnvBotTemperature)) == "" {
		return ""
	}
	return "boteval arena does not read " + model.EnvBotTemperature + "; its model seats use the server's own default temperature"
}
