package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8741.go — end-step closures from #8741 (the trig105
// audit) as Do steps that declare their footprints, so a batch they sit
// in with items that touch none of what they touch no longer asks for an
// order. Each does what the closure it replaces did.

// UntapCounteredPermanentsYouControl is "untap each permanent you control
// with a counter on it" (Xolatoyac, the Smiling Flood): the permanents
// are read as the item resolves, and a counter of any kind counts.
//
// Its footprint is game.FootprintUntapCounteredYouControl.
type UntapCounteredPermanentsYouControl struct{}

func (UntapCounteredPermanentsYouControl) Apply(ctx *Context) error {
	counted := B64HasAnyCounter()
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller != ctx.Controller() || !c.Tapped || !counted(ctx.Game, ctx.Controller(), c) {
			continue
		}
		if err := ctx.Game.UntapTargetForEffect(c.InstanceID); err != nil {
			return err
		}
	}
	return nil
}

func (UntapCounteredPermanentsYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapCounteredYouControl}, true
}

// CreateTokensForEachNontokenDeathThisTurn is "create a <template> token
// for each nontoken creature that died this turn" (Gadrak, the
// Crown-Scourge): the table-wide tally (TurnTally.NontokenCreaturesDied)
// as the item resolves. None creates nothing.
//
// Its footprint is the token step's, counted off that tally
// (FootprintStep.AmountFromNontokenDeaths).
type CreateTokensForEachNontokenDeathThisTurn struct {
	Template game.Card
}

func (s CreateTokensForEachNontokenDeathThisTurn) Apply(ctx *Context) error {
	n := ctx.Game.TurnTally.NontokenCreaturesDied
	if n <= 0 {
		return nil
	}
	return CreateToken{Template: s.Template, N: n}.Apply(ctx)
}

func (s CreateTokensForEachNontokenDeathThisTurn) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 0, s.Template)
	step.AmountFromNontokenDeaths = true
	return step, s.Template.Name != ""
}

// ReturnChosenGraveyardCardsToHand is "return [up to N] target cards from
// your graveyard to your hand" (Spawnbed Protector): each chosen card
// still legal as the item resolves (CR 608.2b) and still in a graveyard.
//
// Its footprint is game.FootprintReturnToHandTargets, and the row needs a
// declared target clause to choose from.
type ReturnChosenGraveyardCardsToHand struct{}

func (ReturnChosenGraveyardCardsToHand) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := ctx.Game.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if err := (ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (ReturnChosenGraveyardCardsToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnToHandTargets}, true
}

// CountersForLifeGainedOnClause is "put a number of +1/+1 counters on
// target creature equal to the amount of life you gained this turn"
// (Betor, Ancestor's Voice), for the creature chosen for clause Slot. The
// life is counted as the item resolves, so life gained in response
// counts; none puts no counters.
//
// Its footprint is game.FootprintCounterOnTargets, counted off the
// controller's gains (FootprintStep.AmountFromLifeGained). It describes
// every chosen target on the battlefield, so the row's other clauses must
// choose elsewhere to be described exactly.
type CountersForLifeGainedOnClause struct {
	Slot int
}

func (s CountersForLifeGainedOnClause) Apply(ctx *Context) error {
	t, ok := ctx.ClauseTarget(s.Slot)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	gained := B15LifeGainedThisTurn(ctx.Game, ctx.Controller())
	if gained <= 0 {
		return nil
	}
	return AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: gained}.Apply(ctx)
}

func (CountersForLifeGainedOnClause) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, Counter: game.CounterPlusOne, AmountFromLifeGained: true}, true
}

// ReanimateClause is "return target creature card from your graveyard to
// the battlefield" (Betor, Ancestor's Voice), for the card chosen for
// clause Slot: it enters under its owner's control.
//
// Its footprint is game.FootprintReturnFromGraveyard, which refuses a
// card that does anything as it enters.
type ReanimateClause struct {
	Slot int
}

func (s ReanimateClause) Apply(ctx *Context) error {
	t, ok := ctx.ClauseTarget(s.Slot)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield}.Apply(ctx)
}

func (ReanimateClause) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnFromGraveyard}, true
}
