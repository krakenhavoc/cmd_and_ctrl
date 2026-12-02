package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD096SkycutterStrike is Goblin Skycutter's ability as it resolves: the
// sacrificed creature deals 2 damage to the target creature with flying, as it
// last existed (CR 608.2h), and that creature loses flying until end of turn.
// A target that is no longer legal makes it do nothing (CR 608.2b).
func OldD096SkycutterStrike(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, refOK := ctx.SourceRef()
	legal := ctx.LegalTargets()
	if !refOK || len(legal) == 0 {
		return nil
	}
	if err := (DealDamage{SourceObject: &ref, Target: legal[0].ID, Amount: 2}).Apply(ctx); err != nil {
		return err
	}
	return UntilEndOfTurn(ctx, legal[0].ID, nil, "Goblin Skycutter — loses flying until end of turn",
		game.RemoveKeywordsMod("flying"))
}

// OldD096UntapAndRemoveFromCombat is "untap this creature and remove it from
// combat" (Gustcloak Cavalier): done only while it is still the object that
// triggered (CR 400.7), and removing it from combat is CR 506.4.
func OldD096UntapAndRemoveFromCombat(g *game.Game, item *game.StackItem) error {
	if SourceIsNewObject(g, item) {
		return nil
	}
	if err := g.UntapTargetForEffect(item.SourceCardID); err != nil {
		return err
	}
	return g.RemoveFromCombatForEffect(item.SourceCardID)
}

// OldD096RevealRandomThenDamage is Ignite Memories' resolution: the target
// player reveals a card at random from their hand and takes damage equal to its
// mana value from the spell. An empty hand reveals nothing and no damage is
// dealt; a target gone as the spell resolves does nothing (CR 608.2b).
func OldD096RevealRandomThenDamage(_ *game.StackItem, ctx *Context) error {
	victim := TargetedPlayerOf(ctx)
	if victim == uuid.Nil {
		return nil
	}
	id, ok := OldB639RevealRandomFromHand(ctx, victim, "Ignite Memories — a card at random from the hand")
	mv := OldB639RevealedManaValue(ctx, id, ok)
	if mv <= 0 {
		return nil
	}
	return DealDamage{Source: ctx.Source(), Target: victim, Amount: mv}.Apply(ctx)
}

// OldD096TapAllNonwhiteCreatures is "tap all nonwhite creatures" (Ivory Giant):
// every creature on the battlefield that is not white as it resolves, whoever
// controls it, tapped as one group.
func OldD096TapAllNonwhiteCreatures(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.IsCreature() || c.HasColor(ctx.TextColors("W")[0]) {
			continue
		}
		if err := (TapTarget{Target: c.InstanceID}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}
