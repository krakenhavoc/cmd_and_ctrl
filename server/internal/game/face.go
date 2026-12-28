package game

import (
	"slices"

	"github.com/google/uuid"
)

// face.go — the multi-face card model (ADR 0034).
//
// Scryfall ships two structurally different "multi-face" shapes and
// conflating them is why this looked like one problem:
//
//	transform / modal_dfc   top-level mana_cost, colors and image_uris
//	                        are all NULL; the real data lives on each
//	                        card_faces entry.
//	adventure / split /     top-level mana_cost is the JOINED string
//	prepare                 "{4}{U} // {1}{U}", which ParseCost rejects.
//
// Either way the top-level type_line is the concatenation
// ("Sorcery // Land"), and game.Card used to copy exactly those
// top-level fields. The consequences, all silent:
//
//   - 1,503 byName keys imported with ManaCost "" — ParseCost("")
//     succeeds and yields the zero cost, so every transform and modal
//     DFC in the game was castable for FREE.
//   - Card.IsLand() is a substring scan over the whole type line, so
//     "Sorcery // Land" matched "land" and CastSpell's land branch
//     put Sea Gate Restoration straight onto the battlefield, before
//     the cost gate ever ran (#289, #265).
//   - ParseTypeLine whitespace-tokenises the line, so every DFC
//     carried the literal types "//" and "—" — 501 oracle IDs whose
//     subtype matching was quietly wrong.
//   - Aang, Swift Savior imported with no cost and no colours, which
//     is what blocked #343 / #325.
//
// The fix is representational: Card grows the printed faces and an
// index naming which one is up, and the existing flat printed fields
// become the MATERIALISATION of the active face rather than a copy of
// Scryfall's top-level record. Everything that already reads
// c.TypeLine / c.ManaCost / c.Power keeps compiling and starts being
// right, because "the characteristics of the face that is currently
// up" is exactly what CR 712.8 says a double-faced permanent has.

// Face is one printed side of a multi-face card, in engine terms.
// Values arrive already parsed — the deck importer does the Scryfall
// string work once, at import, so nothing downstream has to know that
// power is a string on the wire.
type Face struct {
	// Name is the face's own printed name ("Sea Gate Restoration"),
	// never the composite "A // B".
	Name string

	// TypeLine is the FACE's type line — "Sorcery", never
	// "Sorcery // Land". This is the field that makes IsLand(),
	// ParseTypeLine and every client-side type check correct
	// without any of them changing.
	TypeLine string

	// ManaCost is the face's printed cost. Scryfall puts a real
	// cost here for every face-carrying layout, including the ones
	// whose top-level cost is null.
	ManaCost string

	// Colors is the face's colours, resolved at import in the order
	// colors → color_indicator → derived from mana_cost, because
	// the two Scryfall shapes populate different ones (a transform
	// back face has `colors` but no cost; a split face has a cost
	// but null `colors`).
	Colors []string

	// Power and Toughness are the face's printed stats, already
	// parsed. Zero for non-creatures and for non-numeric values
	// ("*"), matching the top-level import's posture.
	Power     int
	Toughness int

	// VariableToughness is Card.VariableToughness for this face: the
	// printed toughness is not a number the engine can use — "*", or
	// missing from a creature face's record — and Toughness is its 0
	// stand-in. SetFace materialises it onto the card.
	VariableToughness bool

	// StartingLoyalty is the face's printed loyalty (CR 306.5b).
	// Zero for every non-planeswalker face — which is the point:
	// Nissa, Vastwood Seer's FRONT face is a creature and must not
	// inherit the back face's loyalty, as the old whole-card
	// fallback made it do.
	StartingLoyalty int

	// StartingDefense is the face's printed defense (CR 310.4).
	// Zero for every non-battle face — and for a battle it lives on
	// the face rather than at the top level, because that is where
	// Scryfall puts it: every printed battle is a `transform` card
	// whose top-level `defense` is null and whose FRONT face carries
	// the number. A top-level-only read would have given every
	// battle in the game zero defense. Added in S27.
	StartingDefense int

	// OracleText is the face's rules text. Not read by the engine
	// (game.Card has never carried oracle text) but carried for the
	// wire so the client's hover overlay can show the back face
	// without a Scryfall round-trip.
	OracleText string

	// Keywords is this face's own canonical keyword tokens, for a card
	// whose layout FaceKeywordsApply names (ADR 0107 §4). The deck importer
	// fills it per face, confirming Scryfall's card-level keyword list
	// (a union over every face) against the face's own keyword lines,
	// and SetFace materialises the face that is up onto Card.Keywords —
	// so a disturbed Lanterns' Lift is not left carrying Lantern
	// Bearer's flying, and a transformed werewolf picks up its back
	// face's keywords (CR 712.8d, 712.8e: a face that is up has only
	// its own characteristics).
	//
	// Nil on every face of a card imported before this field existed,
	// and SetFace then leaves Card.Keywords alone, as it always did; see
	// facesCarryKeywords.
	Keywords []string `json:",omitempty"`

	// Borrow is set on both faces of a card that took another card as its
	// back face (borrowed_face.go, S82 GAP12): which catalog row and which
	// printing the borrowed face reads, and each face's printed-text facts.
	// The zero value (omitted on the wire and on disk) on every printed
	// face. A value, not a pointer: a Face is plain data (ScopedEffect).
	Borrow FaceBorrow `json:",omitzero"`

	// PTCDADropped is Card.PTCDADropped for this face: a copy exception
	// set this face's size. False on every printed face.
	PTCDADropped bool `json:",omitempty"`
}

// facesCarryKeywords reports whether the importer recorded per-face
// keywords for this card: any face carries one. A card none of whose
// faces prints a keyword reads the same either way (Card.Keywords is
// empty), so the empty answer needs no marker.
func facesCarryKeywords(faces []Face) bool {
	for i := range faces {
		if len(faces[i].Keywords) > 0 {
			return true
		}
	}
	return false
}

// FaceKeywordsApply reports whether a card of this layout has its
// keywords read per face — the double-faced layouts, whose faces are
// separate sets of characteristics (CR 712.8), and a flip card, whose
// flipped half has its own text box (CR 710.2, ADR 0151 decision 3), and
// an adventurer or omen card, whose Adventure or Omen spell has only its
// own characteristics (CR 715.3b, 720.3b): Dynamic Soar has not
// Whirlwing Stormbrood's flash. Split and prepare cards keep their
// card-level keywords.
// Exported for the deck importer.
func FaceKeywordsApply(layout string) bool {
	return layout == LayoutTransform || layout == LayoutModalDFC || layout == LayoutFlip || layout == LayoutAdventure
}

// Multi-face layouts, as Scryfall spells them. Only the ones the
// engine branches on are named; every other layout string is carried
// verbatim on Card.Layout and treated as single-faced by
// faceCastable / faceOnResolve.
const (
	// LayoutModalDFC is a modal double-faced card: the two faces are
	// INDEPENDENTLY playable and the choice is made at announce
	// (CR 712.12). 100 oracle IDs, 60 of them with a land back.
	LayoutModalDFC = "modal_dfc"

	// LayoutTransform is an ordinary double-faced card. It is always
	// cast as its front face (CR 712.11); the back face is reached
	// only by an effect that transforms the permanent in place.
	// 401 oracle IDs.
	LayoutTransform = "transform"

	// LayoutAdventure is a creature with an instant/sorcery half
	// (CR 715). The face choice picks which SPELL is cast, but the
	// permanent that ends up on the battlefield is always face 0 —
	// the Adventure half is an instant or sorcery and never becomes
	// one. See adventure.go for the rest of the lifecycle: the
	// Adventure spell exiles as it resolves and its owner may cast
	// the creature from exile for as long as it stays there. An omen
	// card (CR 720) has this layout too; its Omen half is shuffled
	// into its owner's library instead (omen.go).
	LayoutAdventure = "adventure"

	// LayoutSplit and LayoutPrepare carry a joined top-level cost.
	// A split card is cast as either half (CR 709.3) or both (fuse)
	// and is its two halves combined everywhere but the stack and
	// the battlefield (split.go, ADR 0103); for a preparation card
	// face 0 is the rule — CR 722.3, the card is
	// only ever cast as its permanent half, and its prepare spell
	// (face 1) is cast as a COPY out of exile while the permanent is
	// prepared (CR 722.3c, ADR 0090, prepare.go).
	LayoutSplit   = "split"
	LayoutPrepare = "prepare"

	// LayoutFlip is a Kamigawa flip card (CR 710, ADR 0151): ONE face
	// printed the right way up and an alternative set of
	// characteristics printed upside down. It is single-faced (CR
	// 710.1), always cast as its top half (CR 710.2), and reaches its
	// flipped half only by the flip verb (flip.go), which is not
	// transforming. Face 1 is the flipped half; a flip card's
	// ActiveFace is 1 exactly when Card.Flipped is true.
	LayoutFlip = "flip"
)

// IsFlipCard reports whether c is a flip card with both halves
// imported (CR 710.1): the shape the flip verb and the copy rules
// act on.
func IsFlipCard(c Card) bool {
	return c.Layout == LayoutFlip && len(c.Faces) == 2
}

// SetFace switches the card to face i and re-materialises the flat
// printed fields from it. It is the ONLY writer of ActiveFace: the
// invariant that Name / TypeLine / ManaCost / Colors / Power /
// Toughness / StartingLoyalty / StartingDefense equal
// Faces[ActiveFace] is maintained here and nowhere else.
//
// A no-op for single-faced cards (Faces == nil), which is every one
// of the ~33,000 ordinary oracle IDs — they keep today's behaviour to
// the byte. An out-of-range index is clamped to face 0 rather than
// panicking: the index reaches here from a client-supplied cast
// parameter, and refusing the cast is the action layer's job (see
// validateFaceChoice), not this setter's.
//
// Callers switching a face on the BATTLEFIELD must follow with a
// layer-staleness mark — a face change is a printed-value change and
// the cached Effective() characteristic is stale the moment it lands.
func (c *Card) SetFace(i int) {
	if len(c.Faces) == 0 {
		return
	}
	if i < 0 || i >= len(c.Faces) {
		i = 0
	}
	f := c.Faces[i]
	c.ActiveFace = i
	c.Name = f.Name
	c.TypeLine = f.TypeLine
	// CR 710.1c (ADR 0151 decision 3): a flip card's colour and mana
	// cost don't change when it flips. Scryfall prints the flipped
	// half with no cost and no colour, so both always come from the
	// top half, whichever half is up.
	cost, colors := f.ManaCost, f.Colors
	if c.Layout == LayoutFlip {
		cost, colors = c.Faces[0].ManaCost, c.Faces[0].Colors
	}
	c.ManaCost = cost
	c.Colors = append([]string(nil), colors...)
	c.Power = f.Power
	c.Toughness = f.Toughness
	c.VariableToughness = f.VariableToughness
	c.PTCDADropped = f.PTCDADropped
	c.StartingLoyalty = f.StartingLoyalty
	c.StartingDefense = f.StartingDefense
	// #3860: the face that is up is the face whose text is read for
	// "has an activated ability with {T}" (PrintedTapAbility).
	c.PrintsTapAbility = PrintsTapAbilityText(f.TypeLine, f.OracleText)
	// #3943: and for "has a mana ability" (HasPrintedManaAbility), on a
	// card whose text the importer read. A card it never read keeps
	// PrintedUnknown, so the catalog still answers for it.
	if c.ManaAbilityText != PrintedUnknown {
		c.ManaAbilityText = PrintedFactOf(ManaAbilityInText(f.TypeLine, f.OracleText))
	}
	// #4464: and for "a creature card with no abilities".
	if c.NoAbilitiesText != PrintedUnknown {
		c.NoAbilitiesText = PrintedFactOf(NoAbilitiesInText(f.OracleText))
	}
	// S82 GAP6: and for "any abilities other than keywords".
	if c.KeywordsOnlyText != PrintedUnknown {
		c.KeywordsOnlyText = PrintedFactOf(KeywordsOnlyInText(f.OracleText))
	}
	// #5688: and for "card with warp" (HasWarp).
	if c.WarpText != PrintedUnknown {
		c.WarpText = PrintedFactOf(WarpInText(f.OracleText))
	}
	// S82: and for "card with flashback" (HasFlashback).
	if c.FlashbackText != PrintedUnknown {
		c.FlashbackText = PrintedFactOf(FlashbackInText(f.OracleText))
	}
	// S82 GAP7 f147: and for "spells that refer to artifacts or
	// Contraptions in their rules text" (RefersToArtifactsOrContraptions).
	if c.ArtifactTextRef != PrintedUnknown {
		c.ArtifactTextRef = PrintedFactOf(ArtifactTextRefInText(faceNames(c, f), f.OracleText))
	}
	// ADR 0107 §4: a double-faced card's printed keywords are the face
	// that is up's too (CR 712.8d, 712.8e), and so are a flip card's
	// (CR 710.2, ADR 0151 decision 3). Only when the importer recorded
	// them per face — an older card keeps its card-level list.
	if FaceKeywordsApply(c.Layout) && facesCarryKeywords(c.Faces) {
		c.Keywords = append([]string(nil), f.Keywords...)
		if len(c.Keywords) == 0 {
			c.Keywords = nil
		}
	}
	// S82 GAP12: a borrowed face's text facts were read off the card it
	// comes from, which a face here carries no text for (borrowed_face.go).
	if f.Borrow.Borrowed {
		f.Borrow.applyFacts(c)
	}
}

// ColorsInManaCost returns the unique WUBRG letters in a printed
// mana-cost string, hybrid symbols contributing both halves.
//
// Exported wrapper over printedColorsFromCost so the deck importer
// can derive a face's colours from its cost — the last resort when a
// face carries neither `colors` nor a `color_indicator`, which is
// every adventure and split face.
func ColorsInManaCost(cost string) []string {
	return printedColorsFromCost(cost)
}

// IsMultiFace reports whether the card has more than one printed
// face the engine knows about.
func (c Card) IsMultiFace() bool { return len(c.Faces) > 1 }

// FaceCount returns the number of printed faces, or 1 for a
// single-faced card. Never zero, so callers can index-bound against
// it without a special case.
func (c Card) FaceCount() int {
	if len(c.Faces) == 0 {
		return 1
	}
	return len(c.Faces)
}

// CastableFaces returns the face indices a player may choose between
// when casting or playing this card from hand.
//
// This is where the per-layout semantics of "choose a face" live:
//
//	modal_dfc          both — the faces are independently playable
//	                   (CR 712.11b), and this is the whole reason
//	                   the picker exists.
//	adventure          both — CR 715.3 lets the caster choose whether
//	                   to cast the creature or the Adventure, and the
//	                   choice is made wherever the cast is legal from.
//	                   Which HALF a granted cast opens is the
//	                   permission's business, not the card's:
//	                   CR 715.4's exile grant names the creature face
//	                   and an impulse grant over the same card names
//	                   none, so a zone rule here would be wrong for
//	                   one of them. An omen card shares the layout
//	                   and the rule (CR 720.3).
//	transform          front only (CR 712.11). The back is reached by
//	                   transforming the permanent, not by casting it.
//	split              both — CR 709.3: the player chooses which half
//	                   they are casting (ADR 0103). Where each half may
//	                   be cast FROM is validateCastPathLocked's
//	                   business: aftermath's half only from a graveyard
//	                   (CR 702.127a). Casting both halves at once is
//	                   fuse, a separate announcement (CastSpellParams.Fuse).
//	                   A Room is a split card too, so either half.
//	prepare            front only, and that is CR 722.3 rather than
//	                   a deferral: the prepare spell is never cast
//	                   from the card. Its copy in exile is, through
//	                   the permission prepare.go derives, which names
//	                   face 1 (ADR 0090).
//	prototype          both — CR 718.3: the player chooses whether they
//	                   cast the card normally or prototyped
//	                   (prototype.go).
//	anything else      front only.
func (c Card) CastableFaces() []int {
	if len(c.Faces) < 2 {
		return []int{0}
	}
	if c.sleevedBackFace() {
		// Plant a Sapling (sleeved_transformed.go): the back face only.
		return []int{1}
	}
	if c.Layout == LayoutModalDFC || c.Layout == LayoutAdventure || c.Layout == LayoutSplit || c.Layout == LayoutPrototype {
		out := make([]int, len(c.Faces))
		for i := range c.Faces {
			out[i] = i
		}
		return out
	}
	return []int{0}
}

// CastableFacesUnder is CastableFaces narrowed by a permission that
// names faces: the halves a cast of this card BY THIS PLAYER may
// actually choose between, right now.
//
// Two rules, and they are faceForCastLocked's, read from the other
// end. The card's own layout decides when the grant says nothing —
// every cast from hand, the graveyard and the command zone — and a
// grant that NAMES faces opens those and no other: a defeated Siege's
// back, CR 715.4's "cast the creature from exile".
//
// The legal-move enumerator and the view both walk this (legal/cast.go,
// protocol.stampCastableFaces) rather than each spelling the pair out,
// because a face one offers and the other does not is either a bot
// move the announce path refuses or a picker row with nothing behind
// it — and until #992 the view did not walk faces at all, which is
// the second of those.
//
// #4509: and a grant whose filter is about the SPELL narrows to the
// faces it admits, judged face by face (CastPermission.spellFaces): the
// Adventure half of a creature card under "instant or sorcery spells",
// the creature half alone under "creature spells", a modal DFC's land
// face under "play lands". ForSpell holds the announced face to the
// same rule. Not for a HAND grant: a card in hand is castable without
// one (CR 601.2), and a hand grant only prices its own claim (ForClaim),
// so its filter narrows that claim's offer (validateCastPathLocked)
// rather than the faces.
func CastableFacesUnder(c Card, perm *CastPermission, player uuid.UUID) []int {
	faces, ok := perm.GrantsFaces(player)
	if !ok {
		faces = c.CastableFaces()
	}
	if perm != nil && perm.Player == player && perm.Zone != ZoneHand {
		faces = perm.spellFaces(c, faces)
	}
	return faces
}

// faceCastable reports whether face i is a legal announce-time choice
// for this card. Face 0 is always legal — that is the single-faced
// case and the default for every parameter that arrives unset.
func faceCastable(c Card, i int) bool {
	if i == 0 {
		return !c.sleevedBackFace()
	}
	for _, f := range c.CastableFaces() {
		if f == i {
			return true
		}
	}
	return false
}

// faceForCastLocked settles which face a cast announces, given the
// face the caller asked for and any granted cast permission covering
// the card (S32; ADR 0066 made the permission the one model).
// Returns the face and whether the cast is allowed at all.
//
// `grant` is whatever CastPermissionForLocked answered, so it is
// already this player's and already live — which is why #945 could
// take the turn out of the signature rather than re-deriving the
// window here.
//
// Two rules, and the split between them is the whole seam:
//
//  1. NO grant names a face — every cast before S32, and every cast
//     from hand, the graveyard or the command zone today. The card's
//     own CastableFaces decides, exactly as it always has, and a face
//     it does not offer is ErrInvalidFace.
//
//  2. A grant NAMES faces. Then those are the only ones this
//     permission opens; when it names exactly ONE — which is every
//     grant anything declares today — that face is also the ANSWER
//     rather than a thing to check the request against, and the
//     caller's `want` is ignored.
//
// The second half of (2) is the deliberate part, and it is the one
// place this departs from ADR 0034's "reject, never clamp" rule.
// That rule exists because a modal DFC OFFERS a choice and silently
// casting the wrong half of a choice is the worst available failure.
// A single-face grant offers no choice: there is exactly one legal
// cast of that card by that player, so there is nothing to mis-pick
// and nothing a stricter reading would protect. Rejecting instead
// would mean every caller — the client's exile pile, the zone
// browser, a future enumerator entry — had to re-derive the one
// possible answer and spell it back, and each of them forgetting is a
// cast that fails for no reason a player can see. A grant naming
// SEVERAL faces is back to being a choice, so it narrows `want`
// instead of answering for it.
func faceForCastLocked(c Card, want int, grant *CastPermission, playerID uuid.UUID, claim string) (int, bool) {
	// ADR 0107 §4: an offer that casts a face (disturb) answers the
	// question itself, ahead of both rules above. See faceForClaimLocked.
	if offer := faceCastingClaim(c, claim); offer != nil {
		return faceForClaimLocked(c, want, grant, playerID, offer)
	}
	if want == 0 && c.sleevedBackFace() {
		// The unset face of a sleeved-transformed card is the face it
		// shows, the only one it may be cast as (sleeved_transformed.go).
		want = 1
	}
	if faces, ok := grant.GrantsFaces(playerID); ok {
		// A grant for a face the card does not have is REFUSED, not
		// clamped. SetFace clamps, by design, so a card is never left
		// incoherent — but here the clamp would land on face 0, and
		// face 0 of a card whose back face was granted is the half
		// the grant exists to exclude. A defeated Siege whose back
		// face never imported would become a free cast of the battle
		// itself. Refusing costs the player a card they were owed;
		// clamping hands them one they were not.
		if len(faces) == 1 {
			face := faces[0]
			if face < 0 || face >= c.FaceCount() {
				return 0, false
			}
			return face, true
		}
		for _, face := range faces {
			if face == want && want >= 0 && want < c.FaceCount() {
				return want, true
			}
		}
		return 0, false
	}
	if !faceCastable(c, want) {
		return 0, false
	}
	return want, true
}

// faceCastingClaim returns the offer `claim` names on the card as it
// sits in its zone when that offer casts another face — disturb's
// "cast this card transformed" (CR 702.146a) — and nil for every other
// claim, including the empty one.
//
// Read off the zone's face because that is where the offer is printed:
// a double-faced card in a graveyard has only its front face's
// characteristics (CR 712.8a). A caller pricing a copy it has already
// turned to the back face (the bot enumerator) is answered off the
// front face instead, through frontFaceCastOffer.
func faceCastingClaim(c Card, claim string) *AlternativeCost {
	if claim == "" {
		return nil
	}
	alt := AlternativeCostByKey(castOfferKey(c), claim)
	if alt == nil {
		alt = frontFaceCastOffer(c, claim)
	}
	if alt == nil || alt.CastsFace == 0 {
		return nil
	}
	return alt
}

// faceForClaimLocked is faceForCastLocked for a cast that claims an
// offer naming a face (ADR 0107 §4). The offer is the ANSWER, the way a
// grant naming one face is: "cast this card transformed" has exactly
// one legal face, so a caller may send that face or leave the face
// unset (0). Any other face is refused, never clamped.
//
// Refused outright, too, on a card that is not a `transform` card or
// has no such face. CR 712.11a casts only a double-faced card
// transformed, and SetFace would clamp a missing face to the front —
// a cast of the front face at the disturb price, which is exactly the
// cast the offer does not make. A grant that names faces must name
// this one: a permission that opens only the front face does not open
// the back.
func faceForClaimLocked(c Card, want int, grant *CastPermission, playerID uuid.UUID, offer *AlternativeCost) (int, bool) {
	face := offer.CastsFace
	if c.Layout != LayoutTransform || face < 1 || face >= c.FaceCount() {
		return 0, false
	}
	if want != 0 && want != face {
		return 0, false
	}
	if faces, ok := grant.GrantsFaces(playerID); ok && !slices.Contains(faces, face) {
		return 0, false
	}
	return face, true
}

// frontFaceCastOffer is CR 712.11d's half of the offer lookup: "If an
// ability of a double-faced card's front face allows it to be cast
// 'transformed' … that ability is also considered when evaluating that
// spell to determine if it can be cast." Once a disturb cast has turned
// the card to its back face, every catalog read keys on the back face
// (CatalogKey's "<oracle_id>#1"), which prints no disturb — so the
// claim, and the zone it opens, are judged off the front face here.
//
// Answers only for a `transform` card turned to exactly the face the
// front face's offer casts. Nil for every other card, every other key,
// and a card showing its front face, whose own entry the ordinary
// lookup already reads.
func frontFaceCastOffer(c Card, key string) *AlternativeCost {
	if key == "" || c.ActiveFace == 0 || c.Layout != LayoutTransform {
		return nil
	}
	front := c
	front.SetFace(0)
	alt := AlternativeCostByKey(castOfferKey(front), key)
	if alt == nil || alt.CastsFace != c.ActiveFace {
		return nil
	}
	return alt
}

// castPathKey is the catalog key validateCastPathLocked reads the
// card's castable zones and zone-bound offers off: the face being
// cast, except under CR 712.11d, where a claimed disturb offer was
// printed on the front face and so the zone it opens is the front
// face's too.
func castPathKey(c Card, alt *AlternativeCost) string {
	if alt != nil && alt.CastsFace != 0 && c.ActiveFace == alt.CastsFace && c.Layout == LayoutTransform {
		front := c
		front.SetFace(0)
		return CatalogKey(front)
	}
	return CatalogKey(c)
}

// faceOnResolve returns the face the PERMANENT keeps, given the face
// that was cast.
//
// An MDFC keeps what you chose: cast Sea Gate Restoration's back and
// a land called Sea Gate, Reborn is what reaches the battlefield, and
// the front face never returns.
//
// A `transform` card keeps it too, and that is the S32 half of the
// battle seam. The rule it was written to enforce — "a transform card
// always enters front-up (CR 712.11)" — is really a rule about CASTING
// and it is already enforced where it belongs, by CastableFaces
// refusing to offer the back. So face 1 can only ever arrive here
// through an effect that said "cast it TRANSFORMED", and for such a
// cast CR 712.11 does not apply: the object that was put on the stack
// was the back face and the permanent it resolves into is the back
// face. Returning 0 here was what made the Siege seam unfixable from
// the grant side alone — the cast would have announced Refraction
// Elemental and resolved into Invasion of Karsus, a battle
// re-entering the battlefield, which is worse than not casting it.
//
// For every ordinary transform cast castFace is 0, so this is a no-op
// for all 401 transform oracle IDs until a grant opens a back face.
//
// Everything else resolves as its front face — an adventure's
// creature half is what becomes a permanent no matter which half was
// cast (and its spell half never reaches this branch at all, being an
// instant or sorcery).
func faceOnResolve(layout string, castFace int) int {
	switch layout {
	case LayoutModalDFC, LayoutTransform:
		return castFace
	case LayoutPrototype:
		// CR 718.3b: the permanent a prototyped spell becomes has only
		// the alternative characteristics too.
		return castFace
	}
	return 0
}

// setFaceInZoneLocked re-materialises the chosen face on the card as
// it sits in a zone, rather than on a local copy.
//
// CastSpell works from a value copy of the card, which is exactly
// what makes one SetFace call cover the whole announce sequence — but
// a copy is invisible to anything that looks the card up by ID. Two
// paths do: the CR 614 replacement pipeline, which resolves the
// entering card through LookupCardForEffect to find its own
// self-replacement (that is how an MDFC land back finds its
// "enters tapped unless you pay 3 life" clause), and the entry-choice
// resume, which re-enters after the prompt with only the card ID.
// Both read the card in its SOURCE zone, so the face has to be
// written there before the pipeline runs.
//
// Returns the face that was previously active so a failed cast can
// put it back.
//
// Caller must hold g.mu.
func setFaceInZoneLocked(z *Zone, cardID uuid.UUID, face int) int {
	if z == nil {
		return 0
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID != cardID {
			continue
		}
		was := z.Cards[i].ActiveFace
		z.Cards[i].SetFace(face)
		return was
	}
	return 0
}
