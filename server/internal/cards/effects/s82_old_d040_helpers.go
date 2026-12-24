package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d040_helpers.go — shared pieces of the Onslaught cards in gap batch
// d040 (#5610, S82): the Crowns' sacrifice ability, Convalescent Care's
// condition and Custody Battle's tax.

// OldD040LifeAtMostFive is Convalescent Care's intervening "if": you have 5 or
// less life.
func OldD040LifeAtMostFive(g *game.Game, you uuid.UUID) bool {
	p := g.PlayerByIDForEffect(you)
	return p != nil && p.Life <= 5
}

// OldD040CrownSacrifice is the Crowns' "Sacrifice this Aura: Enchanted creature
// and other creatures that share a creature type with it get <+P/+T> and gain
// <keywords> until end of turn". The enchanted creature is the one the Aura was
// attached to as it left (CR 608.2h); the set is fixed as the ability resolves
// (CR 611.2c) and is that creature plus every creature on the battlefield that
// shares a creature type with it (changelings included, game.SharesCreatureType).
// A host that has left the battlefield gives nothing.
func OldD040CrownSacrifice(label string, power, toughness int, keywords ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		host, ok := EnchantedCreatureAsItResolves(ctx)
		if !ok || !OnBattlefield(g, host) {
			return nil
		}
		hostCard, ok := g.LookupCardForEffect(host)
		if !ok {
			return nil
		}
		match := func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.IsCreature() && (c.InstanceID == host || game.SharesCreatureType(&hostCard, &c))
		}
		if power != 0 || toughness != 0 {
			if err := (BoostUntilEOT{Match: match, Power: power, Toughness: toughness, Label: label}).Apply(ctx); err != nil {
				return err
			}
		}
		if len(keywords) > 0 {
			return GrantKeywordUntilEOT{Match: match, Keywords: keywords, Label: label}.Apply(ctx)
		}
		return nil
	}
}

// OldD040SacrificeALandOrOpponentGainsControl is Custody Battle's granted upkeep
// trigger body: "target opponent gains control of this creature unless you
// sacrifice a land". The creature's controller sacrifices a land of their
// choice, or the targeted opponent takes the creature for good (CR 611.2a). With
// no land to sacrifice, the opponent takes it. The creature is the trigger's
// source, so a creature that has left, or come back as a new object, is not
// handed over (CR 400.7).
func OldD040SacrificeALandOrOpponentGainsControl(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		opp, ok := FirstLegalPlayerTarget(ctx)
		if !ok || !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		if len(PermanentsControlledByMatching(g, item.Controller, Land())) == 0 {
			return oldD040HandOver(ctx, name, opp)
		}
		return PickOption{
			Question: name + " — sacrifice a land, or the target opponent gains control of this creature",
			Options: []game.ChoiceOption{
				// #7496: what each branch gives up, so that a bot can
				// weigh the land against the creature (the source).
				{Label: "Sacrifice a land", Sacrifices: "land"},
				{Label: "Target opponent gains control", GivesSourceTo: opp},
			},
			ThenKey: oldD040SacrificeALandOrHandOver,
			Carry:   []uuid.UUID{opp},
			Words:   []string{name},
		}.Apply(ctx)
	}
}

// oldD040SacrificeALandOrHandOver answers the choice: index 0 asks the
// controller for a land, anything else hands the creature over. An on-disk key.
var oldD040SacrificeALandOrHandOver = OptionPickThen("option-pick/custody-battle-sacrifice-a-land-or-give-control", func(ctx *Context, r game.OptionPicked) error {
	name := "this creature"
	if len(r.Words) > 0 {
		name = r.Words[0]
	}
	if r.Index == 0 {
		return SacrificeChoice{
			Player:     ctx.Controller(),
			Candidates: PermanentsControlledByMatching(ctx.Game, ctx.Controller(), Land()),
			Question:   name + " — sacrifice a land",
		}.Apply(ctx)
	}
	if len(r.Carry) == 0 {
		return nil
	}
	return oldD040HandOver(ctx, name, r.Carry[0])
})

// oldD040HandOver gives the source creature to `opp` for good.
func oldD040HandOver(ctx *Context, name string, opp uuid.UUID) error {
	if !OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	return GainControl{
		Target:     ctx.Source(),
		Controller: opp,
		Duration:   game.IndefiniteDuration(),
		Label:      name + " — target opponent gains control of it",
	}.Apply(ctx)
}
