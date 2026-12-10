package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Red and Black Legac — Creature — Lizard {1}{B/R}, 2/1 (Unknown Event, S82
// GAP8 g015, #6479):
//
//	"If you spent black mana on this creature, it enters with a deathtouch
//	 counter. If you spent red mana on this creature, it enters with a first
//	 strike counter. If you spent both, you choose which one counter it
//	 enters with.
//	 At the beginning of your upkeep, flip a coin. If it's heads and this
//	 creature has deathtouch, or it's tails and this creature has haste,
//	 create a treasure token."
//
// The mana is read inside the entry window off the spell that became it
// (game.EntrySpentForEffect); an entry that was not a cast spent none and
// gets no counter. With both colours spent, S8-05's entry counter choice
// (ReplacementEffect.EntryCounterKinds) asks its controller which one, before
// it enters (CR 614.12a). The coin is uncalled (CR 705.2: only the face
// matters), and deathtouch and haste are read as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "47fb3947-92e7-40d9-9874-03b4b9c50500",
		Name:           "Red and Black Legac",
		Completeness:   effects.CompletenessFull,
		ReadsManaSpent: game.ReadsOwnPayment,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersWithCountersFromSpentMana(game.CounterDeathtouch,
				"If you spent black mana on this creature (and no red), it enters with a deathtouch counter.",
				func(m game.ManaSpent) int { return legacOnly(m, "B", "R") }),
			effects.SelfEntersWithCountersFromSpentMana(game.CounterFirstStrike,
				"If you spent red mana on this creature (and no black), it enters with a first strike counter.",
				func(m game.ManaSpent) int { return legacOnly(m, "R", "B") }),
			effects.SelfEntersWithOneCounterOfYourChoice(
				"If you spent both black and red mana on this creature, you choose which one counter it enters with.",
				"Red and Black Legac — you spent both: which one counter does it enter with?",
				[]string{game.CounterDeathtouch, game.CounterFirstStrike},
				func(ev *game.ReplacementEvent, g *game.Game) bool {
					m := g.EntrySpentForEffect(ev)
					return m.Count("B") > 0 && m.Count("R") > 0
				}),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Red and Black Legac — flip a coin; heads with deathtouch or tails with haste, create a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					c, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID)
					deathtouch := ok && !effects.SourceIsNewObject(g, item) && game.HasKeyword(&c, "deathtouch")
					haste := ok && !effects.SourceIsNewObject(g, item) && game.HasKeyword(&c, "haste")
					ctx := effects.NewContext(g, item)
					// What it has is read as the ability resolves and rides the
					// flip (1 deathtouch, 2 haste), so the flip can wait for a
					// reflip (S10-07).
					read := 0
					if deathtouch {
						read |= 1
					}
					if haste {
						read |= 2
					}
					return effects.FlipCoins{Prefer: []bool{deathtouch || !haste}, Then: legacFlipped, TailN: read}.Apply(ctx)
				}),
		},
	})
}

// legacOnly is 1 when mana of `want` was spent and none of `not`.
func legacOnly(m game.ManaSpent, want, not string) int {
	if m.Count(want) > 0 && m.Count(not) == 0 {
		return 1
	}
	return 0
}

// legacFlipped: heads with deathtouch or tails with haste, a Treasure. An
// on-disk key.
var legacFlipped = effects.CoinFacesTail("coin/red-and-black-legac-treasure", func(ctx *effects.Context, faces []bool, o game.TailOutcome) error {
	if len(faces) != 1 {
		return nil
	}
	deathtouch, haste := o.Tail.N&1 != 0, o.Tail.N&2 != 0
	if (faces[0] && deathtouch) || (!faces[0] && haste) {
		return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
	}
	return nil
})
