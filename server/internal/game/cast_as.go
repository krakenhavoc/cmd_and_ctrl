package game

import (
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// cast_as.go — S82 GAP8 seam S8-25 (#6479): "cast or play a card as though
// it were another card".
//
//	Form of the Mulldrifter   "You may cast creature cards from your hand as
//	                           though they were the card Mulldrifter."
//	Richard Garfield, Ph.D.   "You may play cards as though they were other
//	                           cards of your choice with the same mana cost.
//	                           You can't choose the same card twice."
//	Fourth Stage of Magic     "Once per turn, you may cast a nonland card as
//	Design                     though it was another card of your choice with
//	                           the same mana cost. You can't choose the same
//	                           card twice."
//	Dakkon Blackblade Avatar  "You may play any colored card from your hand
//	                           as a copy of a basic land card chosen at
//	                           random that can produce mana of one of the
//	                           card's colors."
//
// # The object
//
// A card cast "as though it were" another card IS that card while it is
// cast, on the stack and as the permanent it becomes (the cards' own
// reminder: "They're Mulldrifters"): its name, mana cost, types, text and
// every other characteristic are the other card's, read from the catalog
// (CR 707.13's Oracle reference, the owner's Q2 a, as seam S8-03 reads a
// copy of a card by name). So the engine writes the other card's values
// onto the card's flat printed fields, exactly as a copy effect does
// (setPrintedValues), and keeps the card's own values on Card.CastAs. Every
// gate of the cast then reads the other card without learning about it:
// its cost, its timing, its targets, its alternative costs (Mulldrifter's
// evoke, which the reminder keeps), its catalog row.
//
// CR 400.7 ends it: a card that moves anywhere else is the card it prints
// again (MoveCard, restoreCastAs). The two moves that keep it are the cast
// or play itself (hand to stack, hand to battlefield for a land) and the
// resolving permanent spell (stack to battlefield); a permanent that leaves
// the battlefield, a spell countered into a graveyard and a card returned
// to hand are their own cards.
//
// # The declaration
//
// The choice is made as the card is cast. The engine takes it as a
// declaration the caster makes on the card in their hand, immediately
// before casting it, while they hold priority (a cast_as special-action
// row, the same row the client already renders for foretell): the card is
// stamped, and the cast that follows is an ordinary cast of the stamped
// card through every ordinary door (targets, modes, X, alternative costs).
// A declaration the caster does not follow with that cast is undone when
// they pass priority (passPriorityLocked) — nothing else can happen in
// between, since no other player acts while they hold priority — so it is
// never a fact of the game, only the first half of one cast. The source's
// limits ("once per turn", "you can't choose the same card twice") are
// checked at the declaration and again as the cast is made, and spent by
// the cast (noteCastAsCastLocked).
//
// "Of your choice with the same mana cost" is the closed card-name prompt
// of seam S8-03 (PendingChoice.NameVocabulary) over the catalog cards with
// an identical mana cost (SameManaCost, CR 202.1); Dakkon's basic land is
// drawn on the keyed pick stream and the land is played at once, so a
// random draw cannot be redrawn by declaring again.
//
// Nothing here is a field of Game or a func reachable from it: the
// permissions are catalog data read through the package hook CatalogCastAs,
// the record and the source's memory are data on the cards (snapshot,
// additive), so the closure census does not move.

// CastAsWho is who a cast-as permission covers.
type CastAsWho string

const (
	// CastAsYou is "you may": the source's controller.
	CastAsYou CastAsWho = "you"
	// CastAsEveryPlayer is "players may".
	CastAsEveryPlayer CastAsWho = "every_player"
)

// CastAsTo is what a cast-as permission lets a card be cast as.
type CastAsTo string

const (
	// CastAsNamedCard is one catalog card, CastAsPermission.Card ("as
	// though they were the card Mulldrifter").
	CastAsNamedCard CastAsTo = "named"
	// CastAsSameManaCost is another catalog card of the caster's choice
	// with an identical mana cost (CR 202.1; Richard Garfield, Ph.D.,
	// Fourth Stage of Magic Design). A card with no mana cost matches
	// cards with no mana cost (CR 202.1b).
	CastAsSameManaCost CastAsTo = "same_mana_cost"
	// CastAsRandomBasicLand is "as a copy of a basic land card chosen at
	// random that can produce mana of one of the card's colors" (Dakkon
	// Blackblade Avatar): played as a land at once.
	CastAsRandomBasicLand CastAsTo = "random_basic_land"
	// CastAsYourCommander is "as though it was a copy of any of your
	// commanders" (Enolc, Perfect Clone; S10-01): the catalog card of one of
	// the caster's commanders, of their choice (the closed card-name prompt
	// over their commanders' names).
	CastAsYourCommander CastAsTo = "your_commander"
	// CastAsGrantedAdventure is "Each creature card in your hand has a
	// {1}{G} Adventure sorcery named Fetch Herbs with 'You gain 2 life.'"
	// (Starting Town NPC, S82 GAP11 seam S11-09): the card may be cast as
	// the Adventure the permission describes (CastAsPermission.Adventure),
	// and as that spell resolves it is exiled and its controller may cast
	// the card later from exile (CR 715.3d; cast_as_adventure.go).
	CastAsGrantedAdventure CastAsTo = "granted_adventure"
)

// CastAsPermission is one printed "you may cast <cards> as though they
// were <another card>" (S8-25). Pure data: the catalog declares it on a
// permanent, a plane or a vanguard (effects.Spec.CastAs) and the engine
// reads it through CatalogCastAs.
type CastAsPermission struct {
	// Label is the row the caster takes ("Cast as Mulldrifter").
	Label string
	// Text is the printed sentence, the permanent's ability row ("You may
	// cast creature cards from your hand as though they were the card
	// Mulldrifter."). Empty reads Label.
	Text string
	// Who is whom it covers.
	Who CastAsWho
	// To is what the card may be cast as; Card is the oracle ID of
	// CastAsNamedCard's card.
	To   CastAsTo
	Card string
	// CardType narrows the cards it reaches to one card type
	// ("creature cards"); empty is any.
	CardType string
	// NonLand is "a nonland card" / "spells": a land card is not
	// reached. Lands is "play cards": a land card is reached, and is
	// played as a land card with no mana cost (CR 202.1b) — another land
	// card — when it is cast as one.
	NonLand bool
	Lands   bool
	// Colored is "any colored card" (Dakkon).
	Colored bool
	// FromHand is "from your hand": only a card in its caster's hand is
	// reached. Without it a card is reached wherever its caster may cast
	// or play it from: the hand, the command zone (a commander), and a
	// library, graveyard or exile card a stored cast permission opens.
	FromHand bool
	// LegalIn narrows the cards it may be cast as to those legal in one
	// of these formats (Scryfall's legality keys); empty is any.
	LegalIn []string
	// SameTypes narrows them to cards with exactly the card's card types
	// ("with the same type and mana cost").
	SameTypes bool
	// OncePerTurn is "once per turn": one cast or play this way each turn
	// for each source object.
	OncePerTurn bool
	// NotTwice is "you can't choose the same card twice": a card cast
	// as is remembered on the source object, which may not be chosen
	// again while it is that object.
	NotTwice bool
	// Self is "you may cast IT as though ..." (Enolc, Perfect Clone,
	// S10-01): the card's own permission, which reaches that card alone,
	// wherever its owner may begin to cast it, while it is not a commander
	// ("If Enolc isn't a commander"). The card is its own source; no other
	// object's permission is read from it.
	Self bool
	// Adventure is CastAsGrantedAdventure's Adventure: the spell the card
	// may be cast as, written by the granting card (S11-09).
	Adventure *GrantedAdventure
}

// CatalogCastAs is the catalog's cast-as permissions for a catalog key.
// Nil before the catalog is loaded. Set at init by the effects registry.
var CatalogCastAs func(key string) []CastAsPermission

// CastAsRecord is a card cast as another card (Card.CastAs): its own
// printed values, put back when the object ends (CR 400.7), the source
// object and the slot of the permission it was declared under, and
// whether it is still only declared (in hand, not yet cast).
type CastAsRecord struct {
	Own    PrintedValues `json:"own"`
	Source ObjectRef     `json:"source"`
	Slot   int           `json:"slot"`
	// By is the player who declared it, who alone may cast it so.
	By       uuid.UUID `json:"by"`
	Declared bool      `json:"declared,omitempty"`
	// UntilEndOfTurn is "<this card> becomes that card until end of turn"
	// (Standard Procedure, S82 GAP10 seam S10-16, owner answer Q27): the
	// card IS the other card from the moment the effect resolves, not
	// only for one declared cast, so passing priority does not undo it
	// (revertCastAsDeclarationsLocked). It is cast as that card and stays
	// that card on the stack; it ends at the cleanup step of the turn it
	// was made (sweepCastAsUntilEndOfTurnLocked) or as the card moves
	// anywhere but the stack (castAsAfterMove, CR 400.7). It names no
	// permission: Source is the card itself and Slot is unused. Additive.
	UntilEndOfTurn bool `json:"untilEndOfTurn,omitempty"`
	// Adventure is a card cast as an Adventure a permission gave it
	// (CastAsGrantedAdventure, S11-09): as that spell resolves it is
	// exiled and its controller may cast the card later (CR 715.3d).
	// Additive.
	Adventure bool `json:"adventure,omitempty"`
	// RestOfGame is "it becomes a copy of <card> for the rest of the game
	// in all zones" (Banned Eldraine Card, S82 GAP11 seam S11-02, ADR
	// 0238): no move ends it (castAsAfterMove), so the card is the other
	// card in every zone from then on. Additive.
	RestOfGame bool `json:"restOfGame,omitempty"`
}

func (r *CastAsRecord) clone() *CastAsRecord {
	if r == nil {
		return nil
	}
	out := *r
	out.Own = r.Own.Clone()
	return &out
}

// The special-action kinds that declare a cast-as (S8-25). Not CR 116.2
// special actions: rows on a card in hand that the client renders and
// sends as one, taken while the caster holds priority, costing nothing and
// changing nothing but the card about to be cast. On-disk values.
const (
	// SpecialActionCastAs declares a cast as the permission's named card.
	SpecialActionCastAs SpecialActionKind = "cast_as"
	// SpecialActionCastAsChosen declares a cast as a card of the
	// caster's choice: a closed card-name prompt follows.
	SpecialActionCastAsChosen SpecialActionKind = "cast_as_chosen"
	// SpecialActionPlayAsBasicLand plays the card as a copy of a basic
	// land card chosen at random (Dakkon Blackblade Avatar).
	SpecialActionPlayAsBasicLand SpecialActionKind = "play_as_basic_land"
)

// ErrCastAsLapsed refuses a cast declared as another card whose
// permission no longer allows it (its source has gone, or its "once per
// turn" or "not the same card twice" has been spent since).
var ErrCastAsLapsed = errors.New("game: the cast-as permission no longer allows this cast")

func isCastAsKind(k SpecialActionKind) bool {
	return k == SpecialActionCastAs || k == SpecialActionCastAsChosen || k == SpecialActionPlayAsBasicLand
}

func castAsKindFor(to CastAsTo) SpecialActionKind {
	switch to {
	case CastAsNamedCard:
		return SpecialActionCastAs
	case CastAsGrantedAdventure:
		return SpecialActionCastAs
	case CastAsSameManaCost, CastAsYourCommander:
		return SpecialActionCastAsChosen
	case CastAsRandomBasicLand:
		return SpecialActionPlayAsBasicLand
	}
	return ""
}

// castAsGrant is one permission in force for a player: the source object
// carrying it and its slot.
type castAsGrant struct {
	perm   CastAsPermission
	source *Card
	slot   int
	// allowed are the oracle IDs a CastAsYourCommander grant may cast the
	// card as: the caster's commanders, read as the grant is gathered.
	allowed []string
}

// castAsGrantsLocked lists the cast-as permissions in force for `player`:
// the battlefield's permanents, and the command zone's face-up planes,
// vanguards and other objects whose statics work there.
//
// Caller must hold g.mu.
func (g *Game) castAsGrantsLocked(player uuid.UUID) []castAsGrant {
	if CatalogCastAs == nil {
		return nil
	}
	var out []castAsGrant
	add := func(src *Card) {
		key := catalogAbilityKeyOf(src)
		if key == "" {
			return
		}
		for i, perm := range CatalogCastAs(key) {
			if perm.Self || (perm.Who == CastAsYou && src.Controller != player) {
				continue
			}
			out = append(out, castAsGrant{perm: perm, source: src, slot: i})
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			add(&g.Battlefield.Cards[i])
		}
	}
	g.forEachCommandSourceLocked(func(src *Card) bool {
		add(src)
		return true
	})
	return out
}

// castAsSourceLocked finds the object a declaration names, still the same
// object, on the battlefield or in the command zone.
func (g *Game) castAsSourceLocked(ref ObjectRef) *Card {
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == ref.ID && c.ObjectEpoch == ref.Epoch {
				return c
			}
		}
	}
	var found *Card
	g.forEachCommandSourceLocked(func(src *Card) bool {
		if src.InstanceID == ref.ID && src.ObjectEpoch == ref.Epoch {
			found = src
			return false
		}
		return true
	})
	return found
}

// castAsReaches is whether a permission reaches this card (its own values)
// in this zone, and whether the source's per-turn limit is unspent.
func (g *Game) castAsReaches(gr castAsGrant, own PrintedValues, zone ZoneKind) bool {
	if gr.perm.FromHand && zone != ZoneHand {
		return false
	}
	types := own.TypeLine
	land := typeLineHas(types, "land")
	switch gr.perm.To {
	case CastAsRandomBasicLand:
		if len(own.Colors) == 0 {
			return false
		}
	case CastAsSameManaCost:
		// "Cast a nonland card" reaches no land; "play cards" does.
		if land && (gr.perm.NonLand || !gr.perm.Lands) {
			return false
		}
	case CastAsNamedCard:
		// "Creature cards" reaches a land creature card (Dryad Arbor)
		// too: as the named card it may be cast.
		if land && gr.perm.NonLand {
			return false
		}
	}
	if gr.perm.CardType != "" && !typeLineHas(types, gr.perm.CardType) {
		return false
	}
	if gr.perm.Colored && len(own.Colors) == 0 {
		return false
	}
	if gr.perm.OncePerTurn && gr.source.CastAsTurn == g.Turn.Seq && gr.source.CastAsTurn != 0 {
		return false
	}
	return true
}

// castAsTargetAllowed is whether `gr` lets a card with own values `own`
// be cast as the catalog card with facts `f`.
func castAsTargetAllowed(gr castAsGrant, own PrintedValues, f CatalogCardFacts) bool {
	switch gr.perm.To {
	case CastAsNamedCard:
		if f.OracleID != gr.perm.Card {
			return false
		}
	case CastAsYourCommander:
		if !slices.Contains(gr.allowed, f.OracleID) {
			return false
		}
	case CastAsSameManaCost:
		// "Other cards": never the card itself.
		if strings.EqualFold(strings.TrimSpace(f.Name), strings.TrimSpace(own.Name)) || !SameManaCost(f.ManaCost, own.ManaCost) {
			return false
		}
		if gr.perm.SameTypes && !sameCardTypes(f.TypeLine, own.TypeLine) {
			return false
		}
		if len(gr.perm.LegalIn) > 0 && !anyFoldIn(gr.perm.LegalIn, f.Legal) {
			return false
		}
		// "Cast a nonland card as though it was another card" is a
		// cast, and a land is never cast (CR 305.9): no land is offered.
		// "Play cards" may play a card as a land and a land as a card.
		if gr.perm.NonLand && typeLineHas(f.TypeLine, "land") {
			return false
		}
	default:
		return false
	}
	if gr.perm.NotTwice && slices.Contains(gr.source.CastAsChosen, f.OracleID) {
		return false
	}
	return true
}

// sameCardTypes is whether two type lines print exactly the same card
// types (CR 205.2a), ignoring supertypes and subtypes.
func sameCardTypes(a, b string) bool {
	set := func(line string) []string {
		var out []string
		for _, t := range []string{"artifact", "battle", "creature", "enchantment", "instant", "kindred", "land", "planeswalker", "sorcery", "tribal"} {
			if typeLineHas(line, t) {
				if t == "tribal" {
					t = "kindred"
				}
				if !slices.Contains(out, t) {
					out = append(out, t)
				}
			}
		}
		return out
	}
	return slices.Equal(set(a), set(b))
}

// castAsOffersLocked are the declaration rows `actor` may take on `card` in
// `zone`: one per kind that some permission in force reaches the card
// with. A card already declared offers none (casting it is the next step,
// passing undoes it).
//
// Caller must hold g.mu.
func (g *Game) castAsOffersLocked(actor uuid.UUID, card Card, zone ZoneKind) []SpecialAction {
	if card.CastAs != nil || !g.castAsZoneOpenLocked(actor, card, zone) {
		return nil
	}
	own := printedValuesOf(card)
	// castAsGrantsForCardLocked(actor, &card), with the card copied only
	// when one of its own permissions keeps a pointer to it (#3615):
	// taking `&card` for every call moved every hand card's 2.8 KB value
	// to the heap, once per card per enumeration and per view.
	grants := g.castAsGrantsLocked(actor)
	if g.castAsHasSelfGrantLocked(actor, &card) {
		c := card
		grants = append(grants, g.castAsSelfGrantsLocked(actor, &c, catalogAbilityKeyOf(&c))...)
	}
	var out []SpecialAction
	for _, gr := range grants {
		kind := castAsKindFor(gr.perm.To)
		if kind == "" || !g.castAsReaches(gr, own, zone) {
			continue
		}
		if slices.ContainsFunc(out, func(sa SpecialAction) bool {
			return sa.Kind == kind && (kind != SpecialActionCastAs || sa.Label == gr.perm.Label)
		}) {
			continue
		}
		out = append(out, SpecialAction{Kind: kind, Label: gr.perm.Label, Zone: zone})
	}
	return out
}

// castAsZoneOpenLocked is whether `actor` may begin to cast or play `card`
// from `zone` at all, which a declaration needs before it is offered: their
// own hand; their own commander in the command zone (CR 903.8); a library,
// graveyard or exile card a stored cast permission of theirs opens. A card
// whose OWN text lets it be cast from a graveyard (flashback, escape) is
// not reached: cast as another card it does not have that text.
func (g *Game) castAsZoneOpenLocked(actor uuid.UUID, card Card, zone ZoneKind) bool {
	p := g.playerByIDLocked(actor)
	if p == nil || CatalogCastAs == nil {
		return false
	}
	switch zone {
	case ZoneHand:
		return card.Owner == actor && p.Hand != nil && p.Hand.Contains(card.InstanceID)
	case ZoneCommand:
		return card.CommanderPlayer() == actor && card.IsCommander && p.Command != nil && p.Command.Contains(card.InstanceID)
	case ZoneLibrary, ZoneGraveyard, ZoneExile:
		return g.CastPermissionForFaceLocked(actor, card, zone, "", 0) != nil
	}
	return false
}

// castAsTimingOKLocked is when a declaration may be taken: whenever the
// actor has priority (the dispatcher's business) for a cast, which the
// cast's own timing then judges; a land play's window for Dakkon's.
func (g *Game) castAsTimingOKLocked(playerID uuid.UUID, card Card, kind SpecialActionKind) bool {
	if kind == SpecialActionPlayAsBasicLand {
		return g.LandPlayWindowOpenLocked(playerID, card.InstanceID) && g.LandDropsRemainingLocked(playerID) > 0
	}
	return true
}

// performCastAsLocked takes a declaration row.
//
// Caller must hold g.mu (write).
func (g *Game) performCastAsLocked(p *Player, cardID uuid.UUID, kind SpecialActionKind) error {
	ptr, zone := g.castAsCardLocked(cardID)
	if ptr == nil {
		return ErrCardNotFound
	}
	card := *ptr
	if card.CastAs != nil || !g.castAsZoneOpenLocked(p.ID, card, zone) {
		return ErrSpecialActionNotOffered
	}
	if !g.castAsTimingOKLocked(p.ID, card, kind) {
		return ErrSpecialActionTiming
	}
	own := printedValuesOf(card)
	var grants []castAsGrant
	for _, gr := range g.castAsGrantsForCardLocked(p.ID, ptr) {
		if castAsKindFor(gr.perm.To) == kind && g.castAsReaches(gr, own, zone) {
			grants = append(grants, gr)
		}
	}
	if len(grants) == 0 {
		return ErrSpecialActionNotOffered
	}
	// S11-09: a granted Adventure is the permission's own data; every
	// other declaration reads the catalog's cards.
	if CatalogCardPool == nil && !slices.ContainsFunc(grants, func(gr castAsGrant) bool { return gr.perm.To == CastAsGrantedAdventure }) {
		return ErrSpecialActionNotOffered
	}
	switch kind {
	case SpecialActionCastAs:
		for _, gr := range grants {
			if gr.perm.To == CastAsGrantedAdventure {
				if gr.perm.Adventure != nil {
					g.declareCastAsLocked(ptr, p.ID, gr.perm.Adventure.template(), gr)
					ptr.CastAs.Adventure = true
					return nil
				}
				continue
			}
			if CatalogCardPool == nil {
				continue
			}
			if t, ok := CatalogCardPool.CatalogCardTemplate(gr.perm.Card); ok {
				g.declareCastAsLocked(ptr, p.ID, t, gr)
				return nil
			}
		}
		return ErrSpecialActionNotOffered
	case SpecialActionCastAsChosen:
		if CatalogCardPool == nil {
			return ErrSpecialActionNotOffered
		}
		names := g.castAsVocabularyLocked(grants, own)
		if len(names) == 0 {
			return ErrSpecialActionNotOffered
		}
		c := PendingChoice{
			Kind:           PendingChoiceCardName,
			Chooser:        p.ID,
			Count:          1,
			Source:         cardID,
			Reason:         card.Name + " — choose the card to cast it as",
			NameVocabulary: names,
		}
		g.keyValueThenLocked(&c, KeyedTail{Ref: castAsChosenTail, Player: p.ID, Source: cardID})
		g.QueueChoiceForEffect(c)
		return nil
	case SpecialActionPlayAsBasicLand:
		if CatalogCardPool == nil {
			return ErrSpecialActionNotOffered
		}
		return g.playAsRandomBasicLandLocked(p, ptr, grants[0])
	}
	return ErrSpecialActionNotOffered
}

// castAsVocabularyLocked is the closed vocabulary of a chosen declaration:
// the names of the catalog cards some grant lets the card be cast as,
// sorted.
func (g *Game) castAsVocabularyLocked(grants []castAsGrant, own PrintedValues) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range CatalogCardPool.CatalogCardFacts() {
		if f.Name == "" || seen[f.Name] {
			continue
		}
		for _, gr := range grants {
			if castAsTargetAllowed(gr, own, f) {
				seen[f.Name] = true
				out = append(out, f.Name)
				break
			}
		}
	}
	slices.Sort(out)
	return out
}

// castAsChosenTail is the chosen declaration's answer: the card (Source)
// is stamped as the catalog card named (Word) under the first grant that
// allows it. A card that has left the hand, or a name no grant allows any
// longer, declares nothing. An on-disk key: never renamed, never reused.
var castAsChosenTail = RegisterTail("cast-as/chosen", func(g *Game, o TailOutcome) error {
	p := g.playerByIDLocked(o.Tail.Player)
	if p == nil || CatalogCardPool == nil {
		return nil
	}
	card, zone := g.castAsCardLocked(o.Tail.Source)
	if card == nil || card.CastAs != nil || !g.castAsZoneOpenLocked(p.ID, *card, zone) {
		return nil
	}
	own := printedValuesOf(*card)
	want := strings.ToLower(strings.TrimSpace(o.Tail.Word))
	for _, gr := range g.castAsGrantsForCardLocked(p.ID, card) {
		if castAsKindFor(gr.perm.To) != SpecialActionCastAsChosen || !g.castAsReaches(gr, own, zone) {
			continue
		}
		for _, f := range CatalogCardPool.CatalogCardFacts() {
			if strings.ToLower(strings.TrimSpace(f.Name)) != want || !castAsTargetAllowed(gr, own, f) {
				continue
			}
			if t, ok := CatalogCardPool.CatalogCardTemplate(f.OracleID); ok {
				g.declareCastAsLocked(card, p.ID, t, gr)
				return nil
			}
		}
	}
	return nil
})

// castAsCardLocked finds a card a declaration may name, in place: in a
// hand, a command zone, a library, a graveyard or exile.
func (g *Game) castAsCardLocked(cardID uuid.UUID) (*Card, ZoneKind) {
	z := g.FindCardZoneForEffect(cardID)
	if z == nil {
		return nil, ""
	}
	switch z.Kind {
	case ZoneHand, ZoneCommand, ZoneLibrary, ZoneGraveyard, ZoneExile:
	default:
		return nil, ""
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == cardID {
			return &z.Cards[i], z.Kind
		}
	}
	return nil, ""
}

// declareCastAsLocked stamps `card` (in its owner's hand) as the catalog
// card `t` under `gr`.
func (g *Game) declareCastAsLocked(card *Card, by uuid.UUID, t Card, gr castAsGrant) {
	own := printedValuesOf(*card)
	card.CastAs = &CastAsRecord{
		Own:      own,
		Source:   ObjectRef{ID: gr.source.InstanceID, Epoch: gr.source.ObjectEpoch},
		Slot:     gr.slot,
		By:       by,
		Declared: true,
	}
	card.setPrintedValues(CopiableValuesOf(t))
	card.ManaAbilities = append([]ManaAbilityShape(nil), t.ManaAbilities...)
	card.ActivatedAbilities = append([]ActivatedAbilityShape(nil), t.ActivatedAbilities...)
	g.layerVersion.Add(1)
}

// restoreCastAs puts the card's own values back (CR 400.7): the object
// that was cast as another card has ended. Any copy effect its permanent
// was under ends first, since its baseline was the other card.
func (c *Card) restoreCastAs() {
	if c.CastAs == nil {
		return
	}
	c.restorePrintedSelf()
	c.setPrintedValues(c.CastAs.Own)
	c.clearCarriedAbilitySlices()
	c.CastAs = nil
}

// castAsAfterMove settles a moved card's cast-as record (MoveCard): the
// declared cast or play keeps it and stops being only declared, a
// resolving permanent spell keeps it, and every other move ends it.
func (c *Card) castAsAfterMove(from, to ZoneKind, toKnown bool) {
	if c.CastAs == nil || c.CastAs.RestOfGame {
		return
	}
	switch {
	case c.CastAs.Declared && toKnown && (to == ZoneStack || to == ZoneBattlefield):
		c.CastAs.Declared = false
	case !c.CastAs.Declared && from == ZoneStack && toKnown && to == ZoneBattlefield:
	default:
		c.restoreCastAs()
	}
}

// checkCastAsDeclarationLocked refuses the cast of a card declared as
// another whose permission no longer allows it, undoing the declaration.
// Nil for every other card.
func (g *Game) checkCastAsDeclarationLocked(playerID, cardID uuid.UUID, src *Zone) error {
	if src == nil {
		return nil
	}
	for i := range src.Cards {
		card := &src.Cards[i]
		if card.InstanceID != cardID || card.CastAs == nil || !card.CastAs.Declared {
			continue
		}
		if card.CastAs.By == playerID && (card.CastAs.UntilEndOfTurn || g.castAsStillAllowedLocked(playerID, *card, src.Kind)) {
			return nil
		}
		card.restoreCastAs()
		g.layerVersion.Add(1)
		return ErrCastAsLapsed
	}
	return nil
}

func (g *Game) castAsStillAllowedLocked(playerID uuid.UUID, card Card, zone ZoneKind) bool {
	rec := card.CastAs
	if rec.Source.ID == card.InstanceID {
		// A card's own permission (Self): read off its own values, which
		// the declaration put aside.
		return g.castAsSelfStillAllowedLocked(playerID, card, zone)
	}
	src := g.castAsSourceLocked(rec.Source)
	if src == nil || CatalogCastAs == nil {
		return false
	}
	perms := CatalogCastAs(catalogAbilityKeyOf(src))
	if rec.Slot < 0 || rec.Slot >= len(perms) {
		return false
	}
	gr := castAsGrant{perm: perms[rec.Slot], source: src, slot: rec.Slot}
	if gr.perm.Who == CastAsYou && src.Controller != playerID {
		return false
	}
	if !g.castAsReaches(gr, rec.Own, zone) {
		return false
	}
	if gr.perm.To == CastAsRandomBasicLand || gr.perm.To == CastAsGrantedAdventure {
		return true
	}
	f := FactsOfCatalogCard(card)
	if CatalogCardPool != nil {
		for _, pf := range CatalogCardPool.CatalogCardFacts() {
			if pf.OracleID == card.OracleID {
				f = pf
				break
			}
		}
	}
	return castAsTargetAllowed(gr, rec.Own, f)
}

// noteCastAsCastLocked spends the source's limits for a card declared as
// another that has just been cast or played: "once per turn" and "you
// can't choose the same card twice" are the source object's (CR 400.7).
func (g *Game) noteCastAsCastLocked(rec *CastAsRecord, castAs string) {
	if rec == nil {
		return
	}
	src := g.castAsSourceLocked(rec.Source)
	if src == nil || CatalogCastAs == nil {
		return
	}
	perms := CatalogCastAs(catalogAbilityKeyOf(src))
	if rec.Slot < 0 || rec.Slot >= len(perms) {
		return
	}
	perm := perms[rec.Slot]
	if perm.OncePerTurn {
		src.CastAsTurn = g.Turn.Seq
	}
	if perm.NotTwice && castAs != "" && !slices.Contains(src.CastAsChosen, castAs) {
		src.CastAsChosen = append(src.CastAsChosen, castAs)
	}
}

// revertCastAsDeclarationsLocked undoes every declaration still only
// declared in `player`'s hand: they pass priority without casting it.
func (g *Game) revertCastAsDeclarationsLocked(player uuid.UUID) {
	changed := false
	for _, z := range g.castAsZonesLocked() {
		for i := range z.Cards {
			if c := &z.Cards[i]; c.CastAs != nil && c.CastAs.Declared && !c.CastAs.UntilEndOfTurn && c.CastAs.By == player {
				c.restoreCastAs()
				changed = true
			}
		}
	}
	if changed {
		g.layerVersion.Add(1)
	}
}

// castAsZonesLocked are the zones a declared card can sit in.
func (g *Game) castAsZonesLocked() []*Zone {
	var out []*Zone
	for _, p := range g.Seats {
		if p != nil {
			out = append(out, p.Hand, p.Command, p.Library, p.Graveyard)
		}
	}
	out = append(out, g.Exile)
	return slices.DeleteFunc(out, func(z *Zone) bool { return z == nil })
}

// playAsRandomBasicLandLocked is Dakkon Blackblade Avatar's play: a basic
// land card that can produce mana of one of the card's colors is drawn at
// random from the catalog on the keyed pick stream, the card is stamped as
// a copy of it, and it is played as that land at once (CR 305.1), through
// the ordinary land play and its land drop.
func (g *Game) playAsRandomBasicLandLocked(p *Player, card *Card, gr castAsGrant) error {
	colors := map[string]bool{}
	for _, c := range card.Colors {
		colors[strings.ToUpper(strings.TrimSpace(c))] = true
	}
	var pool []string
	for _, f := range CatalogCardPool.CatalogCardFacts() {
		if !typeLineHas(f.TypeLine, "basic") || !typeLineHas(f.TypeLine, "land") {
			continue
		}
		t, ok := CatalogCardPool.CatalogCardTemplate(f.OracleID)
		if !ok {
			continue
		}
		if slices.ContainsFunc(basicLandColors(t), func(c string) bool { return colors[c] }) {
			pool = append(pool, f.OracleID)
		}
	}
	if len(pool) == 0 {
		return ErrSpecialActionNotOffered
	}
	pick := pool[g.randForLocked(rngStream{kind: rngStreamPick, player: p.ID, source: gr.source.InstanceID}).IntN(len(pool))]
	t, ok := CatalogCardPool.CatalogCardTemplate(pick)
	if !ok {
		return ErrSpecialActionNotOffered
	}
	cardID := card.InstanceID
	g.declareCastAsLocked(card, p.ID, t, gr)
	if err := g.castSpellLocked(p.ID, cardID, CastSpellParams{}); err != nil {
		g.revertCastAsDeclarationsLocked(p.ID)
		return err
	}
	// CR 117.3c: playing a land is an action, and the passes before it
	// no longer count (CastSpell notes it for an ordinary play).
	g.noteActionTakenLocked(p.ID)
	return nil
}

// basicLandColors are the colours of mana a basic land card's template can
// produce: its ProducedMana, or its basic land types' (CR 305.6).
func basicLandColors(t Card) []string {
	var out []string
	for _, m := range t.ProducedMana {
		out = append(out, strings.ToUpper(strings.TrimSpace(m)))
	}
	for sub, color := range map[string]string{"Plains": "W", "Island": "U", "Swamp": "B", "Mountain": "R", "Forest": "G"} {
		if catalogSubtypeHas(t.TypeLine, sub) {
			out = append(out, color)
		}
	}
	return out
}

// HasCastAsPermissionLocked reports whether any cast-as permission is in
// force for `player`: the enumerator and the view walk a graveyard and
// exile for declaration rows only then.
//
// Caller must hold g.mu.
func (g *Game) HasCastAsPermissionLocked(player uuid.UUID) bool {
	return len(g.castAsGrantsLocked(player)) > 0 || g.ownsSelfCastAsCardOffHandLocked(player)
}

// castAsRows words a CardDef.CastAs slot as ability rows: each
// permission's printed sentence.
func castAsRows(v reflect.Value) []string {
	perms, _ := v.Interface().([]CastAsPermission)
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		if t := strings.TrimSpace(p.Text); t != "" {
			out = append(out, t)
		} else {
			out = append(out, strings.TrimSpace(p.Label))
		}
	}
	return out
}
