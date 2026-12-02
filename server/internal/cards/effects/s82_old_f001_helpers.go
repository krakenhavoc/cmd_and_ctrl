package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f001_helpers.go — the shared pieces of S82 gap7 batch f001
// (#6479), the March of the Machine Commander planes.

// CreaturesWithPowerAtLeastCantAttackOrBlock is "Creatures with power N or
// greater can't attack or block" (Hedron Fields of Agadeem): a restriction
// on every creature on the battlefield, any player's (CR 508.1c, 509.1b).
// The condition is the creature's finished power, which a layer-6 static
// cannot read (layer 7 has not run yet), so the static records the ceiling
// (Characteristic.AttackBlockPowerCeiling) and the engine folds it into
// CantAttack | CantBlock once every layer has run (CR 613.11,
// game/power_floor.go): an anthem or counters that lift a creature to N bar
// it, and a -N/-N that takes it below N frees it.
func CreaturesWithPowerAtLeastCantAttackOrBlock(n int, label string) game.StaticAbility {
	return game.StaticAbility{
		Label: label,
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
			return target.IsCreature()
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			if c.AttackBlockPowerCeiling == 0 || n < c.AttackBlockPowerCeiling {
				c.AttackBlockPowerCeiling = n
			}
		},
	}
}

// DestroyTargetCreatureAndAllOtherCreaturesWithItsName is "destroy target
// creature and all other creatures with the same name as that creature"
// (Isle of Vesuva): the announced creature, if still legal, and every other
// creature on the battlefield, anyone's, whose name is the target's as the
// ability resolves. Each goes through the single-target destroy, so an
// indestructible one survives while the rest go. A noncreature permanent
// with the name is not touched.
func DestroyTargetCreatureAndAllOtherCreaturesWithItsName(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	chosen, found := ctx.Game.LookupCardForEffect(id)
	if !found {
		return nil
	}
	name := chosen.Effective().Name
	ids := []uuid.UUID{id}
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.InstanceID != id && c.IsCreature() && c.Effective().Name == name {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, target := range ids {
		if !OnBattlefield(ctx.Game, target) {
			continue
		}
		if err := (DestroyTarget{Target: target}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// SpellHasASingleTarget is "a spell with a single target": CR 115.9a counts
// the times any object or player was chosen as a target of the spell when
// it was put on the stack, each instance separately, so a spell that names
// the same object for two instances of "target" has two targets.
func SpellHasASingleTarget(g *game.Game, spellID uuid.UUID) bool {
	item := g.StackItemForEffect(spellID)
	if item == nil || item.Kind != game.StackItemSpell {
		return false
	}
	n := 0
	for _, t := range item.AllTargets() {
		if t.Kind == game.TargetCard || t.Kind == game.TargetPlayer {
			n++
		}
	}
	return n == 1
}

// CopySpellForEachOtherObjectItCouldTarget is Glimmervoid Basin's "that
// player copies that spell for each other spell, permanent, card not on the
// battlefield, and/or player the spell could target. Each copy targets a
// different one of them" (CR 707.10d). The copies are `caster`'s, and so is
// the order they go on the stack in (CopyForEachOtherPermanentOrPlayer's
// option pick). The candidates are every player in the game, every
// permanent, every other spell on the stack and every card in a graveyard or
// in exile, each kept only if a copy of the spell could target it instead of
// its target (the spell's own targeting restrictions, judged for the
// caster: hexproof, protection, its zone). The spell itself is never one
// (CR 115.5). Cards in a hand or a library are hidden; no instant or sorcery
// targets one. A spell that has left the stack, or no longer has its single
// target, makes no copy.
func CopySpellForEachOtherObjectItCouldTarget(g *game.Game, caster, source, spellID uuid.UUID, name string) {
	if !SpellHasASingleTarget(g, spellID) {
		return
	}
	sole, ok := g.StackItemSoleTargetForEffect(spellID)
	if !ok {
		return
	}
	var tos []uuid.UUID
	seen := map[uuid.UUID]bool{sole.ID: true, spellID: true}
	consider := func(id uuid.UUID) {
		if id == uuid.Nil || seen[id] {
			return
		}
		seen[id] = true
		if g.SpellCouldTargetInsteadForEffect(spellID, caster, sole.ID, id) {
			tos = append(tos, id)
		}
	}
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			consider(p.ID)
		}
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		consider(c.InstanceID)
	}
	if g.Stack != nil {
		for _, c := range g.Stack.Cards {
			if it := g.StackItemForEffect(c.InstanceID); it != nil && it.Kind == game.StackItemSpell {
				consider(c.InstanceID)
			}
		}
	}
	for _, p := range g.Seats {
		if p != nil && p.Graveyard != nil {
			for _, c := range p.Graveyard.Cards {
				consider(c.InstanceID)
			}
		}
	}
	if g.Exile != nil {
		for _, c := range g.Exile.Cards {
			consider(c.InstanceID)
		}
	}
	if len(tos) == 0 {
		return
	}
	carry := append([]uuid.UUID{spellID, sole.ID}, tos...)
	copyForEachNextOrLast(g, caster, source, name, carry, 0)
}
