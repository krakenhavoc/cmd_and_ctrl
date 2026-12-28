package effects

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// duration_grants.go — ADR 0093 PR 4 (#1584): an ability a RESOLVING
// spell or ability gives a permanent for a while.
//
//	"Until end of turn, target creature gains 'When this creature
//	 dies, return it to the battlefield tapped under its owner's
//	 control.'"                                        (Malakir Rebirth)
//	"Until end of turn, target creature gains '{T}: Return target
//	 nonland permanent to its owner's hand.'"         (Retraction Helix)
//	"I — This Saga gains '{T}: Add {C}.'"                  (Urza's Saga)
//
// The ability is a catalog BUNDLE the card declares in Spec.Grants,
// exactly as a Cryptolith Rite declares its own; what differs is only
// who says "has". A granting permanent's static says it for as long as
// the permanent is there (GrantAbilities). A resolving spell says it
// once, with a duration, and that is ADR 0041 phase 3's ScopedEffect
// record with a `grantAbilities` mod (game.GrantAbilitiesMod) — DATA,
// so a table holding one is still a restore point, and the layer pass
// turns it into the same layer-6 declaration a static makes. Every
// reader downstream — the `grant:` refs, the ability menus, the
// auto-tapper, the trigger harvest, CR 613.6 and CR 707.2 — is the
// static grant's code, unchanged.
//
// The affected set is locked at resolution (CR 611.2c): a creature
// that leaves and comes back is a new object without the ability
// (CR 400.7). That is Feign Death's whole design — the returned
// creature does not return again.

// GrantAbilitiesFor is "<affected> gains '<ability>' <duration>" from
// a resolving spell or ability:
//
//	return GrantAbilitiesFor{
//	    Target: t,
//	    Keys:   []string{feignDeathReturn},
//	    Label:  "Feign Death — the creature gains the return",
//	}.Apply(ctx)
//
// Keys name bundles some card declares in Spec.Grants; either
// spelling of game.GrantKey works. TestEveryDurationGrantKeyResolves
// holds every key written in the catalog to a registered bundle at
// build time, and Apply refuses an unregistered one at resolution.
type GrantAbilitiesFor struct {
	// Target pins the grant to one permanent. Ignored when Match is
	// set.
	Target uuid.UUID

	// Match selects the affected permanents, evaluated ONCE, now
	// (CR 611.2c) — "creatures you control gain … until end of turn".
	Match CardPredicate

	// Keys are the bundles granted.
	Keys []string

	// Also is the rest of the SAME effect, applied at the same
	// timestamp: Fake Your Own Death's "gets +2/+0 and gains …" is
	// Also: []game.Mod{game.ModifyPTMod(2, 0)}. One sentence, one
	// effect, one CR 613.7 timestamp. The grant is applied after
	// these, so a "loses all abilities and has '…'" in Also empties
	// the list before the grant is written (ADR 0046 §2).
	Also []game.Mod

	// Duration is how long the grant lasts (CR 611.2). Leave it zero
	// for "until end of turn"; otherwise build it with one of the
	// Duration* builders (durations.go) or game.IndefiniteDuration
	// pinned to its object for a grant with no stated duration
	// (CR 611.2a).
	Duration game.Duration

	// Label is attribution for logs and tests.
	Label string
}

// Apply registers the grant. Nothing matched registers nothing; a key
// no card registered is an error, because a grant of an unknown bundle
// would be a creature that silently has no new ability.
//
// Caller must be inside the resolution frame (holds g.mu write).
func (s GrantAbilitiesFor) Apply(ctx *Context) error {
	if len(s.Keys) == 0 {
		return fmt.Errorf("effects: GrantAbilitiesFor %q names no ability bundle", s.Label)
	}
	d := s.Duration
	if d.IsZero() {
		d = DurationUntilEndOfTurn(ctx)
	}
	mods := make([]game.Mod, 0, len(s.Also))
	mods = append(mods, s.Also...)
	mods = append(mods, game.GrantAbilitiesMod(s.Keys...))
	return ScopedEffectFor{
		Target:   s.Target,
		Match:    s.Match,
		Mods:     mods,
		Duration: d,
		Label:    eotLabel(s.Label, "ability grant"),
	}.Apply(ctx)
}

// checkGrantMods refuses a grantAbilities mod naming a bundle the
// catalog does not register, or one with a static the layer pass cannot
// apply — ADR 0093 Decision 10, amended 2026-10-10 (#2562) and
// 2026-10-15 (#3784): a granted static in layer 6, 7b, 7c or 7e, with no
// removal, grant or borrow of its own (game.GrantedStaticProblem). The
// same refusal
// TestEveryGrantKeyResolves makes of a granting static.
func CheckGrantMods(mods []game.Mod) error {
	for _, m := range mods {
		if m.Kind != game.ModGrantAbilities {
			continue
		}
		if len(m.Grants) == 0 {
			return fmt.Errorf("effects: a grantAbilities mod names no ability bundle")
		}
		for _, k := range m.Grants {
			if err := DurationGrantKeyProblem(k); err != "" {
				return fmt.Errorf("effects: %s", err)
			}
		}
	}
	return nil
}

// durationGrantKeyProblem is the one reading of "may a resolving
// effect grant this bundle": registered, and every static in it one a
// layer-6 grant can give. Empty when it may. Shared by the
// resolution-time check and the build-time scan.
func DurationGrantKeyProblem(key string) string {
	// LookupDef, not Defs: a derived part (a keyword part, S82 GAP12) is
	// answered from the entry it names.
	def := LookupDef(game.GrantKey(key))
	if def == nil {
		return fmt.Sprintf("ability grant %q names no bundle any card registers in Spec.Grants", key)
	}
	if problem := LayerGrantStaticProblem(def); problem != "" {
		return fmt.Sprintf("ability grant %q names a bundle with a static it cannot give: %s", key, problem)
	}
	return ""
}

// layerGrantStaticProblem is the first static in a bundle that a
// layer-6 grant cannot give (game.GrantedStaticProblem), or "" when
// there is none. ADR 0093 Decision 10 as amended 2026-10-10 (#2562) and
// 2026-10-15 (#3784).
func LayerGrantStaticProblem(def *game.CardDef) string {
	for _, s := range def.Static {
		if problem := game.GrantedStaticProblem(s); problem != "" {
			return problem
		}
	}
	return ""
}

// returnThisCreatureFromGraveyard is the body of the granted "When
// this creature dies, return it to the battlefield tapped under its
// owner's control [with <counters> on it]" — Feign Death, Fake Your
// Own Death and Malakir Rebirth all grant it. The trigger is the
// HOST's (ADR 0093 Decision 4), so "it" is the trigger's source: the
// card that died, now in its owner's graveyard. A token is gone
// (CR 111.7), and a card that has already left the graveyard is a new
// object the ability cannot find (CR 400.7), so both return nothing —
// ErrCardNotFound is swallowed, the CR 608.2b posture.
//
// "Still the object that died" is checked against the epoch the trigger
// stamped (#2156): the stamp is the battlefield object's epoch, and the
// graveyard object it became is one zone change later. A card that
// left the graveyard and came back under the same ID is a different
// object (CR 400.7) and is not returned.
//
// `then` is the rest of the sentence ("and you create a Treasure
// token") and runs whether or not the card came back: it is joined by
// "and", not "if you do".
func ReturnThisCreatureFromGraveyard(counters map[string]int, then func(ctx *Context) error) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if id, ok := DiedCard(g, item); ok {
			if _, err := g.ReturnFromGraveyardWithCountersForEffect(id, uuid.Nil, true, counters); err != nil && !errors.Is(err, game.ErrCardNotFound) {
				return err
			}
		}
		if then != nil {
			return then(ctx)
		}
		return nil
	}
}

// DiedCard is the card a "when this dies, return it" trigger returns: the
// source while it is still the object that died, or else another card of the
// melded or merged permanent it was, when a commander went to the command zone
// and left the rest behind (CR 712.21c, 730.3c). The graveyard return brings
// back any others with it. False when nothing is left to return.
func DiedCard(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	id := item.SourceCardID
	if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard && SameGraveyardObject(z, item) {
		return id, true
	}
	if ref := item.SourceObject; ref.ID == id && id != uuid.Nil {
		return g.StillThereOrSiblingForEffect(game.ObjectRef{ID: id, Epoch: ref.Epoch + 1}, game.ZoneGraveyard)
	}
	return uuid.Nil, false
}

// DiedEventCard is DiedCard for the permanent an ability watched die, named
// by its event (Luminous Broodmoth, Infernal Vessel).
func DiedEventCard(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	if item.Trigger == nil {
		return uuid.Nil, false
	}
	id := item.Trigger.Event.CardID
	if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
		return id, true
	}
	if obj := item.Trigger.Object; obj != nil && obj.Ref().ID == id {
		return g.StillThereOrSiblingForEffect(game.ObjectRef{ID: id, Epoch: obj.Ref().Epoch + 1}, game.ZoneGraveyard)
	}
	return uuid.Nil, false
}

// sameGraveyardObject reports whether the card the trigger names, now
// in graveyard zone z, is the very object that died: its object epoch
// is exactly one past the battlefield epoch stamped on the item. An
// item with no stamp (a snapshot older than #1418) keeps the old
// "is it in a graveyard" answer.
func SameGraveyardObject(z *game.Zone, item *game.StackItem) bool {
	ref := item.SourceObject
	if ref.ID != item.SourceCardID || ref.ID == uuid.Nil {
		return true
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == ref.ID {
			return z.Cards[i].ObjectEpoch == ref.Epoch+1
		}
	}
	return false
}
