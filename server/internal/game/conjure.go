package game

import (
	"errors"
	"sort"
	"sync"

	"github.com/google/uuid"
)

// conjure.go — "conjure a card named <name> into <zone>" (ADR 0099
// amendment 2026-11-24, #5948).
//
// Conjure is an Alchemy keyword action. The Comprehensive Rules do not
// define it; the cards' reminder text does: "(Treat conjured cards like
// cards.)" A conjured card is a new CARD — not a token, not a copy —
// with the printed characteristics of the named card, owned by the
// player who conjured it, put into the named zone. It came from no zone
// and was in no deck.
//
// # Where the card comes from
//
// The engine holds no card database. The catalog files a printed
// template for every card some conjure names (RegisterConjurable, called
// from effects.RegisterConjurable at init), and a conjure builds its new
// object from that template by NAME, the way the card says it. A name no
// template answers is ErrNotConjurable: the card file is wrong, and an
// effect that silently did nothing would be weaker than printed.
//
// The registry is a package-level map, not a field of Game, so nothing
// here is reachable from a game (the closure ratchet,
// closure_fields.txt), and a conjured object is ordinary Card data from
// the moment it exists: a snapshot writes it as it writes any card.
//
// # The zones
//
//   - Hand: pushed onto the owner's hand, known to the owner only
//     (revealed to everyone when the card says "and reveal it").
//   - Library: pushed into the owner's library, known to nobody. Every
//     printed library conjure is followed by "then shuffle", which the
//     caller does once for the whole instruction.
//   - Battlefield: entered through the ordinary CR 614 entry pipeline,
//     staged the way a created token is (Game.enteringTokens), so "enters
//     tapped" effects, entry counters and the enters triggers all see it.
//     Its arrival is announced as a move from no zone (OldZone empty), as
//     a spawned card's is, because a conjured card is not a token and is
//     not "created".
//
// Every conjure emits EventConjured, one per card, before the card
// lands, so the log reads "X conjured Mox Jet into their hand" and then
// whatever the arrival set off. A hand or library conjure names the zone
// and not the card in the public log, as a spawn does (protocol
// projectEvent): the name is hidden information about a hidden zone.

// ErrNotConjurable is returned for a conjure of a name no catalog
// template answers.
var ErrNotConjurable = errors.New("game: no conjurable card has that name")

var (
	conjurableMu sync.RWMutex
	conjurables  = map[string]Card{}
)

// RegisterConjurable files the printed template `c` under c.Name, for
// conjure to build new card objects from. Called from the catalog's
// init; a second template under one name panics, as a duplicate catalog
// registration does.
func RegisterConjurable(c Card) {
	if c.Name == "" {
		panic("game: RegisterConjurable needs a name")
	}
	conjurableMu.Lock()
	defer conjurableMu.Unlock()
	if _, dup := conjurables[c.Name]; dup {
		panic("game: conjurable " + c.Name + " registered twice")
	}
	conjurables[c.Name] = c
}

// ConjurableTemplate is the printed template filed under `name`.
func ConjurableTemplate(name string) (Card, bool) {
	conjurableMu.RLock()
	defer conjurableMu.RUnlock()
	c, ok := conjurables[name]
	return c, ok
}

// ConjurableNames lists every registered name, sorted.
func ConjurableNames() []string {
	conjurableMu.RLock()
	defer conjurableMu.RUnlock()
	out := make([]string, 0, len(conjurables))
	for n := range conjurables {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ConjureSpec is one conjure instruction.
type ConjureSpec struct {
	// Player conjures and owns the new cards.
	Player uuid.UUID
	// Source is the object whose ability is resolving: the log names
	// it, and a battlefield entry carries it.
	Source uuid.UUID
	// Names are the cards conjured, one card per entry, in order
	// ("conjure four cards named Lightning Bolt" is four entries; "the
	// Power Nine" is nine).
	Names []string
	// Zone is ZoneHand, ZoneLibrary, ZoneGraveyard or ZoneBattlefield, or
	// ZoneExile for a duplicate (ConjureDuplicateForEffect) or a named card.
	Zone ZoneKind
	// Tapped, for a battlefield conjure, enters each card tapped ("conjure
	// a card named Mishra's Foundry onto the battlefield tapped").
	Tapped bool
	// Counters, for a battlefield conjure, are the counters each card enters
	// with ("conjure a card … onto the battlefield tapped with eight charge
	// counters on it", CR 122.6): placed as it enters, not after.
	Counters map[string]int
	// FaceDown, for an exile conjure, puts each card into exile face down
	// with no viewer (FaceDownExiled): "conjure a random card from …'s
	// spellbook into exile face down with three egg counters on it"
	// (Darigaaz, Shivan Champion). The log names no card, and Counters are
	// placed on it as it lands. Additive (S82 GAP9 batch h001, #6479).
	FaceDown bool
	// FromTop, for a library conjure, puts each card that many cards down
	// from the top ("conjure a card named X into your library seventh from
	// the top": 7). Zero or one is the top.
	FromTop int
	// RandomTopN, for a library conjure, scatters the cards at random
	// among the top N cards of the library ("conjure three cards named X
	// into the top ten cards of your library at random": 10). The cards
	// end up in N distinct positions drawn from the keyed pick stream, so
	// a restore replays them. A library shorter than N takes the cards
	// among all it has. Takes precedence over FromTop.
	RandomTopN int
	// Reveal reveals each card conjured into a hand ("… into your hand
	// and reveal it").
	Reveal bool
	// AttachTo, for a battlefield conjure, names the permanent each card
	// enters attached to, entry i to Names[i] ("conjure a card named Stab
	// Wound onto the battlefield attached to that creature"). A shorter
	// slice, or a zero entry, attaches nothing. An Aura enters through
	// the ordinary CR 303.4f path with its host fixed, so a host that is
	// no longer legal leaves the Aura in its owner's graveyard.
	AttachTo []TargetRef
	// Attacking, for a battlefield conjure, is the player or planeswalker the
	// cards enter attacking (CR 508.4): they were never declared as
	// attackers. Zero, or something that can't be attacked, enters them not
	// attacking (CR 508.4a).
	Attacking uuid.UUID
	// TokenCard makes each card a "token card" instead of a conjured card
	// (S7-11, token_card.go): "create three Gunk token cards and shuffle
	// them into target opponent's library". The cards are announced as
	// EventTokenCardCreated, not EventConjured. Hand, library and
	// graveyard only: a token card made on the battlefield is a token, and
	// an ordinary token creation says so.
	TokenCard bool
	// By is the player whose effect makes the cards, when they go into
	// another player's zone (Gunk Slug's "into target opponent's
	// library"): the cards are owned by Player, whose zone it is
	// (CR 400.3), and the log names By as the one who made them. Zero is
	// Player.
	By uuid.UUID
	// Then runs once every card has landed, with the IDs of those that
	// did (a battlefield entry may pause on a prompt, so this is how a
	// caller continues). Zero for none.
	Then KeyedTail
}

// ConjureForEffect performs a conjure. It returns the IDs of the cards
// that landed by the time it returned (a battlefield entry that paused
// lands later, and reaches Then instead).
//
// Caller must hold g.mu in write mode.
func (g *Game) ConjureForEffect(spec ConjureSpec) ([]uuid.UUID, error) {
	p := g.playerByIDLocked(spec.Player)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	templates := make([]Card, 0, len(spec.Names))
	for _, n := range spec.Names {
		t, ok := ConjurableTemplate(n)
		if !ok {
			return nil, ErrNotConjurable
		}
		templates = append(templates, t)
	}
	switch spec.Zone {
	case ZoneHand, ZoneLibrary, ZoneGraveyard:
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneExile:
		// A named card conjured into exile (Dazzling Flameweaver, Kayla's
		// Kindling): the shared exile zone, as for a duplicate.
		if spec.TokenCard {
			return nil, ErrInvalidParam
		}
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneBattlefield:
		if spec.TokenCard {
			return nil, ErrInvalidParam
		}
		return g.conjureOntoBattlefieldLocked(p, spec, templates)
	}
	return nil, ErrInvalidParam
}

// ConjureRandomNameForEffect is "conjure a card named A, B, or C at
// random": one of `names`, drawn from the keyed pick stream (ADR 0054),
// so a restore replays it.
//
// Caller must hold g.mu in write mode.
func (g *Game) ConjureRandomNameForEffect(player, source uuid.UUID, names []string) string {
	if len(names) == 0 {
		return ""
	}
	r := g.randForLocked(rngStream{kind: rngStreamPick, player: player, source: source})
	return names[r.IntN(len(names))]
}

// mintConjuredLocked builds one new card object from a template: a
// fresh instance, owned and controlled by `owner`, with nothing of any
// earlier object on it.
func (g *Game) mintConjuredLocked(t Card, owner uuid.UUID) Card {
	c := t
	c.InstanceID = uuid.New()
	g.noteCreatedSourceLocked(c.InstanceID)
	c.Owner = owner
	c.Controller = owner
	c.Counters = nil
	c.CounterStampedAt = nil
	c.Stickers = nil
	c.LostLastCounter = false
	c.Tapped = false
	c.KnownBy = nil
	c.Conjured = true
	c.NotFromStartingDeck = true
	return c
}

func (g *Game) emitConjuredLocked(spec ConjureSpec, name string) {
	g.EmitEvent(Event{
		Kind:    EventConjured,
		Actor:   spec.Player,
		Source:  spec.Source,
		Target:  spec.Player,
		NewZone: spec.Zone,
		Label:   name,
		Amount:  1,
	})
}

func (g *Game) conjureIntoOwnedZoneLocked(p *Player, spec ConjureSpec, templates []Card) ([]uuid.UUID, error) {
	dest := p.Hand
	switch spec.Zone {
	case ZoneLibrary:
		dest = p.Library
	case ZoneGraveyard:
		dest = p.Graveyard
	case ZoneExile:
		// A duplicate conjured into exile (Gyox, Brutal Carnivora): the
		// shared exile zone, face up like every exiled card.
		dest = g.Exile
	}
	if dest == nil {
		return nil, ErrPlayerNotFound
	}
	depths := g.conjureLibraryDepthsLocked(p, spec, len(templates))
	ids := make([]uuid.UUID, 0, len(templates))
	for i, t := range templates {
		c := g.mintConjuredLocked(t, p.ID)
		if spec.TokenCard {
			c.Conjured = false
			c.TokenCard = true
		}
		if spec.Zone == ZoneHand {
			c.AddKnower(p.ID)
		}
		if spec.Zone == ZoneExile && spec.FaceDown {
			c.FaceDown = true
			c.FaceDownKind = FaceDownExiled
			for k, n := range spec.Counters {
				if n > 0 {
					if c.Counters == nil {
						c.Counters = map[string]int{}
					}
					c.Counters[k] += n
				}
			}
		} else if spec.Zone == ZoneExile {
			for _, seat := range g.Seats {
				if seat != nil {
					c.AddKnower(seat.ID)
				}
			}
		}
		if spec.Zone == ZoneGraveyard {
			// A graveyard is public, and the card arrived from no zone
			// (Card.PutInGraveyardFrom, which "from anywhere other than
			// the battlefield" reads).
			for _, seat := range g.Seats {
				if seat != nil {
					c.AddKnower(seat.ID)
				}
			}
			stampGraveyardArrival(&c, "", ZoneGraveyard)
		}
		if spec.TokenCard {
			g.emitTokenCardCreatedLocked(spec, t.Name)
		} else if spec.FaceDown && spec.Zone == ZoneExile {
			g.emitConjuredLocked(spec, "")
		} else {
			g.emitConjuredLocked(spec, t.Name)
		}
		if spec.Zone == ZoneLibrary && depths != nil {
			dest.InsertFromTop(c, depths[i])
		} else {
			dest.PushTop(c)
		}
		if spec.Zone == ZoneGraveyard {
			g.EmitEvent(Event{Kind: EventZoneMove, Actor: p.ID, CardID: c.InstanceID, NewZone: ZoneGraveyard})
		}
		ids = append(ids, c.InstanceID)
		if spec.Zone == ZoneGraveyard {
			// A card conjured into a graveyard is put there from no zone
			// (CR 400.7): "put into your graveyard from anywhere" sees it.
			g.EmitEvent(Event{Kind: EventZoneMove, Actor: p.ID, CardID: c.InstanceID, OldZone: ZoneOutside, NewZone: ZoneGraveyard})
		}
		if spec.Zone == ZoneExile {
			g.EmitEvent(Event{Kind: EventZoneMove, Actor: p.ID, CardID: c.InstanceID, OldZone: ZoneOutside, NewZone: ZoneExile})
		}
	}
	if spec.Zone == ZoneHand && spec.Reveal {
		g.RevealForEffect(RevealSpec{Player: p.ID, Source: spec.Source, Cards: ids, Reason: "conjured"})
	}
	// A card in a hand or library can change what a static reads
	// (hand-size counts, "cards in your library"), and nothing else
	// announced the arrival.
	g.layerVersion.Add(1)
	return ids, g.runKeyedTailLocked(spec.Then, ids, 0)
}

// conjureLibraryDepthsLocked is where each of n cards conjured into a library
// goes, as the depth InsertFromTop reads, in insertion order: nil for the
// top (every card pushed on top), the card's FromTop for a fixed position, or
// N distinct positions among the top RandomTopN drawn from the pick stream.
// The random ones are inserted shallowest first, so a later, deeper
// insertion never moves an earlier card out of the position it was given.
func (g *Game) conjureLibraryDepthsLocked(p *Player, spec ConjureSpec, n int) []int {
	if spec.Zone != ZoneLibrary || n == 0 {
		return nil
	}
	if spec.RandomTopN > 0 {
		span := min(spec.RandomTopN, p.Library.Size()+n)
		if span < n {
			span = n
		}
		r := g.randForLocked(rngStream{kind: rngStreamPick, player: p.ID, source: spec.Source})
		perm := r.Perm(span)[:n]
		sort.Ints(perm)
		depths := make([]int, n)
		for i, v := range perm {
			depths[i] = v + 1
		}
		return depths
	}
	if spec.FromTop > 1 {
		depths := make([]int, n)
		for i := range depths {
			depths[i] = spec.FromTop
		}
		return depths
	}
	return nil
}

func (g *Game) conjureOntoBattlefieldLocked(p *Player, spec ConjureSpec, templates []Card) ([]uuid.UUID, error) {
	steps := make([]tokenEntryStep, 0, len(templates))
	for i, t := range templates {
		c := g.mintConjuredLocked(t, p.ID)
		for _, seat := range g.Seats {
			if seat != nil {
				c.AddKnower(seat.ID)
			}
		}
		g.emitConjuredLocked(spec, t.Name)
		if spec.Attacking != uuid.Nil && g.classifyAttackTargetLocked(spec.Attacking) != AttackTargetNone {
			c.AttackingTarget = spec.Attacking
		}
		g.enteringTokens = append(g.enteringTokens, c)
		step := tokenEntryStep{ID: c.InstanceID}
		if opts := (TokenEntryOptions{Tapped: spec.Tapped, Counters: spec.Counters}); spec.Tapped || len(spec.Counters) > 0 || (i < len(spec.AttachTo) && spec.AttachTo[i] != (TargetRef{})) {
			if i < len(spec.AttachTo) {
				opts.AttachedTo = spec.AttachTo[i]
			}
			step.Entry = snapshotTokenEntry(opts)
		}
		steps = append(steps, step)
	}
	var landed []uuid.UUID
	err := g.enterStagedTokensLocked(&tokenEntryRun{
		Rest:     steps,
		Source:   spec.Source,
		Then:     snapshotKeyedTail(spec.Then),
		Conjured: true,
		report:   &landed,
	})
	return landed, err
}

// GainKeywordPerpetuallyForEffect is "<card> perpetually gains
// <keyword>" (ADR 0099 amendment 2026-11-24): the keyword is added to
// the CARD's own perpetual list, which every zone change keeps and the
// printed baseline reads (Card.PerpetualKeywords). The card may be in
// any zone. A keyword the card already has perpetually is not added
// twice. A card that is gone (ErrCardNotFound) is not an error for the
// caller to handle: the ability simply has nothing to change, so it
// returns nil.
//
// Caller must hold g.mu in write mode.
func (g *Game) GainKeywordPerpetuallyForEffect(cardID uuid.UUID, keyword string) error {
	kw, ok := CanonicalKeyword(keyword)
	if !ok {
		return ErrInvalidParam
	}
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return nil
	}
	// S7-04: after a perpetual "loses all abilities", a keyword gained
	// perpetually is a timestamped layer-6 change of its own, so the
	// earlier removal does not take it (CR 613.6) as it would one in the
	// printed baseline (perpetual.go).
	// S7-15: so is one gained after the card perpetually lost that
	// keyword (double team), which a baseline keyword would not survive.
	if c.hasPerpetualAbilityLoss() || c.perpetuallyLostKeyword(kw) {
		return g.PerpetuallyModifyForEffect(cardID, "", AddKeywordsMod(kw))
	}
	for _, have := range c.PerpetualKeywords {
		if have == kw {
			return nil
		}
	}
	// A fresh slice: the printed cache and a clone may share the old one.
	c.PerpetualKeywords = append(append([]string(nil), c.PerpetualKeywords...), kw)
	c.stampPrinted()
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return nil
}
