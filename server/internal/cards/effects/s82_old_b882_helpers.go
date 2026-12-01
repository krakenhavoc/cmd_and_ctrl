package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b882_helpers.go — shared pieces of S82 OLD batch 882 (Legends, #5639).

// OldB882EnergyTap is Energy Tap's whole effect: "Tap target untapped creature
// you control. If you do, add an amount of {C} equal to that creature's mana
// value." The target is tapped only while it is still a legal, untapped
// creature as the spell resolves (CR 608.2b); the mana is its mana value as it
// is now, and nothing is added when it could not be tapped.
func OldB882EnergyTap(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	c, found := ctx.Game.LookupCardForEffect(id)
	if !found || c.Tapped || !OnBattlefield(ctx.Game, id) {
		return nil
	}
	if err := (TapTarget{Target: id}).Apply(ctx); err != nil {
		return err
	}
	if n := c.ManaValue(); n > 0 {
		return AddMana{Amount: ManaN(n, "C")}.Apply(ctx)
	}
	return nil
}

// OldB882TapAllLegendaryCreatures is "When this artifact enters, tap all
// legendary creatures" (Arena of the Ancients): every legendary creature on the
// battlefield, whoever controls it, as the ability resolves.
func OldB882TapAllLegendaryCreatures(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, And(Creature(), Legendary())) {
		ids = append(ids, c.InstanceID)
	}
	return TapEach(ctx, ids)
}

// OldB882EntersSacrificingUntappedForests is Wood Elemental's "As this creature
// enters, sacrifice any number of untapped Forests. Its power and toughness are
// each equal to the number of Forests sacrificed as it entered": Dracoplasm's
// as-enters sacrifice (DracoplasmEntersSacrificing) over untapped Forests,
// with a Then that sets the entering creature's power and toughness to the
// number of Forests that really left. Sacrificing none is a legal answer.
func OldB882EntersSacrificingUntappedForests(name string) game.ReplacementEffect {
	r := entersOnlyIf(name,
		name+" — sacrifice any number of untapped Forests as it enters.",
		&game.EntryCardChoice{
			Action:    game.EntryCardSacrifice,
			Matches:   func(c game.Card) bool { return c.IsLand() && c.HasSubtypeWord("Forest") && !c.Tapped },
			AnyNumber: true,
			Then: func(_ *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
				ev.EntersWithBasePT = true
				ev.EntersBasePower, ev.EntersBaseToughness = len(picked), len(picked)
				return nil
			},
		})
	r.Replace = nil
	r.RowLabel = "As this creature enters, sacrifice any number of untapped Forests; its power and toughness are each equal to the number sacrificed."
	return r
}

// OldB882SacrificeThisUnlessYouSacrificeTwoSwamps is "When this creature enters,
// sacrifice it unless you sacrifice two Swamps" (Mold Demon): with fewer than
// two Swamps the creature is sacrificed outright; otherwise its controller
// chooses between the two Swamps and the creature. Both are real choices, so
// the step cannot pass unanswered. A Swamp is a land with the subtype, so a
// Swamp an effect has made is one (CR 305.7).
func OldB882SacrificeThisUnlessYouSacrificeTwoSwamps(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if len(PermanentsControlledByMatching(g, item.Controller, Subtype("Swamp"))) < 2 {
			return SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
		}
		return PickOption{
			Question: name + " — sacrifice two Swamps, or sacrifice " + name,
			Options: []game.ChoiceOption{
				{Label: "Sacrifice two Swamps"},
				{Label: "Sacrifice " + name},
			},
			ThenKey: oldB882TwoSwampsOrThis,
		}.Apply(ctx)
	}
}

var oldB882TwoSwampsOrThis = OptionPickThen("option-pick/old-b882-two-swamps-or-this", func(ctx *Context, r game.OptionPicked) error {
	if r.Index != 0 {
		return SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
	}
	return ChoosePermanents{
		Question: "Sacrifice two Swamps",
		Keyed:    oldB882TwoSwamps,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			return PermanentsControlledByMatching(g, of, Subtype("Swamp")), 2, 2
		},
	}.Apply(ctx)
})

var oldB882TwoSwamps = RegisterPermanentsPick("prompt-run/old-b882-two-swamps", PermanentsDef{Sacrifice: true})

// OldB882BrineHagDies is "When this creature dies, the base power and toughness
// of each creature that dealt damage to it this turn become 0/2. (This effect
// lasts indefinitely.)" The dealers are read from the turn's damage record as
// the Hag that has just died (CR 400.7); each that is still the same creature on
// the battlefield has its base power and toughness set until it leaves.
func OldB882BrineHagDies(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, ref := range g.DamageDealersToPermanentThisTurnForEffect(item.SourceCardID) {
		c, ok := g.LookupCardForEffect(ref.ID)
		if !ok || c.ObjectEpoch != ref.Epoch || !OnBattlefield(g, ref.ID) || !c.IsCreature() {
			continue
		}
		if err := (ScopedEffectFor{
			Target:   ref.ID,
			Mods:     game.SetBasePTMods(0, 2),
			Duration: game.IndefiniteDuration(),
			Label:    "Brine Hag — base power and toughness become 0/2",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// OldB882ExileThisWhenItDies is "When this creature dies, exile it" (Cyclopean
// Mummy): the card that died, while it is still that object in a graveyard.
func OldB882ExileThisWhenItDies(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := NewContext(g, item)
	dead := item.Trigger.Event.CardID
	if !DiedCardStillInGraveyard(ctx, dead) {
		return nil
	}
	return ExileTarget{Target: dead}.Apply(ctx)
}
