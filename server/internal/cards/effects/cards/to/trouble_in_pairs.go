package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Trouble in Pairs — Enchantment {2}{W}{W}:
//
//	"If an opponent would begin an extra turn, that player skips that
//	 turn instead.
//	 Whenever an opponent attacks you with two or more creatures,
//	 draws their second card each turn, or casts their second spell
//	 each turn, you draw a card."
//
// The white stax enchantment that taxes everything a Commander table
// does twice. The second sentence is one printed ability with three
// trigger conditions; it is declared here as three entries rather
// than one watching three event kinds, because they key on different
// per-event data and only the attack half wants the "one or more" batch
// collapse. No event can satisfy two of them, so the behaviour is
// the same and each condition reads as its own sentence.
//
// All three counters come off tallies the engine already keeps and
// bumps BEFORE the harvester sees the event, so "their second" is a
// tally of exactly two — the trigger fires once, on the draw or cast
// that reaches two, and not on every one after it. The attack half is
// OncePerBatch: the engine emits one EventAttack per declared
// attacker, so without it a five-creature alpha strike would draw
// four extra cards.
//
// "Attacks YOU", not merely "attacks", is what separates this from
// Firemane Commando — an opponent who swings the whole team at
// somebody else gives you nothing. It is CR 508.3e: only creatures
// attacking you yourself count, so a creature attacking your
// planeswalker or a battle you protect does not (#4864).
//
// "If an opponent would begin an extra turn, that player skips that
// turn instead" is SkipOpponentsExtraTurns (#2529): a CR 614 replacement
// over RepEventExtraTurn, the window the rotation seam opens when a
// queued extra turn is about to begin. An opponent's Time Warp is still
// cast and still resolves; the turn it queued simply never begins, and
// the log says so. The controller's own extra turns are untouched.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f349f58b-8cc8-45e4-9565-2b46fdf976c9",
		Name:         "Trouble in Pairs",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SkipOpponentsExtraTurns()},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.OpponentAttackedYouWithAtLeast(ev, source, g, 2, troubleInPairsAttackLabel)
			}, troubleInPairsAttackLabel, effects.Do(effects.DrawCards{N: 1}))),
			effects.TriggerWithPurpose(effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.OpponentDrewTheirSecondCardThisTurn(ev, source, g)
			}, troubleInPairsDrawLabel, effects.Do(effects.DrawCards{N: 1})), game.Purpose{Fires: game.FiresOpponentSecondDraw, Draws: 1}), // #7974
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.OpponentCastTheirSecondSpellThisTurn(ev, source, g)
			}, troubleInPairsCastLabel, effects.Do(effects.DrawCards{N: 1})),
		},
	})
}

// The three stack labels. The attack one is also the per-turn key the
// batch guard reads, so it has to be stable.
const (
	troubleInPairsAttackLabel = "Trouble in Pairs — an opponent attacked you with two or more creatures: draw a card"
	troubleInPairsDrawLabel   = "Trouble in Pairs — an opponent drew their second card: draw a card"
	troubleInPairsCastLabel   = "Trouble in Pairs — an opponent cast their second spell: draw a card"
)
