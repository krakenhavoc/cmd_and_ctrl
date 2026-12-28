package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Context is the scoped API surface handed to a Spec's OnResolve /
// AsEnters callback. Wraps the Game (under write-lock held by the
// resolution path) and the stack item currently being resolved. An
// OnResolve that needs to read game state or mutate it goes through
// Context rather than through *game.Game directly, so the hard rule
// "primitives run under the already-held write lock; never call a
// public locking mutator" stays visible per method.
//
// NB: Go can't encode "locked context" at the type level. The
// guardrail is documentation + code review. A primitive that reaches
// into Context.Game and calls g.CastSpell (or any other public
// method that takes g.mu itself) will deadlock. Stay on the
// ForEffect methods declared in server/internal/game/effect_api.go.
type Context struct {
	// Game is the live game under resolution. Caller holds g.mu
	// write — read fields directly, mutate via *ForEffect methods.
	Game *game.Game

	// Item is the stack item being resolved (spell or ability).
	// Nil for AsEnters callbacks (which fire after the spell has
	// already resolved and routed to the battlefield).
	Item *game.StackItem

	// groupMember marks a Context the text reaches its permanents
	// through as members of a set ("each creature you control"), not
	// as "this" — so the #1432 new-object question is not asked of
	// them. Set only by asGroupMember (source_object_guard.go, #1463).
	groupMember bool

	// occurrence is the chosen bullet a ModeSteps body's steps belong
	// to, plus one (zero: not a bullet's steps). Set only by
	// bulletContext (do_walk.go, #4019); read with Occurrence.
	occurrence int
}

// NewContext constructs a Context bound to a game + stack item.
// Called from the resolution path just before OnResolve / AsEnters
// fires.
func NewContext(g *game.Game, item *game.StackItem) *Context {
	return &Context{Game: g, Item: item}
}

// Occurrence is the occurrence index of the chosen bullet whose steps
// are running (ModeSteps, #4019), so a step reads its own bullet's
// target with ModeTarget(ctx, ctx.Occurrence()). -1 outside a bullet's
// steps.
func (c *Context) Occurrence() int {
	return c.occurrence - 1
}

// Controller returns the caster / controller of the current stack
// item. uuid.Nil for AsEnters contexts with no item (the resolution
// path can pass a synthetic item with Controller set to the owner
// of the entering permanent if a primitive needs this).
func (c *Context) Controller() uuid.UUID {
	if c.Item == nil {
		return uuid.Nil
	}
	return c.Item.Controller
}

// Source returns the ID of the card producing the current effect
// (the spell itself for spell resolution, the source permanent for
// activated / triggered abilities). Populated into emitted events
// so downstream consumers can attribute "who did what."
func (c *Context) Source() uuid.UUID {
	if c.Item == nil {
		return uuid.Nil
	}
	return c.Item.SourceCardID
}

// textReader is the object whose text this effect is, for a clause
// that judges cards by a colour or subtype WORD (CR 612.2, ADR 0160's
// 2026-10-15 amendment): the resolving spell, or the permanent whose
// ability this is, when its words have been changed. nil when nothing
// changed them, so the printed words stand; lend it with
// game.ThroughTextOf.
//
// An ability whose source has left the battlefield reads the words that
// source last had (CR 608.2h, game.TextReaderForEffect, #3872).
func (c *Context) TextReader() *game.Card {
	if c == nil || c.Game == nil || c.Item == nil {
		return nil
	}
	return c.Game.TextReaderForEffect(c.Item)
}

// TextColor is the colour letter the colour word `letter` reads as in
// the text of the object this effect is (textReader): Pyroblast's
// "if it's blue" is card.HasColor(ctx.TextColor("U")). The printed
// letter when nothing changed the text.
func (c *Context) TextColor(letter string) string { return c.TextReader().TextColor(letter) }

// TextSubtype is TextColor for a basic land type or creature type word.
func (c *Context) TextSubtype(sub string) string { return c.TextReader().TextSubtype(sub) }

// TextColors is TextColor over a colour-setting effect's printed colours,
// each once (game.Card.TextColors): "becomes a white and blue Bird" is
// game.SetColorsMod(ctx.TextColors("W", "U")...).
func (c *Context) TextColors(letters ...string) []string {
	return c.TextReader().TextColors(letters...)
}

// TextSubtypes is TextSubtype over a type-setting effect's printed types,
// each once: game.AddSubtypesMod(ctx.TextSubtypes("Bird")...).
func (c *Context) TextSubtypes(subs ...string) []string {
	return c.TextReader().TextSubtypes(subs...)
}

// TextToken is a token description in this effect's text as the text
// now says it (game.Card.TokenThroughText, #4005): "create a 2/2 black
// Zombie creature token" is ctx.TextToken(TokenCard("2/2 black Zombie")).
// CreateToken and CreateTokenAdvanced call it themselves; a card that
// hands a template to the game's creation methods directly passes it
// through here, or names it a copy (copiedToken) or a token a keyword
// action defines (ruleDefinedToken). TestTokenDescriptionsReadThroughText
// holds every card file to one of the three.
func (c *Context) TextToken(tmpl game.Card) game.Card {
	return c.TextReader().TokenThroughText(tmpl)
}

// Grantor returns the object that granted the resolving ability, for
// an activated ability a layer-6 grant put on its source (ADR 0109 §2,
// owner decision 2) — Teferi's Talent, for the −12 it gives the
// planeswalker it enchants. uuid.Nil for a source's own ability, a
// trigger or a spell. See game.StackItem.GrantedBy.
func (c *Context) Grantor() uuid.UUID {
	if c.Item == nil {
		return uuid.Nil
	}
	return c.Item.GrantedBy
}

// X returns the announce-time value of X for the current stack
// item (0 when the spell has no X or none was announced). The cost
// engine already charged X·generic at cast time; effects read it
// here to scale damage / draw / life. Added in S20 sub-PR 3.
func (c *Context) X() int {
	if c.Item == nil || c.Item.XValue < 0 {
		return 0
	}
	return c.Item.XValue
}

// Paid is what the announcement that put this item on the stack
// actually cost (#789 / #761): the mana tokens that left the pool,
// the counters removed or added, the life paid — and whether the
// engine charged at all (PaidCost.OnPaper).
//
// The accessors below are the readable half; this is here for a card
// that needs more than one fact about the payment.
func (c *Context) Paid() game.PaidCost {
	if c.Item == nil {
		return game.PaidCost{}
	}
	return c.Item.Paid
}

// CountersRemoved is how many counters the ability's cost removed —
// "for each counter removed this way". A fact about the ANNOUNCEMENT,
// read back the way X is: the counters are off the board by
// resolution, so nothing here could recompute it. Added in #789.
func (c *Context) CountersRemoved() int {
	return c.Paid().CountersRemoved
}

// Sacrificed is how many permanents the announcement's cost
// sacrificed — "for each artifact sacrificed this way" (Radiant
// Lotus). A fact about the ANNOUNCEMENT, read back the way X and
// CountersRemoved are: by resolution the permanents are in
// graveyards, so nothing here could recompute it. Added in #1213.
//
// For an ability whose clause prints a fixed count this is simply
// that number; the reason it exists is the VARIABLE count
// ("sacrifice one or more", "sacrifice X"), where the card itself
// cannot say.
func (c *Context) Sacrificed() int {
	return c.Paid().Sacrificed
}

// SacrificedPermanents is the permanents the announcement's cost
// sacrificed, each as it last existed on the battlefield (ADR 0113 §1,
// #2072) — Fling's "the sacrificed creature's power", Momentous Fall's
// power and toughness, Corpse Cobble's "the sacrificed creatures".
//
// CR 400.7j lets the effect find an object its cost moved, and CR
// 608.2h reads it with its last-known information: each ref on
// PaidCost.SacrificedObjects goes through game.PermanentForEffect, so
// an anthem's bonus and the counters it had count, and an object that
// came back as a new one since is never mistaken for it. A ref with no
// record (the object left by a route that bypasses the battlefield
// exit, CR 800.4a) is skipped, which errs weaker. In the order named;
// nil when the cost sacrificed nothing.
//
// Must be called under the write lock the resolution holds, which is
// every OnResolve and Effect.
func (c *Context) SacrificedPermanents() []game.PermanentInfo {
	refs := c.Paid().SacrificedObjects
	if len(refs) == 0 || c.Game == nil {
		return nil
	}
	out := make([]game.PermanentInfo, 0, len(refs))
	for _, ref := range refs {
		if info, ok := c.Game.PermanentForEffect(ref); ok {
			out = append(out, info)
		}
	}
	return out
}

// ReturnedPermanents is the permanents the activation's return-to-hand
// cost returned, each as it last existed on the battlefield (CR 400.7j,
// CR 608.2h; PaidCost.ReturnedObjects): Wonderscape Sage's "that land".
// In the order named; nil when the cost returned nothing.
//
// Must be called under the write lock the resolution holds.
func (c *Context) ReturnedPermanents() []game.PermanentInfo {
	refs := c.Paid().ReturnedObjects
	if len(refs) == 0 || c.Game == nil {
		return nil
	}
	out := make([]game.PermanentInfo, 0, len(refs))
	for _, ref := range refs {
		if info, ok := c.Game.PermanentForEffect(ref); ok {
			out = append(out, info)
		}
	}
	return out
}

// SacrificedPermanent is the first permanent the cost sacrificed, as it
// last existed on the battlefield — the reader for a clause that
// sacrifices exactly one ("the sacrificed creature"). ok is false when
// the cost sacrificed nothing the record can find.
func (c *Context) SacrificedPermanent() (game.PermanentInfo, bool) {
	all := c.SacrificedPermanents()
	if len(all) == 0 {
		return game.PermanentInfo{}, false
	}
	return all[0], true
}

// AltCostPermanents is the permanents the spell's alternative cost paid
// with, each as it last existed on the battlefield (ADR 0135 §4,
// PaidCost.AltCostObjects): an emerge spell's sacrificed creature, Dread
// Return's three. Nil when the cast claimed no offer with a battlefield
// component. For an entry trigger, whose own record is empty, read the
// permanent's CastProvenance through game.AltCostPermanentsForEffect
// instead.
//
// Must be called under the write lock the resolution holds.
func (c *Context) AltCostPermanents() []game.PermanentInfo {
	if c.Game == nil {
		return nil
	}
	return c.Game.AltCostPermanentsForEffect(c.Paid().AltCostObjects)
}

// SacrificedPower is the sacrificed permanent's power as it last
// existed on the battlefield, floored at zero: "damage equal to the
// sacrificed creature's power" with a -1 power creature deals none (CR
// 107.1b). Zero when the cost sacrificed nothing.
func (c *Context) SacrificedPower() int {
	info, ok := c.SacrificedPermanent()
	if !ok || info.Power < 0 {
		return 0
	}
	return info.Power
}

// SacrificedTotalPower is "the total power of the sacrificed creatures"
// (Corpse Cobble): every sacrificed permanent's last-known power summed,
// negatives included, and the TOTAL floored at zero, because CR 107.1b
// replaces a negative result of a calculation that determines an effect
// with zero — not each term of it.
func (c *Context) SacrificedTotalPower() int {
	total := 0
	for _, info := range c.SacrificedPermanents() {
		total += info.Power
	}
	if total < 0 {
		return 0
	}
	return total
}

// ReturnedAttacking is what the permanent the announcement's
// return-to-hand cost returned was ATTACKING — the player,
// planeswalker or battle, uuid.Nil when it was attacking nothing.
// A fact about the ANNOUNCEMENT, read back the way X, CountersRemoved
// and Sacrificed are, and for a stronger reason than any of them: the
// returned permanent's exit CLEARS Card.AttackingTarget and LKI
// carries no combat state, so by resolution there is nowhere else the
// answer could come from. Added in #1227.
//
// Ninjutsu is the clause that asks (CR 702.49a): the ninja is put
// onto the battlefield attacking the same player or planeswalker the
// returned creature was attacking.
func (c *Context) ReturnedAttacking() uuid.UUID {
	return c.Paid().ReturnedAttacking
}

// TappedPower is the power of the permanent the announcement's
// tap-another cost tapped (#759) — station's "charge counters equal
// to the tapped creature's power" (CR 702.184a). ok is false when
// the cost tapped nothing, which is every ability without the
// component.
//
// NOT a number off the payment record: CR 608.2h reads the tapped
// creature AS THE ABILITY RESOLVES if it is still on the battlefield
// (pump it in response and more counters go on), and as it last
// existed there if it is not — game.PaidTapPowerForEffect answers
// both. The one printed clause taps a single permanent; for a cost
// that taps more this is the first one named.
//
// Not clamped: a negative power is returned as negative, and the
// caller decides what "that many counters" means for it.
func (c *Context) TappedPower() (power int, ok bool) {
	taps := c.Paid().TappedOthers
	if len(taps) == 0 || c.Game == nil {
		return 0, false
	}
	return c.Game.PaidTapPowerForEffect(taps[0]), true
}

// TappedStationPower is TappedPower for the station ability of a
// Spacecraft: what the first permanent the cost tapped counts for when it
// stations one (Game.PaidTapStationPowerForEffect; Sulu, Heroic
// Helmsman's tripled power). The plain power, clamped at zero, for a
// creature with no such rule.
func (c *Context) TappedStationPower() (power int, ok bool) {
	taps := c.Paid().TappedOthers
	if len(taps) == 0 || c.Game == nil {
		return 0, false
	}
	return c.Game.PaidTapStationPowerForEffect(taps[0]), true
}

// TappedStationAnyPower is TappedStationPower for the station ability of a
// permanent that is not a Spacecraft (a Planet): what the first permanent
// the cost tapped counts for when it stations one, with CR 702.184c's
// modifiers that reach every station ability (Tapestry Warden).
func (c *Context) TappedStationAnyPower() (power int, ok bool) {
	taps := c.Paid().TappedOthers
	if len(taps) == 0 || c.Game == nil {
		return 0, false
	}
	return c.Game.PaidTapStationAnyPowerForEffect(taps[0]), true
}

// TappedToPay is the permanents a tap-permanents cost tapped, as the
// objects they were when tapped (instance ID and epoch), in the order
// named — "the creature tapped to pay this spell's additional cost"
// (Swallow Whole, #3868). A permanent that has since left and come back
// is a new object (CR 400.7), which the epoch lets a reader tell. Nil
// when the cost tapped nothing.
func (c *Context) TappedToPay() []game.ObjectRef {
	taps := c.Paid().TappedOthers
	if len(taps) == 0 {
		return nil
	}
	out := make([]game.ObjectRef, 0, len(taps))
	for _, t := range taps {
		out = append(out, game.ObjectRef{ID: t.ID, Epoch: t.Epoch})
	}
	return out
}

// Exiled is the cards the announcement's ExileCards cost exiled, in the
// order the activator named them — "the card exiled this way" (Holistic
// Wisdom), "the exiled card" (Back from the Brink). A fact about the
// ANNOUNCEMENT, read back the way Sacrificed and ReturnedAttacking are
// (#1297). The cards themselves are in exile under the same instance
// IDs, so an effect looks them up with LookupCardForEffect; nil when the
// cost exiled nothing. The returned slice is a copy.
func (c *Context) Exiled() []uuid.UUID {
	return append([]uuid.UUID(nil), c.Paid().Exiled...)
}

// ExiledCardPower is "the exiled card's power" for a cost that exiled one
// creature card from a graveyard (Dread Defiler, Corpse Explosion, Corpse
// Lunge): its power as it last existed in the graveyard, never below 0 and 0
// when the cost exiled nothing. Must be called under the lock the resolution
// holds.
func (c *Context) ExiledCardPower() int {
	exiled := c.Paid().Exiled
	if len(exiled) == 0 {
		return 0
	}
	return c.exiledForCostPower(exiled[0])
}

// ExiledSourcePower is "this card's power" for a cost that exiled the card
// itself from a graveyard (scavenge): ExiledCardPower for the source.
func (c *Context) ExiledSourcePower() int { return c.exiledForCostPower(c.Source()) }

// exiledForCostPower is the power the payment recorded for `id` as it left
// the graveyard (PaidCost.ExiledPowers, #9535). An item saved before the
// record had it reads the card where it is now.
func (c *Context) exiledForCostPower(id uuid.UUID) int {
	for _, e := range c.Paid().ExiledPowers {
		if e.ID == id {
			return max(e.Power, 0)
		}
	}
	card, ok := c.Game.LookupCardForEffect(id)
	if !ok {
		return 0
	}
	return max(c.Game.PowerAnywhereForEffect(card), 0)
}

// ExiledPermanents is the permanents a spell's exile-a-permanent
// additional cost took (#3402), each as it last existed on the
// battlefield (CR 608.2h, PaidCost.ExiledObjects) — Soul Exchange's "the
// exiled creature". In the order named; nil when the cost exiled none.
// Must be called under the write lock the resolution holds.
func (c *Context) ExiledPermanents() []game.PermanentInfo {
	refs := c.Paid().ExiledObjects
	if len(refs) == 0 || c.Game == nil {
		return nil
	}
	out := make([]game.PermanentInfo, 0, len(refs))
	for _, ref := range refs {
		if info, ok := c.Game.PermanentForEffect(ref); ok {
			out = append(out, info)
		}
	}
	return out
}

// ManaSpent is what the payment for THIS stack item can be asked
// about: Colors(), Count("R"), Total(), FromTreasure(), Snow() and
// the rest of game.ManaSpent's vocabulary.
//
// The spell's own record, so this is the read a RESOLVING spell makes
// ("if {U} was spent to cast this spell, draw a card" — Ribbons of
// Night). A permanent asking the same question about the spell it
// came from wants ManaSpentToCastThis below; the two return the same
// type on purpose.
//
// Empty for an ability item and for a copy (CR 707.10), and the
// weaker-than-printed answer to everything for a payment the engine
// waived — ask .Known() to tell the last case apart. Returned by
// value since #1212; was []game.ManaToken in #761.
func (c *Context) ManaSpent() game.ManaSpent {
	return c.Paid().Spent()
}

// ManaSpentToCastThis is CR 400.7d's half of the same question: what
// paid for the spell that became the PERMANENT this effect is running
// for.
//
// The sibling of Escaped() below, and it exists for the same reason:
// "when this creature enters, if mana from a Treasure was spent to
// cast it" resolves as a TRIGGER, after the spell has finished
// resolving, so ManaSpent above answers about the trigger's own
// (empty) record and the fact lives on the permanent instead.
//
// The zero view for an ability whose source is not on the
// battlefield, which is also the honest answer: CR 400.7d is written
// about a permanent. Added in #1212.
func (c *Context) ManaSpentToCastThis() game.ManaSpent {
	return c.CastProvenance().Spent()
}

// ColorsSpent is the distinct COLOURS of mana spent to cast this
// spell, in WUBRG order — converge's X (CR 207.2c) and sunburst's
// counter count (CR 702.44). Colourless is not a colour, so {C} never
// appears. Empty when the payment was not recorded, which is the
// weaker-than-printed answer. Added in #761.
func (c *Context) ColorsSpent() []string {
	return c.Paid().ColorsSpent()
}

// ColorsSpentCount is len(ColorsSpent) — the number converge and
// sunburst actually want. Added in #761.
func (c *Context) ColorsSpentCount() int {
	return c.Paid().ColorsSpentCount()
}

// ManaSpentOfColor is how many mana of one colour paid for this
// spell: adamant's "if at least three red mana was spent to cast
// this spell" is ManaSpentOfColor("R") >= 3. Added in #761.
func (c *Context) ManaSpentOfColor(color string) int {
	return c.Paid().SpentOfColor(color)
}

// NoManaSpent reports "if no mana was spent to cast it" (Vexing
// Bauble, Satoru, the Infiltrator).
//
// True only when the engine KNOWS nothing was spent — a free cast, a
// {0} alternative cost, a copy of a spell. A payment the engine
// waived (permissive mode, ForceCast) answers false: the player paid
// something we did not see, and a punisher that fired on it would
// counter half the spells cast at a permissive table. Added in #761.
func (c *Context) NoManaSpent() bool {
	return c.Paid().NoManaSpent()
}

// ManaSpentKnown reports whether the mana half of the record is a
// fact rather than a waived charge. For a card that wants to say
// "unknown" out loud instead of folding it into the weaker answer.
// Added in #761.
func (c *Context) ManaSpentKnown() bool {
	return c.Paid().Known()
}

// Opponents returns the IDs of every seated, non-eliminated opponent of
// the current item's controller, in seat order. "Each opponent" effects
// (Exsanguinate) iterate this. Added in S20 sub-PR 3.
//
// At a team table a teammate is not an opponent (CR 102.3; ADR 0248's
// slice 2b). Under a limited range of influence (an Emperor table, ADR
// 0250 §11) an opponent outside the controller's range is left out: the
// effect can't affect them (CR 801.10) or read them (CR 801.11). At a
// free-for-all table it is every other player, as before.
func (c *Context) Opponents() []uuid.UUID {
	return c.opponents(false)
}

// OpponentsAndDeparted is Opponents with those who have left the game: who
// "your opponents" are when an effect asks what they did (CR 800.4i). An
// effect that acts on opponents uses Opponents.
func (c *Context) OpponentsAndDeparted() []uuid.UUID {
	return c.opponents(true)
}

func (c *Context) opponents(departed bool) []uuid.UUID {
	me := c.Controller()
	var out []uuid.UUID
	for _, p := range c.Game.Seats {
		if p == nil || (p.Eliminated && !departed) || p.ID == me || !c.Game.IsOpponent(me, p.ID) || !c.Game.WithinInfluenceLocked(me, p.ID) {
			continue
		}
		out = append(out, p.ID)
	}
	return out
}

// OtherPlayers is Opponents for the clauses that print "each other player"
// (Syphon Soul): every seated, non-eliminated player but the current item's
// controller, a teammate included, in seat order and within the
// controller's range of influence.
func (c *Context) OtherPlayers() []uuid.UUID {
	me := c.Controller()
	var out []uuid.UUID
	for _, p := range c.Game.Seats {
		if p != nil && !p.Eliminated && p.ID != me && c.Game.WithinInfluenceLocked(me, p.ID) {
			out = append(out, p.ID)
		}
	}
	return out
}

// Modes returns the announce-time mode indexes of a modal spell or
// ability (empty for non-modal cards), in announce order and with
// repeats when the card allows them (CR 700.2d). Added in S20 sub-PR
// 4; a multiset since #764.
func (c *Context) Modes() []int {
	if c.Item == nil {
		return nil
	}
	return c.Item.Modes
}

// HasMode reports whether option i of the spell's ModeSpec was
// chosen at announce. A modal card's OnResolve is a sequence of
// `if ctx.HasMode(0) { … }` blocks in option order (CR 608.2c:
// modes resolve in printed order). Added in S20 sub-PR 4.
func (c *Context) HasMode(i int) bool {
	for _, m := range c.Modes() {
		if m == i {
			return true
		}
	}
	return false
}

// ModeCount is how many times option i was chosen (CR 700.2d). 0
// when the option was not chosen, 1 for the ordinary modal card, and
// more only for a Repeatable ModeSpec — Mystic Confluence's draw
// mode taken three times is 3. Added by #764.
func (c *Context) ModeCount(i int) int {
	return game.ModeCount(c.Modes(), i)
}

// Mode is the OPTION index chosen at occurrence `n` of the announced
// mode list, or -1 when there is no such occurrence. Occurrence
// indexes are announce order and pair a mode with its target group;
// modes RESOLVE in printed order (CR 608.2c), so a card that walks its
// occurrences walks ModeOccurrences, not 0..n. Added by #764.
func (c *Context) Mode(n int) int {
	modes := c.Modes()
	if n < 0 || n >= len(modes) {
		return -1
	}
	return modes[n]
}

// ModeOccurrences is the occurrence indexes of the chosen modes in the
// order they are carried out: printed order (CR 608.2c), repeats of one
// mode in announce order (CR 700.2d). A card that resolves its modes
// by hand in OnResolve and walks them one occurrence at a time walks
// this; `ctx.Mode(occ)` and `ctx.ModeTargets(occ)` then name that
// occurrence's option and target group. Added by #1653.
func (c *Context) ModeOccurrences() []int {
	return game.PrintedModeOrder(c.Modes())
}

// ModeTargets is the target group announced for occurrence `n` — the
// picks that answered THAT occurrence's clauses, in clause order.
// A repeated mode's two occurrences have two groups, which is what
// makes CR 700.2d work. Added by #764.
func (c *Context) ModeTargets(n int) []game.TargetRef {
	var out []game.TargetRef
	for _, t := range c.Targets() {
		if t.Mode == n {
			out = append(out, t)
		}
	}
	return out
}

// ClauseTargets is the picks that answered clause `slot` of the
// announcement — slot 0 is "target creature you control", slot 1 is
// "target creature or planeswalker you don't control". For a modal
// item, narrow to one occurrence with ModeTargets first. Added by
// #764.
func (c *Context) ClauseTargets(slot int) []game.TargetRef {
	var out []game.TargetRef
	for _, t := range c.Targets() {
		if t.Slot == slot {
			out = append(out, t)
		}
	}
	return out
}

// ClauseTarget is the single pick that answered clause `slot`, and
// whether there is one and it is still legal (CR 608.2b). The read a
// two-slot positional card wants: "the creature I control" is
// ClauseTarget(0), "the thing it hits" is ClauseTarget(1). Added by
// #764.
func (c *Context) ClauseTarget(slot int) (game.TargetRef, bool) {
	for _, t := range c.Targets() {
		if t.Slot != slot {
			continue
		}
		return t, c.IsTargetLegal(t)
	}
	return game.TargetRef{}, false
}

// PaidAltCost reports whether the spell was cast for the named
// alternative cost (CR 118.9) — "overload", "evoke", "cleave". False
// for an ordinary cast and for every ability item. Added in S22.
//
// A card whose text changes with the cost is a run of
// `if ctx.PaidAltCost("overload") { … sweep … }` against the printed
// single-target branch — the same shape HasMode gives a modal card,
// and for the same reason: the choice was made at announce and the
// resolution just reads it back.
func (c *Context) PaidAltCost(key string) bool {
	return c.Item != nil && c.Item.AltCost == key && key != ""
}

// CastValue is the number the spell recorded under `key` as it was
// cast (Spec.CastTimeValues, CR 601.2i), and whether it recorded one.
// A spell copy reports its original's (CR 707.10). Resolution falls
// back to a resolution-time reading only when ok is false, which means
// a game restored from before the value existed.
func (c *Context) CastValue(key string) (int, bool) {
	if c.Item == nil {
		return 0, false
	}
	return c.Item.CastValue(key)
}

// OptionalCostTimes is how many times the optional additional cost
// keyed `key` was paid when this spell was announced (CR 601.2b,
// ADR 0073). Zero when it was declined, when the card offers no such
// cost, and for every ability item.
//
// Keyed rather than indexed so a card's resolution never has to know
// its own declaration order, exactly as PaidAltCost is keyed.
func (c *Context) OptionalCostTimes(key string) int {
	if c.Item == nil || len(c.Item.Paid.OptionalCosts) == 0 {
		return 0
	}
	card, ok := c.Game.LookupCardForEffect(c.Item.ID)
	if !ok {
		return 0
	}
	return game.OptionalCostTimesPaid(card, c.Item.Paid.OptionalCosts, key)
}

// PaidCostBranch reports whether the either/or additional cost's
// branch keyed `key` was the one the caster paid (ADR 0100 §2) — "if
// the modified creature was sacrificed" (Lethal Throwdown). Keyed, so a
// resolution never has to know its declaration order. False on a cast
// with no either/or cost, and on an ability item.
func (c *Context) PaidCostBranch(key string) bool {
	if c.Item == nil || c.Item.Paid.CostBranch == 0 {
		return false
	}
	card, ok := c.Game.LookupCardForEffect(c.Item.ID)
	if !ok {
		return false
	}
	return c.Item.Paid.PaidCostBranch(game.CatalogKey(card), key)
}

// Foraged reports whether the item's cost foraged (CR 701.61a, #5184):
// an activated ability's "Forage" cost, or a spell's forage branch of
// "forage or pay …" — "if you foraged". Which way is in the ordinary
// records: Exiled for the three cards, SacrificedPermanents for the Food.
// A "you may forage" effect does not set it; its "if you do" is the
// may-pay's own paid branch.
func (c *Context) Foraged() bool {
	return c.Paid().Foraged
}

// Discarded is the cards the spell's additional cost discarded, in the
// order named (ADR 0100, owner decision 6) — "the discarded card" of
// Grab the Prize. A fact about the ANNOUNCEMENT, read back the way
// Exiled and Sacrificed are. The cards keep their instance IDs wherever
// they have gone since, so an effect looks them up with
// LookupCardForEffect. Nil when the cost discarded nothing; the
// returned slice is a copy.
func (c *Context) Discarded() []uuid.UUID {
	return append([]uuid.UUID(nil), c.Paid().Discarded...)
}

// DiscardedCard is "the discarded card" of an activated ability whose
// cost discards one (ADR 0109 §8, CR 400.7j): Land's Edge's "if the
// discarded card was a land card", Volrath the Fallen's "the
// discarded card's mana value". The first card the cost discarded, as
// it is now wherever the discard put it — the graveyard, or exile
// under madness. ok is false when the cost discarded nothing or the
// card can no longer be found, which every reader treats as "no
// card": the conditional part does nothing and an X reads zero.
func (c *Context) DiscardedCard() (game.Card, bool) {
	d := c.Paid().Discarded
	if len(d) == 0 || c.Game == nil {
		return game.Card{}, false
	}
	return c.Game.LookupCardForEffect(d[0])
}

// DiscardedManaValue is the mana value of "the discarded card" (ADR
// 0109 §8) — Hisoka's comparison, Mercurial Chemister's damage,
// Slumbering Tora's size. Zero when there is no such card or its cost
// cannot be read: nothing was discarded with a value to read.
func (c *Context) DiscardedManaValue() int {
	card, ok := c.DiscardedCard()
	if !ok {
		return 0
	}
	mv, ok := c.Game.ManaValueForEffect(card)
	if !ok {
		return 0
	}
	return mv
}

// WasKicked is CR 702.33's "if this spell was kicked" — the read a
// kicked spell's own resolution branches on, the same shape
// PaidAltCost gives an overloaded one:
//
//	if ctx.WasKicked() { … 4 damage … } else { … 2 damage … }
//
// True for kicker and multikicker alike: no rules text tells them
// apart, and no card prints both.
func (c *Context) WasKicked() bool { return c.KickedTimes() > 0 }

// KickedTimes is CR 702.33d's "the number of times it was kicked" —
// Wolfbriar Elemental's Wolf count. 1 for an ordinary kicked spell,
// 0 for an unkicked one.
func (c *Context) KickedTimes() int {
	return c.OptionalCostTimes(game.KickerKey) + c.OptionalCostTimes(game.MultikickerKey)
}

// KickedWith is CR 702.33f's "if this spell was kicked with its
// [cost] kicker", on a spell with two kicker costs (CR 702.33b) —
// Illuminate's "If this spell was kicked with its {2}{R} kicker". The
// cost is spelled as the card declares it (#2153):
//
//	if ctx.KickedWith("{3}{U}") { … draw X cards … }
//
// A permanent's own trigger reads game.CardKickedWith(*source, cost)
// instead, for the reason CardKickedTimes exists.
func (c *Context) KickedWith(cost string) bool {
	if c.Item == nil || len(c.Item.Paid.OptionalCosts) == 0 {
		return false
	}
	card, ok := c.Game.LookupCardForEffect(c.Item.ID)
	if !ok {
		return false
	}
	return game.KickedWithPaid(card, c.Item.Paid.OptionalCosts, cost)
}

// CastProvenance is what the permanent this effect is running for
// remembers about the SPELL it came from — CR 400.7d, "an ability of
// a permanent can reference information about the spell that became
// that permanent as it resolved, including what costs were paid".
//
// The SOURCE's record, not the item's. PaidAltCost above answers "what
// paid for the spell I am resolving", which is the right question for
// an overloaded Cyclonic Rift and the wrong one for Phlage: by the
// time "sacrifice it unless it escaped" resolves, the item on the
// stack is the TRIGGER, and the spell that paid escape finished
// resolving two steps ago. The fact lives on the permanent from #653.
//
// The zero record for an ability whose source is not on the
// battlefield, which is also the honest answer: CR 400.7d is written
// about a permanent.
func (c *Context) CastProvenance() game.CastProvenance {
	if c.Game == nil || c.Item == nil {
		return game.CastProvenance{}
	}
	return c.Game.CastProvenanceForEffect(c.Item.SourceCardID)
}

// Escaped is CR 702.138b for the permanent this effect is running for:
// it was cast for its escape cost and is still the permanent that
// spell became. The whole of "sacrifice it unless it escaped".
//
// False for a reanimated, hard-cast, blinked or put-onto-the-
// battlefield copy of the same card, and false is the
// weaker-than-printed answer in every one of those cases.
func (c *Context) Escaped() bool {
	return c.CastProvenance().Escaped()
}

// Targets returns the announce-time target slots. Callers that
// assume a specific cardinality should bounds-check — effects run
// in sandbox-adjacent territory where the UI might send too few
// or too many slots, and the primitive silently no-ops rather
// than panicking.
func (c *Context) Targets() []game.TargetRef {
	if c.Item == nil {
		return nil
	}
	return c.Item.Targets
}

// Payload is what the effect that CREATED this item told it — only a
// CR 603.12 reflexive trigger has one (see reflexive.go), and it is
// empty for everything else. Unlike Targets it is never re-checked
// against the board: it is a record of what happened, so an effect
// that cares whether the card is still there asks.
func (c *Context) Payload() []game.TargetRef {
	if c.Item == nil {
		return nil
	}
	return c.Item.Payload
}

// Trigger is the event that fired this triggered ability (#1223): the
// amount for a damage or life event, the CR 603.10 last-known
// snapshot of the object a zone change was about, the counters
// placed, the spell cast, the ability activated.
//
//	ctx.Trigger().Event.Amount      // "that much damage"
//	ctx.Trigger().Object.ManaValue  // "the creature that died"
//
// The zero value — `Fired()` false, `Object` nil — for a spell, an
// activated ability, a CR 603.12 reflexive trigger and a trigger
// restored from a snapshot written before the field existed. A card
// that reads it unconditionally gets zeroes rather than a panic,
// which is the #259 direction: the weaker-than-printed answer.
//
// Read this rather than walking `ctx.Game.Events` backwards for the
// event. The log scan finds the LAST event of a kind, which is the
// wrong one the moment two land in the same batch (two creatures
// dying to one wrath), and it finds nothing at all for a trigger that
// resolved a priority round later.
func (c *Context) Trigger() game.TriggerContext {
	if c.Item == nil || c.Item.Trigger == nil {
		return game.TriggerContext{}
	}
	return *c.Item.Trigger
}

// TriggeringPermanent is the permanent the trigger's event was about —
// the creature that entered, the permanent that left — read at
// RESOLUTION under CR 608.2h (#1379): as it is now while that object is
// still on the battlefield, so a pump in response counts, and as it last
// existed there once it has gone. PermanentInfo.Left says which.
//
// "Where X is that creature's power" is `info.Power` (counters included,
// not clamped). A clause that ACTS on the permanent — "put two +1/+1
// counters on it" — must check Left first: last-known information is
// something to read, not something to change.
//
// False when the event named no permanent, the item is not a trigger,
// or the object left by a route the engine keeps no record of (its
// owner left the game).
func (c *Context) TriggeringPermanent() (game.PermanentInfo, bool) {
	obj := c.Trigger().Object
	if obj == nil {
		return game.PermanentInfo{}, false
	}
	return c.Game.PermanentForEffect(obj.Ref())
}

// SourceRef names the OBJECT this ability came from (#1418, CR 400.7):
// its source card plus the epoch that card had when the ability
// triggered or was activated. Source() is the card; this is the
// object, which is what "this permanent" means in the text. A source
// that left and came back while the ability waited is a new object,
// and this ref does not name it.
//
// False for a spell and for an ability with no source card.
func (c *Context) SourceRef() (game.ObjectRef, bool) {
	if c.Item == nil {
		return game.ObjectRef{}, false
	}
	return c.Game.SourceObjectForEffect(c.Item)
}

// SourcePermanent is "this permanent" read at RESOLUTION (#1418,
// CR 608.2h): as it is now while the object the ability came from is
// still on the battlefield, and as it last existed there once it has
// gone — including when its card is back on the battlefield as a new
// object. PermanentInfo.Left says which, and a clause that ACTS on
// the permanent ("untap this artifact") must check it first:
// last-known information is something to read, not something to
// change.
//
// Mana Vault's "if this artifact is tapped" is `info.Tapped`.
//
// False for a spell, for an ability whose source was never a
// permanent (a trigger from a graveyard, an ability activated from a
// hand), and for a permanent that left by a route the engine keeps no
// record of.
func (c *Context) SourcePermanent() (game.PermanentInfo, bool) {
	ref, ok := c.SourceRef()
	if !ok {
		return game.PermanentInfo{}, false
	}
	return c.Game.PermanentForEffect(ref)
}

// PayloadCards is Payload narrowed to its card refs, in the order the
// creating effect listed them. The common read: "the creatures that
// were tapped this way", "the cards revealed this way".
func (c *Context) PayloadCards() []uuid.UUID {
	var out []uuid.UUID
	for _, ref := range c.Payload() {
		if ref.Kind == game.TargetCard {
			out = append(out, ref.ID)
		}
	}
	return out
}

// ChosenPlayer is the player most recently named by a
// ChoosePlayer on this item (#929, choose_player.go), or uuid.Nil
// when the last question could not be asked and when none was asked
// at all.
//
// A chosen player is NOT a target: it is picked while the effect
// resolves, nothing may respond to it, and nothing re-checks it
// against the board. A branch that acts on a seat which may since
// have left checks for itself, exactly as Payload's readers do.
func (c *Context) ChosenPlayer() uuid.UUID {
	return game.ChosenPlayerOn(c.Item)
}

// ChosenPlayers is every player named by a ChoosePlayer on this item,
// in the order the card asked. The read behind "choose a SECOND
// player": pass it back as ChoosePlayer.Except.
func (c *Context) ChosenPlayers() []uuid.UUID {
	return game.ChosenPlayersOn(c.Item)
}

// PlayerByID is a read-through to the live game. Returns nil if
// the player is not seated / has left.
func (c *Context) PlayerByID(id uuid.UUID) *game.Player {
	return c.Game.PlayerByIDForEffect(id)
}

// LegalTargets returns the announce-time target slots that are still
// legal now, in announce order (S20 sub-PR 5). A multi-target effect
// iterates this instead of Targets() so a slot whose target left or
// stopped qualifying is skipped — CR 608.2b's "does as much as it
// can" — while the all-illegal fizzle has already run before
// OnResolve. Positional effects (Arc Trail) index Targets() and check
// IsTargetLegal per slot instead, since skipping would shift the
// slots.
func (c *Context) LegalTargets() []game.TargetRef {
	var out []game.TargetRef
	for _, t := range c.Targets() {
		if c.IsTargetLegal(t) {
			out = append(out, t)
		}
	}
	return out
}

// IsTargetLegal reruns the CR 608.2b check for a single target ref
// under the item's announced clause (existence only for items with
// no structured spec). Primitives use this when they want to silently skip
// a now-illegal slot (the "partial targets illegal" case) without
// aborting the whole resolution. The "all targets illegal" short-
// circuit runs before OnResolve even fires, so primitives don't
// need to handle the all-fizzle case themselves.
func (c *Context) IsTargetLegal(t game.TargetRef) bool {
	return c.Game.TargetStillLegalForEffect(c.Item, t)
}

// CreatureIDs returns the InstanceIDs of every creature currently
// on the battlefield. Iterated primitives (Wrath of God, Pyroclasm)
// call this then loop a per-card primitive over the slice. The
// snapshot is stable within the resolution — primitives do not
// mutate between rounds of iteration.
func (c *Context) CreatureIDs() []uuid.UUID {
	cards := c.Game.BattlefieldCardsForEffect()
	out := make([]uuid.UUID, 0, len(cards))
	for _, cd := range cards {
		if cd.IsCreature() {
			out = append(out, cd.InstanceID)
		}
	}
	return out
}
