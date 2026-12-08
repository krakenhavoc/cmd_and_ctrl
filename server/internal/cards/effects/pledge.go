package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pledge.go — "Pledge (Join a two-colored guild if you haven't already
// this game.)" (Guildmark, Guilded Lotus; S82 Q23 on #6479).
//
// The owner's reading (docs/rulings/un-readings.md): pledge happens as the
// permanent enters, once per player per game. A player who is already in a
// guild has joined one this game (a guild lasts the game, game/affiliations.go),
// so they are not asked; anyone else picks one of the ten two-coloured
// guilds and joins it (game.JoinGuildForEffect). "Your guild's colors" is
// read live from the controller's guild when the mana ability is activated
// (ProducedGuildColors): no guild, no mana.

// pledgeGuilds are the ten Ravnican guilds, allied pairs first, each as
// its two colour letters in WUBRG order (game.GuildColors).
var pledgeGuilds = []struct{ colors, label string }{
	{"WU", "Azorius (white and blue)"},
	{"UB", "Dimir (blue and black)"},
	{"BR", "Rakdos (black and red)"},
	{"RG", "Gruul (red and green)"},
	{"WG", "Selesnya (green and white)"},
	{"WB", "Orzhov (white and black)"},
	{"UR", "Izzet (blue and red)"},
	{"BG", "Golgari (black and green)"},
	{"WR", "Boros (red and white)"},
	{"UG", "Simic (green and blue)"},
}

// pledgeJoined is the answer to the pledge prompt: Carry is the permanent
// and the player, Words the guilds' colour pairs in offered order. A
// dropped prompt joins nothing. An on-disk key: never renamed, never
// reused.
var pledgeJoined = game.RegisterOptionPickThen("option-pick/pledge-join-guild", func(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) < 2 || r.Index < 0 || r.Index >= len(r.Words) {
		return nil
	}
	// Re-checked at the answer: a second pledge answered first has
	// already joined this player to a guild this game.
	if g.GuildForEffect(r.Carry[1]) != "" {
		return nil
	}
	g.JoinGuildForEffect(r.Carry[1], r.Words[r.Index])
	return nil
})

// PledgeAsEnters builds the Spec.AsEnters for pledge: the permanent's
// controller, unless already in a guild, chooses a two-coloured guild and
// joins it.
func PledgeAsEnters(name string) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		you := card.Controller
		if ctx.Game.GuildForEffect(you) != "" {
			return nil
		}
		options := make([]game.ChoiceOption, len(pledgeGuilds))
		words := make([]string, len(pledgeGuilds))
		for i, gd := range pledgeGuilds {
			options[i] = game.ChoiceOption{Label: gd.label}
			words[i] = gd.colors
		}
		ctx.Game.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  you,
			Source:   card.InstanceID,
			Question: name + " — pledge: join a two-colored guild",
			Options:  options,
			ThenKey:  pledgeJoined,
			Carry:    []uuid.UUID{card.InstanceID, you},
			Words:    words,
		})
		return nil
	}
}

// ProducedGuildColors is a ProducedFunc for "Add <n> mana in any
// combination of your guild's colors": n slots, each one of the
// controller's two guild colours. A player in no guild adds nothing.
func ProducedGuildColors(n int) func(g *game.Game, controller, source uuid.UUID) string {
	return func(g *game.Game, controller, _ uuid.UUID) string {
		guild := g.GuildForEffect(controller)
		if len(guild) != 2 {
			return ""
		}
		slot := "{" + guild[:1] + "|" + guild[1:] + "}"
		return strings.Repeat(slot, n)
	}
}
