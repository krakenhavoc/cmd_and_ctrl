package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f087_helpers.go — shared pieces for GAP7 batches f087 and f088, the
// Lulu cycle (S82, #6479).

// WheneverYouAttackWithOtherFlyers is "Whenever you attack with one or more
// other creatures with flying, ...", the Lulu, Hollyphant trigger: one trigger
// per declaration of attackers (AtBatchEnd, ThatManyEvents) that includes a
// creature other than the source with flying. The creatures with flying are
// read as the declaration settles, from the event log, and filed on the
// trigger: "that many" is their number (Params.Amount, FlyingAttackers) and
// "those creatures" their objects (Params.Objects), so a creature that has
// lost flying, left combat or died by resolution still counts and, if it is
// still the same object, is still one of them (CR 400.7).
func WheneverYouAttackWithOtherFlyers(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if !AttackDeclaredByYou(ev, source.Controller) || ev.CardID == source.InstanceID {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && HasKeyword("flying")(g, source.Controller, c)
	}, label, effect)
	// The trigger waits for the declaration to finish (every EventAttack of it
	// is logged one at a time), so Build below sees all of the attackers.
	t.AtBatchEnd = ThatManyEvents()
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		for i := len(g.Events) - 1; i >= 0; i-- {
			e := g.Events[i]
			if e.Batch < ev.Batch {
				break
			}
			if e.Batch != ev.Batch || !AttackDeclaredByYou(e, source.Controller) || e.CardID == source.InstanceID {
				continue
			}
			if c, ok := g.LookupCardForEffect(e.CardID); ok && c.IsCreature() && HasKeyword("flying")(g, source.Controller, c) {
				item.Params.Objects = append(item.Params.Objects, game.ObjectRef{ID: e.CardID, Epoch: g.ObjectEpochForEffect(e.CardID)})
			}
		}
		item.Params.Amount = len(item.Params.Objects)
		return item
	}
	return t
}

// FlyingAttackers is what WheneverYouAttackWithOtherFlyers filed on the item:
// how many creatures with flying attacked with the source ("that many").
func FlyingAttackers(item *game.StackItem) int {
	if item == nil {
		return 0
	}
	return item.Params.Amount
}
