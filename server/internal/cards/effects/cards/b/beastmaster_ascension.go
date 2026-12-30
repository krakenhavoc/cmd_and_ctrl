package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Beastmaster Ascension — Enchantment {2}{G} (EDHREC rank 561):
//
//	"Whenever a creature you control attacks, you may put a quest
//	 counter on this enchantment.
//	 As long as this enchantment has seven or more quest counters on
//	 it, creatures you control get +5/+5."
//
// Two turns of attacking with a wide board, then Overrun forever.
// The counter trigger fires once per attacking creature (the text is
// "a creature", not "one or more") and is optional, so each one is a
// yes/no prompt — tedious across a seven-creature attack, and
// exactly the printed card. The anthem is an ordinary Layer 7c static
// whose AppliesTo reads the enchantment's own quest counters, and the
// layer engine recomputes on every counter change, so the seventh
// counter switches it on mid-combat.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11b5308d-5bc0-4782-875f-a28be36e665d",
		Name:         "Beastmaster Ascension",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #6724: declared, so a bot's swing counts the +5/+5 its
			// own attack switches on.
			effects.TriggerWithPurpose(effects.Optional(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Beastmaster Ascension — put a quest counter",
				// #10049: a described step, read with the anthem's
				// declared threshold below.
				effects.Do(effects.CounterOnThis{Kind: "quest", N: 1})), "Beastmaster Ascension — put a quest counter on it?"), game.Purpose{
				Fires:         game.FiresCreatureAttacks,
				CounterAnthem: &game.CounterAnthem{Kind: "quest", Threshold: 7, Pump: game.Pump{Power: 5, Toughness: 5}},
			}),
		},
		Static: []game.StaticAbility{{
			Layer:    game.Layer7PT,
			Label:    "Creatures you control get +5/+5 while this has seven or more quest counters.",
			SubLayer: game.SubLayer7C_Modify,
			// #10049: on or off by its quest count alone, so a batch
			// that can't carry the count to seven needn't ask.
			AnthemWhileOwnCounter:        "quest",
			AnthemWhileOwnCounterAtLeast: 7,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller &&
					source.Counters["quest"] >= 7
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power += 5
				c.Toughness += 5
			},
		}},
	})
}
