package game

import "github.com/google/uuid"

// face_down.go — face-down objects (CR 406.3a, CR 708), ADR 0069.
//
// Everything a face-down object needs is a pure function of ONE field,
// Card.FaceDownKind:
//
//	who may look at it        faceDownViewersLocked   (decision 2)
//	what its characteristics  faceDownCharacteristic  (decision 3)
//	whether it has any text   CatalogKey's guard      (decision 4)
//
// The kind rather than the zone, because a Card knows nothing about
// where it is and the engine has no Card.Zone. That is what lets the
// projection sit on a Card method with no *Game in reach, and it is
// what makes "is this a CR 708.2 object" one comparison at every read
// point instead of a zone lookup.

// FaceDownKind is WHY an object is face down. The zero value is "face
// up"; a non-empty kind and Card.FaceDown are set and cleared
// together by SetFaceDown / ClearFaceDown.
type FaceDownKind string

const (
	// FaceDownNone is face up. Named so a switch reads as one.
	FaceDownNone FaceDownKind = ""

	// FaceDownExiled is CR 406.3's plain face-down exile: NO player
	// may examine it, the player who exiled it included. Necropotence
	// is the only card in the catalog that makes one.
	FaceDownExiled FaceDownKind = "exiled"

	// FaceDownForetold is CR 702.143b's foretell exile. Its OWNER may
	// look at it (CR 702.143d, permitted by CR 406.3a); nobody else
	// may. Not made by anything yet — #658.
	FaceDownForetold FaceDownKind = "foretold"

	// FaceDownManifested is CR 701.40's manifest: the top card of a
	// library put onto the battlefield face down as a 2/2.
	FaceDownManifested FaceDownKind = "manifested"

	// FaceDownMorphed is CR 702.37's morph — a spell cast face down
	// and the permanent it resolves into. Not made by anything yet —
	// #95.
	FaceDownMorphed FaceDownKind = "morphed"

	// FaceDownDisguised is CR 702.168's disguise: morph plus ward
	// {2}. Not made by anything yet — #95.
	FaceDownDisguised FaceDownKind = "disguised"

	// FaceDownDisguisedGranted is disguise an effect GRANTED a card that
	// prints none, whose disguise cost is the card's mana cost (Disguise
	// Agent's "Commanders you own have disguise. Their disguise cost is
	// equal to their mana cost.", S82 GAP10 seam S10-03). The body is
	// disguise's (the 2/2 with ward {2}, CR 702.168a). Its own kind
	// rather than `disguised` because the cost of turning it face up is
	// not on the card's catalog row (ADR 0082 decision 4 reads a
	// disguised permanent's off its declared cast): CR 611.3d keeps the
	// granted ability with the object until the end of the game, so the
	// kind is that record, and TurnFaceUpOffers prices it at the card's
	// mana cost whether or not the granting permanent is still there.
	FaceDownDisguisedGranted FaceDownKind = "disguised_granted"

	// FaceDownCloaked is CR 701.58's cloak: manifest plus ward {2}.
	// Not made by anything yet — #95.
	FaceDownCloaked FaceDownKind = "cloaked"

	// FaceDownTurned is CR 708.2a: a permanent that was ALREADY on
	// the battlefield, face up, and was turned face down by a spell
	// or ability that listed no characteristics for it — Ixidron,
	// Backslide, Cyber Conversion. It is a 2/2 with no text like the
	// other four, and it is the only one of the six that is not a
	// keyword's doing.
	//
	// A SEVENTH KIND RATHER THAN A REUSE, and the two candidates fail
	// for rules reasons rather than tidiness ones (ADR 0082's
	// 2026-09-23 amendment, #1209):
	//
	//   - `morphed` would price the wrong thing. TurnFaceUpOffer's
	//     morph arm demands that the CARD's declared face-down cast
	//     match the state's kind, which is right for a cast (you cast
	//     it face down USING that keyword) and wrong for a turn:
	//     CR 702.37e and CR 702.168d both key the turn-face-up
	//     permission on the card HAVING the ability, whatever put the
	//     permanent face down. A Backslid disguise creature would be
	//     refused its own way back up.
	//   - `disguised` and `cloaked` would hand it WARD {2}. That body
	//     is the one those two keywords list (CR 702.168a,
	//     CR 701.58a); CR 708.2a's is "no text", full stop, and
	//     HasWard is false here for exactly that reason.
	//
	// It also has to be distinguishable at a glance from the four
	// keyword states, because CR 708.7 ("the ability or rules that
	// allow a permanent to be face down MAY ALSO allow the
	// permanent's controller to turn it face up") is a question about
	// WHICH rules did it — which is what FaceDownKind is for.
	//
	// It is also the kind an EFFECT gives an object it puts onto the
	// battlefield face down without a keyword — Yedora's graveyard
	// return, Cybership's library put (#1270). Those are not manifest
	// (CR 701.40 is a keyword action, and CR 701.40b's "a creature
	// card may be turned up for its mana cost" is manifest's alone),
	// and every question this kind answers — CR 708.7's "only the
	// card's own morph or disguise brings it back up", no ward, the
	// controller as the only viewer — is the same question for them.
	// So the kind reads "an effect, not a keyword, did this", and
	// where the object was a moment earlier is not part of it.
	FaceDownTurned FaceDownKind = "turned"

	// FaceDownHidden is CR 702.75a's hideaway exile (ADR 0091): the
	// card "gains 'The player who controls the permanent that exiled
	// this card may look at this card in the exile zone.'" An EXILE
	// kind, like the first two — no CR 708.2 body, and it keeps its
	// catalog entry for the free play that is the whole point of it.
	//
	// Its viewer is the one rule no other kind has: not the owner and
	// not the card's own controller, but the CONTROLLER OF ANOTHER
	// OBJECT, the permanent Card.HiddenBy names. So the answer follows
	// that permanent — a Windbrisk Heights that changes hands hands the
	// look over with it (hideawayKnowersSweepLocked) — and a player who
	// has looked keeps looking until the card leaves exile, which is
	// CR 406.3's "may continue to look at that card until it leaves the
	// exile zone … even if the instruction allowing the player to do so
	// no longer applies". A seventh reuse would get one of those wrong:
	// `foretold` names the owner, `exiled` names nobody.
	FaceDownHidden FaceDownKind = "hideaway"

	// FaceDownPermitted is a face-down exile whose viewer is whoever
	// holds a cast permission over it (ADR 0066's 2026-09-24
	// amendment, #1573): "exiles it face down. They may play that card
	// for as long as it remains exiled" (Gonti, Night Minister), "exiles
	// the top X cards of their library face down. You may look at and
	// play those cards" (Outrageous Robbery). An EXILE kind, like
	// `exiled` and `hideaway` — no CR 708.2 body, and it keeps its
	// catalog entry, because casting it is the whole point.
	//
	// The viewer is not a seat the kind can name on its own — not the
	// owner (`foretold`), not another object's controller (`hideaway`)
	// — but the PLAYER of each stored CastPermission that names this
	// object (castPermissionHoldersLocked). The permission is granted
	// after the card lands, so the grant itself stamps the look
	// (GrantCastPermissionForEffect); the kind is what lets it, and
	// what keeps Necropotence's `exiled` card unreadable to a grant
	// that happens to name it. Nobody else may look (CR 406.3), and
	// the card turns face up as it leaves exile — cast, played, or
	// moved any other way (CR 400.7, MoveCard's ClearFaceDown).
	FaceDownPermitted FaceDownKind = "permitted"
)

// FaceDownListing is CR 708.2's LISTED characteristics: "face-down
// spells and face-down permanents have no characteristics other than
// those listed by the ability or rules that allowed the spell or
// permanent to be face down". CR 708.2a's nameless 2/2 is what an
// object gets when nothing lists anything, and FaceDownBody is that
// default; a listing REPLACES it (ADR 0082's second 2026-09-23
// amendment, #1270).
//
// It replaces rather than decorates, and Yedora is why: "It's a
// Forest land" is not a creature, so a listing is the whole body —
// types, subtypes, and P/T only when Types says creature.
//
// Only the characteristics a printed card lists are here. No card
// lists a name, a mana cost, a colour, a supertype or an ability,
// and every one of those is "none" on a CR 708.2 object. A Forest's
// "{T}: Add {G}" is not an ability the listing grants: CR 305.6 hands
// it to anything with the Forest subtype, and the engine derives it
// from the effective subtypes (intrinsicLandManaAbilities).
//
// The per-OBJECT payload beside the per-KIND FaceDownKind. The kind
// still answers every question that is about WHY the object is face
// down — who may look, whether it can be turned up, whether it has
// ward; the listing answers only "what is it", which is the one
// question the kind could not.
type FaceDownListing struct {
	// Types are the card types, in printed order: {"Artifact",
	// "Creature"} for a Cyberman, {"Land"} for Yedora's Forest.
	Types []string `json:"types,omitempty"`
	// Subtypes: {"Cyberman"}, {"Forest"}.
	Subtypes []string `json:"subtypes,omitempty"`
	// Power and Toughness are meaningful only when Types holds
	// "Creature"; a listed land leaves them zero.
	Power     int `json:"power,omitempty"`
	Toughness int `json:"toughness,omitempty"`
	// TextKey is the one listed body that has text (You're Toast!, S82
	// GAP10 seam S10-21, #6479): "face down as a Food artifact with '{2},
	// {T}, Sacrifice this artifact: You gain 3 life.'" The listed ability
	// is a catalog row's text, named by its key (the Food token's,
	// "token:food"), and the face-down permanent has exactly that text
	// (printedTextKeyOf): its activated, triggered and static rows and
	// nothing of the card underneath (CR 708.2). Empty is no text, every
	// listing before it.
	TextKey string `json:"textKey,omitempty"`
	// CantTurnFaceUp is "It can't be turned face up" (You're Toast!): no
	// special action and no effect turns it up (TurnFaceUpOffers,
	// CanTurnFaceUpForEffect). It leaves face down as any face-down
	// permanent does (CR 708.9 reveals it as it leaves).
	CantTurnFaceUp bool `json:"cantTurnFaceUp,omitempty"`
	// NotedName is a name the putting effect noted for this object (S82
	// GAP11 seam S11-10, #6479): Magar of the Magic Strings' "Note the name
	// of target instant or sorcery card in your graveyard and put it onto
	// the battlefield face down. It's a 3/3 creature with 'Whenever this
	// creature deals combat damage to a player, you may create a copy of
	// the card with the noted name …'". The listed text (TextKey) reads it
	// off the object it is on, so it is per object, kept as the body is,
	// and copied with it. A trigger that needs it after the object has left
	// stamps it on its item as it triggers. Empty is no noted name, every
	// listing before it.
	NotedName string `json:"notedName,omitempty"`
	// TurnedUpBecomes is a secret an effect pinned to this one face-down
	// object (S82 GAP11 seam S11-10, #6479): The Good Time Sleuth's
	// "Secretly choose one of them. As that creature is turned face up,
	// reveal the choice and it becomes a 5/5 black Demon." It changes
	// nothing while the object is face down (the body is still the
	// listing's, which is the default 2/2) and is never on the wire; as
	// the object is turned face up, on any route (CR 708.8, 708.11), the
	// choice is revealed and an indefinite effect pinned to the object
	// applies it (faceUpBecomesLocked). Nil is no such secret.
	TurnedUpBecomes *FaceUpBecomes `json:"turnedUpBecomes,omitempty"`
}

// FaceUpBecomes is what a face-down object becomes as it is turned face
// up (FaceDownListing.TurnedUpBecomes): base power and toughness (CR
// 613.4b), colours (CR 613.1e) and creature types, which replace its
// others (CR 205.1b), as one effect of `SourceName`'s whose controller is
// `Controller`.
type FaceUpBecomes struct {
	Power         int       `json:"power"`
	Toughness     int       `json:"toughness"`
	Colors        []string  `json:"colors,omitempty"`
	CreatureTypes []string  `json:"creatureTypes,omitempty"`
	Source        uuid.UUID `json:"source,omitempty"`
	Controller    uuid.UUID `json:"controller,omitempty"`
	SourceName    string    `json:"sourceName,omitempty"`
}

// ListedGrantTextKey is a FaceDownListing.TextKey naming one granted
// ability bundle (copy_grants.go) as the whole of a listed body's text:
// the grant-only composite "|grant:<name>", which catalogDef answers with
// the bundle's rows and no card's (S11-10, Magar of the Magic Strings).
func ListedGrantTextKey(name string) string {
	return catalogKeyWithGrants("", []string{GrantKey(name)})
}

// NotedNameOf is the name the listing that made `c` face down noted
// (FaceDownListing.NotedName), or "" for a card with no listing or no
// noted name.
func NotedNameOf(c *Card) string {
	if c == nil || c.FaceDownListed == nil {
		return ""
	}
	return c.FaceDownListed.NotedName
}

// clone is the deep copy clone.go and the snapshot take. nil in, nil
// out.
func (l *FaceDownListing) clone() *FaceDownListing {
	if l == nil {
		return nil
	}
	out := *l
	out.Types = append([]string(nil), l.Types...)
	out.Subtypes = append([]string(nil), l.Subtypes...)
	if b := l.TurnedUpBecomes; b != nil {
		cp := *b
		cp.Colors = append([]string(nil), b.Colors...)
		cp.CreatureTypes = append([]string(nil), b.CreatureTypes...)
		out.TurnedUpBecomes = &cp
	}
	return &out
}

// characteristic is the listing as a layer-0 body.
func (l *FaceDownListing) characteristic() Characteristic {
	return Characteristic{
		Power:     l.Power,
		Toughness: l.Toughness,
		Types:     append([]string(nil), l.Types...),
		Subtypes:  append([]string(nil), l.Subtypes...),
	}
}

// IsPermanentState reports whether this kind is one of the CR 708.2
// object states — a face-down permanent, or a morph or disguise on
// the stack — rather than one of the two face-down EXILE states.
//
// This is the partition the whole file turns on. A CR 708.2 object
// has the 2/2 body and no text; a face-down card in exile has no
// characteristics at all (CR 406.3a) and keeps its catalog entry,
// because the cast out of exile needs it.
func (k FaceDownKind) IsPermanentState() bool {
	switch k {
	case FaceDownManifested, FaceDownMorphed, FaceDownDisguised, FaceDownDisguisedGranted, FaceDownCloaked, FaceDownTurned, FaceDownMasked:
		return true
	}
	return false
}

// HasWard reports whether this kind's CR 708.2 body has ward {2} —
// disguise (CR 702.168a) and cloak (CR 701.58a).
//
// Nothing consumes this yet. The ward itself is NOT a keyword in
// Characteristic.Abilities: canonicalKeywords is a closed set with no
// "ward" token, deliberately, because a bare token has nowhere to put
// the cost (keywords.go, cards/effects/attachments_batch3.go). It is a
// CR 702.21a triggered ability, built by effects.Ward, and #95 hangs
// it off this predicate when it ships disguise and cloak. See ADR 0069
// decision 3.
func (k FaceDownKind) HasWard() bool {
	return k == FaceDownDisguised || k == FaceDownDisguisedGranted || k == FaceDownCloaked
}

// CatalogFaceDownWard builds the ward {2} a DISGUISED (CR 702.168a)
// or CLOAKED (CR 701.58a) object has — the one ability a CR 708.2
// object does have.
//
// A hook rather than a value, for the boundary reason ADR 0069
// decision 3 gave and ADR 0082 decision 8 restates: ward is a
// CR 702.21a TRIGGERED ABILITY, not a token in `canonicalKeywords`
// (that table is closed, and a bare token has nowhere to put the
// cost), it is built by `effects.Ward`, and `effects` is a package
// `game` cannot import. So it arrives the way every other catalog
// fact does — a function variable the effects package sets at init.
//
// Nil in a game-package test, which is why every reader goes through
// faceDownWardLocked rather than calling this.
var CatalogFaceDownWard func() []TriggeredAbility

// FaceDownWardGrantKey names the ability bundle that is the same ward on a
// COPY of a disguised or cloaked permanent (faceDownCopiableValues). The
// effects package files it. An on-disk key.
const FaceDownWardGrantKey = "rules/face-down-ward"

// faceDownWardLocked is the ward a face-down object has right now: the
// disguise and cloak rows of the kind table, and nothing for the other
// four kinds or for any face-up card in the game.
//
// It does not come from the catalog read, which is precisely what CR
// 708.2a silences: this ability belongs to the face-down STATE and not
// to the card underneath, so a disguised Sheoldred has ward {2} and none
// of its own abilities.
func faceDownWardLocked(c Card) []TriggeredAbility {
	if !c.FaceDown || !c.FaceDownKind.HasWard() || CatalogFaceDownWard == nil {
		return nil
	}
	return CatalogFaceDownWard()
}

// FaceDownCast is the CR 708 half of morph (CR 702.37b), megamorph
// (CR 702.37b) and disguise (CR 702.168a): the keyword's permission
// to cast the card FACE DOWN, and the price of turning the permanent
// it becomes back face up.
//
// It hangs off AlternativeCost, because casting face down IS an
// alternative cost — a price paid instead of the mana cost, chosen at
// CR 601.2b, that changes what the spell is. The {3} lives on the
// AlternativeCost's own ManaCost, because that half is the KEYWORD's
// and is the same on every card that prints it.
//
// FaceUpCost is here rather than in a declaration of its own for the
// one reason ADR 0082 decision 4 is arranged around: a face-down
// permanent has no catalog entry, so the price of turning it up
// cannot be read off the object. It has to be read off the CARD, and
// the card's "I may be cast face down" declaration is the only place
// in the catalog that already knows which face-down state this card
// produces. One declaration cannot be half-written.
type FaceDownCast struct {
	// Kind is the CR 708.2 state the cast produces —
	// FaceDownMorphed for morph and megamorph, FaceDownDisguised for
	// disguise. Must be a permanent state; Register refuses anything
	// else at boot.
	Kind FaceDownKind

	// FaceUpCost is the MORPH COST (CR 702.37b) or DISGUISE COST
	// (CR 702.168b) — what the controller pays to turn the permanent
	// face up, in Scryfall brace notation. Empty is a free
	// turn-face-up, which Zoetic Cavern's "Morph {0}"-shaped cards
	// really are.
	FaceUpCost string

	// FaceUpCounter is megamorph's "turn it face up, then put a
	// +1/+1 counter on it" (CR 702.37b). False for morph and
	// disguise.
	//
	// It rides the COST: CR 702.37b puts the counter on "if its
	// megamorph cost was paid to turn it face up", so it is copied onto
	// the offer (keywordOffer) and an effect that turns the permanent
	// up pays nothing and gets no counter. AsTurnedFaceUp, below, is
	// the clause that does not ride the cost.
	FaceUpCounter bool

	// FaceUpMinusCounter is negamorph's "Turn it face up any time for
	// its negamorph cost and put a -1/-1 counter on it" (Flavor
	// Disaster, a Mystery Booster 2 playtest card, #5465): megamorph's
	// counter with the other sign. It rides the cost as FaceUpCounter
	// does, so an effect that turns the permanent up puts none.
	FaceUpMinusCounter bool

	// NoTurnFaceUp is a face-down cast whose card prints no way face up
	// (S11-09, spellmorph: "Cast it any time for its spellmorph cost").
	// The card is an instant or sorcery, which is never turned face up
	// (CR 701.40g, 701.58g, 730.2g), so TurnFaceUpOffers makes no offer
	// for it; it leaves the battlefield by being cast instead
	// (cast_from_battlefield.go).
	NoTurnFaceUp bool

	// AsTurnedFaceUp is the card's own printed "As this creature is
	// turned face up, put N +1/+1 counters on it" — Bubble Smuggler's
	// four, Crowd-Control Warden's X (#5237). Nil for every card that
	// prints no such clause, megamorph included.
	//
	// It is a replacement effect (CR 614.1e), and CR 708.11 applies it
	// WHILE the permanent is being turned face up, not afterward, so
	// the counters are already on it when any "when this is turned face
	// up" trigger looks (finishTurnFaceUpLocked puts them on before it
	// emits EventTurnedFaceUp).
	//
	// Unlike FaceUpCounter it is an ability of the face-up CARD, not a
	// rider on a cost, so it applies whichever way the permanent comes
	// up: its disguise cost, a manifested card's mana cost
	// (CR 701.40b), or an effect that turns it face up (CR 708.8). It
	// is never copied onto a SpecialAction for that reason.
	//
	// Nor onto the permanent. finishTurnFaceUpLocked reads it off the
	// card's CATALOG ROW at the moment of turning, so a computed count
	// is a function in the catalog and never a closure on game state
	// (ADR 0041's closure ratchet), and a restored game reads the same
	// row the running one did. A pointer, so FaceDownCast stays
	// comparable.
	AsTurnedFaceUp *AsTurnedFaceUpCounters

	// AsTurnedFaceUpChoice is the card's own printed "As this creature
	// enters or is turned face up, it becomes your choice of ..." (Aquamorph
	// Entity, S82 gap c014): the same anchor-word question its AsEnters hook
	// asks, put again as the permanent turns face up, on every route up. The
	// answer lands on Card.ChosenOption exactly as the entry's does. Nil for
	// every card that prints no such clause. A pointer, so FaceDownCast stays
	// comparable; catalog data, never state, so a snapshot is unchanged.
	AsTurnedFaceUpChoice *AsTurnedFaceUpChoice

	// FaceUpCostLess is "this cost is reduced by {1} for each ..." printed
	// on the morph or disguise cost itself (Fugitive Codebreaker's "Disguise
	// {5}{R}. This cost is reduced by {1} for each instant and sorcery card in
	// your graveyard", #4452). Nil for every card that prints none. It
	// reduces the generic part of the turn-face-up cost as it is priced
	// (CR 118.7: never a coloured symbol, never below zero generic), before
	// any other cost modifier is applied, on every route that pays the
	// keyword's cost; the view's charged cost, the enumerator and the
	// performer all price through SpecialActionManaCostForEffect, so they
	// agree. A pointer, so FaceDownCast stays comparable.
	FaceUpCostLess *FaceUpCostReduction

	// FaceUpReveal is a morph cost that is not mana: "Morph—Reveal a
	// green card in your hand" (Temur Charger, #6249). It is the colour
	// letter ("W", "U", "B", "R", "G") the revealed card must have, and
	// empty for every cost that is mana. Paying it is showing the table
	// one such card from the controller's hand (CR 702.37e, CR 701.20a);
	// nothing moves (CR 701.20b). FaceUpCost is "" beside it, so no mana
	// is asked for unless a cost modifier adds some. face_up_reveal.go.
	FaceUpReveal string

	// FaceUpSacrificeAnotherCreature is a morph cost that is a sacrifice:
	// "Morph—Sacrifice another creature" (Gift of Doom, S82). Paying it is
	// sacrificing a creature its controller controls other than the
	// face-down permanent (CR 702.37e, 701.21a); FaceUpCost is "" beside
	// it. face_up_sacrifice_attach.go.
	FaceUpSacrificeAnotherCreature bool

	// AsTurnedFaceUpMayAttach is the card's own "As this Aura is turned
	// face up, you may attach it to a creature" (Gift of Doom, S82): a CR
	// 708.11 choice made while it is turned face up, on every route up.
	// face_up_sacrifice_attach.go.
	AsTurnedFaceUpMayAttach bool

	// FaceUpDiscard is a morph cost that is a discard: "Morph—Discard a
	// card" (Gathan Raiders, S82, #5580). Paying it is discarding one card
	// the controller names from their hand (CR 702.37e, 701.9a);
	// FaceUpCost is "" beside it. face_up_discard_return.go.
	FaceUpDiscard bool

	// FaceUpDiscardSubtype narrows FaceUpDiscard to a card with that
	// subtype: "Morph—Discard a Zombie card" (Putrid Raptor, S82). Empty
	// is any card.
	FaceUpDiscardSubtype string

	// FaceUpReturn is a morph cost that returns permanents: "Morph—Return
	// two Islands you control to their owner's hand" (Fathom Seer, S82,
	// #5553). Nil for every other cost; FaceUpCost is "" beside it. A
	// pointer, so FaceDownCast stays comparable. face_up_discard_return.go.
	FaceUpReturn *FaceUpReturnCost

	// AsTurnedFaceUpMayCopy is the card's own "As this creature enters or
	// is turned face up, you may choose another creature on the
	// battlefield. If you do, until this creature is turned face down, it
	// becomes a copy of that creature, except it has ..." (Vesuvan
	// Shapeshifter, S82, #5517), for the turn-face-up half: a CR 708.11
	// choice made while it is turned face up, on every route up. The entry
	// half is an ordinary copy-selector replacement with
	// CopySelector.UntilTurnedFaceDown. Nil for every other card; a
	// pointer, so FaceDownCast stays comparable. face_up_copy.go.
	AsTurnedFaceUpMayCopy *AsTurnedFaceUpCopy

	// FaceUpPayLife is a morph cost that is life: "Morph—Pay 5 life"
	// (Zombie Cutthroat, S82 gap d030). Paying it is losing that much life as
	// a cost (CR 119.4, CR 702.37e); FaceUpCost is "" beside it, and nothing
	// is named on the payload, so the wire is unchanged. Zero for every
	// other cost. face_up_pay_life.go.
	FaceUpPayLife int
}

// FaceUpReturnCost is the payload of FaceDownCast.FaceUpReturn: return
// Count permanents with the land subtype Subtype that the controller
// controls to their owner's hand.
type FaceUpReturnCost struct {
	Subtype string
	Count   int

	// Sacrifice makes the cost "sacrifice" rather than "return to hand":
	// "Morph—Sacrifice two Mountains" (Skirk Volcanist, S82 #6479). The
	// permanents are named the same way (SpecialActionParams.ReturnIDs) and
	// go to their owners' graveyards as a cost (CR 701.21a). Additive.
	Sacrifice bool `json:",omitempty"`
}

// AsTurnedFaceUpCopy is the payload of FaceDownCast.AsTurnedFaceUpMayCopy.
// Grant is the catalog key of the ability bundle the copy's except clause
// gives it (CR 707.9a, PrintedValues.GrantAbility); "" for none. Data
// only, never a closure (the closure ratchet).
type AsTurnedFaceUpCopy struct {
	Grant string
}

// FaceUpCostReduction is the payload of FaceDownCast.FaceUpCostLess.
type FaceUpCostReduction struct {
	// Count is how many generic mana the cost is reduced by, read as the
	// cost is priced with g.mu held: read the board through the ForEffect
	// accessors and mutate nothing. controller is the player turning the
	// permanent face up ("your graveyard"). A catalog row, never a field of
	// Game (the closure ratchet).
	Count func(g *Game, controller uuid.UUID) int
}

// AsTurnedFaceUpChoice is the question FaceDownCast.AsTurnedFaceUpChoice
// puts as the permanent turns face up: the prompt's header and the card's own
// words in printed order (QueueChooseOptionAsEntersForEffect).
type AsTurnedFaceUpChoice struct {
	Question string
	Words    []string
}

// AsTurnedFaceUpCounters is "put N +1/+1 counters on it" as a
// CR 614.1e "As this permanent is turned face up" replacement — the
// payload of FaceDownCast.AsTurnedFaceUp. N is fixed, or Count's
// answer when Count is set.
type AsTurnedFaceUpCounters struct {
	// N is a printed, fixed count: Bubble Smuggler's "four".
	N int

	// Count, when set, computes N at the moment the permanent is
	// turned face up, and N is ignored: Crowd-Control Warden's "where X
	// is the number of other creatures you control". It is called once
	// per turn, after the face-down state is cleared (so `c` is the
	// face-up card, under its controller), with g.mu held: read the
	// board through the ForEffect accessors and mutate nothing.
	Count func(g *Game, c *Card) int
}

// amount is N for this turn face up. Zero or less puts nothing on.
func (a *AsTurnedFaceUpCounters) amount(g *Game, c *Card) int {
	if a.Count != nil {
		return a.Count(g, c)
	}
	return a.N
}

// FaceDownCastFor returns the card's own CR 708.4 face-down cast
// offer, or nil when the card prints none.
//
// It reads the catalog under the key given, so a caller holding a
// FACE-DOWN card has to decide for itself which key it means: the
// OBJECT's (CatalogKey, which is "" — a face-down permanent has no
// text) or the CARD's (faceUpCatalogKey, whose two permitted callers
// its own doc comment names).
func FaceDownCastFor(catalogKey string) *AlternativeCost {
	for _, ac := range AlternativeCostsFor(catalogKey) {
		if ac.FaceDown != nil {
			out := ac
			return &out
		}
	}
	return nil
}

// faceUpCatalogKey is the catalog key of the CARD UNDERNEATH a
// face-down object — CatalogKey with the CR 708.2a suppression lifted.
//
// EXACTLY ONE RULE may ask, and it is CR 708.6: "any time you have
// priority, you may turn this permanent face up by paying its morph
// cost". That cost is printed on the CARD, and the player reading it
// is the one CR 708.5 allows to look at it. Every other reader in the
// engine wants the OBJECT and must keep using CatalogKey, which
// answers "" — a face-down permanent has no text, no abilities and no
// catalog entry (ADR 0069 decision 4).
//
// So it is unexported and it has exactly THREE callers, all named
// here and all asking about a price the CARD prints:
//
//  1. TurnFaceUpOffers — CR 708.6's morph cost, above.
//  2. castOfferKey — the CR 601.2b re-derivation of the
//     alternative cost a face-down cast is ALREADY paying, below.
//  3. faceUpCostLessLocked (face_up_cost_less.go, #4452) — the
//     "this cost is reduced by" printed on that same morph or disguise
//     cost, read when CR 708.6's price is quoted.
//
// A fourth caller is a rules bug. It caches nothing and materialises
// nothing: the read is a pure function of the card, taken at the
// moment the price is quoted, and the instant ClearFaceDown runs
// CatalogKey answers on its own again.
func faceUpCatalogKey(c Card) string {
	up := c
	up.ClearFaceDown()
	return CatalogKey(up)
}

// castOfferKey is the catalog key an ALTERNATIVE-COST CLAIM is
// resolved against — CatalogKey for every card in the game, and the
// card underneath for a face-down spell.
//
// A face-down spell (CR 708.4) is the one object whose claimed cost
// cannot be re-derived from its own catalog entry: the stamp that
// made it a CR 708.2 object silenced the very entry the claim came
// out of. But the claim itself is legitimate and was validated
// against the CARD before the stamp — CR 601.2b chooses the cost
// while the card is still a card in a zone — and morph's {3} is a
// price the CARD prints, not text the OBJECT has.
//
// So this is a re-read of a decision already made, not a new look at
// a face-down permanent's text. It cannot widen what a cast may
// claim: CastSpell resolved the claim before stamping anything, and a
// key the card does not offer was refused there.
//
// Locked in name only — it takes no game state — but it is the
// alternative-cost path's half of the pair and reads the way its
// caller does.
func castOfferKey(c Card) string {
	if c.FaceDownIsPermanent() {
		return faceUpCatalogKey(c)
	}
	return CatalogKey(c)
}

// TurnFaceUpRoute is WHICH rule a turn-face-up offer is taken under
// (ADR 0189 decision 4). One permanent can have two, and they can cost
// the same: a manifested Den Protector turns up for its mana cost
// ({1}{G}, CR 701.40b) or for its megamorph cost ({1}{G}, CR 701.40c /
// CR 702.37e), and only the second adds a counter. The cost cannot tell
// the offers apart, so the route does.
type TurnFaceUpRoute string

const (
	// TurnFaceUpByManaCost is CR 701.40b / CR 701.58b: a manifested or
	// cloaked creature card, for its mana cost.
	TurnFaceUpByManaCost TurnFaceUpRoute = "mana_cost"

	// TurnFaceUpByMorph is the morph cost (CR 702.37b, megamorph
	// included), under CR 708.6 or, for a manifested card, CR 701.40c.
	TurnFaceUpByMorph TurnFaceUpRoute = "morph"

	// TurnFaceUpByDisguise is the disguise cost (CR 702.168b), under
	// CR 708.6 or, for a cloaked card, CR 701.58c.
	TurnFaceUpByDisguise TurnFaceUpRoute = "disguise"
)

// ParseTurnFaceUpRoute reads a wire value. The empty string is the
// valid "take the first offer", and ok is false for anything that is
// neither empty nor a route.
func ParseTurnFaceUpRoute(s string) (TurnFaceUpRoute, bool) {
	switch r := TurnFaceUpRoute(s); r {
	case "", TurnFaceUpByManaCost, TurnFaceUpByMorph, TurnFaceUpByDisguise:
		return r, true
	}
	return "", false
}

// keywordRoute is the route a declared face-down cast turns up under.
func keywordRoute(kind FaceDownKind) TurnFaceUpRoute {
	if kind == FaceDownDisguised || kind == FaceDownDisguisedGranted {
		return TurnFaceUpByDisguise
	}
	return TurnFaceUpByMorph
}

// keywordOffer is the offer the card's own morph or disguise cost
// makes, stamped with its route.
func keywordOffer(alt *AlternativeCost) SpecialAction {
	sa := SpecialAction{
		Kind:               SpecialActionTurnFaceUp,
		Cost:               alt.FaceDown.FaceUpCost,
		FaceUpCounter:      alt.FaceDown.FaceUpCounter,
		FaceUpMinusCounter: alt.FaceDown.FaceUpMinusCounter,
		Route:              keywordRoute(alt.FaceDown.Kind),
		Label:              turnFaceUpLabel(alt.FaceDown.FaceUpCost),
		RevealColor:        alt.FaceDown.FaceUpReveal,

		SacrificeAnotherCreature: alt.FaceDown.FaceUpSacrificeAnotherCreature,
		PayLife:                  alt.FaceDown.FaceUpPayLife,

		DiscardCost:    alt.FaceDown.FaceUpDiscard,
		DiscardSubtype: alt.FaceDown.FaceUpDiscardSubtype,
	}
	if r := alt.FaceDown.FaceUpReturn; r != nil {
		sa.ReturnSubtype, sa.ReturnCount, sa.ReturnSacrifices = r.Subtype, r.Count, r.Sacrifice
	}
	if sa.RevealColor != "" {
		sa.Label = turnFaceUpRevealLabel(sa.RevealColor)
	}
	if sa.SacrificeAnotherCreature {
		sa.Label = turnFaceUpSacrificeLabel
	}
	if sa.DiscardCost {
		sa.Label = turnFaceUpDiscardLabel
		if sa.DiscardSubtype != "" {
			sa.Label = turnFaceUpDiscardSubtypeLabel(sa.DiscardSubtype)
		}
	}
	if sa.ReturnCount > 0 {
		sa.Label = turnFaceUpReturnLabel(sa.ReturnSubtype, sa.ReturnCount)
		if sa.ReturnSacrifices {
			sa.Label = turnFaceUpSacrificeNLabel(sa.ReturnSubtype, sa.ReturnCount)
		}
	}
	if sa.PayLife > 0 {
		sa.Label = turnFaceUpPayLifeLabel(sa.PayLife)
	}
	return sa
}

// TurnFaceUpOffers is CR 708.6's answer for ONE face-down permanent:
// may this be turned face up, and at what price. It is the whole of
// ADR 0082 decision 5 as ADR 0189 decision 4 amended it, and the ONE
// place the per-kind rule is written down — the engine, the
// legal-move enumerator and the wire projection all reach it through
// SpecialActionsOfferedByCard.
//
//	morphed      the card declares a morph cast    its morph cost    CR 702.37b
//	disguised    the card declares a disguise cast its disguise cost CR 702.168b
//	manifested   a CREATURE CARD: its mana cost                      CR 701.40b
//	             and/or the card's own morph or disguise cost        CR 701.40c
//	cloaked      a CREATURE CARD: its mana cost                      CR 701.58b
//	             and/or the card's own morph or disguise cost        CR 701.58c
//	turned       the card declares EITHER cast     that cast's cost  CR 702.37e / CR 702.168d
//
// Every offer carries the Route it is taken under. A manifested or
// cloaked card whose card ALSO prints morph or disguise gets both
// offers, cheaper mana value first and the keyword route first on a
// tie, and their labels name their routes; with one offer the label is
// unchanged.
//
// An empty result means "no", and the three ways to get one all
// matter: a manifested Mountain (CR 701.40b — it stays face down
// forever), an Ixidron'd Sheoldred (CR 708.7 — a permanent turned face
// down by an effect that did not give it a way back up, and whose own
// card prints no way either, can never be turned face up), and every
// face-up permanent in the game.
//
// "Creature card" is PrintedIsCreature deliberately: that accessor is
// the copiable-value surface (CR 707.2) and answers "what does this
// CARD say", which is exactly what CR 701.40b asks. The face-down
// projection would answer "yes, a 2/2 creature" for a manifested
// Island.
func TurnFaceUpOffers(c Card) []SpecialAction {
	if !c.FaceDownIsPermanent() || c.faceDownCantTurnUp() || printsNoTurnFaceUp(c) {
		return nil
	}
	switch c.FaceDownKind {
	case FaceDownMorphed, FaceDownDisguised:
		// CR 708.6: "its morph cost" is printed on the CARD, which is
		// what the controller is allowed to look at (CR 708.5).
		alt := FaceDownCastFor(faceUpCatalogKey(c))
		if alt == nil || alt.FaceDown == nil || alt.FaceDown.Kind != c.FaceDownKind {
			// The permanent is in a state its card does not print a
			// way out of. CR 708.7: it can never be turned face up.
			//
			// The kind EQUALITY is the whole of this guard, and it
			// belongs here and nowhere else: a morphed or disguised
			// permanent is one a CAST made, using that keyword, so
			// the card's declaration and the state cannot disagree
			// unless something is wrong. The turned arm below
			// deliberately does not ask (#1209).
			return nil
		}
		return []SpecialAction{keywordOffer(alt)}
	case FaceDownDisguisedGranted:
		// S10-03: disguise granted with "their disguise cost is equal to
		// their mana cost" (Disguise Agent). CR 702.168d: "what the
		// permanent's disguise cost would be if it were face up" is the
		// card's mana cost, and CR 611.3d keeps the granted ability on
		// the object, so the offer stands without the granting
		// permanent. A card that also prints disguise may use its own
		// cost too, the cheaper offer first.
		if c.ManaCost == "" {
			return nil
		}
		offers := []SpecialAction{{
			Kind:  SpecialActionTurnFaceUp,
			Cost:  c.ManaCost,
			Route: TurnFaceUpByDisguise,
			Label: turnFaceUpLabel(c.ManaCost),
		}}
		if alt := FaceDownCastFor(faceUpCatalogKey(c)); alt != nil && alt.FaceDown != nil && alt.FaceDown.Kind == FaceDownDisguised {
			own := keywordOffer(alt)
			if turnFaceUpMV(own.Cost) < turnFaceUpMV(c.ManaCost) {
				offers = append([]SpecialAction{own}, offers...)
			} else {
				offers = append(offers, own)
			}
		}
		return offers
	case FaceDownTurned, FaceDownMasked:
		// #6219: a masked permanent (Illusionary Mask) is one an effect
		// put face down too, and only its card's own morph or disguise
		// turns it up voluntarily.
		//
		// CR 708.2a put it here, and CR 708.7 says the rules that did
		// so "may also allow the permanent's controller to turn it
		// face up" — Ixidron's and Cyber Conversion's do not, and
		// that is the nil below. But morph and disguise are not the
		// effect's to give or withhold: CR 702.37e is "any time you
		// have priority, you may turn a face-down permanent you
		// control WITH A MORPH ABILITY face up", and CR 702.168d says
		// the same for disguise. Both key on the CARD having the
		// ability rather than on how the permanent came to be face
		// down — which is exactly why Backslide is printed "target
		// creature with a morph ability", and why Master of the
		// Veil's loop is a loop.
		//
		// So EITHER declared cast opens the door and the kind
		// equality the arm above makes is deliberately absent here. A
		// megamorph card re-hidden this way still gets CR 702.37b's
		// +1/+1 counter when its megamorph cost is paid to turn it
		// up, because the counter rides the cost that was paid.
		alt := FaceDownCastFor(faceUpCatalogKey(c))
		if alt == nil || alt.FaceDown == nil {
			return nil
		}
		return []SpecialAction{keywordOffer(alt)}
	case FaceDownManifested, FaceDownCloaked:
		var offers []SpecialAction
		// CR 701.40b / CR 701.58b: a manifested or cloaked CREATURE
		// CARD may be turned face up for its mana cost. Anything else
		// stays face down for as long as it is on the battlefield
		// (unless the card also prints a way up, below), and so does a
		// creature card with no mana cost (Dryad Arbor), whose cost is
		// unpayable and not free (CR 118.6). A printed {0} is a cost.
		if c.PrintedIsCreature() && c.ManaCost != "" {
			offers = append(offers, SpecialAction{
				Kind:  SpecialActionTurnFaceUp,
				Cost:  c.ManaCost,
				Route: TurnFaceUpByManaCost,
				Label: turnFaceUpLabel(c.ManaCost),
			})
		}
		// CR 701.40c / CR 701.58c, with CR 702.37e / CR 702.168d: a
		// manifested or cloaked card that is a card with morph or
		// disguise may ALSO be turned up for that cost, whatever its
		// card type. The lookup is the turned arm's, for its reason:
		// the rules key on the card having the ability, not on how it
		// came to be face down.
		if alt := FaceDownCastFor(faceUpCatalogKey(c)); alt != nil && alt.FaceDown != nil {
			offers = append(offers, keywordOffer(alt))
		}
		if len(offers) < 2 {
			return offers
		}
		// Cheaper mana value first; the keyword route first on a tie.
		// The keyword offer was appended second, so swapping it ahead
		// when it is no dearer does both.
		if turnFaceUpMV(offers[1].Cost) <= turnFaceUpMV(offers[0].Cost) {
			offers[0], offers[1] = offers[1], offers[0]
		}
		for i := range offers {
			offers[i].Label = turnFaceUpRouteLabel(offers[i])
		}
		return offers
	}
	return nil
}

// TurnFaceUpOffer is the FIRST of TurnFaceUpOffers, or nil. It is
// what every single-offer reader (SpecialActionOffered) asks, so a
// permanent with two routes answers its first one there and an empty
// route parameter takes it.
func TurnFaceUpOffer(c Card) *SpecialAction {
	offers := TurnFaceUpOffers(c)
	if len(offers) == 0 {
		return nil
	}
	return &offers[0]
}

// turnFaceUpMV is the mana value of a turn-face-up cost, for ordering
// two routes only. An unreadable cost sorts as 0.
func turnFaceUpMV(cost string) int {
	parsed, err := ParseCost(cost)
	if err != nil {
		return 0
	}
	return parsed.ManaValue()
}

// turnFaceUpRouteLabel is the label when a permanent has two routes up
// and the player has to tell them apart: "Turn face up {1}{G}
// (megamorph, +1/+1 counter)", "(morph)", "(disguise)", "(mana cost)".
func turnFaceUpRouteLabel(sa SpecialAction) string {
	base := turnFaceUpLabel(sa.Cost)
	switch sa.Route {
	case TurnFaceUpByManaCost:
		return base + " (mana cost)"
	case TurnFaceUpByDisguise:
		return base + " (disguise)"
	}
	if sa.FaceUpCounter {
		return base + " (megamorph, +1/+1 counter)"
	}
	if sa.FaceUpMinusCounter {
		return base + " (negamorph, -1/-1 counter)"
	}
	return base + " (morph)"
}

// faceUpCounterKind is the counter the offer's cost puts on the
// permanent as it is turned face up: megamorph's +1/+1, negamorph's
// -1/-1, or "" for none.
func (sa SpecialAction) faceUpCounterKind() string {
	switch {
	case sa.FaceUpCounter:
		return "+1/+1"
	case sa.FaceUpMinusCounter:
		return "-1/-1"
	}
	return ""
}

// turnFaceUpLabel is the menu row and the log line. The COST is in it
// and the card's name is not: the row is shown to the controller, who
// can already see the card, and the log line is read by the whole
// table, who may not (CR 708.5).
func turnFaceUpLabel(cost string) string {
	if cost == "" {
		return "Turn face up"
	}
	return "Turn face up " + cost
}

// turnFaceUpLocked is the turn_face_up special action's performer,
// run by PerformSpecialAction once the morph cost is paid
// (CR 708.6, CR 116.2g). It validates, then hands the turn itself to
// finishTurnFaceUpLocked, which holds the CR 708.8 contract (not a new
// object, clear before emit) and is shared with TurnFaceUpForEffect.
//
// Caller must hold g.mu (write).
func (g *Game) turnFaceUpLocked(p *Player, cardID uuid.UUID, sa SpecialAction) error {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return ErrCardNotFound
	}
	c := &g.Battlefield.Cards[idx]
	// Re-checked here rather than trusted from the dispatcher: the
	// offer was priced against this card, and between then and now
	// nothing may have changed it — but "nothing may have" is not a
	// guarantee the performer is entitled to make about itself.
	if !c.FaceDownIsPermanent() || c.Controller != p.ID {
		return ErrSpecialActionNotOffered
	}
	// The special action's event names the permanent as its own
	// Source: it turns ITSELF face up and nothing else is involved. It
	// also carries the X chosen as the action was taken (CR 107.3d,
	// CR 702.168e, #5249).
	return g.finishTurnFaceUpLocked(idx, p.ID, cardID, cardID, sa.faceUpCounterKind(), sa.X, sa.AttachTo, sa.CopyOf, false)
}

// CanTurnFaceUpForEffect reports whether an instruction to turn this
// permanent face up can do anything to it (ADR 0082's 2026-10-07
// second amendment, CR 708.8).
//
// An effect is not the special action. CR 702.37e / CR 701.40b price
// the ACTION — a morph cost, a manifested creature card's mana cost —
// and an effect that says "turn it face up" pays nothing, so the
// per-kind offer TurnFaceUpOffer is not the question. What an effect
// can still not do is CR 701.40b's one refusal: a manifested (or, by
// CR 701.58b, cloaked) card that is not a creature card stays face
// down, because it has no face-up form the rules let it take. Every
// other face-down permanent can be turned up, INCLUDING one an
// Ixidron left with no way back up (CR 708.7 withholds the special
// action, not the effect) and one whose controller could not afford
// its cost.
//
// "Creature card" is PrintedIsCreature, for the reason TurnFaceUpOffer
// gives: the question is what the CARD says, and the face-down
// projection would call a manifested Island a 2/2 creature.
func CanTurnFaceUpForEffect(c Card) bool {
	if !c.FaceDownIsPermanent() || c.faceDownCantTurnUp() || printsNoTurnFaceUp(c) {
		return false
	}
	switch c.FaceDownKind {
	case FaceDownManifested, FaceDownCloaked:
		return c.PrintedIsCreature()
	}
	return true
}

// TurnFaceUpForEffect turns the face-down battlefield permanent `id`
// face up as part of an effect, paying nothing (CR 701.40b, CR 708.8).
// Hauntwoods Shrieker's "you may turn it face up", Zimone's "turn a
// permanent you control face up" and Staff Room's "turn that creature
// face up". `actor` is the player whose effect it is — NOT the
// permanent's controller, who need not be the same (the Shrieker
// reaches an opponent's creature card) — and `source` is the object
// doing it.
//
// Returns whether it turned. A permanent that is not on the
// battlefield, is not face down, or that CanTurnFaceUpForEffect
// refuses is left exactly as it was and nothing is emitted: CR 701.40b
// has a manifested non-creature card stay face down, and abilities
// that trigger when a permanent is turned face up do not see it.
//
// THE SAME PATH AS THE SPECIAL ACTION, and that is the point:
// finishTurnFaceUpLocked is the one writer, so the copiable values
// revert (CR 708.8), the object stays the same object, the timestamp
// is renewed (CR 613.7f), every seat becomes a knower, and
// EventTurnedFaceUp fires after the state is cleared — "when this is
// turned face up" and Growing Dread's "whenever you turn a permanent
// face up" cannot tell the two apart, which is correct.
//
// What differs is what is NOT paid: no cost, and no megamorph counter.
// CR 702.37b puts that counter on the permanent only if its megamorph
// cost was paid to turn it face up, so a megamorph card turned up by
// an effect arrives without it. The counter rides the cost, and an
// effect has none. The card's own "As this creature is turned face up,
// put N +1/+1 counters on it" (FaceDownCast.AsTurnedFaceUp) is
// different and does apply here: it is the card's ability, not a rider
// on a cost (CR 614.1e, CR 708.11).
//
// Caller must hold g.mu (write).
func (g *Game) TurnFaceUpForEffect(source, actor, id uuid.UUID) bool {
	if g.Battlefield == nil || id == uuid.Nil {
		return false
	}
	idx := findCardOnBattlefield(g, id)
	if idx < 0 || !CanTurnFaceUpForEffect(g.Battlefield.Cards[idx]) ||
		g.turnFaceUpForbiddenLocked(&g.Battlefield.Cards[idx]) { // #5241, CR 101.2
		return false
	}
	if source == uuid.Nil {
		source = id
	}
	// No megamorph counter is requested. The shared tail's only other
	// error is the AsTurnedFaceUp placement's, on a permanent it has
	// just found on the battlefield, so it cannot happen either.
	// No X either: an effect pays no cost, so there is no X to choose.
	return g.finishTurnFaceUpLocked(idx, actor, source, id, "", 0, uuid.Nil, uuid.Nil, true) == nil
}

// finishTurnFaceUpLocked is the one writer of "this permanent is now
// face up", shared by the CR 116.2g special action (turnFaceUpLocked)
// and the effect door (TurnFaceUpForEffect). `idx` is the permanent's
// battlefield index, already validated by the caller; `actor` is who
// turned it; `source` is the object doing it — the permanent itself
// for the special action, the effect's source otherwise (the log
// narrates the second and stays silent on the first, which its own
// special-action line already covers). `counter` is CR 702.37b's
// megamorph counter, owed only when the megamorph COST was paid. The
// card's own "As this creature is turned face up" counters
// (asTurnedFaceUpCountersLocked) are owed on every call. `x` is the X
// chosen for an {X} in the turn-face-up cost (CR 107.3d), which the
// event carries as its Amount for the permanent's other abilities
// (CR 702.168e); zero when nothing chose one.
//
// CR 708.8: turning a permanent face up DOES NOT make it a new
// object. So this touches nothing that identifies one — InstanceID,
// ObjectEpoch, counters, damage, attachments, the combat
// declarations, EnteredBattlefieldAt and SummonedThisTurn all ride
// through untouched. A morph that is attacking stays attacking, and
// one that has been out since last turn can attack the moment it is
// turned up. The ONE thing that changes is CR 613.7f's timestamp,
// which goes on its own field (Card.FaceTurnedAt, #1271).
//
// The ORDER is the rule. The state is cleared BEFORE the event is
// emitted, because the trigger harvester reads a source's abilities
// through CatalogKey: emitting first would harvest against an object
// with no text and drop the very "when this is turned face up"
// trigger CR 708.8 exists for.
//
// Caller must hold g.mu (write).
//
// S82 (Gift of Doom, face_up_sacrifice_attach.go): `attach` is the
// creature the special action named for "As this Aura is turned face up,
// you may attach it to a creature" (uuid.Nil for none), and `fromEffect`
// asks the controller instead when an effect turned it up and so named
// nothing. The attach is made before EventTurnedFaceUp, as CR 708.11
// orders it.
//
// S82 (Vesuvan Shapeshifter, face_up_copy.go): `copyOf` is the creature
// the special action named for "As this creature ... is turned face up,
// you may choose another creature" (uuid.Nil for none). The copy is made
// before EventTurnedFaceUp (CR 708.11). When an effect turned it up and a
// creature could be chosen, the controller is asked and the event waits
// on the answer.
func (g *Game) finishTurnFaceUpLocked(idx int, actor, source, cardID uuid.UUID, counter string, x int, attach, copyOf uuid.UUID, fromEffect bool) error {
	c := &g.Battlefield.Cards[idx]
	var becomes *FaceUpBecomes
	if c.FaceDownListed != nil && c.FaceDownListed.TurnedUpBecomes != nil {
		cp := *c.FaceDownListed.TurnedUpBecomes
		becomes = &cp
	}
	c.ClearFaceDown()
	// ADR 0103: a Room turned face up is a Room on the battlefield
	// again — the halves its doors unlock, none if it entered face
	// down (CR 708.8: nothing relating to entering applies).
	c.materialiseDoors()
	// CR 613.7f (#1271): "a permanent receives a new timestamp each
	// time it turns face up or face down". The statics the card just
	// got back are ordered AFTER everything already on the
	// battlefield. Its own field, not EnteredBattlefieldAt — see
	// Card.FaceTurnedAt for why that one must ride through.
	c.FaceTurnedAt = timeNowUnixNano()
	// The card's OWN cached resolution is nilled at the mutation site
	// rather than left to the listener, for the window between the
	// two: EmitEvent dispatches synchronously, and a listener earlier
	// in the slice than layerVersionBump would otherwise read the 2/2
	// off the card it has just been told is face up. The same
	// treatment, for the same reason, that
	// TransformPermanentForEffect gives a transform (ADR 0079).
	c.effective = nil
	// The battlefield is a public zone and the object is public again
	// (CR 708.2 stops applying the moment the permanent is face up),
	// so every seat becomes a knower — the mirror of the face-down
	// landing, which REPLACED the marking rather than adding to it.
	g.markCardKnownInZoneLocked(g.Battlefield, cardID)
	// S11-10: a secret an effect pinned to this object (The Good Time
	// Sleuth) is revealed and applied as it is turned face up (CR 708.11).
	g.faceUpBecomesLocked(cardID, becomes)
	if counter != "" {
		// CR 702.37b: megamorph turns it face up AND puts a +1/+1
		// counter on it — before the event, so a "when this is turned
		// face up" trigger already sees it. Negamorph's -1/-1 counter
		// goes on the same way.
		if err := g.applyCounterByLocked(cardID, counter, 1, actor, cardID); err != nil {
			return err
		}
	}
	// CR 614.1e / CR 708.11: the card's own "As this creature is turned
	// face up, put N +1/+1 counters on it", on every route up and also
	// before the event (#5237).
	if err := g.asTurnedFaceUpCountersLocked(cardID); err != nil {
		return err
	}
	g.asTurnedFaceUpChoiceLocked(cardID)
	// S82, CR 708.11: Gift of Doom's "you may attach it to a creature".
	g.attachAsTurnedFaceUpLocked(cardID, attach, fromEffect)
	// S82, CR 708.11: Vesuvan Shapeshifter's "you may choose another
	// creature"; an effect's turn-up asks, and the event waits.
	if g.copyAsTurnedFaceUpLocked(cardID, copyOf, actor, source, x, fromEffect) {
		return nil
	}
	// S82 GAP7 f094 (#6479, Harrowing Swarm): abilities an effect gave
	// the permanent while it was face down ("gains 'When this permanent
	// is turned face up, …'") are read off its layered view, which the
	// face-up state has just changed, so settle the layers before the
	// event looks for them (CR 708.8: the object is the same, so the
	// grant persists).
	g.layerVersion.Add(1)
	g.RecomputeLayersIfStaleLocked()
	g.EmitEvent(Event{
		Kind:   EventTurnedFaceUp,
		Actor:  actor,
		Source: source,
		CardID: cardID,
		Amount: x,
	})
	return nil
}

// asTurnedFaceUpCountersLocked applies the CR 614.1e "As this creature
// is turned face up, put N +1/+1 counters on it" clause the card at
// cardID declares (FaceDownCast.AsTurnedFaceUp), if it declares one.
// finishTurnFaceUpLocked calls it once the face-down state is cleared
// and before EventTurnedFaceUp goes out, which is CR 708.11's "applied
// while that permanent is being turned face up, not afterward".
//
// The declaration is read off the CATALOG ROW of the card that is now
// face up — CatalogKey answers again the instant ClearFaceDown has run
// — and a computed N is counted here, against the board as it stands
// at this moment. Nothing is stored anywhere for it, so a face-down
// permanent restored from a snapshot comes up exactly as the running
// game's would.
//
// The permanent's CONTROLLER puts the counters: the clause is that
// permanent's ability, whoever's effect turned it face up (Hauntwoods
// Shrieker can reach an opponent's creature card). They go through the
// CR 614 counter window, settled now, so Hardened Scales and Doubling
// Season see them as they would any other placement; a permanent that
// can't have counters put on it gets none (#4692).
//
// Caller must hold g.mu (write).
func (g *Game) asTurnedFaceUpCountersLocked(cardID uuid.UUID) error {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return nil
	}
	up := g.Battlefield.Cards[idx]
	alt := FaceDownCastFor(CatalogKey(up))
	if alt == nil || alt.FaceDown == nil || alt.FaceDown.AsTurnedFaceUp == nil {
		return nil
	}
	n := alt.FaceDown.AsTurnedFaceUp.amount(g, &up)
	if n <= 0 {
		return nil
	}
	_, err := g.AddCounterByMustSettleNowForEffect(up.Controller, cardID, "+1/+1", n)
	return err
}

// asTurnedFaceUpChoiceLocked puts the card's "as this creature is turned face
// up, it becomes your choice of ..." question (FaceDownCast.AsTurnedFaceUpChoice),
// if it declares one, to the permanent's controller. It is the entry hook's
// question asked again (CR 614.12, CR 708.11): the table waits on the answer
// before the next priority, as it does for the entry.
//
// Caller must hold g.mu (write).
func (g *Game) asTurnedFaceUpChoiceLocked(cardID uuid.UUID) {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return
	}
	up := g.Battlefield.Cards[idx]
	alt := FaceDownCastFor(CatalogKey(up))
	if alt == nil || alt.FaceDown == nil || alt.FaceDown.AsTurnedFaceUpChoice == nil {
		return
	}
	ch := alt.FaceDown.AsTurnedFaceUpChoice
	g.QueueChooseOptionAsEntersForEffect(up.Controller, cardID, ch.Question, ch.Words)
}

// CanTurnFaceDown reports whether an instruction to turn this
// permanent face down can do anything to it.
//
// Two refusals, and both are "nothing happens" rather than an error
// — the rules say so in those words:
//
//   - CR 708.2b: "A face-down permanent can't be turned face down. If
//     a spell or ability attempts to turn a face-down permanent face
//     down, nothing happens and that effect doesn't change any of its
//     characteristics or their copiable values." Ixidron resolving
//     over a board that already holds a morph is the case, and
//     Ixidron's own ruling says it in as many words: "turning a
//     face-down creature face-down typically has no effect".
//   - CR 712.16: "Melded permanents and other double-faced permanents
//     can't be turned face down." The predicate is transform.go's,
//     because the layout allowlist that decides what "double-faced"
//     means has to have one definition — an `adventure` card also has
//     two Faces and is not a double-faced card.
//
// A TOKEN is deliberately NOT refused. Nothing in CR 708 or CR 111
// stops one being turned face down: it becomes a nameless 2/2 and
// goes on sitting on the battlefield, and Card.IsToken reads the
// PRINTED type line rather than the CR 708.2 projection, so CR 704.5d
// still removes it the instant it leaves. Ixidron says "nontoken" in
// its own text, which is that card's restriction and not the rule's;
// Cyber Conversion happily hits one.
func CanTurnFaceDown(c Card) bool {
	if c.FaceDown {
		return false
	}
	// CR 712.16's first word: a melded permanent is represented by two
	// meld cards and has no Faces of its own, so the double-faced
	// allowlist does not see it (ADR 0145).
	if c.IsMelded() {
		return false
	}
	return !isDoubleFacedPermanent(c)
}

// TurnFaceDownForEffect turns the named face-up battlefield
// permanents face down (CR 708.2a) — Ixidron's whole board, Cyber
// Conversion's one target, Backslide's re-hidden morph. `source` is
// the object doing it; the variadic tail is the batch, and one ID is
// the ordinary case.
//
// Returns the IDs that actually turned over, in the order given: a
// card that is not on the battlefield is skipped (CR 608.2b's per-slot
// existence re-check for free), and so is one CanTurnFaceDown refuses.
// A caller that has to count what it did — Ixidron sizing itself —
// counts this.
//
// NOT A NEW OBJECT, which is the whole of the contract. CR 708.8
// gives the rule for the other direction and CR 613.7f gives it for
// both ("a permanent receives a new timestamp each time it turns face
// up or face down" is a statement about one permanent, not two), so
// this touches nothing that identifies one: InstanceID, ObjectEpoch,
// counters, marked damage, attachments, tap state, the combat
// declarations, EnteredBattlefieldAt and SummonedThisTurn all ride
// through untouched. An Ixidron'd attacker goes on attacking as a
// 2/2. The Equipment stays equipped. CR 613.7f's new TIMESTAMP is not
// identity and goes on Card.FaceTurnedAt (#1271).
//
// The AURA stays attached too, and then may not survive the next
// state-based check — CR 704.5m, and the engine needs no line here
// for it: attachmentSBALocked re-asks the enchant restriction every
// pass, and a "enchant creature with flying" Aura on something that
// is now a vanilla 2/2 is put into its owner's graveyard by the same
// sweep that handles a creature losing flying any other way.
//
// WHO MAY LOOK is reset to the CR 708.5 answer — the controller and
// nobody else — through applyFaceDownLandingLocked, the same one
// writer the exile route and the face-down battlefield entry use. It
// is a genuine narrowing: every player SAW the creature a moment ago,
// and CR 708.6's differentiation rule assumes at a paper table they
// remember. ADR 0082's 2026-09-23 amendment decision A3 records why
// the engine forgets instead — KnownBy has always modelled "may look
// at", CR 708.5 is explicit that you may not look at another player's
// face-down permanent, and the log line the change produces is
// redacted by the very same knower predicate, so the identity does
// not leak back out through the history.
//
// THE ORDER IS MUTATE, THEN ANNOUNCE, and it is worth being explicit
// because the mirror of it looks tempting. ADR 0082 decision 7 clears
// the face-down state BEFORE emitting EventTurnedFaceUp so that the
// trigger harvester, which reads a source's abilities through
// CatalogKey, finds the card's text again. Reading that as "the
// readable state comes first" would put the emit before the mutation
// here. It is not the rule. The rule is that an event is emitted
// after the change it reports — layerVersionBump must not be told
// about a change that has not happened, and a listener earlier in the
// slice must not read face-up characteristics off a card it has just
// been told is face down. What the order costs is the permanent's OWN
// "when this is turned face down" trigger, which CR 708.2a has
// already silenced by then; no printed card has one, and the
// asymmetry belongs to the rules rather than to this function.
//
// The whole batch is turned over before the FIRST event goes out, for
// phaseOutLocked's reason: Ixidron turns every other creature face
// down at once, and a trigger that fired halfway through would read a
// board that never existed.
//
// Caller must hold g.mu (write). Added in S46 (ADR 0082's 2026-09-23
// amendment, #1209).
func (g *Game) TurnFaceDownForEffect(source uuid.UUID, ids ...uuid.UUID) []uuid.UUID {
	return g.TurnFaceDownListedForEffect(source, nil, ids...)
}

// TurnFaceDownListedForEffect is TurnFaceDownForEffect for an effect
// that LISTS the characteristics the permanent has face down
// (CR 708.2) — Cyber Conversion's "Turn target creature face down.
// It's a 2/2 Cyberman artifact creature." nil `listed` is CR 708.2a's
// default body, which is what TurnFaceDownForEffect passes.
//
// Everything else is TurnFaceDownForEffect's contract, including the
// CR 708.2b refusal: a permanent that is already face down is left
// alone, and "that effect doesn't change any of its characteristics"
// means its listing too — a Cyber Conversion aimed at a morph does
// not make it a Cyberman.
//
// Caller must hold g.mu (write). Added for #1270.
func (g *Game) TurnFaceDownListedForEffect(source uuid.UUID, listed *FaceDownListing, ids ...uuid.UUID) []uuid.UUID {
	if g.Battlefield == nil || len(ids) == 0 {
		return nil
	}
	// CR 613.7f (#1271): one timestamp for the whole batch — Ixidron
	// turns every creature over as one event, so none of them is
	// "later" than another.
	now := timeNowUnixNano()
	seen := make(map[uuid.UUID]bool, len(ids))
	actors := make(map[uuid.UUID]uuid.UUID, len(ids))
	turned := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || seen[id] {
			continue
		}
		seen[id] = true
		idx := findCardOnBattlefield(g, id)
		if idx < 0 {
			continue
		}
		if !CanTurnFaceDown(g.Battlefield.Cards[idx]) {
			continue
		}
		// Read before the write: the CR 708.2 body has no controller
		// of its own to report, and layer 2 rides through unchanged
		// anyway (faceDownCharacteristic keeps baseController).
		actors[id] = g.Battlefield.Cards[idx].Controller
		// S82 (Vesuvan Shapeshifter): a copy that lasts "until this
		// creature is turned face down" ends now, so the card under the
		// face-down permanent is its own again (face_up_copy.go).
		if g.endTurnedFaceDownCopiesLocked(id) {
			idx = findCardOnBattlefield(g, id)
		}
		g.applyFaceDownLandingLocked(g.Battlefield, id, FaceDownTurned, listed)
		// CR 613.7f (#1271): a new timestamp for turning face down.
		// FaceTurnedAt rather than EnteredBattlefieldAt, which is the
		// object's identity pin and must ride through (CR 708.8's
		// "not a new object" holds this direction too).
		g.Battlefield.Cards[idx].FaceTurnedAt = now
		// The card's own cached resolution is nilled at the mutation
		// site rather than left to the listener, for the window
		// between the two: EmitEvent dispatches synchronously, and a
		// listener earlier in the slice than layerVersionBump would
		// otherwise read the real card off the permanent it has just
		// been told is a 2/2. The same treatment, for the same
		// reason, that turnFaceUpLocked gives the other direction.
		g.Battlefield.Cards[idx].effective = nil
		turned = append(turned, id)
	}
	for _, id := range turned {
		g.EmitEvent(Event{
			Kind:   EventTurnedFaceDown,
			Actor:  actors[id],
			Source: source,
			CardID: id,
		})
	}
	if len(turned) == 0 {
		return nil
	}
	return turned
}

// SetFaceDown puts the card into a face-down state with CR 708.2a's
// default body, or takes it out of one when kind is FaceDownNone.
// SetFaceDownListed is the same with a listed body.
//
// It does not touch KnownBy: who may look is the caller's business,
// because the answer needs the seat list (faceDownViewersLocked).
func (c *Card) SetFaceDown(kind FaceDownKind) {
	c.SetFaceDownListed(kind, nil)
}

// SetFaceDownListed is the ONLY writer of the face-down triple —
// FaceDown, FaceDownKind and FaceDownListed — so "face down with no
// kind" and "a listing on a face-up card" cannot be built.
//
// A listing is kept only on a CR 708.2 permanent state. A face-down
// card in EXILE has no characteristics at all (CR 406.3a), so nothing
// can be listed for it and a listing handed in with an exile kind is
// dropped rather than trusted. The listing is copied, so the caller's
// value can never alias a card's.
func (c *Card) SetFaceDownListed(kind FaceDownKind, listed *FaceDownListing) {
	if kind == FaceDownNone {
		c.ClearFaceDown()
		return
	}
	c.FaceDown = true
	c.FaceDownKind = kind
	c.FaceDownListed = nil
	if kind.IsPermanentState() {
		c.FaceDownListed = listed.clone()
	}
}

// ClearFaceDown turns the object face up. Called unconditionally by
// MoveCard on every zone change (CR 400.7), which is what drops a
// listed body with the state it belonged to.
func (c *Card) ClearFaceDown() {
	c.FaceDown = false
	c.FaceDownKind = FaceDownNone
	c.FaceDownListed = nil
}

// FaceDownIsPermanent reports whether this card is a CR 708.2 object
// right now — face down AND in one of the four permanent states.
//
// The one predicate behind the 2/2 projection (printedCharacteristic
// and the four accessors that bypass it) and behind catalog
// suppression (CatalogKey). If it is true, this object is a 2/2
// colourless creature with no name and no text, whatever the card
// underneath says.
func (c Card) FaceDownIsPermanent() bool { return c.faceDownPermanent() }

// PublicName is what a sentence the whole table reads may call this card: a
// prompt's question or option, a stack item's or an effect's label. It is
// the card's name, except that a face-down permanent has none to give away
// (CR 708.2a, CR 708.5, #7407). That text goes to every seat unredacted, so
// it is the same for the controller, who may look.
func (c *Card) PublicName() string {
	if !c.faceDownPermanent() {
		return c.Name
	}
	if c.IsCreature() {
		return "a face-down creature"
	}
	return "a face-down permanent"
}

// faceDownPermanent is FaceDownIsPermanent on a pointer receiver. A
// value-receiver method called through a *Card copies the whole card —
// over a kilobyte — to make its receiver, inlined or not, and the
// catalog-key and printed-cache reads ask this once per card per walk
// (#1498). Code holding a *Card on a hot path asks this one.
func (c *Card) faceDownPermanent() bool {
	return c.FaceDown && c.FaceDownKind.IsPermanentState()
}

// faceDownCharacteristic is the CR 708.2 body: what an effect LISTED
// for this object (Card.FaceDownListed, #1270) when it listed
// anything, and otherwise CR 708.2a's 2/2 creature with no name, no
// mana cost, no subtypes and no colour.
//
// It is returned from printedCharacteristic, which is layer 0 — the
// baseline the whole CR 613 pass is applied to — so an anthem still
// pumps it to 3/3, "creatures you control" still counts it, targeting
// still sees a legal creature and the wire still ships 2/2, with no
// further plumbing anywhere. See ADR 0069 decision 3 for why this is
// not a layer-1 copy override.
//
// The layer-2 control baseline rides through unchanged: turning a
// permanent face down does not change who controls it.
func faceDownCharacteristic(c Card) Characteristic {
	var ch Characteristic
	if c.FaceDownListed != nil {
		ch = c.FaceDownListed.characteristic()
	} else {
		ch, _ = FaceDownBody(c.FaceDownKind)
	}
	ch.Controller = c.baseController()
	return ch
}

// FaceDownBody is the CR 708.2a DEFAULT body as a pure function of the
// kind, and the ONE definition of the 2/2. An object an effect listed
// characteristics for carries them on Card.FaceDownListed instead,
// and faceDownCharacteristic prefers that (#1270). ok is false — and the
// Characteristic is the zero value — for a kind that is not a CR 708.2
// object state, so a caller's guard and this one cannot drift.
//
// Exported for the protocol layer, which has to re-stamp the body onto
// a redacted CardView and has a kind string rather than a Card. A
// face-down permanent's 2/2 is PUBLIC: every player can see it and it
// identifies nothing. The #646 redaction strips name, type line,
// colours and P/T because on an ordinary card those name it; on a
// face-down permanent they ARE this projection, so the protocol layer
// puts them back rather than widening the redaction allowlist for
// every card in the game.
func FaceDownBody(kind FaceDownKind) (Characteristic, bool) {
	if !kind.IsPermanentState() {
		return Characteristic{}, false
	}
	return Characteristic{
		Power:     2,
		Toughness: 2,
		Types:     []string{"Creature"},
	}, true
}

// faceDownViewersLocked is WHO may look at a face-down object —
// ADR 0069 decision 2, and the only definition of it:
//
//	exiled                              nobody         CR 406.3
//	foretold                            the owner      CR 702.143d
//	hideaway                            the hider's controller CR 702.75a
//	permitted                           each permission holder  #1573
//	manifested/morphed/disguised/cloaked the controller CR 708.5
//
// The result is written into KnownBy (replacing whatever was there,
// not added to it: a scryed library card carried into a face-down
// exile would otherwise leave exactly one seat able to read a card
// the rules say nobody can). KnownBy stays the single source of truth
// the wire projection reads; this function decides what it is set to.
//
// A nil or empty result means "nobody", which is a legitimate answer
// and the Necropotence one. Returns nothing for a card that is not
// face down.
//
// One more viewer of a face-down CREATURE is not in this table and is
// never written into KnownBy: a player holding a look grant (Found
// Footage's static, Lumbering Laundry's until end of turn, #5251). That
// answer changes without the object moving, so it is derived per frame
// by FaceDownLookGrantsLocked and the view reads it beside KnownBy; see
// face_down_look.go.
//
// Caller must hold g.mu.
func (g *Game) faceDownViewersLocked(c Card) []uuid.UUID {
	if !c.FaceDown {
		return nil
	}
	var viewer uuid.UUID
	switch c.FaceDownKind {
	case FaceDownExiled:
		return nil
	case FaceDownForetold:
		viewer = c.Owner
	case FaceDownHidden:
		// CR 702.75a: the controller of the permanent that exiled it,
		// while that permanent is still the object that did. Gone, it
		// names nobody new — anyone who already looked is kept by the
		// caller's CR 406.3 rule, not re-derived here.
		viewer = g.hiddenByControllerLocked(c)
	case FaceDownPermitted:
		// #1573: every holder of a stored permission naming this
		// object. Usually empty at the landing itself — the grant is
		// made once the card is in exile, and stamps its holder then.
		return g.castPermissionHoldersLocked(c)
	default:
		// CR 708.5: the controller of a face-down permanent may look
		// at it. Falls back to the owner for a card that has no
		// controller stamped — a fixture, or a permanent whose
		// controller has left the game.
		viewer = c.Controller
		if viewer == uuid.Nil || g.playerByIDLocked(viewer) == nil {
			viewer = c.Owner
		}
	}
	if viewer == uuid.Nil || g.playerByIDLocked(viewer) == nil {
		return nil
	}
	return []uuid.UUID{viewer}
}

// applyFaceDownLandingLocked puts the card at cardID in zone into the
// face-down state `kind` — with the body an effect listed for it, or
// CR 708.2a's default when `listed` is nil — and sets its knowers to
// the decision-2 answer. The one write path every face-down state uses — the exile
// route (zone_route.go), the battlefield entry (battlefield_put.go)
// and, since #1209, the CR 708.2a turn-face-down above, which is the
// only one of the three whose card was already sitting in its zone
// face up.
//
// The caller must NOT also call markCardKnownInZoneLocked: exile and
// the battlefield are both public zones, so the ordinary path would
// mark every seat, and skipping it is the one line that separates
// "public zone" from "public object".
//
// Caller must hold g.mu.
func (g *Game) applyFaceDownLandingLocked(zone *Zone, cardID uuid.UUID, kind FaceDownKind, listed *FaceDownListing) {
	if zone == nil || kind == FaceDownNone {
		return
	}
	for i := range zone.Cards {
		if zone.Cards[i].InstanceID != cardID {
			continue
		}
		zone.Cards[i].SetFaceDownListed(kind, listed)
		viewers := g.faceDownViewersLocked(zone.Cards[i])
		zone.Cards[i].ClearKnown()
		zone.Cards[i].AddKnowersAll(viewers)
		return
	}
}

// passFaceDownLookLocked moves the CR 708.5 look with a face-down
// permanent whose control has just changed: its new controller may look at
// it, and the player it was taken from may not any more. What the whole
// table was shown (Hauntwoods Shrieker's reveal, ADR 0082 D5) stays shown.
// stackControlPassLocked does the same for a face-down spell.
//
// Caller must hold g.mu (write).
func (g *Game) passFaceDownLookLocked(c *Card, from uuid.UUID) {
	if !c.faceDownPermanent() || g.knownToEverySeatLocked(c) {
		return
	}
	delete(c.KnownBy, from)
	c.AddKnowersAll(g.faceDownViewersLocked(*c))
}

// knownToEverySeatLocked reports whether every seat may see what c is.
//
// Caller must hold g.mu.
func (g *Game) knownToEverySeatLocked(c *Card) bool {
	for _, s := range g.Seats {
		if !c.IsKnownTo(s.ID) {
			return false
		}
	}
	return true
}

// revealFaceDownExitLocked is CR 708.9: a face-down object leaving the
// zone it is a CR 708.2 object in is revealed by its owner.
//
// TWO exits reach it, and both are the rule rather than one being an
// accident of the other:
//
//   - a face-down PERMANENT leaving the BATTLEFIELD — a manifest
//     destroyed, a morph bounced or tucked into a library;
//   - a face-down SPELL leaving the STACK — a countered morph, one
//     that fizzled, one Hinder shuffles away (#1194). The table finds
//     out what the {3} was buying, which is the answer the rules give
//     and the one a player would insist on at a paper table.
//
// `before` is the card as it was BEFORE the move — MoveCard has
// already cleared the flag by then (CR 400.7), so the question can
// only be asked of the pre-move copy. The reveal itself names the
// card where it landed, which is what "reveals it" means even when
// the destination is a hidden zone.
//
// `from` is the zone it left, and it is carried in ONLY to say so in
// the log line: the rule is the same on both exits, and a reveal that
// told the table a countered spell "left the battlefield" would be
// describing a game that did not happen.
//
// It runs BEFORE the destination's own knowledge rule, and that order
// is the rule: the reveal is what every player SAW, and the
// destination then decides what they still KNOW. A morph tucked into
// a library is revealed to the table and then lost in it (CR 401.2).
//
// It goes through the S22 reveal frame rather than anything new:
// RevealForEffect marks every seated player a knower and emits one
// EventRevealCards, and it moves nothing — a reveal is not a zone
// change, which is exactly the shape CR 708.9 wants.
//
// A face-down EXILE that leaves exile is not revealed by this rule:
// its kind is not a CR 708.2 object state, so FaceDownIsPermanent is
// false for it. The ordinary knowledge rules apply, which for a public
// destination already means everyone.
//
// Caller must hold g.mu.
func (g *Game) revealFaceDownExitLocked(before Card, from ZoneKind) {
	if !before.FaceDownIsPermanent() {
		return
	}
	g.RevealForEffect(RevealSpec{
		Player: before.Owner,
		Source: before.InstanceID,
		Reason: faceDownExitReason(from),
		Cards:  []uuid.UUID{before.InstanceID},
	})
}

// faceDownExitReason is the one-line log reason for a CR 708.9 reveal,
// in the words of the zone the object actually left.
func faceDownExitReason(from ZoneKind) string {
	switch from {
	case ZoneStack:
		return "turned face up as it left the stack"
	case ZoneBattlefield:
		return "turned face up on leaving the battlefield"
	}
	return "turned face up on leaving the " + string(from)
}

// revealFaceDownOwnedByLocked is the leaving half of CR 702.143f and CR
// 708.9: when a player leaves the game, all cards they own that are face
// down in exile, on the battlefield or on the stack are revealed.
//
// It is called from leaveGameLocked BEFORE the leaver's objects
// are swept out of the game — after the sweep there is nothing left to
// reveal. A Necropotence exile is revealed with the foretold cards, the
// same instruction read literally (CR 406.3 stops players examining it
// while the game is running; it stops nothing once the owner is gone).
//
// The game-end half is revealFaceDownAtGameEndLocked.
//
// Caller must hold g.mu.
func (g *Game) revealFaceDownOwnedByLocked(playerID uuid.UUID) {
	if playerID == uuid.Nil {
		return
	}
	var ids []uuid.UUID
	g.forEachFaceDownToRevealLocked(func(c *Card) {
		if c.Owner == playerID {
			ids = append(ids, c.InstanceID)
		}
	})
	g.RevealForEffect(RevealSpec{
		Player: playerID,
		Reason: "face-down cards revealed as their owner leaves",
		Cards:  ids,
	})
}

// forEachFaceDownToRevealLocked calls fn with every card that is revealed
// when its owner leaves or the game ends: the face-down permanents and
// spells of CR 708.9 and the face-down cards in exile of CR 702.143f. A
// phased-out permanent is not among them (CR 702.26b: it is treated as
// though it does not exist). fn must not move cards.
//
// Caller must hold g.mu.
func (g *Game) forEachFaceDownToRevealLocked(fn func(*Card)) {
	for _, z := range []*Zone{g.Battlefield, g.Stack} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].faceDownPermanent() {
				fn(&z.Cards[i])
			}
		}
	}
	if g.Exile == nil {
		return
	}
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].FaceDown {
			fn(&g.Exile.Cards[i])
		}
	}
}

// faceDownCantTurnUp reports whether the listing that made `c` face down
// says it can't be turned face up (S10-21, You're Toast!).
func (c Card) faceDownCantTurnUp() bool {
	return c.FaceDownListed != nil && c.FaceDownListed.CantTurnFaceUp
}

// faceDownListedTextKey is the catalog key of the text a listed face-down
// body has (FaceDownListing.TextKey), or "".
func faceDownListedTextKey(c *Card) string {
	if c.FaceDownListed == nil {
		return ""
	}
	return c.FaceDownListed.TextKey
}

// printsNoTurnFaceUp reports whether the card under face-down permanent c
// declares a face-down cast with no way face up (FaceDownCast.NoTurnFaceUp,
// S11-09): an instant or sorcery card, which stays face down whatever would
// turn it up (CR 701.40g, 701.58g, 730.2g).
func printsNoTurnFaceUp(c Card) bool {
	alt := FaceDownCastFor(faceUpCatalogKey(c))
	return alt != nil && alt.FaceDown != nil && alt.FaceDown.NoTurnFaceUp
}

// FaceUpPrintedOf is the printed card underneath a face-down permanent:
// what its controller sees when they look at it (CR 708.5, #8172), and
// what it becomes when it is turned face up (CR 708.8) before any
// effect applies. ok is false for every card that is not a CR 708.2
// object right now, a face-down card in exile included.
//
// It is the protocol layer's read for the controller's own view and
// nobody else's: the answer names the card, so FilterViewFor promotes
// it onto the wire for the permanent's controller alone. It reads the
// card and no game state, as faceUpCatalogKey does, and it does not
// change what the object is: every rules reader still sees the 2/2.
func FaceUpPrintedOf(c *Card) (Characteristic, bool) {
	if c == nil || !c.faceDownPermanent() {
		return Characteristic{}, false
	}
	up := *c
	up.ClearFaceDown()
	return printedFresh(&up), true
}
