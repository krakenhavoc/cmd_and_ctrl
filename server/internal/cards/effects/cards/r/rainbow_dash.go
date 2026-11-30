package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rainbow Dash — Legendary Creature — Pegasus {1}{R}{W}, 2/2 (Secret Lair,
// S82 batch 4, #5462):
//
//	"Flying, haste
//	 Whenever a creature you control with flying and/or haste attacks, you
//	 get 20% cooler. (You start at 0% coolness.)
//	 Sonic Rainboom — {T}: If you're at least 100% cool, add {W}{U}{B}{R}{G},
//	 draw a card, and reset your coolness."
//
// Coolness is a per-player percentage (Player.Coolness, game/coolness.go),
// not a counter, shown on the player panel. The attack trigger fires once
// for each creature you control declared as an attacker (CR 508.3a) that
// has flying or haste, read through the layers as it is declared; each
// makes its controller 20% cooler.
//
// Sonic Rainboom has no target and could add mana, so it is a mana ability
// (CR 605.1a) and resolves at once (CR 605.3b). Below 100% it adds nothing
// (ADR 0117 §5: the enumerator then offers no move). At 100% or more it
// adds the five colours, then the rider draws a card and resets coolness
// to 0%.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fe0b4822-7db2-4d74-ba31-8df495fbaeb1",
		Name:            "Rainbow Dash",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, rainbowDashFlierOrHasteAttacked,
				"Rainbow Dash — you get 20% cooler",
				func(g *game.Game, item *game.StackItem) error {
					g.AddCoolnessForEffect(item.Controller, 20)
					return nil
				}),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Label:        "Sonic Rainboom — {T}: If you're at least 100% cool, add {W}{U}{B}{R}{G}, draw a card, and reset your coolness.",
			ProducedFunc: rainbowDashProduced,
			Answers:      game.AnswerValue,
			Rider:        rainbowDashRider,
		}},
	})
}

// rainbowDashFullyCool is "if you're at least 100% cool".
func rainbowDashFullyCool(g *game.Game, controller uuid.UUID) bool {
	return g.CoolnessForEffect(controller) >= 100
}

// rainbowDashFlierOrHasteAttacked is "whenever a creature you control with
// flying and/or haste attacks".
func rainbowDashFlierOrHasteAttacked(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if source == nil || !effects.AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && (game.HasKeyword(&c, "flying") || game.HasKeyword(&c, "haste"))
}

// rainbowDashProduced is the five colours at 100% cool, nothing below.
func rainbowDashProduced(g *game.Game, controller, _ uuid.UUID) string {
	if !rainbowDashFullyCool(g, controller) {
		return ""
	}
	return "{W}{U}{B}{R}{G}"
}

// rainbowDashRider is "draw a card, and reset your coolness", only when the
// condition held (coolness is unchanged since the mana was added).
func rainbowDashRider(g *game.Game, controller, _ uuid.UUID) error {
	if !rainbowDashFullyCool(g, controller) {
		return nil
	}
	if err := g.DrawNForEffect(controller, 1); err != nil {
		return err
	}
	g.ResetCoolnessForEffect(controller)
	return nil
}
