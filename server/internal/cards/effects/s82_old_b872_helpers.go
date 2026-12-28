package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b872_helpers.go — shared pieces of S82 OLD batch 872 (Legends pump
// and combat tricks, #5639): Beasts of Bogardan, Great Defender, Rabid Wombat
// and Gabriel Angelfire.

// OldB872NontokenWhite matches a nontoken permanent that is white.
func OldB872NontokenWhite() CardPredicate {
	white := OfColor("W")
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		return !c.IsToken() && white(g, caster, c)
	}
}

// OldB872PumpSelfWhileOpponentControls is "This creature gets +P/+T as long as an
// opponent controls a <pred> permanent" (Beasts of Bogardan): a layer 7c modify
// on the source, the condition read on every recompute.
func OldB872PumpSelfWhileOpponentControls(pred CardPredicate, power, toughness int, label string) game.StaticAbility {
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID && OldB828OpponentControlsA(g, source, pred)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// OldB872PumpPerAttachedAura is "This creature gets +P/+T for each Aura attached to
// it" (Rabid Wombat): a layer 7c modify counted on every recompute, whoever
// controls each Aura.
func OldB872PumpPerAttachedAura(power, toughness int, label string) game.StaticAbility {
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *game.Characteristic, target *game.Card, g *game.Game, _ *game.Card) {
			n := B18AurasAttachedTo(g, target.Controller, target.InstanceID)
			c.Power += power * n
			c.Toughness += toughness * n
		},
	}
}

// OldB872GreatDefender is "Target creature gets +0/+X until end of turn, where X
// is its mana value": X is read as the spell resolves.
func OldB872GreatDefender(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return ToughnessByManaValueUntilEOT(ctx, id)
}

// oldB872GabrielKeywords are Gabriel Angelfire's four options in their printed
// order.
var oldB872GabrielKeywords = []string{"flying", "first strike", "trample", "rampage 3"}

// OldB872GabrielUpkeep is "choose flying, first strike, trample, or rampage 3.
// Gabriel Angelfire gains that ability until your next upkeep": its controller
// picks as the trigger resolves, and the grant lasts until the beginning of their
// next upkeep.
func OldB872GabrielUpkeep(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	return PickOption{
		Question: "Gabriel Angelfire — choose flying, first strike, trample, or rampage 3",
		Options:  []game.ChoiceOption{{Label: "Flying"}, {Label: "First strike"}, {Label: "Trample"}, {Label: "Rampage 3"}},
		ThenKey:  oldB872GabrielChosen,
		Carry:    []uuid.UUID{item.SourceCardID},
	}.Apply(NewContext(g, item))
}

// oldB872GabrielChosen grants the chosen ability to Gabriel until its controller's
// next upkeep, if it is still on the battlefield. An on-disk key: never renamed,
// never reused.
var oldB872GabrielChosen = OptionPickThen("option-pick/s82-old-b872-gabriel-angelfire-ability", func(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) != 1 || r.Index < 0 || r.Index >= len(oldB872GabrielKeywords) {
		return nil
	}
	if !OnBattlefield(ctx.Game, r.Carry[0]) {
		return nil
	}
	kw := oldB872GabrielKeywords[r.Index]
	return ScopedEffectFor{
		Target:   r.Carry[0],
		Mods:     []game.Mod{game.AddKeywordsMod(kw)},
		Duration: DurationUntilYourNextUpkeep(ctx, ctx.Controller()),
		Label:    "Gabriel Angelfire — gains " + kw + " until your next upkeep",
	}.Apply(ctx)
})
