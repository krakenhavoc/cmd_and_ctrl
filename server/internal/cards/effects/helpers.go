package effects

import (
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// thisGetsPlusOneZeroAndCantBeBlockedThisTurn is "this creature gets
// +1/+0 until end of turn and can't be blocked this turn" as a trigger's
// whole body (Nimrodel Watcher, Merfolk Cave-Diver): both halves land on
// the source only while it is still the permanent the ability came from
// (CR 400.7).
func ThisGetsPlusOneZeroAndCantBeBlockedThisTurn(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		ctx := NewContext(g, item)
		if err := (BoostUntilEOT{Target: item.SourceCardID, Power: 1, Label: label}).Apply(ctx); err != nil {
			return err
		}
		return RestrictUntilEOT{Target: item.SourceCardID, Restrictions: game.CantBeBlocked, Label: label}.Apply(ctx)
	}
}

// exileTheFirstTargetIfLegal is "Exile target <thing>" for a spell or
// ability whose first target is the one exiled (Baleful Mastery, Fall to
// Earth). It re-checks the target against the item's own targets rather
// than a captured slice, for undo safety, and does nothing for a target
// that is no longer legal (CR 608.2b).
func ExileTheFirstTargetIfLegal(ctx *Context) error {
	if ctx.Item == nil || len(ctx.Item.Targets) == 0 || !ctx.IsTargetLegal(ctx.Item.Targets[0]) {
		return nil
	}
	return ExileTarget{Target: ctx.Item.Targets[0].ID}.Apply(ctx)
}

// returnLegalGraveyardTargetsToHand returns every still-legal graveyard
// target to its owner's hand, in announce order — the body of the
// "return N target cards from your graveyard to your hand" spells whose
// count an optional cost raises (Peerless Recycling's gift, Blood
// Beckoning's kicker, #1716). A pick that left the graveyard in
// response is dropped by the CR 608.2b re-check before this runs.
func ReturnLegalGraveyardTargetsToHand(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// cardDied reports whether an EventLTB marks `source` going to the
// graveyard from the battlefield — i.e. it "died" (CR 700.4) — as
// opposed to being exiled, bounced, or tucked into the library.
// Dies-triggers gate their AppliesTo on this: a plain EventLTB fires
// for every battlefield exit, so matching on the event kind alone
// would mis-fire a "when ~ dies" ability on a bounce or a Path to
// Exile. The harvester stamps EventLTB.NewZone at every exit site.
// Added in S19 sub-PR 4.
func CardDied(ev game.Event, source *game.Card) bool {
	return ev.CardID == source.InstanceID && ev.NewZone == game.ZoneGraveyard
}

// resumeClause runs a prompt's continuation against the game the
// answer arrived in.
//
// The two lines every asynchronous clause in the catalog ends with: a
// nil `then` is a prompt nobody was waiting on, and a non-nil one gets
// a FRESH Context bound to the same stack item rather than one captured
// when the prompt was queued. An undo restores the game's fields in
// place, so the *Game a closure captured can be the wrong object by the
// time the player answers (the contract massEffect.apply spells out).
//
// Named because it is one idea rather than two coincidences: the clone
// gate found the body in ChoosePlayer and SacrificeChoice and the third
// copy would have been written the same way.
func resumeClause(g *game.Game, item *game.StackItem, then func(ctx *Context) error) error {
	if then == nil {
		return nil
	}
	return then(NewContext(g, item))
}

// IsBasicLand reports whether a card carries the Basic supertype
// (CR 205.4a) — read off Effective().Supertypes, not a "basic land"
// type-line substring. A Snow-Covered basic's type line is "Basic
// Snow Land — Plains": the word "Basic" and the word "Land" both
// appear, but never adjacent, so a substring match on "basic land"
// silently misses every snow basic. That was this function's
// original body, and it shipped 16 tutor / fetch call sites weaker
// than printed against a snow-basic-playing deck (#1334). Off the
// battlefield the effective supertypes are the printed ones.
//
// Used by tutor / fetch primitives that need to match Forest /
// Island / Mountain / Plains / Swamp / Wastes (and their snow
// counterparts) without enumerating each subtype. Path to Exile,
// Cultivate, and Solemn Simulacrum share this predicate; keep it
// here rather than duplicating the loop per-card.
func IsBasicLand(c game.Card) bool {
	if !c.IsLand() {
		return false
	}
	for _, s := range c.Effective().Supertypes {
		if s == "Basic" {
			return true
		}
	}
	return false
}

// lookAtTargetPlayersHandThenDraw is "Look at target player's hand.
// Draw a card." — Gitaxian Probe and Peek, which print the same two
// sentences at different prices.
//
// "Look at" is not "reveal", and that is the whole body: only the
// CASTER learns the hand, so each card is marked with the caster as a
// knower rather than routed through RevealHandForEffect, which would
// show the hand to the whole table — information neither printed card
// gives the other players.
//
// The hand is read at resolution, so a discard or a draw in response
// changes what is seen. A target player with no hand zone, or one who
// has left, is skipped and the draw still happens — the draw is not
// conditional on the look.
func LookAtTargetPlayersHandThenDraw(item *game.StackItem, ctx *Context) error {
	LookAtTargetPlayersHand(item, ctx)
	return DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
}

// lookAtTargetPlayersHand is "Look at target player's hand": the body
// of lookAtTargetPlayersHandThenDraw without the draw, and Glasses of
// Urza's whole ability. Only the resolving effect's controller learns
// the hand (see above).
func LookAtTargetPlayersHand(item *game.StackItem, ctx *Context) {
	if len(item.Targets) > 0 && item.Targets[0].Kind == game.TargetPlayer {
		if p := ctx.PlayerByID(item.Targets[0].ID); p != nil && p.Hand != nil {
			for i := range p.Hand.Cards {
				p.Hand.Cards[i].AddKnower(ctx.Controller())
			}
		}
	}
}

// returnTargetedCardToHand returns the resolving item's first
// targeted card to hand — "return target artifact card from your
// graveyard to your hand" (Buried Ruin) and every "return another
// target X card in your graveyard to your hand" trigger (Junk Diver,
// Myr Retriever) that has no clause beyond the return itself. The
// target's zone is whatever TargetCardInGraveyard already restricted
// it to; this is only the resolution half.
func ReturnTargetedCardToHand(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return ReturnFromGraveyard{
		Target: item.Targets[0].ID,
		Dest:   game.ZoneHand,
	}.Apply(NewContext(g, item))
}

// IsBasicLandOfAnySubtype is "a basic <A>, <B>, or <C> card" — the
// narrowed fetch predicate the multicolour fetch lands print. Shared
// by the New Capenna Overlook cycle (b08OverlookLand) and the Alara
// Panorama cycle (b43PanoramaFetch), which name the same clause with
// different costs around it.
//
// Post-layer subtypes are irrelevant here: the card being matched is
// in a LIBRARY, where nothing changes its type line. The subtypes named
// are words of the searching object's text (CR 612.2, #3984), read
// through the lens the search lends (HasSubtypeWord): an Overlook
// changed from "Forest" to "Swamp" and sacrificed to its own ability
// finds a Swamp, from its last-known words.
func IsBasicLandOfAnySubtype(subtypes ...string) func(game.Card) bool {
	want := append([]string(nil), subtypes...)
	return func(c game.Card) bool {
		if !IsBasicLand(c) {
			return false
		}
		for _, s := range want {
			if c.HasSubtypeWord(s) {
				return true
			}
		}
		return false
	}
}

// containsFoldASCII is a zero-alloc case-insensitive substring
// check for ASCII-only needles. The type lines we feed this come
// straight from Scryfall and are plain ASCII; if future text goes
// Unicode the caller should switch to strings.EqualFold + slicing.
func ContainsFoldASCII(haystack, needle string) bool {
	if len(haystack) < len(needle) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			h := haystack[i+j]
			if h >= 'A' && h <= 'Z' {
				h += 'a' - 'A'
			}
			if h != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// combatDamageToPlayerBy reports whether ev is combat damage dealt
// to a player by a creature that `controller` controls. The
// creature is looked up live: combat damage is dealt before SBAs
// run, so an attacker that traded with its blocker is still on the
// battlefield when its damage event fires. "Whenever a creature you
// control deals combat damage to a player" (Bident of Thassa,
// Coastal Piracy) gates on this. Added in S19 sub-PR 7.
//
// Caller must hold g.mu.
func CombatDamageToPlayerBy(ev game.Event, controller uuid.UUID, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
		return false
	}
	if p := g.PlayerByIDForEffect(ev.Target); p == nil {
		return false
	}
	src, ok := g.LookupCardForEffect(ev.Source)
	return ok && src.IsCreature() && src.Controller == controller
}

// damageToPlayerBy is combatDamageToPlayerBy without the CR 603
// combat-damage restriction. It exists for the printed text that
// says "deal damage" with no "combat" in it — Breeches, Brazen
// Plunderer and Malcolm, Keen-Eyed Navigator both print "Whenever
// one or more Pirates you control deal damage to your opponents",
// unlike Bident of Thassa, Coastal Piracy and every other caller of
// combatDamageToPlayerBy, which all print "combat damage" and must
// keep reading it that way.
//
// A SIBLING, not a broadened combatDamageToPlayerBy: docs/adding-cards.md's
// shared-file rule is append a function, never change an existing
// one's behaviour, and every existing caller of
// combatDamageToPlayerBy would silently widen if the combat check
// were dropped from it instead.
//
// Caller must hold g.mu.
func DamageToPlayerBy(ev game.Event, controller uuid.UUID, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 {
		return false
	}
	if p := g.PlayerByIDForEffect(ev.Target); p == nil {
		return false
	}
	src, ok := g.LookupCardForEffect(ev.Source)
	return ok && src.IsCreature() && src.Controller == controller
}

// --- Pirates deck helpers ----------------------------------------

// artifactEnteredUnderYourControl reports whether ev is an ETB for
// an artifact controlled by source's controller — the trigger
// condition shared by Reckless Fireweaver, Ingenious Artillerist and
// Quicksmith Genius.
//
// Batching gap: the real cards read "whenever one or more
// artifacts you control enter", one trigger for a simultaneous
// batch. The engine emits one EventETB per card, so a mass token
// creation fires the trigger once per artifact instead of once with
// a count. For every card here that means the same total damage —
// it only diverges for a card that cares about the batch size in a
// nonlinear way.
func IsArtifactEnteredUnderYourControl(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsArtifact() && c.Controller == source.Controller
}

// discardedByYou reports whether ev is a discard by source's
// controller.
func DiscardedByYou(ev game.Event, source *game.Card) bool {
	return ev.Kind == game.EventDiscardCard && ev.Actor == source.Controller
}

// exileFromGraveyardIfStillThere is "exile that [discarded] card from
// your graveyard": a no-op if the card has already left — answered in
// response with a reanimation, a madness cast, or anything else that
// moves it first — because "from your graveyard" names an object in
// one zone (CR 400.7). Bag of Holding's own trigger and Currency
// Converter's share this body verbatim (#1218); the linked-exile
// identity each reads back afterward is b27ExiledWith, keyed on the
// caller's own (source, label) pair, not on anything this function
// does.
func ExileFromGraveyardIfStillThere(g *game.Game, item *game.StackItem, cardID uuid.UUID) error {
	if !DiscardedCardStillInGraveyard(g, item, cardID) {
		return nil
	}
	return ExileTarget{Target: cardID}.Apply(NewContext(g, item))
}

// discardedCardStillInGraveyard reports whether the card a discard
// trigger names is still the object that was discarded: it is in a
// graveyard AND its object epoch is the one the trigger stamped when it
// fired (TriggerContext.Object, taken after the discard landed). A card
// that left the graveyard and came back is a new object (CR 400.7), so
// "exile that card" does nothing to it (#2453). An item with no stamp
// keeps the plain "is it in a graveyard" answer.
func DiscardedCardStillInGraveyard(g *game.Game, item *game.StackItem, cardID uuid.UUID) bool {
	if cardID == uuid.Nil {
		return false
	}
	if z := g.FindCardZoneForEffect(cardID); z == nil || z.Kind != game.ZoneGraveyard {
		return false
	}
	if item != nil && item.Trigger != nil && item.Trigger.Object != nil && item.Trigger.Object.ID == cardID {
		return g.ObjectEpochForEffect(cardID) == item.Trigger.Object.Epoch
	}
	return true
}

// eventCardHasType reports whether the card just discarded has
// any of the given type-line words ("Island", "Pirate", "Vehicle").
// The card is read from the graveyard, where its printed type line
// is intact.
// Needles must be lowercase — containsFoldASCII folds the haystack,
// not the needle.
func EventCardHasType(ev game.Event, g *game.Game, words ...string) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	for _, w := range words {
		if ContainsFoldASCII(c.TypeLine, w) {
			return true
		}
	}
	return false
}

// damageEachOpponentThenGainLife is "~ deals N damage to each opponent
// and you gain N life" as a whole effect (Y'shtola, Night's Blessed;
// Quintorius Kand).
func DamageEachOpponentThenGainLife(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if err := DamageToEachOpponent(g, item, n); err != nil {
			return err
		}
		return GainLife{Player: item.Controller, Amount: n}.Apply(NewContext(g, item))
	}
}

// damageToEachOpponent deals n damage to every opponent of the
// source's controller. The shared body of the "pings the table"
// pirates.
func DamageToEachOpponent(g *game.Game, item *game.StackItem, n int) error {
	ctx := NewContext(g, item)
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, opp := range ctx.Opponents() {
			if err := g.DealDamageToPlayerForEffect(ctx.Source(), opp, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// lootOne draws a card then queues the discard choice — "draw a
// card, then discard a card" in the printed order, so the drawn card
// is a legal discard exactly as it is in paper.
//
// The ORDER is the whole helper (#651, #2391). The discard is the
// continuation of the draw (drawThenDiscard), so it opens only once
// every draw has resolved, even one paused on a dredge offer. A card
// that reads the other way round
// ("discard a card, then ...") puts its second half in
// DiscardPrompt.Then instead.
func LootOne(g *game.Game, item *game.StackItem, n int) error {
	return DrawThenDiscard(g, item.Controller, item.SourceCardID, n, n, "")
}

// drawTwoThenDiscardOne is "draw two cards, then discard a card" as a
// modal bullet's body — Three Steps Ahead's and Sultai Charm's. The draw
// is the statement above the queue because the discard prompt is built
// from the post-draw hand.
func DrawTwoThenDiscardOne(item *game.StackItem, ctx *Context, _ int) error {
	return DrawThenDiscard(ctx.Game, item.Controller, item.SourceCardID, 2, 1, "")
}

// --- S21 sub-PR 3: aristocrats helpers ---------------------------

// diedCreature resolves the creature that just died from a dies
// (EventLTB → graveyard) event: the card as it now sits in the
// graveyard, plus ok=false when the event isn't a creature death.
//
// The card is read post-move, so Tapped / Counters are already
// cleared (CR 400.7) but TypeLine and Owner survive. Its controller is
// NOT read off it: "another creature YOU CONTROL dies" asks
// leftUnderControlOf(ev, card), the controller the exit stamped on the
// event (#1682), because a card in a graveyard has no controller
// (CR 108.4).
//
// Whether it WAS a creature is not read off that card (#1675). CR
// 603.10a: a leaves-the-battlefield ability looks back in time, and
// in the graveyard every effect that made the permanent a creature
// has stopped applying — a crewed Vehicle is an artifact again, an
// animated manland a land. So the test is the permanent's type as it
// last existed, which the exit stamps on the event (leftAsType).
func DiedCreature(ev game.Event, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !LeftAsType(ev, c, "creature") {
		return game.Card{}, false
	}
	return c, true
}

// leftAsType reports whether the permanent an EventLTB names had card
// type cardType ("creature", "artifact", "land", …) as it last existed
// on the battlefield (#1675, CR 603.10a) — Event.LastKnownTypes, the
// post-layer types the exit read with the card still in play. c is
// the card as it sits now, and is consulted only for an event that
// carries no last-known types (one logged before the field existed,
// or built by hand in a test), which is the pre-#1675 reading.
//
// Every dies / leaves-the-battlefield condition that asks "was it a
// creature / an artifact / a land" asks here, never c.IsCreature():
// the card in the graveyard, hand or exile no longer has the types an
// effect gave it.
func LeftAsType(ev game.Event, c game.Card, cardType string) bool {
	if was, known := ev.WasType(cardType); known {
		return was
	}
	return c.HasCardType(cardType)
}

// leftAsSubtype is leftAsType for a SUBTYPE (#1679, CR 603.10a):
// whether the permanent an EventLTB names was a Zombie / an Elf / an
// Egg as it last existed on the battlefield — Event.LastKnownSubtypes
// plus the "every creature type" flag, answered with Card.HasSubtype's
// semantics, so a printed changeling counts for every tribe and so
// does a creature under Maskwood Nexus or a lord's type grant. c is
// the card as it sits now, consulted only for an event that carries
// no last-known information.
//
// Every tribal dies / leaves-the-battlefield condition asks here,
// never dead.HasSubtype: in the graveyard no grant applies any more,
// so a creature that was a Zombie only through one reads as whatever
// it prints — and one an effect STOPPED being a Zombie reads as one
// again.
func LeftAsSubtype(ev game.Event, c game.Card, subtype string) bool {
	if was, known := ev.WasSubtype(subtype); known {
		return was
	}
	return c.HasSubtype(subtype)
}

// leftAsSupertype is leftAsType for a SUPERTYPE (#1682, CR 603.10a):
// whether the permanent an EventLTB names was legendary / snow as it
// last existed on the battlefield — Event.LastKnownSupertypes, the
// post-layer supertypes the exit read with the card still in play. A
// Clone that copied a legend was legendary, and is a plain Clone in
// the graveyard. c is the card as it sits now, consulted only for an
// event that carries no last-known information.
func LeftAsSupertype(ev game.Event, c game.Card, supertype string) bool {
	if was, known := ev.WasSupertype(supertype); known {
		return was
	}
	return c.HasSupertype(supertype)
}

// leftUnderControlOf is the player who controlled the permanent an
// EventLTB names as it last existed on the battlefield (#1682, CR
// 603.10a) — Event.LastKnownController. c is the card as it sits now,
// and its Controller is consulted only for an event that carries no
// stamp.
//
// Every "you control" / "an opponent controls" dies or
// leaves-the-battlefield condition asks here, never dead.Controller:
// "you control" is a question about the permanent, and a card in a
// graveyard has no controller (CR 108.4). A stolen creature sacrificed
// by its thief died under the THIEF's control, so the thief's
// Zulaport Cutthroat drains and the owner's does not. OWNER clauses —
// "its owner's graveyard", "under its owner's control", "a creature
// card you own" — read c.Owner and are not this question.
func LeftUnderControlOf(ev game.Event, c game.Card) uuid.UUID {
	if controller, known := ev.LeftUnderControlOf(); known {
		return controller
	}
	return c.Controller
}

// leftAsColor is leftAsType for a COLOUR (#1689, CR 603.10a): whether
// the permanent an EventLTB names was colour `color` ("B" for black)
// as it last existed on the battlefield — Event.LastKnownColors, the
// post-layer colours the exit read with the card still in play. A
// creature that was black only through an effect (Darkest Hour, a
// black-making static, an Aura) was black on the battlefield and is
// whatever it prints in the graveyard. c is the card as it sits now,
// consulted only for an event that carries no last-known information.
//
// Teysa, Orzhov Scion's "whenever another black creature you control
// dies" asks here, never dead.HasColor: in the graveyard no effect
// applies any more, so a creature painted black by Darkest Hour reads
// as whatever it prints, and one an effect painted another colour
// still reads as its printed colour.
func LeftAsColor(ev game.Event, c game.Card, color string) bool {
	if was, known := ev.WasColor(color); known {
		return was
	}
	return c.HasColor(color)
}

// leftWithKeyword is leftAsType for a KEYWORD (#4613, CR 603.10a): whether
// the permanent an EventLTB names had `keyword` ("deathtouch") as it last
// existed on the battlefield — Event.LastKnownKeywords, the post-layer
// abilities the exit read with the card still in play. A creature that had
// deathtouch only through an effect (a Gift of the Viper, a lord) had it on
// the battlefield and is a plain creature in the graveyard. c is the card as
// it sits now, consulted only for an event that carries no last-known
// information.
func LeftWithKeyword(ev game.Event, c game.Card, keyword string) bool {
	if was, known := ev.WasKeyword(keyword); known {
		return was
	}
	return game.HasKeyword(&c, keyword)
}

// diedWhileAttacking resolves the creature that just died from a dies
// event when it was ATTACKING as it died — "whenever an attacking
// creature dies" (Kardur, Doomscourge), Garna's "if it was attacking".
// The card is returned as it now sits in the graveyard, exactly as
// diedCreature returns it, so a "you control" clause reads its
// Controller the same way.
//
// The attack is read off the event, never the card: the exit took the
// creature out of combat and cleared Card.AttackingTarget before the
// event fired, and Event.AttackingTarget is the combat state as it
// last existed (#1661, CR 603.10a). So a creature that dies to combat
// damage, to a removal spell after blockers and to a sacrifice
// mid-combat all count, and one that was removed from combat first
// (a control change, CR 506.4) does not.
//
// No IsCreature check on the graveyard card, deliberately: only a
// creature attacks, and a crewed Vehicle that died attacking is an
// artifact again by the time it is in the graveyard. The event says
// what it was.
func DiedWhileAttacking(ev game.Event, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.AttackingTarget == uuid.Nil {
		return game.Card{}, false
	}
	return g.LookupCardForEffect(ev.CardID)
}

// diedWhileBlocking is diedWhileAttacking for a creature that was
// BLOCKING as it died — "whenever a blocking creature dies" (Death
// Tyrant). Event.BlockingTarget names the attacker it was blocking.
func DiedWhileBlocking(ev game.Event, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.BlockingTarget == uuid.Nil {
		return game.Card{}, false
	}
	return g.LookupCardForEffect(ev.CardID)
}

// IsToken reports whether a card is a token. Token type lines are
// stamped "Token Creature — Spirit" by the templates in tokens.go;
// "Token" isn't one of the supertypes ParseTypeLine knows, so a
// substring check on the printed line is the reliable test. The check
// itself is game.Card.IsToken, so the engine and the catalog can never
// disagree about what a token is.
func IsToken(c game.Card) bool {
	return c.IsToken()
}

// --- S22: attack triggers ----------------------------------------

// attackDeclared reports whether ev is `source` itself being
// declared as an attacker — "whenever this creature attacks"
// (Krenko, Tin Street Kingpin).
//
// EventAttack carries the attacking creature in CardID, exactly as
// EventETB carries the entering permanent. That is deliberate: a
// card printed "whenever this creature enters or attacks" (Sun
// Titan) is ONE ability with two trigger conditions, and the shared
// field lets it watch both kinds with the bare
// `ev.CardID == source.InstanceID` rather than a kind switch.
func AttackDeclared(ev game.Event, source *game.Card) bool {
	return ev.Kind == game.EventAttack && ev.CardID == source.InstanceID
}

// attackDeclaredByYou reports whether ev is any creature controlled
// by `controller` being declared as an attacker — "whenever a
// creature you control attacks" (Hellrider). EventAttack stamps the
// attacking creature's controller in Actor at declaration time.
//
// This deliberately includes the source itself when the source is
// the creature that attacked: the printed text is "a creature you
// control", not "another". A card that wants the "another" reading
// adds `ev.CardID != source.InstanceID`.
func AttackDeclaredByYou(ev game.Event, controller uuid.UUID) bool {
	return ev.Kind == game.EventAttack && ev.Actor == controller
}

// --- staples helpers (Commander staples pass) --------------------

// IsLandWithSubtype returns a SearchLibrary predicate matching any
// land whose type line carries `subtype`. Distinct from IsBasicLand:
// Nature's Lore fetches "a Forest card", which is any land with the
// Forest subtype — a Snow-Covered Forest or a Bayou both qualify,
// while IsBasicLand would admit an Island.
//
// Reads EFFECTIVE types and subtypes, which for the library-search
// callers (Nature's Lore, the fetchlands) is the printed type line
// verbatim — a card in a library has no layer cache. The difference
// shows up for the battlefield caller, the checkland condition
// youControlLandTyped: under Urborg, Tomb of Yawgmoth every land
// really is a Swamp, and Drowned Catacomb really does enter
// untapped off a Forest.
//
// Whole-token subtype match rather than a substring of the type
// line, so "Forest" no longer matches a card that merely has the
// word somewhere. Callers wanting "basic" semantics should compose
// with IsBasicLand instead.
//
// `subtype` is a word of the text of the object whose clause this is
// (CR 612.2, #3872), so it is read through the lens a lending walk
// gives the candidate (HasSubtypeWord): SearchLibrary, the targeting
// walk, the cost walks and the scans that lend their source. Nature's
// Lore under a Magical Hack fetches the Island it now names. A caller
// that applies it to a card nobody lent reads the printed word, so a
// card file never does that with a literal
// (TestNoHardCodedTextWordsInCardFiles).
func IsLandWithSubtype(subtype string) func(game.Card) bool {
	return func(c game.Card) bool {
		return c.IsLand() && c.HasSubtypeWord(subtype)
	}
}

// IsBasicLandExcept returns a predicate matching a basic land whose
// type line does NOT carry `subtype` — Farseek's "Plains, Island,
// Swamp, or Mountain" expressed as "a basic land that isn't a
// Forest". Cheaper and more future-proof than enumerating four
// subtypes, and it keeps the Wastes case out by accident rather
// than by omission (Wastes has no basic land type Farseek names,
// but it also isn't a Forest — a known sandbox over-permission,
// noted on the card).
func IsBasicLandExcept(subtype string) func(game.Card) bool {
	return func(c game.Card) bool {
		return IsBasicLand(c) && !ContainsFoldASCII(c.TypeLine, subtype)
	}
}

// IsLandWithAnySubtype is "a <A>, <B>, or <C> card" — any land
// carrying ANY of the named land subtypes, basic or not. Composes
// IsLandWithSubtype rather than re-scanning the type line, so it
// admits Hallowed Fountain and Indatha Triome (Plains Swamp Forest)
// exactly the way a fetchland's two-name landWithEitherSubtype does;
// this is that same shape generalised past two names.
//
// Farseek's "a Plains, Island, Swamp, or Mountain card" is this
// predicate over those four names — a land TYPE test, not a "basic"
// test, so it also excludes Wastes, which prints none of the four.
func IsLandWithAnySubtype(subtypes ...string) func(game.Card) bool {
	want := append([]string(nil), subtypes...)
	return func(c game.Card) bool {
		for _, s := range want {
			if IsLandWithSubtype(s)(c) {
				return true
			}
		}
		return false
	}
}

// controllerOfTarget resolves the controller of a targeted card, for
// the "its controller …" clause on Beast Within / Generous Gift /
// Nature's Claim. Returns ok=false when the target has left the
// battlefield between announce and resolution — the caller has
// already destroyed nothing in that case, so it just skips the
// rider rather than guessing whose token it is.
func ControllerOfTarget(ctx *Context, target uuid.UUID) (uuid.UUID, bool) {
	c, ok := ctx.Game.LookupCardForEffect(target)
	if !ok {
		return uuid.Nil, false
	}
	return c.Controller, true
}

// --- shared effect bodies (folded by #583) -------------------------

func ReturnTargetCardToHand(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return ReturnFromGraveyard{Target: item.Targets[0].ID, Dest: game.ZoneHand}.Apply(NewContext(g, item))
}

// putTargetOnTopOfOwnersLibrary is "put target <permanent> on top of
// its owner's library" as a spell's whole effect — Submerge, Set
// Adrift. The tuck is the last instruction, so the fire-and-forget
// form is right: nothing reads where the card went.
func PutTargetOnTopOfOwnersLibrary(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return ctx.Game.TuckToLibraryForEffect(item.Targets[0].ID, false)
}

// DestroyChosenPermanent is "Destroy target [permanent]." as an ability's
// Effect. ADR 0240: and every creature in a log with it that the ability
// targets too.
func DestroyChosenPermanent(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	ctx := NewContext(g, item)
	return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
		return DestroyTarget{Target: id}.Apply(ctx)
	})
}

// sourceDealsOneToFirstTarget is "{T}: this creature deals 1 damage to
// any target" — Goblin Sharpshooter's own ping and the ping Thornbite
// Staff GRANTS (ADR 0093), where the source is the equipped host. The
// ability's source deals 1 damage to the first chosen target.
//
// ADR 0240: and to every creature in a log with it that the ability
// targets too.
func SourceDealsOneToFirstTarget(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 {
		return nil
	}
	ctx := NewContext(g, item)
	return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
		return DealDamage{Source: item.SourceCardID, Target: id, Amount: 1}.Apply(ctx)
	})
}

// destroyFirstLegalCardTarget is the whole Effect of an activated
// ability whose printed text is "Destroy target [permanent]." — it
// re-checks legality through ctx.LegalTargets() (CR 608.2b) rather
// than trusting item.Targets[0] blindly, which matters for an
// activation whose target could leave the battlefield in response.
// Hopeful Initiate's and Staff of Compleation's destroy activations
// share this exact shape.
//
// ADR 0240: and every creature in a log with it that the ability targets
// too.
func DestroyFirstLegalCardTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if ref, ok := firstLegalCardTargetRef(ctx); ok {
		return EachTargetAndLogMate(ctx, ref, func(id uuid.UUID) error {
			return DestroyTarget{Target: id}.Apply(ctx)
		})
	}
	return nil
}

// exileFirstLegalCardTarget is destroyFirstLegalCardTarget's sibling
// for "Exile target [permanent]." — the first card target still legal
// at resolution (CR 608.2b) is exiled, and nothing happens when none
// is. Teysa, Orzhov Scion's and Hanged Executioner's activations.
//
// ADR 0240: and every creature in a log with it that the ability targets
// too.
func ExileFirstLegalCardTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if ref, ok := firstLegalCardTargetRef(ctx); ok {
		return EachTargetAndLogMate(ctx, ref, func(id uuid.UUID) error {
			return ExileTarget{Target: id}.Apply(ctx)
		})
	}
	return nil
}

// targetOpponentLosesAndYouGain is "target opponent loses n life and
// you gain n life" for a trigger whose target clause is a player. A
// target that is no longer legal is skipped, and the gain happens only
// when a target was drained. Vein Ripper.
func TargetOpponentLosesAndYouGain(g *game.Game, item *game.StackItem, n int) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, t.ID, -n); err != nil {
			return err
		}
		return GainLife{Player: item.Controller, Amount: n}.Apply(ctx)
	}
	return nil
}

// returnFirstLegalGraveyardTarget returns the first still-legal card
// target of a single-target "return target … card from your graveyard
// to <zone>" ability to `dest`, under its owner's control. A target
// that left the graveyard in response is skipped (CR 608.2b). The two
// named forms below are what a card's Effect slot takes.
func ReturnFirstLegalGraveyardTarget(g *game.Game, item *game.StackItem, dest game.ZoneKind) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return ReturnFromGraveyard{Target: t.ID, Dest: dest}.Apply(ctx)
		}
	}
	return nil
}

// returnFirstLegalGraveyardTargetToHand is "return target … card from
// your graveyard to your hand" — Codex Shredder, Samwise Gamgee.
func ReturnFirstLegalGraveyardTargetToHand(g *game.Game, item *game.StackItem) error {
	return ReturnFirstLegalGraveyardTarget(g, item, game.ZoneHand)
}

// returnFirstLegalGraveyardTargetToBattlefield is "return target …
// card from your graveyard to the battlefield" — Cauldron of Essence,
// Whisper, Blood Liturgist.
func ReturnFirstLegalGraveyardTargetToBattlefield(g *game.Game, item *game.StackItem) error {
	return ReturnFirstLegalGraveyardTarget(g, item, game.ZoneBattlefield)
}

// returnFirstLegalGraveyardTargetToBattlefieldTapped is "return target …
// card from your graveyard to the battlefield tapped" — Ratchet, Field
// Medic's and Terra, Herald of Hope's reflexive bodies.
func ReturnFirstLegalGraveyardTargetToBattlefieldTapped(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Tapped: true}.Apply(ctx)
		}
	}
	return nil
}

// returnFirstLegalGraveyardTargetUnderYourControl is "put target … card
// from a graveyard onto the battlefield under your control" — Captain
// N'ghathrod's end step, Ruthless Technomancer's return: the card enters
// under the item's controller, whoever owns it.
func ReturnFirstLegalGraveyardTargetUnderYourControl(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Controller: item.Controller}.Apply(ctx)
		}
	}
	return nil
}

// exileEveryLegalCardTarget is "exile up to N target permanents": each
// card target still legal as the ability resolves is exiled (CR 608.2b)
// — Karn Liberated's −3 and Angel of the Ruins.
func ExileEveryLegalCardTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// counterTheTargetSpell is the whole OnResolve of "Counter target
// spell." — Cancel's body, named so a new card calls it rather than
// adding another copy to that clone family.
//
// It is also the whole OnResolve of "Counter target spell, activated
// ability, or triggered ability" (#1211): CounterTarget takes a STACK
// ITEM id and has discriminated on item.Kind since S13.1, and a
// picked ability arrives in the same TargetRef a picked spell does.
// The name keeps the spell in it because the clause is what differs
// between the two families and the body is not — see Disallow,
// Voidslime, Stifle and Tale's End, which all call this.
func CounterTheTargetSpell(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 {
		return nil
	}
	return CounterTarget{StackID: item.Targets[0].ID}.Apply(ctx)
}

// counterTheChosenSpell is the Effect of an ACTIVATED ability that
// reads "Counter target spell" — Tidal Control's, Kozilek, the Great
// Distortion's. The first target still legal as the ability resolves
// (CR 608.2b) is countered; counterTheTargetSpell is the same body for
// a spell's OnResolve, which is handed the item instead.
func CounterTheChosenSpell(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		return CounterTarget{StackID: t.ID}.Apply(ctx)
	}
	return nil
}

// destroyTheTargetPermanent is the whole OnResolve of "Destroy target
// [permanent]." — Bedevil's body, named for the same reason.
//
// ADR 0240: and every creature in a log with it that the spell targets too.
func DestroyTheTargetPermanent(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
		return DestroyTarget{Target: id}.Apply(ctx)
	})
}

// tapChosenPermanent is the whole Effect of an activated ability whose
// printed text is "Tap target <permanent>." — Staff of Domination's
// fourth ability and Ring of the Lucii's second. Named because two
// cards shipping the same six lines is one helper waiting to exist
// (#583).
//
// ADR 0240: and every creature in a log with it that the ability targets
// too.
func TapChosenPermanent(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	ctx := NewContext(g, item)
	return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
		return TapTarget{Target: id}.Apply(ctx)
	})
}

// regenerateTheTargetPermanent is the whole Effect of "{cost}:
// Regenerate target [permanent]." — Asceticism's {1}{G} ability,
// Welding Jar's sacrifice, Goblin Chirurgeon's. What the three may
// point at differs and is declared on each ability's TargetSpec; what
// they DO is one line (CR 701.19a).
//
// A target that has left the battlefield by the time the ability
// resolves is a no-op (CR 701.19b), which the primitive handles;
// reading the target through LegalTargets is what makes an ability
// whose ONLY target is gone fizzle properly instead.
//
// ADR 0240: and every creature in a log with it that the ability targets
// too.
func RegenerateTheTargetPermanent(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := firstLegalCardTargetRef(ctx)
	if !ok {
		return nil
	}
	return EachTargetAndLogMate(ctx, t, func(id uuid.UUID) error {
		return Regenerate{Target: id}.Apply(ctx)
	})
}

// destroyTheTargetPermanentNoRegen is the same sentence with the
// CR 701.19c rider on the end — "Destroy target [permanent]. It can't
// be regenerated." Terminate, Mortify and Putrefy are that sentence
// and nothing else; they differ only in what their TargetSpec lets
// them point at, which is declared on the Spec rather than written
// here.
//
// It exists because #667 made the rider real: the three bodies were
// already identical and became a new clone family the moment they all
// grew the same extra field. One helper, three callers.
//
// ADR 0240: and every creature in a log with it that the spell targets too.
func DestroyTheTargetPermanentNoRegen(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
		return DestroyTarget{Target: id, CantBeRegenerated: true}.Apply(ctx)
	})
}

// returnThisCardFromYourGraveyard is the whole effect of a graveyard
// trigger that brings its own card back — Bloodghast's landfall,
// Narcomoeba's arrival (#925). The card is its own payload, so it
// reads the ID off item.SourceCardID rather than out of a closure,
// which is what lets both cards share one package-level func.
func ReturnThisCardFromYourGraveyard(g *game.Game, item *game.StackItem) error {
	// CR 400.7: a card that has left the graveyard since the ability
	// triggered — a second Bloodghast landfall after the first already
	// returned it — is a new object, and the ability does nothing. The
	// guard its two siblings below already have; without it the
	// resolution failed with "card instance not found in zone".
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ReturnFromGraveyard{
		Target: item.SourceCardID,
		Dest:   game.ZoneBattlefield,
	}.Apply(NewContext(g, item))
}

// damageToFirstTarget is "~ deals N damage to any target" — the whole
// body of Lightning Bolt and of Rift Bolt, which print the same
// sentence at different prices and with a keyword between them.
//
// It reads the FIRST target slot and nothing else, which is what a
// single "any target" clause fills, and does nothing when the slot is
// empty (CR 608.2b — every target became illegal, so the spell was
// countered by game rules before it got here; the guard is belt and
// braces).
//
// ADR 0240: a creature in a log with the target that the spell targets too
// is dealt the same damage.
func DamageToFirstTargetStep(amount int) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		if len(item.Targets) == 0 {
			return nil
		}
		return EachTargetAndLogMate(ctx, item.Targets[0], func(id uuid.UUID) error {
			return DealDamage{
				Source: ctx.Source(),
				Target: id,
				Amount: amount,
			}.Apply(ctx)
		})
	}
}

// EachLandIsAlso is "each land is a <basic land type> in addition to
// its other land types" — Urborg's sentence with the type as an
// argument, which is Yavimaya, Cradle of Growth.
//
// One layer-4 static, and an APPEND rather than a set: "in addition
// to" takes nothing away, so an Island keeps {U} and keeps its printed
// ability in slot 0. The intrinsic mana ability for the added type is
// not declared here — game.ManaAbilitiesForCard derives it from the
// EFFECTIVE subtypes (CR 305.6), which is the whole reason the
// sentence does anything.
//
// "Each land" is every land on the battlefield under every player's
// control, the source included. IsLand is read through the effective
// view on purpose: a permanent another layer-4 effect made a land is
// one, and CR 613.8a then makes this depend on that effect rather
// than race it by timestamp (ADR 0067).
//
// Contrast SetsBasicLandType, which is CR 305.7's REPLACEMENT (Magus
// of the Moon, Blood Moon) and takes the land's own rules text with
// it.
// putIndestructibleCounterOnSource is the ability effect body
// behind "…: Put an indestructible counter on this permanent" (Tekuthal,
// Inquiry Dominus; Solphim, Mayhem Dominus; Drivnod; Zopandrel): a no-op if something
// killed the source before the ability resolves, otherwise a counter
// on the source itself. The indestructible counter needs nothing
// else: the engine reads keyword counters itself (CR 122.1b, ADR 0101).
// plusOneCountersOnThis is "Put N +1/+1 counters on this creature" —
// the body most of the exhaust cards print (Prowcatcher Specialist,
// Greenbelt Guardian, Afterburner Expert, Elvish Refueler, Boom
// Scholar) and a common one outside them.
//
// Unlike putIndestructibleCounterOnSource beside it, it does NOT
// check that the source is still on the battlefield: AddCounter is a
// no-op on a card that has gone, and the two cards that read that
// check place a keyword counter on a source that must still be there.
// Keep them separate rather than merging them into one flagged helper.
func PlusOneCountersOnThis(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return AddCounter{
			Target: item.SourceCardID,
			Kind:   game.CounterPlusOne,
			N:      n,
		}.Apply(NewContext(g, item))
	}
}

// plusOneCounterOnThisIfStillHere is "put a +1/+1 counter on this
// creature" as the first step of a Do whose next step also acts on the
// source (Gwenna, Eyes of Gaea's untap, Pacesetter Paragon's double
// strike): nothing happens if the source has left or come back as a new
// object (CR 400.7).
func PlusOneCounterOnThisIfStillHere(ctx *Context) error {
	if !SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	return AddCounter{Target: ctx.Item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
}

// plusOneCounterOnTheTarget is "Put a +1/+1 counter on target creature"
// (Vastwood Fortification, Ingenious Leonin's first sentence): one counter
// through the counter pipeline on the first still-legal target card, and
// nothing for a target that is gone (CR 608.2b).
func PutPlusOneCounterOnTheTarget(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
}

// tapTargetAndStunIt is "Tap target creature. Put a stun counter on it."
// (Cryotheory Adept, Loch Mare): the first legal target is tapped and
// gets one stun counter; a target gone by resolution gets nothing.
func TapTargetAndStunIt(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ts := ctx.LegalTargets()
	if len(ts) == 0 {
		return nil
	}
	if err := (TapTarget{Target: ts[0].ID}).Apply(ctx); err != nil {
		return err
	}
	return AddCounter{Target: ts[0].ID, Kind: game.CounterStun, N: 1}.Apply(ctx)
}

func PutIndestructibleCounterOnSource() Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !B15OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		return AddCounter{Target: item.SourceCardID, Kind: game.CounterIndestructible, N: 1}.
			Apply(NewContext(g, item))
	}
}

// EachLandIsAlso is "Each land is also a <subtype>" (Yavimaya, Cradle
// of Growth; Urborg, Tomb of Yawgmoth). The type is a word of the
// source's text (CR 612.2, #3872), read through it as the layer pass
// applies the static: Yavimaya under a Magical Hack makes every land an
// Island too.
func EachLandIsAlso(subtype string) game.StaticAbility {
	return game.StaticAbility{
		Label: "Each land is also a " + subtype + ".",
		Layer: game.Layer4Type,
		AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
			return target.IsLand()
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			now := source.TextSubtype(subtype)
			for _, st := range c.Subtypes {
				if strings.EqualFold(st, now) {
					return
				}
			}
			c.Subtypes = append(c.Subtypes, now)
		},
	}
}

// permanentsControlledByMatching lists the permanents `playerID`
// controls that satisfy `pred`, in battlefield order — the candidate
// set behind "sacrifice an artifact of your choice" and its
// relatives.
//
// The fixed-predicate versions that predate it (landsControlledByPlayer,
// creaturesControlledByPlayer, NonlandPermanentsControlledBy) stay as
// they are; this is the shape for a clause whose filter is an ordinary
// CardPredicate, so the card file writes Artifact() rather than another
// battlefield loop.
//
// Caller must hold g.mu — it is an effect-time read.
func PermanentsControlledByMatching(g *game.Game, playerID uuid.UUID, pred CardPredicate) []uuid.UUID {
	if g == nil || playerID == uuid.Nil {
		return nil
	}
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != playerID {
			continue
		}
		if pred != nil && !pred(g, playerID, c) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// spellManaValueForEffect is "that spell's mana value" for a card that
// may or may not still be findable: zero when it is in no zone at all,
// and otherwise the CR 202.3e read that counts {X} only while the card
// is on the stack (#788).
//
// Caller must hold g.mu.
func SpellManaValueForEffect(g *game.Game, cardID uuid.UUID) int {
	c, ok := g.LookupCardForEffect(cardID)
	if !ok {
		return 0
	}
	mv, _ := g.ManaValueForEffect(c)
	return mv
}

// firstLegalPlayerTarget returns the first still-legal player slot on
// the item being resolved, or false when there is none. The CR 608.2b
// read for every single-player-target card: a target that became
// illegal in response is skipped, and a card whose only target is
// gone does nothing rather than erroring.
func FirstLegalPlayerTarget(ctx *Context) (uuid.UUID, bool) {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return t.ID, true
		}
	}
	return uuid.Nil, false
}

// youAndTargetOpponentEachDraw is "you and target opponent each draw a
// card" (Flumph, Teyo, Geometric Tactician): your draw, then the
// still-legal target's, as one Do so the second waits for any prompt
// the first asks (CR 608.2c, #4155).
func YouAndTargetOpponentEachDraw() Effect {
	return Do(
		DrawCards{N: 1},
		Instruction(func(ctx *Context) error {
			if p, ok := FirstLegalPlayerTarget(ctx); ok {
				return DrawCards{Player: p, N: 1}.Apply(ctx)
			}
			return nil
		}),
	)
}

// notACreature strips the Creature card type from a characteristic
// being built in layer 4: every "as long as <condition>, this isn't a
// creature" clause (a Theros God's devotion, The Warring Triad's
// graveyard gate, impending's time counters).
//
// The creature subtypes go with it, and so does "is every creature
// type", but not here: the layer pass applies CR 205.1a to every
// layer-4 effect (game/card_type_loss.go, #2041), so a God that isn't a
// creature is a "Legendary Enchantment" and an artifact creature keeps
// its artifact types.
//
// It does NOT touch power and toughness. A characteristic with no
// Creature type has no P/T that anything reads, and layer 7 runs
// after layer 4 in any case.
func NotACreature(c *game.Characteristic) {
	kept := make([]string, 0, len(c.Types))
	for _, t := range c.Types {
		if t != "Creature" {
			kept = append(kept, t)
		}
	}
	c.Types = kept
}

// EnteringPermanentChooser is the `Controller` hook every entry
// replacement that asks its own question shares: WHO is asked.
//
// One copy rather than three (#1198). The clone gate found the same
// sixteen lines in `EntersAsCopyOf` (copy_effects.go, CR 707.2's
// "enter as a copy of…?"), `EntersTappedUnlessYouPayLife`
// (shocklands.go) and `EntersTappedUnlessYouRevealFromHand`
// (reveal_lands.go), and it is the same RULE in all three rather than
// merely the same text: the question belongs to whoever is putting
// the permanent onto the battlefield.
//
// `ev.Actor` first, because the battlefield-entry path stamps
// Card.Controller only AFTER the replacement pipeline has run — so at
// this point src.Controller is whatever the card carried in the zone
// it is leaving, and the Actor is the one field guaranteed correct.
// The card's own controller, then its owner, are the fallbacks for an
// entry driven by something that stamped no actor.
func EnteringPermanentChooser(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
	if ev != nil && ev.Actor != uuid.Nil {
		return ev.Actor
	}
	if src == nil {
		return uuid.Nil
	}
	if src.Controller != uuid.Nil {
		return src.Controller
	}
	return src.Owner
}

// untapTheTarget is the Effect body for an ability whose whole
// instruction is "Untap target <something>". Four cards print it
// behind four different costs — Magewright's Stone ({1}, {T}),
// Wirewood Lodge ({G}, {T}), Quirion Ranger (return a Forest) and
// Wirewood Symbiote (return an Elf) — and the clause that differs
// between them is the TARGET clause, which lives on the ability, not
// this body.
//
// It walks ctx.LegalTargets() rather than indexing item.Targets so a
// target that became illegal in response is skipped (CR 608.2b) and
// the ability resolves doing nothing, which is the printed outcome.
// Named in #1213, where the third and fourth copies would have been
// written.
func UntapTheTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return UntapTarget{Target: t.ID}.Apply(ctx)
		}
	}
	return nil
}

// destroyEachLegalTarget is "destroy target …" for a clause of any
// count: every card target still legal at resolution is destroyed, and
// one that left in response is skipped (CR 608.2b). Curtains' Call's
// "two target creatures" and Wear Down's gift-promised "two target
// artifacts and/or enchantments" — and the one-target unpromised Wear
// Down, which is the same loop over one slot. A permanent chosen for two
// of the spell's "target" words (CR 115.3, Urgent Necropsy's artifact
// creature) is destroyed once.
func DestroyEachLegalTarget(_ *game.StackItem, ctx *Context) error {
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard || ctx.IsNewSourceObject(t.ID) || slices.Contains(ids, t.ID) {
			continue
		}
		ids = append(ids, t.ID)
	}
	if len(ids) > 0 {
		// ONE simultaneous event (CR 700.4, CR 603.10a), not a loop of
		// DestroyTarget: a Blood Artist among the targets sees every
		// death, not only the ones after its own (#4095).
		ctx.Game.DestroyPermanentsForEffect(ids)
	}
	return nil
}

// putPlusOneCounterOnEachLegalTarget places one +1/+1 counter on each
// still-legal target, skipping one that left or stopped qualifying in
// response (CR 608.2b). Shared by Phyrexian Scriptures ("put a +1/+1
// counter on each of X target creatures") and Rishkar, Peema Renegade
// ("put a +1/+1 counter on each of up to two target creatures") — the
// same loop as destroyEachLegalTarget, one primitive over.
func PutPlusOneCounterOnEachLegalTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// twoPlusOneCountersOnModeTarget is a mode's "Put two +1/+1 counters on
// target creature [you control]": the bullet's still-legal target gets two
// counters (CR 608.2b). Shared by Apothecary Stomper's first mode and Trash
// the Town's first Spree bullet.
func TwoPlusOneCountersOnModeTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 2}.Apply(ctx)
}

// plusOneCounterPlacementOnYourCreature is Hardened Scales' and
// Branching Evolution's shared predicate: "if one or more +1/+1
// counters would be PUT ON a creature you control" (CR 122.6 / CR
// 614.1 — placement only, ev.CounterDelta > 0 excludes a removal,
// #1291). Named here because both cards' AppliesTo bodies were
// byte-identical and the clone gate found the third growing copy
// before it could land.
func PlusOneCounterPlacementOnYourCreature(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if ev.Kind != game.RepEventCounter {
		return false
	}
	if ev.CounterDelta <= 0 {
		return false
	}
	if ev.CounterName != "+1/+1" {
		return false
	}
	target, ok := g.LookupCardForEffect(ev.CounterTarget)
	if !ok {
		return false
	}
	if !target.IsCreature() {
		return false
	}
	return target.Controller == src.Controller
}

// drawOnePerPicked is the "if you do, draw that many cards" tail of a
// resolution-time sacrifice pick: `player` draws one card for each
// permanent chosen, and nothing when none was. God-Eternal Bontu's and
// Sephiroth's shared Then (the clone gate found the second copy).
func DrawOnePerPicked(player uuid.UUID) func(ctx *Context, picked game.PromptedPicks) error {
	return func(ctx *Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		return DrawCards{Player: player, N: n}.Apply(ctx)
	}
}

// drainTargetOpponentOne is "target opponent loses 1 life and you gain
// 1 life" as a trigger's resolution: the first still-legal player
// target loses 1, then the item's controller gains 1. A target that
// left the game has already countered the ability (CR 608.2b), so
// nothing happens. Shared by Vengeful Bloodwitch, Sephiroth, Fabled
// SOLDIER and Sephiroth's Super Nova emblem.
func DrainTargetOpponentOne(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, t.ID, -1); err != nil {
			return err
		}
		return GainLife{Player: item.Controller, Amount: 1}.Apply(ctx)
	}
	return nil
}

// dealOneDamageToPlayerWhoDrew is "whenever an opponent draws a card,
// this [creature/enchantment] deals 1 damage to that player" —
// Underworld Dreams and Fate Unraveler. The drawer is read off the
// item's triggering event (item.Trigger.Event.Actor, ADR 0041 P9)
// rather than captured, so a table with this trigger waiting on the
// stack is a restore point. A drawer who has since left the game
// takes no damage.
func DealOneDamageToPlayerWhoDrew(g *game.Game, item *game.StackItem) error {
	drawer := item.Trigger.Event.Actor
	if g.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: drawer, Amount: 1}.Apply(NewContext(g, item))
}

// damagedCreatureReflectsChosenAmount is "whenever a [Dragon/Dinosaur]
// you control is dealt damage, it deals that much damage to any
// target that isn't a [Dragon/Dinosaur]" — Wrathful Red Dragon and
// Wrathful Raptors. The damaged permanent and the amount are read off
// the item's triggering event (item.Trigger.Event, ADR 0041 P9)
// rather than captured.
func DamagedCreatureReflectsChosenAmount(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 {
		return nil
	}
	return DealDamage{Source: item.Trigger.Event.Target, Target: item.Targets[0].ID, Amount: item.Trigger.Event.Amount}.Apply(NewContext(g, item))
}

// thatPlayerLosesOneLife is "you may have that player lose 1 life" —
// Blood Seeker's and Suture Priest's second ability, both triggered
// by a creature an opponent controls entering: the entering
// creature's controller, read off the trigger's last-known object
// (item.Trigger.Object, ADR 0041 P9), loses the life, and a departed
// player is asked nothing.
func ThatPlayerLosesOneLife(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Object == nil {
		return nil
	}
	victim := item.Trigger.Object.Controller
	if g.PlayerByIDForEffect(victim) == nil {
		return nil
	}
	return g.ChangePlayerLifeForEffect(item.SourceCardID, victim, -1)
}

// sourceDealsDamageToEachLegalTarget is the Effect "<this> deals N
// damage to <its target>": the ability's source deals `amount` to every
// target still legal at resolution (CR 608.2b). Niv-Mizzet, the
// Firemind's draw trigger and Balduvian Trading Post's "1 damage to
// target attacking creature" share it.
func SourceDealsDamageToEachLegalTarget(amount int) func(g *game.Game, item *game.StackItem) error {
	return SourceDealsComputedDamageToEachLegalTarget(func(*Context) int { return amount })
}

// sourceDealsComputedDamageToEachLegalTarget is
// sourceDealsDamageToEachLegalTarget for an amount read at resolution
// ("damage equal to 2 plus the sacrificed permanent's mana value" —
// Broadside Bombardiers). The amount is read once, before any damage is
// dealt.
func SourceDealsComputedDamageToEachLegalTarget(amount func(ctx *Context) int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		n := amount(ctx)
		return ctx.Game.DamageInstanceForEffect(func() error {
			for _, t := range ctx.LegalTargets() {
				if err := (DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	}
}

// bounceTheTarget is the OnResolve "Return target <permanent> to its
// owner's hand" as a spell's whole effect (Void Squall): the first
// target still legal as it resolves (CR 608.2b).
func BounceTheTarget(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return BounceToHand{Target: id}.Apply(ctx)
}

// flickerTheTargetToItsOwner is the OnResolve "Exile target creature
// you control, then return it to the battlefield under its owner's
// control" (Momentary Blink, Ephemerate): the creature comes back as a
// new object (CR 400.7) under its OWNER's control, which is the
// difference from Cloudshift's "under your control".
func FlickerTheTargetToItsOwner(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return Flicker{Target: id}.Apply(ctx)
}

// boostTheTargetUntilEOT is the OnResolve "Target creature gets +P/+T
// until end of turn": the one target slot, pumped until cleanup (CR
// 514.2). A target that became illegal never gets here (CR 608.2b: a
// spell whose only target is illegal is countered by the game rules).
// Artful Maneuver and Prey's Vengeance print it.
func BoostTheTargetUntilEOT(power, toughness int, label string) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
			return nil
		}
		return BoostUntilEOT{Target: item.Targets[0].ID, Power: power, Toughness: toughness, Label: label}.Apply(ctx)
	}
}

// boostTheTargetAndUnblockableThisTurn is the OnResolve "Target
// creature gets +P/+0 until end of turn and can't be blocked this
// turn" (Distortion Strike, Taigam's Strike): the pump and the
// restriction, both ending at cleanup.
func BoostTheTargetAndUnblockableThisTurn(power int, name string) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
			return nil
		}
		target := item.Targets[0].ID
		if err := (BoostUntilEOT{Target: target, Power: power, Label: name + " — power boost"}).Apply(ctx); err != nil {
			return err
		}
		return RestrictUntilEOT{Target: target, Restrictions: game.CantBeBlocked, Label: name + " — can't be blocked"}.Apply(ctx)
	}
}

// protectionFromAChosenColorForTheTarget is the OnResolve "Target
// creature you control gains protection from the color of your choice
// until end of turn" (Center Soul, Emerge Unscathed): the colour is
// chosen as the spell resolves, and asked as the colour the creature is
// protected FROM (#780), so a bot names the biggest threat. A target
// that left in response is asked nothing.
func ProtectionFromAChosenColorForTheTarget(name string) func(item *game.StackItem, ctx *Context) error {
	return func(item *game.StackItem, ctx *Context) error {
		var target game.TargetRef
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard {
				target = t
			}
		}
		if target.Kind != game.TargetCard {
			return nil
		}
		ChooseProtectionColorFor(ctx, item.Controller, target.ID, name, name+" — choose a color")
		return nil
	}
}

// tapTheFirstLegalTarget is "Tap target <permanent>" as an ability's
// whole effect: the first target still legal as it resolves (CR
// 608.2b). Citadel Siege's Dragons mode and Storm Elemental share it.
func TapTheFirstLegalTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		return TapTarget{Target: t.ID}.Apply(ctx)
	}
	return nil
}

// returnThisPermanentToOwnersHand is "Return this <permanent> to its
// owner's hand" as an ability's whole effect. It reads the source as
// the object the ability came from (CR 400.7): one that left and came
// back in response is a new object and stays where it is. Quicksilver
// Wall and Leashling share it.
func ReturnThisPermanentToOwnersHand(g *game.Game, item *game.StackItem) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	return BounceToHand{Target: item.SourceCardID}.Apply(NewContext(g, item))
}

// returnThisCardFromYourGraveyardToHand is "return this card from your
// graveyard to your hand" (Ringwraiths' trigger, Gollum, Patient
// Plotter's ability) and Spine of Ish Sah's "return it to its owner's
// hand" from the graveyard it died into. The card may have left the
// graveyard before the ability resolves; then it does nothing, since
// the card it names is gone.
func ReturnThisCardFromYourGraveyardToHand(g *game.Game, item *game.StackItem) error {
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ReturnFromGraveyard{Target: item.SourceCardID, Dest: game.ZoneHand}.Apply(NewContext(g, item))
}

// counterTheSpellIfNoManaWasSpent is "counter that spell" behind the
// intervening "if no mana was spent to cast it" (Vexing Bauble;
// Boromir, Warden of the Tower). CR 603.4: the "if" is checked again
// on resolution. A spell that is no longer on the stack answers "known
// nothing", but CounterTarget on a missing item is already a no-op, so
// the re-read is the honest check and not the guard.
func CounterTheSpellIfNoManaWasSpent(g *game.Game, item *game.StackItem) error {
	spell := item.Trigger.Event.CardID
	if !NoManaWasSpentToCast(g, spell) {
		return nil
	}
	return CounterTarget{StackID: spell}.Apply(NewContext(g, item))
}

// putChargeCounterOnThis is "put a charge counter on this permanent"
// as a trigger body (Door of Destinies, Black Market). A source that
// left and came back in response is a new object, so the counter goes
// nowhere (#1432).
func PutChargeCounterOnThis(g *game.Game, item *game.StackItem) error {
	if SourceIsNewObject(g, item) { // #1432
		return nil
	}
	return g.AddCounterForEffect(item.SourceCardID, "charge", 1)
}

// millHalfOfTargetPlayer is "target player mills half their library,
// rounded down" as an OnResolve: Traumatize, Overture. A target that
// left the game in response makes the spell do nothing.
func MillHalfOfTargetPlayer(_ *game.StackItem, ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return B22MillHalf(ctx, t.ID)
		}
	}
	return nil
}

// targetPlayerMills is "target player mills N cards" as a trigger's Effect:
// the player the item targets, if still legal as it resolves (CR 608.2b),
// mills N through the mill primitive. Scrabbling Skullcrab and Desperate
// Bloodseeker share it.
func TargetPlayerMillsEffect(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		p := TargetedPlayerOf(ctx)
		if p == uuid.Nil {
			return nil
		}
		return MillCards{Player: p, N: n}.Apply(ctx)
	}
}

// plusOneCounterOnChosenTargets is "put a +1/+1 counter on target
// creature": a triggered ability's Effect that reads the creature(s) the
// controller chose from the item and puts one counter on each that is
// still a legal target as it resolves (CR 608.2b). Ivy Lane Denizen and
// Sunrise Cavalier are the same body behind different conditions.
func PlusOneCounterOnChosenTargets(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if err := (AddCounter{Target: t.ID, Kind: "+1/+1", N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// searchForACardThenLoseLife is "Search your library for a card, put
// that card into your hand, then shuffle. You lose N life." as an
// ability's Effect body (The Cruelty of Gix's chapter II; Grim Tutor
// is the spell). The life is lost in the search's continuation, after
// the card is in hand, and whether or not a card was taken: it is not a
// cost.
func SearchForACardThenLoseLife(item *game.StackItem, ctx *Context, reason string, life int) error {
	source, controller := item.SourceCardID, item.Controller
	return SearchLibrary{
		Player:   controller,
		Dest:     game.ZoneHand,
		Limit:    1,
		Shuffle:  true,
		Reason:   reason,
		ThenTail: game.KeyedTail{Ref: ThenChangeLife, Player: controller, Source: source, N: -life},
	}.Apply(ctx)
}

// damageEachCreatureAndEachOpponent is "~ deals N damage to each
// creature and each opponent" (The Elder Dragon War's chapter I): one
// damage instance, every creature on the battlefield and then each
// opponent still in the game, in seat order. The controller is not
// dealt any — Pyrohemia's "each player" is the sibling that is.
func DamageEachCreatureAndEachOpponent(ctx *Context, n int) error {
	return DamageEachMatchingAndEachOpponent(ctx, Creature(), n)
}

// damageEachMatchingAndEachOpponent is damageEachCreatureAndEachOpponent
// for a narrower creature set: "N damage to each non-Villain creature and
// each opponent" (Avengers: Under Siege's chapter II).
func DamageEachMatchingAndEachOpponent(ctx *Context, match CardPredicate, n int) error {
	controller := ctx.Controller()
	return ctx.Game.DamageInstanceForEffect(func() error {
		if err := DamageEachMatching(ctx, match, n); err != nil {
			return err
		}
		for _, p := range ctx.Game.Seats {
			if p == nil || p.Eliminated || p.ID == controller {
				continue
			}
			if err := (DealDamage{Source: ctx.Source(), Target: p.ID, Amount: n}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// PlusOneCounterOnChosenTarget is the effect body of "put a +1/+1
// counter on target creature you control": it puts one counter on the
// first target that is still legal at resolution (CR 608.2b) and does
// nothing when none is. The target clause itself is declared on the
// ability (Idyllic Grange, Luminarch Aspirant).
func PlusOneCounterOnChosenTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
	}
	return nil
}

// bounceEachLegalTarget is "return [up to N] target <things> to their
// owners' hands" as a trigger or ability body: every target still legal at
// resolution goes to its owner's hand (CR 608.2b), a target that has gone
// is skipped, and none chosen is not an error. Nightscape Battlemage's
// kicker and Getaway Car share it.
func BounceEachLegalTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (BounceToHand{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// replacementSourceController is a static replacement's Controller when
// the effect is controlled by its source's controller (CR 616.1): the
// usual case for a permanent's own replacement effect. uuid.Nil for a
// missing source.
func replacementSourceController(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
	if src == nil {
		return uuid.Nil
	}
	return src.Controller
}

// PlusOneCounterOnTheTarget is "put a +1/+1 counter on target creature"
// (or "up to one target creature"): one counter on the item's first card
// target still legal as it resolves (CR 608.2b), nothing when none is
// (Shortcut to Mushrooms, Bifur, Melodic Rider, The Mountain-king's
// Return).
//
// ADR 0240: and one on every creature in a log with it that the item
// targets too.
func PlusOneCounterOnTheTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if t, ok := firstLegalCardTargetRef(ctx); ok {
		return EachTargetAndLogMate(ctx, t, func(id uuid.UUID) error {
			return AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
		})
	}
	return nil
}

// eachOpponentSacrificesACreature is "each opponent sacrifices a creature
// of their choice": every other player chooses and sacrifices their own
// (Ultimo, Civilization's End; Origin of Black Widow's chapter I).
func EachOpponentSacrificesACreature(g *game.Game, item *game.StackItem) error {
	return EachPlayerSacrifices{
		ExceptController: true,
		Match:            Creature(),
		Label:            "a creature",
	}.Apply(NewContext(g, item))
}

// returnTargetCreatureWithPlusOneCounter is the OnResolve of "return target
// creature card from your graveyard to the battlefield with a +1/+1 counter
// on it" (Generous Revival, Prison Break). The counter is a CR 614.1c
// "enters with".
func ReturnTargetCreatureWithPlusOneCounter(_ *game.StackItem, ctx *Context) error {
	return returnTargetCreatureWithPlusOneCounters(ctx, 1)
}

// returnTargetCreatureWithTwoPlusOneCounters is the same OnResolve with
// "two additional +1/+1 counters on it" (Evil Reawakened).
func ReturnTargetCreatureWithTwoPlusOneCounters(_ *game.StackItem, ctx *Context) error {
	return returnTargetCreatureWithPlusOneCounters(ctx, 2)
}

// returnTargetCreatureWithPlusOneCounters returns the first legal target
// from the graveyard under the caster's control with n +1/+1 counters as
// it enters (CR 614.1c).
func returnTargetCreatureWithPlusOneCounters(ctx *Context, n int) error {
	ts := ctx.LegalTargets()
	if len(ts) == 0 {
		return nil
	}
	_, err := ctx.Game.ReturnFromGraveyardWithCountersForEffect(ts[0].ID, ctx.Controller(), false,
		map[string]int{game.CounterPlusOne: n})
	if errors.Is(err, game.ErrCardNotFound) {
		return nil // CR 400.7: it left the graveyard in response
	}
	return err
}

// bounceTheTargetToHand is bounceTheTarget as a trigger or ability's Effect:
// "return target creature to its owner's hand" (or "up to one") for the first
// target still legal as it resolves (Chulane, Teller of Tales; Spider-Man
// 2099, Miguel O'Hara).
func BounceTheTargetToHand(g *game.Game, item *game.StackItem) error {
	return BounceTheTarget(item, NewContext(g, item))
}

// conniveFirstLegalTarget is "target creature you control connives": the
// announced creature, if still legal, connives (Mob Lookout, Scorpion,
// Seething Striker).
func ConniveFirstLegalTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return ConniveEach{Controller: ctx.Controller(), Creatures: []uuid.UUID{id}}.Apply(ctx)
}

// bounceTheTargetThenDraw is "Return target nonland permanent to its
// owner's hand. Draw a card." as a spell's whole OnResolve (Fantastic
// Bounce, Johann's Stopgap): the bounce, then the draw as a keyed tail
// that waits behind it, so a replacement or an order prompt on the
// return is answered before the card is drawn.
func BounceTheTargetThenDraw(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return BounceToHand{Target: item.Targets[0].ID, ThenTail: ctx.TailN(ThenDrawCards, 1)}.Apply(ctx)
}

// bounceTheTargetThenDrawIfKicked is "Return target nonland permanent to
// its owner's hand. If this spell was kicked, draw a card." as a spell's
// whole OnResolve (Whoosh!, Into the Roil): bounceTheTargetThenDraw's
// keyed draw, for one card when the kicker was paid and none otherwise.
func BounceTheTargetThenDrawIfKicked(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	draws := 0
	if ctx.WasKicked() {
		draws = 1
	}
	return BounceToHand{Target: item.Targets[0].ID, ThenTail: WithN(ctx.Tail(ThenDrawCards), draws)}.Apply(ctx)
}

// sacrificedSourceDealsItsPowerToTheTarget is "Sacrifice this creature:
// It deals damage equal to its power to <target>" as an activated
// ability's whole Effect (Hellhole Flailer, Heartfire Immolator). The
// sacrifice is the cost, so "its power" is the power the creature had as
// it last existed on the battlefield (CR 113.7a, ctx.SourcePermanent), and
// it is still the damage's source. Nothing is dealt for a power of 0 or
// less, or when the target is no longer legal (CR 608.2b).
func SacrificedSourceDealsItsPowerToTheTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, ok := ctx.SourcePermanent()
	legal := ctx.LegalTargets()
	if !ok || info.Power <= 0 || len(legal) == 0 {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: legal[0].ID, Amount: info.Power}.Apply(ctx)
}

// plusOneCountersEqualToItsPower puts X +1/+1 counters on the permanent
// id, where X is its power as the effect applies, with the layers applied
// (CR 608.2h). A permanent that has left the battlefield, or whose power
// is 0 or less, gets nothing (Railway Brawler, Heroes' Bane).
func PlusOneCountersEqualToItsPower(g *game.Game, item *game.StackItem, id uuid.UUID) error {
	if !OnBattlefield(g, id) {
		return nil
	}
	g.RecomputeLayersIfStaleLocked()
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.CurrentPower() <= 0 {
		return nil
	}
	return AddCounter{Target: id, Kind: game.CounterPlusOne, N: c.CurrentPower()}.Apply(NewContext(g, item))
}

// returnThisFromGraveyardWithAFinalityCounter is "<cost>: Return this card
// from your graveyard to the battlefield with a finality counter on it"
// (Uchbenbak, the Great Mistake; Gastal Thrillroller): the card comes back
// with the counter as it enters, and a card that left the graveyard in
// response stays where it is. Grim Reaper's Scythe's verb aimed at the
// source.
func ReturnThisFromGraveyardWithAFinalityCounter(g *game.Game, item *game.StackItem) error {
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return g.ReturnFromGraveyardWithCountersKeyedForEffect(item.SourceCardID, item.Controller, false,
		map[string]int{game.CounterFinality: 1}, game.KeyedTail{})
}

// returnCardsExiledWithToOwnersHands is "Return all cards exiled with this
// <permanent> to their owner's hand" (Bag of Holding, Connecting the Dots):
// every card still in exile that the source's ability labelled `label`
// put there (b27ExiledWith) returns to its OWNER's hand (CR 610.3). The
// source is usually sacrificed as the cost, which costs the reader
// nothing: the stack item keeps its instance ID, and the record was
// written against that ID while it was on the battlefield.
func ReturnCardsExiledWithToOwnersHands(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, id := range B27ExiledWith(g, item.SourceCardID, label) {
			if err := (BounceToHand{Target: id}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
}

// pumpEquippedCreatureUntilEOT is "equipped creature gets +P/+T until end
// of turn" (Umezawa's Jitte's first bullet, Adventuring Gear's landfall).
// The creature is the one the source is attached to as the ability
// resolves, read from the source's last-known information when the
// Equipment has left the battlefield (CR 608.2h). An unattached
// Equipment, or a host that has gone or is no longer a creature, pumps
// nothing.
func PumpEquippedCreatureUntilEOT(ctx *Context, power, toughness int, label string) error {
	source, ok := ctx.SourcePermanent()
	if !ok || source.AttachedObject == nil {
		return nil
	}
	host, ok := ctx.Game.PermanentForEffect(*source.AttachedObject)
	if !ok || host.Left {
		return nil
	}
	creature, found := ctx.Game.LookupCardForEffect(source.AttachedObject.ID)
	if !found || !creature.IsCreature() {
		return nil
	}
	return BoostUntilEOT{Target: source.AttachedObject.ID, Power: power, Toughness: toughness, Label: label}.Apply(ctx)
}

// exileThatManyYouMayPlayThisTurn is "exile that many cards from the top of
// your library. You may play those cards this turn", where "that many" is
// the triggering damage event's amount: Breeches' play-this-turn window over
// the trigger controller's own library. Thor, Guardian of Midgard and
// Virtue of Courage.
func ExileThatManyYouMayPlayThisTurn(g *game.Game, item *game.StackItem) error {
	return ExileTopWithPermission{
		From:    item.Controller,
		GrantTo: item.Controller,
		N:       item.Trigger.Event.Amount,
	}.Apply(NewContext(g, item))
}

// caveCount is "the number of Caves you control plus the number of Cave
// cards in your graveyard" (The Lost Caverns of Ixalan: Sinuous
// Benthisaur, Calamitous Cave-In), read when it is asked. A permanent
// whose instance is `except` is left out, for Cavernous Maw's "other
// Caves"; uuid.Nil leaves out nothing. Cave is a land type, read through
// the effective view on the battlefield (so a type grant counts) and the
// printed type line in the graveyard.
func CaveCount(g *game.Game, player, except uuid.UUID) int {
	n := B19ZombieCardsInGraveyard(g, player, "Cave")
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.InstanceID != except && c.IsLand() && c.HasSubtype("Cave") {
			n++
		}
	}
	return n
}

// returnDiedCardToBattlefieldTapped is "When enchanted creature dies,
// return it to the battlefield tapped under its owner's control" as the
// dies trigger's body (Ferocity of the Hunt, Fungal Fortitude): the card
// the trigger's event names comes back as a new object, tapped, under its
// OWNER's control. A token has no card to return, so it does nothing.
func ReturnDiedCardToBattlefieldTapped(g *game.Game, item *game.StackItem) error {
	_, err := g.ReturnToBattlefieldForEffect(item.Trigger.Event.CardID, uuid.Nil, true)
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

// whenThisEntersReturnAnotherPermanentYouControl is "When this creature
// enters, return up to one other target permanent you control to its
// owner's hand" (Mischievous Pup, Stickytongue Sentinel): the still-legal
// pick returns to its owner's hand (bounceTheTargetToHand), and choosing
// none returns nothing. "Other" is the object, never a name.
func WhenThisEntersReturnAnotherPermanentYouControl(cardName string) game.TriggeredAbility {
	return Targeting(
		WhenThisEnters(cardName+" — return up to one other target permanent you control to its owner's hand",
			BounceTheTargetToHand),
		Another(TargetPermanent("up to one other target permanent you control", YouControl())).WithCount(0, 1),
	)
}

// opponentsArtifactsEnterTapped is "Artifacts your opponents control enter
// tapped" (Manglehorn, Dauntless Dismantler): Kismet's CR 614 replacement
// narrowed to artifacts entering under another player's control. A token
// runs the same entry pipeline, so an opponent's Treasure enters tapped
// too.
func OpponentsArtifactsEnterTapped(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield {
				return false
			}
			entering, ok := g.LookupCardForEffect(ev.CardID)
			if !ok || entering.Controller == src.Controller {
				return false
			}
			return entering.IsArtifact()
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.EntersTapped = true
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// exileEachChosenCard is a choose-cards answer that exiles every picked
// card (Ego Drain's and Ruthless Negotiation's "exile a card from your
// hand"). The prompt's LiveZone has already dropped a pick that left.
func ExileEachChosenCard(g *game.Game, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := g.ExileCardForEffect(id); err != nil {
			return err
		}
	}
	return nil
}

// shieldCounterOnFirstTarget puts a shield counter on the ability's first
// target, if it is still there (CR 608.2b).
func ShieldCounterOnFirstTarget(ctx *Context) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return AddCounter{Target: t.ID, Kind: game.CounterShield, N: 1}.Apply(ctx)
}

// targetCantBlockThisCreature is "Target creature can't block this creature
// this turn." as an activated ability's body (Shrewd Hatchling, Screeching
// Griffin): the record bars only blocks of the ability's source, and a
// target gone by resolution gets nothing (CR 608.2b).
func TargetCantBlockThisCreature(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		return CantBlockThisCreatureThisTurn{Blocker: id, Attacker: item.SourceCardID, Label: label}.Apply(ctx)
	}
}
