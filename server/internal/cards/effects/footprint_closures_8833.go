package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8833.go — "whenever a player casts a spell"
// effects as Do steps that declare a footprint (#8833).

// ByCast is a step whose number comes off the triggering spell or the
// turn's casts: "you gain 1 life for each spell you've cast this turn"
// is ByCast{Amount: game.CastAmountSpellsYouCast, Make: func(n int)
// Applier { return GainLife{Amount: n} }} (Aetherflux Reservoir). The
// number is read as the item resolves, and 0 does nothing.
//
// Its footprint is Make(1)'s, scaled by the amount (game.CastAmount). It
// has one only when Make's own footprint scales with n: in its N, or in
// the size of an X/X token (Shark Typhoon). Make must build nothing but
// its step.
type ByCast struct {
	Amount game.CastAmount
	Make   func(n int) Applier
}

func (s ByCast) Apply(ctx *Context) error {
	n, ok := ctx.Game.CastAmountForEffect(ctx.Item, s.Amount)
	if !ok || n <= 0 || s.Make == nil {
		return nil
	}
	return s.Make(n).Apply(ctx)
}

func (s ByCast) footprints() ([]game.FootprintStep, bool) {
	if s.Make == nil || s.Amount == "" {
		return nil, false
	}
	var by [4][]game.FootprintStep
	for n := 1; n < len(by); n++ {
		fp, ok := StepFootprints(s.Make(n))
		if !ok || len(fp) == 0 || len(fp) != len(by[1]) && n > 1 {
			return nil, false
		}
		by[n] = fp
	}
	out := append([]game.FootprintStep(nil), by[1]...)
	scaled := false
	for i := range out {
		one, two, three := by[1][i], by[2][i], by[3][i]
		if one.Kind != two.Kind || one.Kind != three.Kind {
			return nil, false
		}
		switch {
		case one.N > 0 && two.N == 2*one.N && three.N == 3*one.N:
			out[i].AmountFromCast = s.Amount
			scaled = true
		case one.N != two.N || one.N != three.N:
			return nil, false
		case one.Kind == game.FootprintCreateToken && one.TokenPower == 1 && two.TokenPower == 2 && three.TokenPower == 3:
			out[i].TokenSizeFromCast = s.Amount
			scaled = true
		}
	}
	return out, scaled
}

// TriggeringSpellMVAtLeast is "if that spell's mana value is N or
// greater", a rider on a cast trigger (Prismari Pianist). Nothing a
// described step does changes a spell's mana value, so its footprint
// reads nothing the check has to order.
type TriggeringSpellMVAtLeast struct{ N int }

func (c TriggeringSpellMVAtLeast) Holds(ctx *Context) bool {
	mv, ok := ctx.Game.CastAmountForEffect(ctx.Item, game.CastAmountManaValue)
	return ok && mv >= c.N
}

func (c TriggeringSpellMVAtLeast) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondTriggeringSpell, c.N), true
}

// DamageTheCaster is "<this> deals N damage to that player", who cast the
// triggering spell (Pyrostatic Pillar).
type DamageTheCaster struct{ N int }

func (s DamageTheCaster) Apply(ctx *Context) error {
	return ScgB1DamageThatPlayer(s.N)(ctx.Game, ctx.Item)
}

func (s DamageTheCaster) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageCaster, N: s.N}, s.N > 0
}

// TheCasterLosesLife is "that player loses N life", for the player who
// cast the triggering spell (Soot Imp).
type TheCasterLosesLife struct{ N int }

func (s TheCasterLosesLife) Apply(ctx *Context) error {
	if s.N <= 0 || ctx.Item == nil || ctx.Item.Trigger == nil || ctx.Item.Trigger.Event.Actor == uuid.Nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Item.SourceCardID, ctx.Item.Trigger.Event.Actor, -s.N)
}

func (s TheCasterLosesLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCasterLosesLife, N: s.N}, s.N > 0
}

// TheTargetGetsUntilEOT is "target creature gets +Power/+Toughness [and
// gains Keywords] until end of turn": the first card target still legal
// as the item resolves (CR 608.2b), and nothing when none is. Restrict
// adds "and can't block" and the like. Its footprint needs a pump that is
// not negative: a creature a -N toughness could kill is left undescribed.
type TheTargetGetsUntilEOT struct {
	Power, Toughness int
	Keywords         []string
	Restrict         game.Restriction
	Label            string
}

func (s TheTargetGetsUntilEOT) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if s.Power != 0 || s.Toughness != 0 {
		if err := (BoostUntilEOT{Target: id, Power: s.Power, Toughness: s.Toughness, Label: s.Label}).Apply(ctx); err != nil {
			return err
		}
	}
	if len(s.Keywords) > 0 {
		if err := (GrantKeywordUntilEOT{Target: id, Keywords: s.Keywords, Label: s.Label}).Apply(ctx); err != nil {
			return err
		}
	}
	if s.Restrict != 0 {
		return RestrictUntilEOT{Target: id, Restrictions: s.Restrict, Label: s.Label}.Apply(ctx)
	}
	return nil
}

func (s TheTargetGetsUntilEOT) footprints() ([]game.FootprintStep, bool) {
	if s.Power < 0 || s.Toughness < 0 {
		return nil, false
	}
	var out []game.FootprintStep
	if n := max(s.Power, s.Toughness); n > 0 {
		out = append(out, game.FootprintStep{Kind: game.FootprintPumpTargets, N: n})
	}
	if len(s.Keywords) > 0 || s.Restrict != 0 {
		out = append(out, game.FootprintStep{Kind: game.FootprintAlterTargets,
			PlainKeywords: s.Restrict == 0 && game.PlainDamageKeywords(s.Keywords)})
	}
	return out, len(out) > 0
}

// UntapChosenTarget is "untap target <permanent>", the first card target
// still legal as the item resolves.
type UntapChosenTarget struct{}

func (UntapChosenTarget) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return UntapTarget{Target: id}.Apply(ctx)
}

func (UntapChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapTargets}, true
}

// TapChosenTarget is "tap target <permanent>", the first card target still
// legal as the item resolves.
type TapChosenTarget struct{}

func (TapChosenTarget) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return TapTarget{Target: id}.Apply(ctx)
}

func (TapChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapTargets}, true
}

// TapOrUntapChosenTarget is "tap or untap target permanent" (Merrow
// Reejerey, #8838), chosen as the item resolves.
type TapOrUntapChosenTarget struct{ CardName string }

func (s TapOrUntapChosenTarget) Apply(ctx *Context) error {
	return B38TapOrUntapTarget(s.CardName)(ctx.Game, ctx.Item)
}

func (s TapOrUntapChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapOrUntapTargets}, true
}

// TheTargetLosesAllAbilitiesUntilEOT is "target creature loses all
// abilities and has base power and toughness Power/Toughness until end of
// turn" (Warkite Marauder, #8838).
type TheTargetLosesAllAbilitiesUntilEOT struct {
	Power, Toughness int
	Label            string
}

func (s TheTargetLosesAllAbilitiesUntilEOT) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return UntilEndOfTurn(ctx, id, nil, s.Label,
		append([]game.Mod{game.LoseAllAbilitiesMod()}, game.SetBasePTMods(s.Power, s.Toughness)...)...)
}

func (s TheTargetLosesAllAbilitiesUntilEOT) footprints() ([]game.FootprintStep, bool) {
	base, ok := TargetHasBasePTUntilEOT(s).Footprint()
	return []game.FootprintStep{{Kind: game.FootprintAlterTargets}, base}, ok
}

// TypeCounterOnTheTargets puts one Kind counter on each of the item's
// targets still legal, where the counter gives its permanent types: a
// flood counter's Island (Xolatoyac, #8838), through CardName's record,
// or an everything counter's every type (Omo), through Omo's own static.
type TypeCounterOnTheTargets struct{ Kind, CardName string }

func (s TypeCounterOnTheTargets) Apply(ctx *Context) error {
	if s.Kind == "flood" {
		return FloodTargetLand(ctx, s.CardName)
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: s.Kind, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s TypeCounterOnTheTargets) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintCounterOnTargets, N: 1, Counter: s.Kind},
		{Kind: game.FootprintGrantTargets},
	}, s.Kind != ""
}

// UntapNonlandPermanentsYouControl is "untap all nonland permanents you
// control" (Paradox Engine).
type UntapNonlandPermanentsYouControl struct{}

func (UntapNonlandPermanentsYouControl) Apply(ctx *Context) error {
	return B16UntapAllYouControlMatching(ctx, ctx.Controller(), func(c game.Card) bool { return !c.IsLand() })
}

func (UntapNonlandPermanentsYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapNonlandYouControl}, true
}

// Loot is "draw Draw cards, then discard a card" (Gale, Temporal
// Conduit). As a "you may" row's step it is the whole "yes".
type Loot struct{ Draw int }

func (s Loot) Apply(ctx *Context) error {
	return DrawThenDiscard(ctx.Game, ctx.Controller(), ctx.Source(), s.Draw, 1, "")
}

func (s Loot) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLoot, N: s.Draw}, s.Draw > 0
}

// RemoveFromThis is "remove a <Kind> counter from this <permanent>"
// (Magmaroth): RemoveACounterFromThis as a step.
type RemoveFromThis struct{ Kind string }

func (s RemoveFromThis) Apply(ctx *Context) error {
	return RemoveACounterFromThis(s.Kind)(ctx.Game, ctx.Item)
}

func (s RemoveFromThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintRemoveCounterFromSource, N: 1, Counter: s.Kind}, s.Kind != ""
}

// SacrificeThisPermanent is "sacrifice this creature" (Illusory Demon),
// while it is still the object that triggered (CR 400.7).
type SacrificeThisPermanent struct{}

func (SacrificeThisPermanent) Apply(ctx *Context) error { return SacrificeThisIfStillHere(ctx) }

func (SacrificeThisPermanent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSacrificeSource}, true
}

// ReturnThisToHand is "return this creature to its owner's hand"
// (Jackalope Herd), while it is still the object that triggered.
type ReturnThisToHand struct{}

func (ReturnThisToHand) Apply(ctx *Context) error {
	return S82OldB744ReturnThisToHand(ctx.Game, ctx.Item)
}

func (ReturnThisToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnSourceToHand}, true
}

// TapThis is "tap this creature" (Ogre Recluse).
type TapThis struct{}

func (TapThis) Apply(ctx *Context) error { return TapTarget{Target: ctx.Source()}.Apply(ctx) }

func (TapThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapSource}, true
}

// ReturnChosenTargetToHand is "return target permanent to its owner's
// hand" (Tidespout Tyrant): the first card target still legal as the item
// resolves (CR 608.2b).
type ReturnChosenTargetToHand struct{}

func (ReturnChosenTargetToHand) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return BounceToHand{Target: id}.Apply(ctx)
}

func (ReturnChosenTargetToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnToHandTargets}, true
}
