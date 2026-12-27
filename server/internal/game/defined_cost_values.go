package game

import (
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// defined_cost_values.go — #5458 (S82): costs whose value the text defines
// from the board (CR 107.3c: "If a spell or activated ability has an {X},
// [-X], or X in its cost and/or its text, and the value of X is defined by
// the text of that spell or ability, then that's the value of X").
//
//   - DefinedX: X is a count in ONE opponent's hand or graveyard, the
//     opponent being the caster's or activator's to choose as X is
//     announced (Bargaining Table: "X is the number of cards in an
//     opponent's hand"; Spoils of War: "X is the number of artifact
//     and/or creature cards in an opponent's graveyard as you cast this
//     spell"). The opponent matters for nothing but the number, so the
//     choice IS the choice of one of the per-opponent counts: the legal
//     X values are exactly those (DefinedXValuesLocked), and an announced
//     X outside them is refused. Plain data on the cost or the card
//     definition: nothing for the closure census.
//   - AbilityCost.ManaFromAttachedHost: "Pay enchanted creature's mana
//     cost" (Merseine). The mana component is the mana cost of the
//     permanent the source is attached to, read as the activation is
//     announced, {X} counting as 0 (CR 107.3h). A host with no mana cost
//     makes the cost unpayable (CR 118.6, 202.1b).
//   - ActivatedAbilityShape.EnchantedControllerOnly: "Only the controller
//     of the enchanted creature may activate this ability" (Merseine), a
//     named activator beside ADR 0106's others (MayActivateForEffect).

// DefinedXKind names what a DefinedX counts. On-disk identities: never
// renamed, never reused.
type DefinedXKind string

const (
	// DefinedXOpponentHandSize is the number of cards in an opponent's
	// hand (Bargaining Table).
	DefinedXOpponentHandSize DefinedXKind = "opponent_hand_size"
	// DefinedXOpponentGraveyardCount is the number of cards in an
	// opponent's graveyard with any of CardTypes (Spoils of War's
	// "artifact and/or creature cards").
	DefinedXOpponentGraveyardCount DefinedXKind = "opponent_graveyard_count"
)

// DefinedX is an X the text defines as a count in one opponent's zone
// (see the file comment). Label is the printed words, for the refusal log
// and the client's hint.
type DefinedX struct {
	Kind      DefinedXKind `json:"kind"`
	CardTypes []string     `json:"cardTypes,omitempty"`
	Label     string       `json:"label,omitempty"`
}

// DefinedXValuesLocked is every X `player` may announce for `dx`: one
// count per opponent still in the game, distinct, ascending. Empty when
// the player has no opponent left, which leaves nothing to announce (the
// spell can't be cast, the ability can't be activated). Nil dx is nil.
//
// Caller must hold g.mu (read or write).
func (g *Game) DefinedXValuesLocked(player uuid.UUID, dx *DefinedX) []int {
	if dx == nil {
		return nil
	}
	var out []int
	for _, p := range g.Seats {
		if p == nil || !g.IsOpponent(player, p.ID) || p.Eliminated {
			continue
		}
		n := 0
		switch dx.Kind {
		case DefinedXOpponentHandSize:
			if p.Hand != nil {
				n = p.Hand.Size()
			}
		case DefinedXOpponentGraveyardCount:
			if p.Graveyard != nil {
				for _, c := range p.Graveyard.Cards {
					if cardHasAnyType(c, dx.CardTypes) {
						n++
					}
				}
			}
		}
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// DefinedXValuesForEffect is DefinedXValuesLocked for the legal-move
// enumerator and the view. Caller holds g.mu.
func (g *Game) DefinedXValuesForEffect(player uuid.UUID, dx *DefinedX) []int {
	return g.DefinedXValuesLocked(player, dx)
}

// cardHasAnyType reports whether a card in a graveyard has any of the
// card types (its printed type line, CR 205.2a).
func cardHasAnyType(c Card, types []string) bool {
	for _, t := range types {
		if c.HasCardType(strings.ToLower(t)) {
			return true
		}
	}
	return false
}

// CatalogDefinedX is the catalog hook for a spell whose X its text defines
// as a per-opponent count (Spoils of War); carddef.go's init reads it off
// the CardDef. Nil, or a nil answer, is every other card.
var CatalogDefinedX func(oracleID string) *DefinedX

// DefinedXFor is the spell's DefinedX, or nil.
func DefinedXFor(key string) *DefinedX {
	if CatalogDefinedX == nil || key == "" {
		return nil
	}
	return CatalogDefinedX(key)
}

// errDefinedXNotAllowed is the refusal of an announced X that is not one
// opponent's count (CR 107.3c).
var errDefinedXNotAllowed = errors.New("game: X must be the count for one of your opponents")

// checkDefinedXLocked is the announce gate for a DefinedX: the X must be
// one of DefinedXValuesLocked. Nil dx passes.
//
// Caller must hold g.mu.
func (g *Game) checkDefinedXLocked(player uuid.UUID, dx *DefinedX, x int) error {
	if dx == nil {
		return nil
	}
	if !slices.Contains(g.DefinedXValuesLocked(player, dx), x) {
		return errDefinedXNotAllowed
	}
	return nil
}

// ErrUnpayableCost is CR 118.6's refusal: "attempting to pay an unpayable
// cost is an illegal action" — "Pay enchanted creature's mana cost" when
// that creature has no mana cost, or the Aura enchants nothing.
var ErrUnpayableCost = errors.New("game: that cost can't be paid (CR 118.6)")

// attachedHostLocked is the permanent `source` is attached to, or nil.
func (g *Game) attachedHostLocked(source Card) *Card {
	if source.AttachedTo.ID == uuid.Nil {
		return nil
	}
	return findBattlefieldCard(g, source.AttachedTo.ID)
}

// hostManaCostLocked is the mana a ManaFromAttachedHost component charges:
// the host's mana cost with each {X} as 0 (CR 107.3h). ok is false when
// there is no host or it has no mana cost (CR 118.6, 202.1b).
func (g *Game) hostManaCostLocked(source Card) (string, bool) {
	host := g.attachedHostLocked(source)
	if host == nil || strings.TrimSpace(host.ManaCost) == "" {
		return "", false
	}
	cost := strings.ReplaceAll(host.ManaCost, "{X}", "")
	if cost == "" {
		cost = "{0}"
	}
	return cost, true
}

// HostManaCostUnpayableForEffect reports whether `ab` pays its source's
// host's mana cost and that cost is unpayable now (CR 118.6). The view and
// the legal-move enumerator ask it, as the activation does. Caller holds
// g.mu.
func (g *Game) HostManaCostUnpayableForEffect(source Card, ab ActivatedAbilityShape) bool {
	if !ab.Cost.ManaFromAttachedHost {
		return false
	}
	_, ok := g.hostManaCostLocked(source)
	return !ok
}

// EnchantedControllerOf is the controller of the permanent `source` is
// attached to, or uuid.Nil. Caller holds g.mu.
func (g *Game) EnchantedControllerOf(source Card) uuid.UUID {
	if host := g.attachedHostLocked(source); host != nil {
		return host.Controller
	}
	return uuid.Nil
}

// MayActivateForEffect is MayActivate with the one named activator that
// needs the board: "Only the controller of the enchanted creature may
// activate this ability" (ActivatedAbilityShape.EnchantedControllerOnly,
// Merseine), on the battlefield. Every caller of MayActivate asks through
// here: the activation, the enumerator and the view. Caller holds g.mu.
func (g *Game) MayActivateForEffect(player uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, origin AbilityOrigin) bool {
	// CR 801.6: a player can't activate the activated abilities of an
	// object outside their range of influence (an Emperor table, ADR
	// 0250 §11). An object is placed with its controller (CR 801.2d), so
	// this only ever refuses an "any player may activate" row and its kin.
	if !g.objectWithinInfluenceLocked(player, &source, zone) {
		return false
	}
	if ab.EnchantedControllerOnly && zone == ZoneBattlefield {
		who := g.EnchantedControllerOf(source)
		return who != uuid.Nil && who == player
	}
	// S10-04: another player's rank ability, through First Officer
	// (Rank)'s permission (other_rank_activation.go).
	if g.otherRankActivationLocked(player, source, zone) {
		return true
	}
	// S11-13: an opponent's artifact, as though `player` controlled it
	// (opponents_artifact_activation.go, CR 609.4).
	if g.reachesOpponentsArtifactLocked(player, source, zone) &&
		MayActivate(player, asThoughControlled(source, player), zone, ab, origin) {
		return true
	}
	// "Only your opponents may activate this ability": not a teammate (CR
	// 102.3), which MayActivate, holding no game, can't tell.
	if ab.OpponentsOnly && (zone == ZoneBattlefield || zone == ZoneStack) && g.AreTeammates(source.Controller, player) {
		return false
	}
	return MayActivate(player, source, zone, ab, origin)
}
