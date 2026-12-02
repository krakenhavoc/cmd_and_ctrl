package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exile_with_counter_on_it.go — cards outside the battlefield that carry a
// counter (#6124): "exile target card … with a <kind> counter on it", and
// the target clause that reads the counter back, "target creature card in
// exile with a <kind> counter on it" (The Animus's memory counters).
//
// A counter on a card in exile stays on it until the card leaves exile
// (CR 122.2, 400.7): the card that leaves is a new object with none. The
// counter goes on once the exile has really happened, from the exile's own
// keyed tail, so a replacement that sends the card elsewhere (a commander
// its owner puts in the command zone, CR 903.9a) leaves it with no counter,
// and a table that stops to ask about the move is still a restore point.

// ExileWithCounterOnIt exiles Target and puts one Kind counter on it in
// exile. A Target that has already left the zone the effect read (CR
// 608.2b) or that does not reach exile gets nothing.
type ExileWithCounterOnIt struct {
	Target uuid.UUID
	// Kind is the counter's name: a game.KnownCardCounters entry such as
	// game.CounterMemory.
	Kind string
}

// Apply runs the exile, then the counter.
func (e ExileWithCounterOnIt) Apply(ctx *Context) error {
	t := WithCarry(ctx.ItemTail(exileWithCounterOnItTail), e.Target)
	t.Word = e.Kind
	return ExileTarget{Target: e.Target, ThenTail: t}.Apply(ctx)
}

// exileWithCounterOnItTail puts the counter named by the tail's Word on the
// carried card, if the exile put it there. An on-disk key: never renamed,
// never reused.
var exileWithCounterOnItTail = CardTail("exile/with-a-counter-on-it", func(ctx *Context, o game.TailOutcome) error {
	id := TailCarry0(o)
	if len(o.IDs) != 1 || o.IDs[0] != id || o.Tail.Word == "" {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return AddCounter{Target: id, Kind: o.Tail.Word, N: 1}.Apply(ctx)
})

// WithCounterOnIt is a CardPredicate for a card with at least one `kind`
// counter on it, in whatever zone it is read: "creature card in exile with
// a memory counter on it".
func WithCounterOnIt(kind string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.Counters[kind] > 0 }
}

// TargetCardInExileWithCounter is "target card in exile with a <kind>
// counter on it", narrowed further by preds (Creature() for "creature
// card"). Any player's card in exile qualifies. Like every exile clause it
// is judged again at resolution (CR 608.2b): a card that left exile in
// response, or came back as a new object with no counter, is no longer a
// legal target.
func TargetCardInExileWithCounter(label, kind string, preds ...CardPredicate) *game.TargetSpec {
	return TargetCardInExile(label, append([]CardPredicate{WithCounterOnIt(kind)}, preds...)...)
}
