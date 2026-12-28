package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_lifegain_8817.go — "whenever you gain life" closures from #8817
// as Do steps that declare their footprints, so a batch they sit in with
// items that touch none of what they touch no longer asks for an order.
// Each does what the closure it replaces did.

// CounterOnEachOfTypesYouControl is "put a +1/+1 counter on each <A>, <B>,
// and <C> you control" (Blech, Loafing Pest): every permanent the item's
// controller controls with one or more of Subtypes gets one counter,
// however many of them it has. The set is read as the item resolves, and
// the subtypes through the source's text (CR 612.2).
//
// Its footprint is game.FootprintCounterOnEachPermanentOfSubtypes.
type CounterOnEachOfTypesYouControl struct {
	Subtypes []string
}

func (s CounterOnEachOfTypesYouControl) Apply(ctx *Context) error {
	g := ctx.Game
	subtypes := ctx.TextSubtypes(s.Subtypes...)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != ctx.Controller() {
			continue
		}
		for _, sub := range subtypes {
			if c.HasSubtypeWord(sub) {
				ids = append(ids, c.InstanceID)
				break
			}
		}
	}
	group := ctx.AsGroupMember()
	for _, id := range ids {
		if !OnBattlefield(g, id) {
			continue
		}
		if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(group); err != nil {
			return err
		}
	}
	return nil
}

func (s CounterOnEachOfTypesYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnEachPermanentOfSubtypes, N: 1, Counter: game.CounterPlusOne, Subtypes: s.Subtypes}, len(s.Subtypes) > 0
}

// CounterThenKeywordsOnChosenTarget is "put N <kind> counters on target
// creature. It gains <keywords> until end of turn" (Spider-Man, Peter
// Parker): both on the first target still legal and on the battlefield as
// the item resolves (CR 608.2b). One step, not two, because the target's
// legality is read once.
//
// ThatMany is "put that many <kind> counters" instead (Cat Café, after a
// life gain): the triggering event's Amount, and N is unused.
//
// Its footprints are game.FootprintCounterOnTargets (AmountFromEvent for
// ThatMany) and game.FootprintGrantTargets with its Keywords.
type CounterThenKeywordsOnChosenTarget struct {
	Kind     string
	N        int
	ThatMany bool
	Keywords []string
	Label    string
}

func (s CounterThenKeywordsOnChosenTarget) Apply(ctx *Context) error {
	target := FirstLegalBattlefieldTarget(ctx)
	if target == uuid.Nil {
		return nil
	}
	n := s.N
	if s.ThatMany {
		n = ctx.Trigger().Event.Amount
	}
	if err := (AddCounter{Target: target, Kind: s.Kind, N: n}).Apply(ctx); err != nil {
		return err
	}
	return GrantKeywordUntilEOT{Target: target, Keywords: s.Keywords, Label: s.Label}.Apply(ctx)
}

func (s CounterThenKeywordsOnChosenTarget) footprints() ([]game.FootprintStep, bool) {
	counter := game.FootprintStep{Kind: game.FootprintCounterOnTargets, N: s.N, Counter: s.Kind}
	if s.ThatMany {
		counter = game.FootprintStep{Kind: game.FootprintCounterOnTargets, AmountFromEvent: true, Counter: s.Kind}
	}
	return []game.FootprintStep{
		counter,
		{Kind: game.FootprintGrantTargets, Keywords: s.Keywords},
	}, (s.N > 0 || s.ThatMany) && s.Kind != "" && len(s.Keywords) > 0
}

// CounterOnEachChosenTarget is "put N <kind> counters on each of them" for
// the item's chosen targets (Heroic Feast): each still legal as its
// counters would go on.
//
// Its footprint is game.FootprintCounterOnTargets, which writes every
// chosen target on the battlefield.
type CounterOnEachChosenTarget struct {
	Kind string
	N    int
}

func (s CounterOnEachChosenTarget) Apply(ctx *Context) error {
	for _, t := range ctx.Item.Targets {
		if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: s.Kind, N: s.N}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s CounterOnEachChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// PlusCountersOnChosenTargetByParty is "put N +1/+1 counters on target
// creature. If you have a full party, put FullParty +1/+1 counters on that
// creature instead" (The Destined White Mage). The party is counted as the
// item resolves (CR 700.8c).
//
// Its footprint is game.FootprintCounterOnTargets with FullPartyN.
type PlusCountersOnChosenTargetByParty struct {
	N, FullParty int
}

func (s PlusCountersOnChosenTargetByParty) Apply(ctx *Context) error {
	target, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	n := s.N
	if FinB9HasFullParty(ctx.Game, ctx.Controller()) {
		n = s.FullParty
	}
	return AddCounter{Target: target, Kind: game.CounterPlusOne, N: n}.Apply(ctx)
}

func (s PlusCountersOnChosenTargetByParty) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, N: s.N, FullPartyN: s.FullParty, Counter: game.CounterPlusOne}, s.N > 0 && s.FullParty > 0
}

// PrizePigCounter is the counter Prize Pig collects.
const PrizePigCounter = "ribbon"

// prizePigFull is the count at which Prize Pig's counters come off.
const prizePigFull = 3

// PrizePigRibbons is Prize Pig's whole trigger: as many ribbon counters on
// it as the life gained, then, if it has three or more, all of them come
// off and it untaps. A Pig that has left the battlefield, or come back as a
// new object (CR 400.7), gets none and untaps nothing.
//
// Its footprint is game.FootprintCountersOnSourceThenUntap.
type PrizePigRibbons struct{}

func (PrizePigRibbons) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	return g.AddCounterByKeyedForEffect(uuid.Nil, item.SourceCardID, PrizePigCounter, item.Trigger.Event.Amount,
		ctx.ItemTail(prizePigCheckTail))
}

func (PrizePigRibbons) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCountersOnSourceThenUntap, N: prizePigFull, Counter: PrizePigCounter}, true
}

// prizePigCheckTail is the "Then if …" after the counters settle. An on-disk
// identity: never renamed, never reused.
var prizePigCheckTail = CardTail("then/prize-pig-ribbon-check", func(ctx *Context, _ game.TailOutcome) error {
	g, id := ctx.Game, ctx.Source()
	if !OnBattlefield(g, id) || SourceIsNewObject(g, ctx.Item) {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	n := c.Counters[PrizePigCounter]
	if n < prizePigFull {
		return nil
	}
	if err := g.AddCounterForEffect(id, PrizePigCounter, -n); err != nil {
		return err
	}
	return UntapTarget{Target: id}.Apply(ctx)
})
