package game

import "github.com/google/uuid"

// regeneration.go teaches the engine CR 701.19 — the keyword action
// that, until #667, the catalog could print and nothing could read.
//
// # What regeneration is, in the rules' own words
//
// CR 701.19a: "If the effect of a resolving spell or ability
// regenerates a permanent, it creates a shield for that permanent. …
// The next time that permanent would be destroyed this turn, instead
// its controller taps it, removes all damage marked on it, and
// removes it from combat."
//
// Four things are worth pulling out of that sentence, because each
// one decides a line of code below:
//
//   - It is a REPLACEMENT EFFECT on the destruction, not a trigger
//     and not a state-based action. So it lives where every other
//     replacement lives — the CR 614 pipeline — and it lives there as
//     an ENGINE built-in (builtin_replacements.go), not as a card's
//     declared effect, because the shield outlives the ability that
//     made it and belongs to the permanent rather than to a source.
//   - It is a SHIELD with a charge. "The next time" is one
//     destruction; regenerating twice is two shields and survives two
//     destructions. So the state is a COUNT on the permanent —
//     Card.RegenerationShields — decremented when it applies.
//   - It lasts UNTIL END OF TURN. Cleared by the cleanup sweep
//     (CR 514.2, rotation.go) beside the marked damage it is
//     bookkeeping-shaped like, and by the battlefield exit, because
//     CR 400.7 makes what lands in the next zone a new object.
//   - What it DOES is three things and only three: tap, remove all
//     damage, remove from combat. The permanent is not destroyed, so
//     it does not leave the battlefield, nothing "dies", and no
//     dies-trigger fires.
//
// # What regeneration does NOT stop
//
// This list is the reason the rider is declared on the event rather
// than inferred from "a permanent is on its way to a graveyard":
//
//	CR 701.21a  SACRIFICE. Never destruction. sacrifice.go routes
//	            through the same battlefield exit this does, and the
//	            ONLY thing that tells the two apart is the
//	            Destruction flag the destroy route sets.
//	CR 704.5f   toughness 0 or less — the creature is PUT INTO a
//	            graveyard, not destroyed.
//	CR 704.5i   a planeswalker at 0 loyalty — likewise.
//	CR 704.5v/w   a battle at 0 defense — sacrificed.
//	CR 704.5j   the legend rule — put into a graveyard.
//	CR 704.5m   an illegally attached Aura — put into a graveyard.
//	            Exile, bounce, tuck and mill, obviously.
//
// The SBA sweep is the awkward one, because ONE pass collects
// permanents doomed by all of CR 704.5f/g/h/i/v and destroys them as
// one simultaneous event (CR 704.3). Two of those arms are
// destruction and three are not, so the sweep carries the flag per
// permanent — see doomedPermanent in simultaneous.go.
//
// # "Can't be regenerated"
//
// CR 701.19c: an effect that says a permanent can't be regenerated
// ignores regeneration shields. CR 701.19c adds the part that is easy
// to get wrong: the shield is NOT used up. Damnation destroys a
// creature with a shield on it; if somehow it survived, the shield
// would still be there for the next destruction. So the rider gates
// AppliesTo rather than being consumed inside Replace.
//
// It rides as one bool from the destroying effect down to the event:
//
//	DestroyOptions{CantBeRegenerated: true}
//	  → destroyRouteWith(opts)        (the zoneRoute template)
//	  → ReplacementEvent.CantBeRegenerated
//	  → the built-in's AppliesTo says no.
//
// # Where the pieces are
//
//	Card.RegenerationShields        card.go — the shield count
//	RegenerateForEffect             here — "regenerate [permanent]"
//	regenerationShieldReplacement   builtin_replacements.go — the rule
//	applyRegenerationShieldLocked   here — what the shield DOES
//	clearRegenerationShieldsLocked  here, from rotation.go's cleanup
//	DestroyOptions                  here — the can't-be-regenerated rider
//
// Added in #667.

// DestroyOptions is the rider a destruction may print beyond "destroy
// it". One field today: CR 701.19c's "it can't be regenerated", which
// every wipe and kill spell that prints the clause passes.
//
// A struct rather than a bare bool because the destroy entry points
// are the catalog's most-used verbs and a second positional boolean
// at every call site would be unreadable; and because "if it would
// die, exile it instead" is the same shape of rider if it lands. (Umbra
// armor, CR 702.89, turned out to need no rider: "can't be regenerated"
// does not stop it, so it reads only ev.Destruction — umbra_armor.go.)
type DestroyOptions struct {
	// CantBeRegenerated makes this destruction ignore regeneration
	// shields (CR 701.19c). The shields are not spent — CR 701.19c
	// leaves them on the permanent for a later destruction that does
	// not say this.
	CantBeRegenerated bool
}

// firstDestroyOptions reads the optional rider off a variadic
// ...DestroyOptions parameter.
//
// The destroy verbs take the rider variadically because ~120 call
// sites in the engine, the catalog and their tests say "destroy this"
// with nothing to add, and making every one of them write an empty
// struct would be a hundred lines of noise around one real change.
// At most one is meaningful; a second is ignored rather than merged,
// because "destroy it twice, and the second time it can't be
// regenerated" is not a thing any card says.
func firstDestroyOptions(opts []DestroyOptions) DestroyOptions {
	if len(opts) == 0 {
		return DestroyOptions{}
	}
	return opts[0]
}

// RegenerateForEffect creates one regeneration shield for a
// permanent (CR 701.19a) — the whole of what "Regenerate target
// creature" does when it resolves. The shield sits on the permanent
// until it replaces a destruction or until the cleanup step, and a
// second call stacks a second shield.
//
// Returns ErrCardNotFound for a card that is not on the battlefield:
// CR 701.19b says regenerating a permanent that is not there does
// nothing, and a targeted regeneration whose target has already left
// is the ordinary way to reach that.
//
// It deliberately does NOT check whether the permanent could ever be
// destroyed. Regenerating an indestructible creature, or a land, is
// legal and wasteful, exactly as it is in paper.
//
// Caller must hold g.mu (a *ForEffect surface — it runs inside a
// resolution that already owns the write lock).
func (g *Game) RegenerateForEffect(cardID uuid.UUID) error {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return ErrCardNotFound
	}
	g.Battlefield.Cards[idx].RegenerationShields++
	return nil
}

// RegenerateWithCounterRiderForEffect is RegenerateForEffect for a shield
// that carries Skeleton Scavengers' rider: "Regenerate this creature. When
// it regenerates this way, put a +1/+1 counter on it." The shield is an
// ordinary one (CR 701.19a), and Card.RegenerationCounterShields counts the
// ones whose use is announced with EventRegenerated Amount 1. Those shields
// are their own built-in replacement (regenerationCounterShieldReplacement,
// #5631), so beside a shield from another source the permanent's controller
// chooses which one a destruction uses (CR 616.1): Matopi Golem's -1/-1
// counter comes only from its own shield.
//
// Caller must hold g.mu (write).
func (g *Game) RegenerateWithCounterRiderForEffect(cardID uuid.UUID) error {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return ErrCardNotFound
	}
	g.Battlefield.Cards[idx].RegenerationShields++
	g.Battlefield.Cards[idx].RegenerationCounterShields++
	return nil
}

// RegenerateWithOpponentMayDrawForEffect is RegenerateForEffect for a shield
// that carries Soldevi Sentry's rider: "Regenerate this creature. When it
// regenerates this way, that player may draw a card." `player` is the
// opponent the activation named; the regeneration's EventRegenerated carries
// them as its Target when the shield is used up.
//
// Caller must hold g.mu (write).
func (g *Game) RegenerateWithOpponentMayDrawForEffect(cardID, player uuid.UUID) error {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return ErrCardNotFound
	}
	c := &g.Battlefield.Cards[idx]
	c.RegenerationShields++
	c.RegenerationDrawers = append(c.RegenerationDrawers, player)
	return nil
}

// RegenerationShieldsOn reports how many regeneration shields a
// permanent is carrying. Zero for a card that is not on the
// battlefield.
//
// Exported for the wire view and for catalog tests; the rule itself
// reads the field directly.
//
// Caller must hold g.mu (read or write).
func (g *Game) RegenerationShieldsOn(cardID uuid.UUID) int {
	if idx := findCardOnBattlefield(g, cardID); idx >= 0 {
		return g.Battlefield.Cards[idx].RegenerationShields
	}
	return 0
}

// regenerationShieldAppliesLocked is the built-in's AppliesTo: does
// this permanent have a shield, and is this event a destruction the
// shield is allowed to replace?
//
// Three conditions, one per clause of the rule:
//
//	ev.Destruction        CR 701.19a — a shield replaces a
//	                      DESTRUCTION. A sacrifice, a zero-toughness
//	                      SBA, an exile or a bounce takes the same
//	                      battlefield exit and is not one.
//	regenerationRefused   CR 701.19c — the destroying effect said no,
//	                      or the permanent can't be regenerated this
//	                      turn (ADR 0108 §2). Gated here rather than
//	                      inside Replace so the shield is not spent
//	                      (CR 701.19c).
//	shields > 0           there is a shield to spend.
//
// Caller must hold g.mu.
//
// Since #5631 it counts only the shields that carry no counter rider
// (Card.RegenerationCounterShields): those are the second built-in's,
// regenerationCounterShieldAppliesLocked below, so a permanent with both
// kinds up has two applicable replacements and its controller picks which
// shield is used (CR 616.1).
func (g *Game) regenerationShieldAppliesLocked(ev *ReplacementEvent) bool {
	c := g.regenerationShieldTargetLocked(ev)
	return c != nil && c.RegenerationShields-c.RegenerationCounterShields > 0
}

// regenerationCounterShieldAppliesLocked is the counter-rider built-in's
// AppliesTo (#5631): the permanent carries a shield that an ability made
// with "when it regenerates this way, put a counter on it" (Skeleton
// Scavengers, Matopi Golem), and the destruction may be regenerated.
//
// Caller must hold g.mu.
func (g *Game) regenerationCounterShieldAppliesLocked(ev *ReplacementEvent) bool {
	c := g.regenerationShieldTargetLocked(ev)
	return c != nil && c.RegenerationCounterShields > 0 && c.RegenerationShields > 0
}

// regenerationShieldTargetLocked is the half both shield built-ins share:
// the permanent a destruction is about, when a shield may replace it (the
// event is a destruction, CR 701.19a, and nothing says it can't be
// regenerated, CR 701.19c). Nil otherwise.
//
// Caller must hold g.mu.
func (g *Game) regenerationShieldTargetLocked(ev *ReplacementEvent) *Card {
	if ev == nil || ev.Kind != RepEventMove || !ev.Destruction {
		return nil
	}
	c := findBattlefieldCard(g, ev.CardID)
	if c == nil || g.regenerationRefusedLocked(ev, c) {
		return nil
	}
	return c
}

// regenerationRefusedLocked is THE regeneration gate (ADR 0108 §2,
// CR 701.19c): this destruction may not be replaced by a regeneration,
// because the destroying instruction said "it can't be regenerated"
// (ev.CantBeRegenerated) or because the permanent itself has been told
// it can't be regenerated this turn (a live ModCantBeRegenerated
// record — Incinerate, Whippoorwill). Every regeneration reads it: the
// shield built-in above, and every catalog static regeneration through
// RegenerationAllowedForEffect (CR 701.19b — "If this creature would be
// destroyed, regenerate it" is a regeneration too). A census test holds
// the catalog to it (static_regeneration_census_test.go).
//
// Caller must hold g.mu.
func (g *Game) regenerationRefusedLocked(ev *ReplacementEvent, c *Card) bool {
	return ev.CantBeRegenerated || g.permanentCantBeRegeneratedLocked(c)
}

// permanentCantBeRegeneratedLocked reports whether a live
// ModCantBeRegenerated record covers the permanent `c`: pinned to that
// object (CR 400.7), until cleanup (CR 514.2).
//
// Caller must hold g.mu.
func (g *Game) permanentCantBeRegeneratedLocked(c *Card) bool {
	if c == nil {
		return false
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope == ScopeNone && scopedEffectHasMod(e, ModCantBeRegenerated) && affectedPredicate(e.Affected)(c, g, nil) {
			return true
		}
	}
	// #1946: "creatures dealt damage by <it> this turn can't be
	// regenerated" — Runesword's record and Bone Shaman's static.
	return g.dealtDamageCantBeRegeneratedLocked(c)
}

// PermanentCantBeRegeneratedForEffect is permanentCantBeRegeneratedLocked
// by instance ID, for the view's chip (ADR 0108 §2 decision 5). False for
// a card that is not on the battlefield.
//
// Caller must hold g.mu (read or write).
func (g *Game) PermanentCantBeRegeneratedForEffect(cardID uuid.UUID) bool {
	return g.permanentCantBeRegeneratedLocked(findBattlefieldCard(g, cardID))
}

// CantBeRegeneratedThisTurnForEffect is "<that permanent> can't be
// regenerated this turn" (ADR 0108 §2, #1887; CR 701.19c): Incinerate,
// Whippoorwill, Furnace Brood. Until cleanup, no regeneration shield on
// it is applied — and none is used up — and no static regeneration
// replaces its destruction. Pinned to the object (CR 400.7), so a
// permanent that is flickered comes back free of it. Registers nothing
// for a card that is not on the battlefield.
//
// Caller must hold g.mu (write).
func (g *Game) CantBeRegeneratedThisTurnForEffect(sourceID, cardID uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(cardID)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, uuid.Nil,
		[]Mod{{Kind: ModCantBeRegenerated}}, g.PinnedTo(g.UntilEndOfTurnDuration(), cardID),
		label, timeNowUnixNano())
}

// RegenerationAllowedForEffect is the gate a catalog STATIC regeneration
// asks in its AppliesTo (CR 701.19b — "If this creature would be
// destroyed, regenerate it", Clergy of the Holy Nimbus): ev is a
// destruction of the permanent `cardID`, which is on the battlefield,
// and nothing says it can't be regenerated (regenerationRefusedLocked).
// The census test in the catalog fails a replacement that answers a
// destruction with RegenerateInsteadForEffect without asking this.
//
// Caller must hold g.mu.
func (g *Game) RegenerationAllowedForEffect(ev *ReplacementEvent, cardID uuid.UUID) bool {
	if ev == nil || ev.Kind != RepEventMove || !ev.Destruction || ev.CardID != cardID {
		return false
	}
	c := findBattlefieldCard(g, cardID)
	return c != nil && !g.regenerationRefusedLocked(ev, c)
}

// RegenerateInsteadForEffect is a static regeneration's Replace (CR
// 701.19b): the destruction is replaced — remove all damage marked on
// the permanent, its controller taps it, and it is removed from combat
// — with no shield spent, since a static ability has none. Its AppliesTo
// must be RegenerationAllowedForEffect.
//
// Caller must hold g.mu (write).
func (g *Game) RegenerateInsteadForEffect(ev *ReplacementEvent) {
	if ev == nil {
		return
	}
	idx := findCardOnBattlefield(g, ev.CardID)
	if idx < 0 {
		return
	}
	g.regenerateLocked(ev, &g.Battlefield.Cards[idx], 0, uuid.Nil)
}

// applyRegenerationShieldLocked is the built-in's Replace: spend one
// shield and perform the regeneration (CR 701.19a).
//
// The destruction is CANCELLED rather than redirected. "Instead" with
// a null zone change is exactly what ev.Cancel() means everywhere
// else in this pipeline, and it is what makes the rest fall out
// right: the permanent never leaves, so MoveCard's battlefield-exit
// cleanup never runs, no EventLTB fires, nothing dies, and
// destroyedThisWayLocked reads the live board and counts no
// destruction (#815).
//
// Then the three things the rule names, in its order:
//
//   - TAP IT. Not "tap it if it is untapped" — a tapped permanent
//     simply stays tapped, which is what assigning true does. Only an
//     untapped one becomes tapped, so only it emits EventTapCard.
//   - REMOVE ALL DAMAGE. Through the same clearBattlefieldDamage the
//     cleanup step and the battlefield exit use, so "what clearing
//     means" — the damage AND the CR 702.2c deathtouch mark — is
//     written down once (#708 / #816). This is also what stops the
//     lethal-damage state-based action (CR 704.5g) from destroying
//     the creature again on the very next pass: the damage that
//     doomed it is gone, so the SBA finds nothing. Without it a
//     regenerated creature would spend its shields in a loop and die
//     anyway.
//   - REMOVE IT FROM COMBAT. Through #921's removeFromCombatLocked,
//     which clears the attack and block ANNOUNCEMENTS as well as the
//     declarations (CR 506.4, #871).
//
// The shield is decremented FIRST, so a Replace that somehow re-enters
// the pipeline cannot spend the same shield twice.
//
// Caller must hold g.mu.
//
// This is the shield WITHOUT a counter rider (#5631). One that carries
// the rider is spent by applyRegenerationCounterShieldLocked, the other
// built-in's Replace, only when its controller has picked it (CR 616.1),
// so "when it regenerates this way" fires only for that ability's own
// shield.
func (g *Game) applyRegenerationShieldLocked(ev *ReplacementEvent) {
	if ev == nil {
		return
	}
	idx := findCardOnBattlefield(g, ev.CardID)
	if idx < 0 {
		return
	}
	c := &g.Battlefield.Cards[idx]
	if c.RegenerationShields-c.RegenerationCounterShields <= 0 {
		return
	}
	c.RegenerationShields--
	g.spendRegenerationRiderLocked(c)
	var drawer uuid.UUID
	if len(c.RegenerationDrawers) > 0 {
		drawer = c.RegenerationDrawers[0]
		c.RegenerationDrawers = c.RegenerationDrawers[1:]
	}
	g.regenerateLocked(ev, c, 0, drawer)
}

// applyRegenerationCounterShieldLocked is the counter-rider built-in's
// Replace (#5631): spend one shield an ability made with "when it
// regenerates this way, put a counter on it" and regenerate, announcing it
// with EventRegenerated Amount 1, which that ability's trigger reads.
//
// Caller must hold g.mu (write).
func (g *Game) applyRegenerationCounterShieldLocked(ev *ReplacementEvent) {
	if ev == nil {
		return
	}
	idx := findCardOnBattlefield(g, ev.CardID)
	if idx < 0 {
		return
	}
	c := &g.Battlefield.Cards[idx]
	if c.RegenerationCounterShields <= 0 || c.RegenerationShields <= 0 {
		return
	}
	c.RegenerationShields--
	c.RegenerationCounterShields--
	g.regenerateLocked(ev, c, 1, uuid.Nil)
}

// regenerateLocked is what regenerating DOES (CR 701.19a/b), shield or
// static: the destruction is cancelled, the permanent is tapped, its
// damage is removed and it leaves combat.
//
// Caller must hold g.mu (write).
func (g *Game) regenerateLocked(ev *ReplacementEvent, c *Card, rider int, drawer uuid.UUID) {
	ev.Cancel()
	// CR 701.19a/b: "its controller taps it". The creature BECOMES
	// tapped, so "whenever ~ becomes tapped" sees it, as every other tap
	// does (#4597). A permanent that was already tapped stays tapped and
	// does not become tapped again, so it announces nothing.
	// S11-06: one that can't become tapped (Ood Sphere) is regenerated
	// and stays untapped.
	becameTapped := !c.Tapped && !g.CantBecomeTappedLocked(c)
	if becameTapped {
		c.Tapped = true
	}
	clearBattlefieldDamage(c)
	g.removeFromCombatLocked(c)
	id, controller := c.InstanceID, c.Controller
	if becameTapped {
		g.EmitEvent(Event{Kind: EventTapCard, Actor: controller, CardID: id})
	}
	g.EmitEvent(Event{
		Kind:   EventRegenerated,
		Actor:  controller,
		Source: id,
		CardID: id,
		// Amount is 1 when the shield carried a counter rider
		// (RegenerateWithCounterRiderForEffect), 0 for every other.
		Amount: rider,
		// Target is the player Soldevi Sentry's shield named, uuid.Nil for
		// every other regeneration.
		Target: drawer,
	})
}

// clearRegenerationShieldsLocked drops every unused shield on the
// board. CR 701.19a scopes a shield to the turn it was created in, so
// the cleanup step's sweep is where it ends (rotation.go,
// sweepTurnEndLocked) — the same pass that removes marked damage, and
// for the same reason: both are per-turn state on one permanent.
//
// Idempotent, like everything else in that sweep.
//
// Caller must hold g.mu.
func (g *Game) clearRegenerationShieldsLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		g.Battlefield.Cards[i].RegenerationShields = 0
		g.Battlefield.Cards[i].RegenerationCounterShields = 0
		g.Battlefield.Cards[i].RegenerationDrawers = nil
	}
}
