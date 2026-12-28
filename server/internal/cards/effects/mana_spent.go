package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mana_spent.go — the catalog-side vocabulary for #761's record of
// what mana paid for a spell: converge (CR 207.2c), sunburst (CR
// 702.44), adamant (CR 207.2c) and "if no mana was spent to cast it".
//
// Each of these is one read of game.PaidCost through effects.Context,
// and each is written once here rather than per card. A card file says
// what the card says — ctx.ColorsSpentCount(), AdamantSpent("R", 3) —
// and never reaches for the record itself.
//
// Sunburst is the one that is NOT here. CR 702.44a is an "enters with
// counters" keyword, so since ADR 0109 §11 (#1552) a card declares it
// as one — PrintedKeywords: []string{game.KeywordSunburst} — and the
// engine counts its instances on the resolving spell and reads the
// paid-cost record off the stack item while the CR 614 entry window is
// open (game/enter_as_copy_static.go, ownEntryCountersLocked). A spell can be
// GIVEN sunburst (ThatSpellGains, Lux Artillery) the same way.
//
// The one rule they all inherit, from ADR 0068 §3: a payment the
// engine WAIVED (an insufficient permissive pool or Cast anyway) answers
// "unknown", and every reader here takes unknown as the weaker
// answer. Since #3844 the pool still pays its share, so converge
// counts the colours that left the pool, adamant turns on only when
// the pool alone paid enough, and "if no mana was spent" is false.
// None of these helpers has to say so; PaidCost already does.

// AdamantSpent is adamant's condition (CR 207.2c): "if at least three
// <colour> mana was spent to cast this spell". An ability word, so the
// counting lives on each card — this is the shared reading of it.
//
// False for a payment the engine waived, which is the
// weaker-than-printed direction: the spell does the printed thing and
// not the bonus.
func AdamantSpent(ctx *Context, color string, n int) bool {
	return ctx.ManaSpentOfColor(color) >= n
}

// NoManaWasSpentToCast reports "if no mana was spent to cast it" for a
// spell already on the stack — the read a CAST TRIGGER makes, where
// the trigger's source is some other permanent (Vexing Bauble) and the
// spell is named by the event.
//
// For a spell the stack item's ID IS the card's instance ID, so
// EventCast.CardID is the key. True only when the engine KNOWS nothing
// was spent: a cascade or "without paying its mana cost" free cast, a
// {0} alternative cost, or a copy of a spell (CR 707.10 — mana is not
// an object, so nothing was spent to cast the copy).
//
// An unrecorded cast answers FALSE. The player paid something the
// engine did not see; a punisher cannot treat that as a known zero.
//
// Read-only, and it runs under g.mu: a trigger's AppliesTo already
// does.
func NoManaWasSpentToCast(g *game.Game, spellID uuid.UUID) bool {
	return g.StackItemPaidForEffect(spellID).NoManaSpent()
}

// ProducedPerCounterRemoved is the produced-mana output for a mana
// ability that adds one mana per counter its cost removed —
// Mage-Ring Network's "Add {C} for each storage counter removed this
// way" is ProducedPerCounterRemoved("C") (#789).
//
// `color` is one colour letter ("C", "B"). The result is a count, not
// text (#3112): the engine caps it at game.MaxProducedMana before it
// builds anything and announces the cut, so a land holding a huge pile
// of counters cannot allocate a huge string. Removing nothing produces
// nothing, which is the printed behaviour of a variable removal that
// removed no counters — the land still taps.
func ProducedPerCounterRemoved(color string) func(*game.Game, uuid.UUID, uuid.UUID, game.PaidCost) game.ManaOutput {
	return ProducedPerCounterRemovedInAnyCombinationOf(color)
}

// ProducedPerCounterRemovedInAnyCombinationOf is ProducedPerCounterRemoved
// with a choice of colours for each mana: the Time Spiral storage lands'
// "Remove X storage counters from this land: Add X mana in any combination
// of {W} and/or {U}" is ProducedPerCounterRemovedInAnyCombinationOf("W", "U").
// Each of the X mana is picked independently from `colors` (#5596).
func ProducedPerCounterRemovedInAnyCombinationOf(colors ...string) func(*game.Game, uuid.UUID, uuid.UUID, game.PaidCost) game.ManaOutput {
	opts := append([]string(nil), colors...)
	return func(_ *game.Game, _, _ uuid.UUID, paid game.PaidCost) game.ManaOutput {
		return game.ManaOutput{Amount: game.ManaAmount{Options: opts, N: paid.CountersRemoved}}
	}
}
