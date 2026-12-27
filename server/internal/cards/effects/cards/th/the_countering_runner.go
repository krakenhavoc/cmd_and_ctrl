package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Countering Runner — Legendary Creature — Merfolk Gamer {3}{U}{U}, 3/7
// (Unknown Event playtest, S82 seam S10-20, #6479):
//
//	"Spells you cast that would counter a spell cost {U}{U} less to cast.
//	 Whenever a spell an opponent controls is countered by a spell or ability
//	 you control, draw a card. The Countering Runner deals 2 psychic damage to
//	 that player. (Psychic damage doesn't cause loss of life, but a player
//	 who's been dealt 20 psychic damage loses the game.)
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// "Would counter a spell" is read as the cost is determined (CR 601.2f, after
// the targets are announced): the spell's text counters something and one of
// its targets is a spell (game.SpellWouldCounterASpell), so a modal spell
// counts only with its counter mode chosen and a counter aimed at an ability
// does not count. {U}{U} less takes blue mana off first and generic mana when
// the cost has no blue left (CR 118.7). Psychic damage is damage that costs no
// life and is tallied, 20 losing the game (game/psychic_damage.go); the seat's
// view shows it. "That player" is the countered spell's controller as it last
// existed on the stack (CR 608.2h). Ready to run is the deck checker's pairing
// (deck/commander_variants.go).
//
// No simplification.
func init() {
	const label = "The Countering Runner — draw a card; 2 psychic damage to that player"
	unit, err := game.ParseCost("{U}{U}")
	if err != nil {
		panic("effects: The Countering Runner: " + err.Error())
	}
	reduction := effects.CostsLess(1, "Spells you cast that would counter a spell cost {U}{U} less to cast.", effects.YourSpell(),
		func(q game.CostQuery) bool { return q.Game.SpellWouldCounterASpell(q.Card, q.Targets) })
	reduction.Unit = &unit
	reduction.ReadsTargets = true
	trigger := effects.On(game.EventCounterSpell, opponentsSpellCounteredByYou, label,
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
				return err
			}
			return g.DealPsychicDamageToPlayerForEffect(item.SourceCardID, item.Params.Player, 2)
		})
	trigger.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Player, _ = g.LastKnownSpellControllerForEffect(ev.Target)
		return item
	}
	effects.Register(effects.Spec{
		OracleID:      "9761c2bc-1e18-4fe4-8ccc-7b2df9ae7046",
		Name:          "The Countering Runner",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Draws: 1},
		CostModifiers: []game.CostModifier{reduction},
		Triggered:     []game.TriggeredAbility{trigger},
	})
}

// opponentsSpellCounteredByYou is "whenever a spell an opponent controls is
// countered by a spell or ability you control": a countered SPELL (an
// ability's counter event carries its label) whose last controller is not
// this ability's controller, countered by a resolving spell or ability this
// ability's controller controls.
func opponentsSpellCounteredByYou(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCounterSpell || ev.Label != "" || ev.Cause != game.MoveCauseEffect || ev.CauseController != source.Controller {
		return false
	}
	ctrl, ok := g.LastKnownSpellControllerForEffect(ev.Target)
	return ok && g.IsOpponent(source.Controller, ctrl)
}
