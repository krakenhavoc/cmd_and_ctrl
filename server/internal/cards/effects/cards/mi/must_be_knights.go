package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Must Be Knights — Creature — Human Knight {1}{R}, 2/2 (Unknown Event, S82 gap7
// f165, #6479):
//
//	"Haste
//	 Whenever Must Be Knights attacks, if defending player controls an Enchanting
//	 Tale, Must Be Knights deals damage equal to its power to any target.
//	 (Enchanting Tales have the expansion code WOT. Other versions of them don't
//	 count.)"
//
// An Enchanting Tale is a permanent whose card is the Wilds of Eldraine
// Enchanting Tales printing, set code "wot" (game.PrintedFacts, S7-10); another
// printing of the same card is not one, and a permanent with no printing is not.
// The defending player is read off the attack (the controller of an attacked
// planeswalker or battle). The intervening "if" (CR 603.4) is checked as the
// creature attacks and again as the ability resolves; the damage is its power as
// the ability resolves, or as it last had it (CR 608.2h).
//
// No simplification.
func init() {
	holds := func(g *game.Game, defender uuid.UUID) bool {
		if defender == uuid.Nil {
			return false
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == defender && c.PrintedInSet("wot") {
				return true
			}
		}
		return false
	}
	t := effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.AttackDeclared(ev, source) && holds(g, effects.B17DefendingPlayer(g, ev))
	}, "Must Be Knights — it deals damage equal to its power to any target", func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil || !holds(g, effects.B17DefendingPlayer(g, item.Trigger.Event)) {
			return nil
		}
		ctx := effects.NewContext(g, item)
		ref, ok := ctx.SourceRef()
		ts := ctx.LegalTargets()
		if !ok || len(ts) == 0 {
			return nil
		}
		info, ok := g.PermanentForEffect(ref)
		if !ok {
			return nil
		}
		return effects.DealDamage{SourceObject: &ref, Target: ts[0].ID, Amount: max(info.Power, 0)}.Apply(ctx)
	})
	t.Targets = effects.TargetAny()
	effects.Register(effects.Spec{
		OracleID:        "b964c69c-2efe-420c-be7b-52d78caa1aef",
		Name:            "Must Be Knights",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
