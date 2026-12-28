package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// source_object_guard.go — "this permanent" is an OBJECT, not a card
// (#1432, CR 400.7; ADR 0018 amendment 2026-09-24, Decisions 17-19).
//
// An ability that says "put a +1/+1 counter on this creature",
// "sacrifice it" or "untap this artifact" names the permanent it came
// from. Card files spell that `Target: item.SourceCardID`, and an
// instance ID survives a zone change: a creature flickered in response
// comes back under the same ID as a NEW object with no memory of the
// ability. Acting on it anyway makes the card stronger than printed —
// the #259 direction.
//
// The fix lives HERE, in the primitives, not in the ~100 card files
// that pass the source's ID. Every primitive that acts on a permanent
// asks isNewSourceObject about its target before it acts, and does
// nothing when the answer is yes. A card file cannot forget to ask,
// because it never asks: it hands the primitive an ID and the
// primitive knows whether that ID is its own item's source.
//
// What the question is (game.AbilitySourceIsNewObjectForEffect):
//
//   - the target is the resolving item's own SOURCE card, and
//   - the item is a stamped ability (StackItem.SourceObject, #1418),
//     never a spell, and
//   - that card is on the battlefield now as a different object, and
//   - this resolution did not put it there itself.
//
// The last two are the exceptions, and they are one rule: the guard
// is about a permanent that left and came back WITHOUT this effect's
// help. Text that follows the card to another zone — "when this dies,
// return it to its owner's hand", "return this card from your
// graveyard", "shuffle it into its owner's library" — is not asked
// about, because the card is not on the battlefield. Text that acts on
// the object its own effect just moved — unearth's "it gains haste", a
// self-flicker's "return it with a +1/+1 counter" — is not caught,
// because the move happened during this resolution.
//
// "It" and "that creature" in a triggered ability are asked the same way
// (IsNewTriggerSubject, ADR 0018 amendment 2026-12-28): the permanent the
// triggering event's CardID names, compared with the object the trigger
// recorded as it triggered. DealDamage and calls made on the game directly do
// not ask; those bodies ask TriggeringPermanentHere or TriggerSubjectHere.
// "The creature that dealt the damage" is the event's Source: its row is
// wrapped in AboutEventSource and its body asks EventSourceHere. "The creature
// dealt damage" is its Target: AboutEventTarget and EventTargetHere. A later
// ability is handed the object with PinnedToSubject and asks PinnedHere.
//
// Keying on the ID alone cannot tell "this" from "each creature you
// control" when the set happens to reach the source: the source's new
// object is a legitimate member of that set (CR 400.7, CR 611.2c). So
// a caller that acts on the members of a set it read off the board —
// or on a permanent a player chose from such a set at resolution —
// hands the primitive ctx.asGroupMember(), and the question is not
// asked of those targets (#1463; ADR 0018 amendment 2026-09-24,
// Decision 20). The default stays guarded on purpose: a loop that
// forgets asGroupMember skips one object — weaker than printed — while
// a "this" call site that forgot a marker would act on a stranger,
// which is the #259 direction. Chosen targets keep the default: CR
// 608.2b already makes a target that left and came back illegal.
// Mass primitives that select with a Match predicate
// (BoostUntilEOT.Match, DestroyAllMatching, …) never asked.
//
// Sites that name the source BY CONSTRUCTION — ctx.Source(),
// item.SourceCardID, a zero Target meaning "this", a "for as long as
// ~" duration, an "until ~ leaves" — ask isNewSourceObjectAsThis,
// which ignores the group mark: those are "this" whatever Context
// they were handed.

// asGroupMember returns a copy of c for acting on the members of a set
// the text names by group — "each creature you control", "untap all
// lands you control" — rather than on "this". Primitives applied with
// it do not ask the #1432 question of their target, so the source's
// new object, a member of the set like any other, is acted on. The
// copy shares Game and Item; nothing else is carried.
func (c *Context) AsGroupMember() *Context {
	if c == nil {
		return nil
	}
	cp := *c
	cp.groupMember = true
	return &cp
}

// isNewSourceObject reports whether `target` is this context's own
// source and that source is on the battlefield as a new object the
// ability knows nothing about. See the file comment. False for a nil
// context, a nil item (an AsEnters hook), uuid.Nil, any target that is
// not the source, and any target reached through asGroupMember.
func (c *Context) IsNewSourceObject(target uuid.UUID) bool {
	if c == nil || c.groupMember {
		return false
	}
	return c.IsNewSourceObjectAsThis(target) || c.IsNewTriggerSubject(target)
}

// IsNewTriggerSubject is the same question about "it" / "that creature": the
// permanent the trigger's event named, back on the battlefield as a new
// object (game.TriggerSubjectIsNewObjectForEffect). The source is asked by
// IsNewSourceObjectAsThis. Honours AsGroupMember.
func (c *Context) IsNewTriggerSubject(target uuid.UUID) bool {
	if c == nil || c.groupMember || c.Item == nil || c.Game == nil || target == c.Item.SourceCardID {
		return false
	}
	return c.Game.TriggerSubjectIsNewObjectForEffect(c.Item, target)
}

// TriggerSubjectHere reports whether `id`, the permanent the trigger's event
// named, is still on the battlefield as the object the event was about. The
// check for a body whose first half happens elsewhere: "move a counter from
// this creature onto it" removes nothing when there is no "it" to move the
// counter onto. A trigger saved before subjects were kept has no object to
// compare, and is judged by the battlefield alone. When the event was about
// the ability's own source ("this or another creature you control enters"),
// the source is asked.
func (c *Context) TriggerSubjectHere(id uuid.UUID) bool {
	return OnBattlefield(c.Game, id) && !c.IsNewTriggerSubject(id) && !c.IsNewSourceObjectAsThis(id)
}

// TriggerSubjectInfo is TriggeringPermanent for a body that reads the
// permanent after acting on it: as it is now, or as it last existed once it
// has gone, including when its card is back as a new object (CR 608.2h). A
// trigger saved before subjects were kept reads the permanent there now.
func (c *Context) TriggerSubjectInfo() (game.PermanentInfo, bool) {
	tc := c.Trigger()
	if tc.Object != nil || !tc.Fired() {
		return c.TriggeringPermanent()
	}
	ref, ok := c.Game.PermanentRefForEffect(tc.Event.CardID)
	if !ok {
		return game.PermanentInfo{}, false
	}
	return c.Game.PermanentForEffect(ref)
}

// AboutEventSource makes a trigger's "it" the object its event's Source names:
// the creature that dealt the damage (TriggeredAbility.SubjectIsEventSource).
// The trigger then records that object as it triggers, and the body can ask
// EventSourceHere and EventSourceInfo.
func AboutEventSource(t game.TriggeredAbility) game.TriggeredAbility {
	t.SubjectIsEventSource = true
	return t
}

// EventSourceHere is the permanent the trigger's event names as its Source,
// to act on: false once that object has left the battlefield, whether or not
// its card is back (CR 400.7). The row is AboutEventSource. A trigger saved
// before its row was has no object to compare, and is judged by the
// battlefield alone.
func (c *Context) EventSourceHere() (uuid.UUID, bool) {
	id := c.Trigger().Event.Source
	return id, c.TriggerSubjectHere(id)
}

// EventSourceInfo is that permanent to read: as it is now, or as it last
// existed once it has gone (CR 608.2h).
func (c *Context) EventSourceInfo() (game.PermanentInfo, bool) {
	tc := c.Trigger()
	if tc.Object != nil && tc.Object.ID == tc.Event.Source {
		return c.TriggeringPermanent()
	}
	ref, ok := c.Game.PermanentRefForEffect(tc.Event.Source)
	if !ok {
		return game.PermanentInfo{}, false
	}
	return c.Game.PermanentForEffect(ref)
}

// AboutEventTarget makes a trigger record the permanent its event's Target
// names (the creature dealt damage, the player or planeswalker attacked, the
// creature an Equipment became attached to), for EventTargetHere. The event's
// own object stays the trigger's subject.
func AboutEventTarget(t game.TriggeredAbility) game.TriggeredAbility {
	t.Build = BuildPinnedToEventTarget(t.Key)
	return t
}

// EventTargetHere is what the trigger's event names as its Target, to act on:
// a player, or a permanent while it is still that object on the battlefield
// (CR 400.7). The row is AboutEventTarget. A trigger saved before its row was
// has no object to compare, and is judged by the battlefield alone.
//
// An item asked a question loses its Params (game.NewAskedItem), so a body
// that acts after a prompt carries the answer: CarryEventTarget.
func (c *Context) EventTargetHere() (uuid.UUID, bool) {
	id := c.Trigger().Event.Target
	if id != uuid.Nil && c.Game.PlayerByIDForEffect(id) != nil {
		return id, true
	}
	if !OnBattlefield(c.Game, id) {
		return id, false
	}
	ref := c.Item.Params.Object
	return id, ref.ID != id || ref.Epoch == c.Game.ObjectEpochForEffect(id)
}

// CarryEventTarget is EventTargetHere as the Carry of a prompt asked before
// the act: uuid.Nil when there is nothing to act on.
func (c *Context) CarryEventTarget() []uuid.UUID {
	id, here := c.EventTargetHere()
	if !here {
		id = uuid.Nil
	}
	return []uuid.UUID{id}
}

// CarriedEventTarget reads CarryEventTarget back in the prompt's answer. A
// prompt saved before it carried one reads the event.
func (c *Context) CarriedEventTarget(carry []uuid.UUID) uuid.UUID {
	if len(carry) == 0 {
		return c.Trigger().Event.Target
	}
	return carry[0]
}

// PinnedToSubject is p naming the trigger's subject as the object it was, for
// an ability that resolves later ("when you do", "at the beginning of the next
// end step") and acts on it with PinnedHere. A card ID on its payload does not
// say which object it meant.
func (c *Context) PinnedToSubject(p game.EffectParams) game.EffectParams {
	if o := c.Trigger().Object; o != nil {
		p.Object = o.Ref()
	}
	return p
}

// PinnedHere is whether id, a card on this ability's payload, is still on the
// battlefield as the object the ability was pinned to. One created before it
// was pinned is judged by the battlefield alone.
func (c *Context) PinnedHere(id uuid.UUID) bool {
	ref := c.Item.Params.Object
	return OnBattlefield(c.Game, id) && (ref.ID != id || ref.Epoch == c.Game.ObjectEpochForEffect(id))
}

// isNewSourceObjectAsThis is isNewSourceObject for a site that names
// the source by construction ("this" whatever Context it was handed),
// so the group mark does not switch it off.
func (c *Context) IsNewSourceObjectAsThis(target uuid.UUID) bool {
	if c == nil || c.Item == nil || c.Game == nil || target == uuid.Nil || target != c.Item.SourceCardID {
		return false
	}
	return c.Game.AbilitySourceIsNewObjectForEffect(c.Item)
}

// sourceLeftBattlefield reports whether `target` is this context's own
// source and that source left the battlefield while the ability waited
// (#3667): "put a counter on this creature" after the creature was
// sacrificed in response has nothing to land on. Honours asGroupMember
// like isNewSourceObject.
func (c *Context) SourceLeftBattlefield(target uuid.UUID) bool {
	if c == nil || c.groupMember || c.Item == nil || c.Game == nil || target == uuid.Nil || target != c.Item.SourceCardID {
		return false
	}
	return c.Game.AbilitySourceLeftBattlefieldForEffect(c.Item)
}

// YouStillControl reports whether `target` is on the battlefield under
// this ability's controller. "Sacrifice that permanent" asks it of a
// permanent other than the source, which can have changed hands since the
// ability began to follow it (CR 701.21a).
func (c *Context) YouStillControl(target uuid.UUID) bool {
	if c == nil || c.Item == nil || c.Game == nil || !OnBattlefield(c.Game, target) {
		return false
	}
	card, ok := c.Game.LookupCardForEffect(target)
	return ok && card.Controller == c.Item.Controller
}

// SourceControlledByAnother reports whether `target` is this context's
// own source, still on the battlefield, and controlled by a player other
// than the ability's controller: someone gained control of it after the
// ability was put on the stack. "Sacrifice this permanent" does nothing
// then (CR 701.21a). Honours AsGroupMember like IsNewSourceObject.
func (c *Context) SourceControlledByAnother(target uuid.UUID) bool {
	if c == nil || c.groupMember || c.Item == nil || c.Game == nil || target == uuid.Nil || target != c.Item.SourceCardID {
		return false
	}
	if !OnBattlefield(c.Game, target) {
		return false
	}
	card, ok := c.Game.LookupCardForEffect(target)
	return ok && card.Controller != c.Item.Controller
}

// sourceIsNewObject is isNewSourceObject for a body written against
// (g, item) — the shape every triggered and activated Effect has — and
// the check a card file makes before it calls a game mutator on its
// own source directly rather than through a primitive.
func SourceIsNewObject(g *game.Game, item *game.StackItem) bool {
	return g != nil && g.AbilitySourceIsNewObjectForEffect(item)
}

// withoutNewSourceObject is `ids` minus this context's source when
// the source is a new object — for the primitives that take a list
// (TurnFaceDown, PhaseOut). Returns `ids` itself when nothing is
// dropped, so the common case allocates nothing.
func (c *Context) WithoutNewSourceObject(ids []uuid.UUID) []uuid.UUID {
	for i, id := range ids {
		if !c.IsNewSourceObject(id) {
			continue
		}
		out := append([]uuid.UUID(nil), ids[:i]...)
		for _, rest := range ids[i+1:] {
			if rest != id {
				out = append(out, rest)
			}
		}
		return out
	}
	return ids
}

// sourceIsStillThisPermanent reports whether the item's source is on
// the battlefield as the same object the ability came from — the test
// for a bullet that moves "this permanent" itself ("put Gandalf on top
// of its owner's library", "exile this artifact, then return it"). A
// source that died in response is in another zone, and one that left
// and came back is a new object (CR 400.7); either way the instruction
// finds nothing to move.
func SourceIsStillThisPermanent(g *game.Game, item *game.StackItem) bool {
	return item != nil && OnBattlefield(g, item.SourceCardID) && !SourceIsNewObject(g, item)
}

// sacrificeThisIfStillHere sacrifices the item's source while it is
// still the permanent the ability came from — the "or else" of
// "sacrifice this unless …" (Static Prison's energy, Icy Prison's any
// player). A source that has left, or come back as a new object, is
// not sacrificed (CR 400.7).
func SacrificeThisIfStillHere(ctx *Context) error {
	if !SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	return SacrificePermanent{Target: ctx.Item.SourceCardID}.Apply(ctx)
}

// SourceCounters is "the number of <kind> counters on <this>" for the
// resolving ability's own source: as it is now, or as it last existed on
// the battlefield once it has gone (CR 608.2h), including when its card
// is back as a new object (CR 400.7).
func SourceCounters(ctx *Context, kind string) int {
	info, ok := ctx.SourcePermanent()
	if !ok {
		return 0
	}
	return info.Counters[kind]
}

// SourcePowerOrLastKnown is "its power" for the resolving ability's own
// source, read the way SourceCounters reads its counters. It can be
// negative: a caller that makes or deals that many stops at zero.
func SourcePowerOrLastKnown(ctx *Context) int {
	info, ok := ctx.SourcePermanent()
	if !ok {
		return 0
	}
	return info.Power
}

// SourceToughnessOrLastKnown is "its toughness" for the resolving ability's
// own source, read the way SourcePowerOrLastKnown reads its power.
func SourceToughnessOrLastKnown(ctx *Context) int {
	info, ok := ctx.SourcePermanent()
	if !ok {
		return 0
	}
	return info.Toughness
}

// thisObject is the resolving ability's source as the object that deals the
// damage "this creature deals" (DealDamage.SourceObject): a source that has
// left still deals it, as it last existed (CR 113.7a, 608.2h), and a card
// that has come back is another object (CR 400.7). Nil when the source was
// never a permanent.
func thisObject(ctx *Context) *game.ObjectRef {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	return &ref
}
