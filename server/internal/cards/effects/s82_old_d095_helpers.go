package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD095DurkwoodTrackerFight is Durkwood Tracker's ability as it resolves: "If
// this creature is on the battlefield, it deals damage equal to its power to
// target attacking creature. That creature deals damage equal to its power to
// this creature." Nothing happens if the Tracker is not still the permanent
// that activated it (CR 400.7) or the target is no longer legal (CR 608.2b).
func OldD095DurkwoodTrackerFight(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !SourceIsStillThisPermanent(g, item) || !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	tracker, foe := item.SourceCardID, targets[0].ID
	if c, ok := g.LookupCardForEffect(tracker); ok {
		if err := (DealDamage{Source: tracker, Target: foe, Amount: c.CurrentPower()}).Apply(ctx); err != nil {
			return err
		}
	}
	attacker, ok := g.LookupCardForEffect(foe)
	if !ok || !OnBattlefield(g, tracker) {
		return nil
	}
	return DealDamage{Source: foe, Target: tracker, Amount: attacker.CurrentPower()}.Apply(ctx)
}

// OldD095DestroyTheBlocker is "destroy that creature" for a trigger on a block
// pair with the source as the attacker (Evil Eye of Urborg): the blocker named
// by the event, if it is still on the battlefield.
func OldD095DestroyTheBlocker(g *game.Game, item *game.StackItem) error {
	if item == nil || item.Trigger == nil {
		return nil
	}
	foe := item.Trigger.Event.CardID
	if !OnBattlefield(g, foe) {
		return nil
	}
	return NothingIfGone(DestroyTarget{Target: foe}.Apply(NewContext(g, item)))
}
