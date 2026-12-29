package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TheEnteredGainsUntilEOT is "it gains <keywords> until end of turn" on a
// "whenever another creature you control enters" row (Rapid Augmenter's
// haste, #8128): a layer-6 record pinned to the permanent whose entering
// triggered the item, if it is still that object on the battlefield (CR
// 400.7). An item with no entering object, or one that left, does
// nothing.
//
// Its footprint (game.FootprintKeywordOnSubject) writes that object and
// nothing else: registering the record emits no event.
type TheEnteredGainsUntilEOT struct {
	Keywords []string
	Label    string
}

func (s TheEnteredGainsUntilEOT) Apply(ctx *Context) error {
	item := ctx.Item
	if len(s.Keywords) == 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventETB {
		return nil
	}
	id := item.Trigger.Event.CardID
	if o := item.Trigger.Object; o != nil {
		c, ok := ctx.Game.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			return nil
		}
		id = o.ID
	}
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	return GrantKeywordUntilEOT{Target: id, Keywords: s.Keywords, Label: s.Label}.Apply(ctx)
}

// Footprint: a write of the entering object; a row with no keyword or
// label declares none.
func (s TheEnteredGainsUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintKeywordOnSubject, PlainKeywords: game.PlainDamageKeywords(s.Keywords)}, len(s.Keywords) > 0 && s.Label != ""
}

// CounterOnTheEntered is "put N <kind> counters on it" on a "whenever a
// creature you control enters" row (Good-Fortune Unicorn, The Great
// Henge, #8439): the counters go on the permanent whose entering
// triggered the item, if it is still that object on the battlefield (CR
// 400.7), as TheEnteredGainsUntilEOT finds it. An item with no entering
// object, or one that left, does nothing.
//
// Its footprint (game.FootprintCounterOnSubject) writes that object and
// emits a counter being put.
type CounterOnTheEntered struct {
	Kind string
	N    int
}

func (s CounterOnTheEntered) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || s.Kind == "" || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventETB {
		return nil
	}
	id := item.Trigger.Event.CardID
	if o := item.Trigger.Object; o != nil {
		c, ok := ctx.Game.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			return nil
		}
		id = o.ID
	}
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	return AddCounter{Target: id, Kind: s.Kind, N: s.N}.Apply(ctx)
}

// Footprint: counters on the entering object; a row with no counter
// declares none.
func (s CounterOnTheEntered) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnSubject, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// UntapTheEntered is "untap it" on a "whenever a permanent you control
// enters tapped" row (Amulet of Vigor, #8538): the permanent whose
// entering triggered the item is untapped, if it is still that object on
// the battlefield (CR 400.7) and still tapped, as TheEnteredGainsUntilEOT
// finds it. An item with no entering object, or one that left, does
// nothing.
//
// Its footprint (game.FootprintUntapSubject) writes that object and
// emits an untap.
type UntapTheEntered struct{}

func (s UntapTheEntered) Apply(ctx *Context) error {
	item := ctx.Item
	if item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventETB {
		return nil
	}
	id := item.Trigger.Event.CardID
	if o := item.Trigger.Object; o != nil {
		c, ok := ctx.Game.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			return nil
		}
		id = o.ID
	}
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	if c, ok := ctx.Game.LookupCardForEffect(id); !ok || !c.Tapped {
		return nil
	}
	return UntapTarget{Target: id}.Apply(ctx)
}

// Footprint: an untap of the entering object.
func (s UntapTheEntered) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapSubject}, true
}

// TheAttackerGainsUntilEOT is "it gains <keywords> until end of turn" on
// a "whenever a creature attacks" row that the engine announces once per
// declared attacker (Frontier Warmonger's "those creatures gain menace
// until end of turn", #8579): a layer-6 record on the attacker the
// triggering EventAttack names, if it is still on the battlefield. An
// item with no attack event does nothing.
//
// Its footprint (game.FootprintKeywordOnSubject on an attack) writes that
// attacker and nothing else: registering the record emits no event.
type TheAttackerGainsUntilEOT struct {
	Keywords []string
	Label    string
	// Lone is set on an "attacks alone" row (AlaB1LoneAttackerGains,
	// #8693): its footprint names the keywords, so a grant of combat-only
	// ones is read as #8089's keyword grants are and commutes with a pump
	// or a +1/+1 counter of the same attacker (exalted's).
	Lone bool
}

func (s TheAttackerGainsUntilEOT) Apply(ctx *Context) error {
	item := ctx.Item
	if len(s.Keywords) == 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventAttack {
		return nil
	}
	id := item.Trigger.Event.CardID
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	return GrantKeywordUntilEOT{Target: id, Keywords: s.Keywords, Label: s.Label}.Apply(ctx)
}

// Footprint: a write of the attacker (on a Lone row, naming the keywords);
// a row with no keyword or label declares none.
func (s TheAttackerGainsUntilEOT) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintStep{Kind: game.FootprintKeywordOnSubject, PlainKeywords: game.PlainDamageKeywords(s.Keywords)}
	if s.Lone {
		step.Keywords = s.Keywords
	}
	return step, len(s.Keywords) > 0 && s.Label != ""
}
