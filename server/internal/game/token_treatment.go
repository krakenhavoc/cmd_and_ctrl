package game

import (
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// token_treatment.go — S82 GAP12 (#6479): "You may treat Food tokens as
// though they were Junk tokens and vice versa." (Bin Chicken).
//
// # The reading
//
// "You" is the controller of the permanent with the static. The
// treatment is theirs alone: it reaches a check made FOR them (a cost
// they pay, a target or object they choose, a count or condition of a
// spell or ability they control, a static ability they control) and
// never a check made for another player. A Food token treated as a Junk
// token is a Junk token for that check, and the reverse; CR 111.10b and
// 111.10t define each kind of token by its subtype AND its ability, so
// a token treated as the other kind has the other kind's ability too
// (the card's own Grants, layer 6, while the treatment is on).
//
// # The "may"
//
// The permission is a standing choice of the player's, on by default:
// Player.DeclinedTokenTreatments lists the pairs they have chosen not to
// apply. They change it any time they hold priority with a free
// declaration row on the permanent (SpecialActionTreatTokens, the
// verb cast_as.go's declarations ride), so before any count, condition
// or trigger they would rather not have read the other kind they switch
// it off. A choice among objects (what to sacrifice, tap or target)
// is a permission in itself: the treated tokens are offered beside the
// real ones and the player picks.
//
// A check whose only effect on the player is a loss is not routed: a
// "may" they would always decline there (Butterbur's "if you don't
// control a Food", Noyd's exile of "all Food tokens you control" and its
// ban on creating them, Ham Sandwich's "that isn't a Food"), so the
// object is read as it is.
//
// # The read
//
// Every Food or Junk check asks through SubtypeForEffect(asker, card,
// subtype) — the plain HasSubtype answer, or a token of the paired
// subtype that the asker treats as one. The history tallies
// (SacrificedWithSubtypeThisTurn, EnteredWithSubtypeThisTurn) also
// record a token under each paired subtype it lacked, and add that
// count for a player who treats the pair when asked.
//
// Nothing here is a field of Game or a func reachable from it: the pairs
// are catalog data (CardDef.TokenTreatments, read through the package
// hook CatalogTokenTreatments; the boot-time registry tokenTreatmentPairs
// is a package variable), and the choice is data on the player
// (snapshot, additive), so the closure census does not move.

// TokenTreatment is one "You may treat <A> tokens as though they were
// <B> tokens and vice versa" static: two subtypes, as the type line
// spells them ("Food", "Junk").
type TokenTreatment struct {
	A, B string
}

// key is the pair's name in Player.DeclinedTokenTreatments: both
// subtypes, lower case, in sorted order, joined by "|".
func (t TokenTreatment) key() string {
	a, b := strings.ToLower(t.A), strings.ToLower(t.B)
	if b < a {
		a, b = b, a
	}
	return a + "|" + b
}

// partner is the other subtype of the pair when sub is one of them, or "".
func (t TokenTreatment) partner(sub string) string {
	switch {
	case strings.EqualFold(sub, t.A):
		return t.B
	case strings.EqualFold(sub, t.B):
		return t.A
	}
	return ""
}

// CatalogTokenTreatments is the catalog's token-treatment statics for a
// catalog key. Nil before the catalog is loaded. Set at init by
// carddef.go.
var CatalogTokenTreatments func(key string) []TokenTreatment

// tokenTreatmentPairs is every pair some catalog card declares, filled
// at boot by RegisterTokenTreatment (effects.Register). The tally writer
// reads it to know which paired subtypes a token lacks.
var tokenTreatmentPairs []TokenTreatment

// RegisterTokenTreatment records a pair a catalog card declares. Boot
// time only (effects.Register), before any game exists.
func RegisterTokenTreatment(t TokenTreatment) {
	if !slices.ContainsFunc(tokenTreatmentPairs, func(o TokenTreatment) bool { return o.key() == t.key() }) {
		tokenTreatmentPairs = append(tokenTreatmentPairs, t)
	}
}

// SpecialActionTreatTokens switches the actor's token treatment on or off
// (S82 GAP12): not a CR 116.2 special action but a declaration on the
// permanent whose static it is, free, taken while its controller holds
// priority. An on-disk value.
const SpecialActionTreatTokens SpecialActionKind = "treat_tokens"

// tokenTreatmentsOfLocked are the pairs a permanent's static gives its
// controller, read through the permanent's abilities as they are now (a
// permanent that lost its abilities gives none).
func tokenTreatmentsOfLocked(c *Card) []TokenTreatment {
	if c == nil || CatalogTokenTreatments == nil || c.FaceDown {
		return nil
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return nil
	}
	return CatalogTokenTreatments(key)
}

// TokenTreatmentsOf is the token-treatment pairs a permanent's static
// gives its controller now (the legal-move walk asks it).
func TokenTreatmentsOf(c Card) []TokenTreatment { return tokenTreatmentsOfLocked(&c) }

// tokenTreatmentDeclined is whether p has switched the pair off.
func tokenTreatmentDeclined(p *Player, t TokenTreatment) bool {
	return p != nil && slices.Contains(p.DeclinedTokenTreatments, t.key())
}

// treatsTokensLocked is whether `asker` applies the pair now: a permanent
// they control on the battlefield has the static, and they have not
// switched it off.
func (g *Game) treatsTokensLocked(asker uuid.UUID, t TokenTreatment) bool {
	if g == nil || asker == uuid.Nil || g.Battlefield == nil {
		return false
	}
	if tokenTreatmentDeclined(g.playerByIDLocked(asker), t) {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != asker {
			continue
		}
		for _, o := range tokenTreatmentsOfLocked(c) {
			if o.key() == t.key() {
				return true
			}
		}
	}
	return false
}

// TokenTreatedAsForEffect reports whether `asker` treats c, a token that
// does not have `sub`, as a token of that subtype: c is a token of a
// subtype paired with sub by a treatment the asker applies now.
//
// Caller must hold g.mu (read or write).
func (g *Game) TokenTreatedAsForEffect(asker uuid.UUID, c Card, sub string) bool {
	if g == nil || asker == uuid.Nil || len(tokenTreatmentPairs) == 0 || !c.IsToken() {
		return false
	}
	for _, t := range tokenTreatmentPairs {
		other := t.partner(sub)
		if other == "" || !c.HasSubtype(other) {
			continue
		}
		if g.treatsTokensLocked(asker, t) {
			return true
		}
	}
	return false
}

// SubtypeForEffect is c.HasSubtype(sub) as `asker` reads it: the
// object's own subtypes, or a token of a paired subtype the asker treats
// as one (Bin Chicken). Every Food and Junk check made for a player asks
// here. uuid.Nil asks for nobody and reads the object alone.
//
// Caller must hold g.mu (read or write).
func (g *Game) SubtypeForEffect(asker uuid.UUID, c Card, sub string) bool {
	return c.HasSubtype(sub) || g.TokenTreatedAsForEffect(asker, c, sub)
}

// TreatsTokensForEffect reports whether `player` applies the pair of a,
// b now (the layer-6 grant of the other kind's ability reads it).
//
// Caller must hold g.mu (read or write).
func (g *Game) TreatsTokensForEffect(player uuid.UUID, a, b string) bool {
	return g.treatsTokensLocked(player, TokenTreatment{A: a, B: b})
}

// treatedTallyKey is the tally cell for a token that lacked `sub` but
// had a subtype paired with it: never a printable subtype.
func treatedTallyKey(sub string) string { return "token-as:" + strings.ToLower(sub) }

// recordTreatableTally bumps, for a token, one cell per paired subtype it
// lacks and could be treated as.
func recordTreatableTally(bump func(string), c *Card) {
	if c == nil || !IsTokenPtr(c) {
		return
	}
	var seen []string
	for _, t := range tokenTreatmentPairs {
		for _, pair := range [][2]string{{t.A, t.B}, {t.B, t.A}} {
			have, as := pair[0], pair[1]
			if !hasSubtype(c, have) || hasSubtype(c, as) || slices.Contains(seen, strings.ToLower(as)) {
				continue
			}
			seen = append(seen, strings.ToLower(as))
			bump(treatedTallyKey(as))
		}
	}
}

// treatedTallyCountLocked is the tally of tokens `player` counted under
// sub's treated cell, when the player applies a pair that has sub now.
func (g *Game) treatedTallyCountLocked(m map[string]int, player uuid.UUID, sub string) int {
	n := 0
	for _, t := range tokenTreatmentPairs {
		if t.partner(sub) != "" && g.treatsTokensLocked(player, t) {
			n = m[subtypeTallyKey(player, treatedTallyKey(sub))]
			break
		}
	}
	return n
}

// tokenTreatmentOffersLocked are the declaration rows `actor` may take on
// `card`: one per pair the permanent's static gives them, labelled with
// what taking it does.
func (g *Game) tokenTreatmentOffersLocked(actor uuid.UUID, card Card, zone ZoneKind) []SpecialAction {
	if zone != ZoneBattlefield || card.Controller != actor {
		return nil
	}
	p := g.playerByIDLocked(actor)
	var out []SpecialAction
	for _, t := range tokenTreatmentsOfLocked(&card) {
		label := "Stop treating " + t.A + " and " + t.B + " tokens as each other"
		if tokenTreatmentDeclined(p, t) {
			label = "Treat " + t.A + " and " + t.B + " tokens as each other"
		}
		out = append(out, SpecialAction{Kind: SpecialActionTreatTokens, Label: label, Zone: zone})
	}
	return out
}

// performTreatTokensLocked switches the pairs of the actor's permanent:
// each pair on becomes off and each off becomes on. Caller must hold
// g.mu (write).
func (g *Game) performTreatTokensLocked(p *Player, cardID uuid.UUID, params SpecialActionParams) error {
	if params.Cost != "" || params.Door != DoorNone || params.Route != "" {
		return ErrInvalidParam
	}
	src := findBattlefieldCard(g, cardID)
	if src == nil || src.Controller != p.ID {
		return ErrCardNotFound
	}
	offers := g.tokenTreatmentOffersLocked(p.ID, *src, ZoneBattlefield)
	if len(offers) == 0 {
		return ErrSpecialActionNotOffered
	}
	for _, t := range tokenTreatmentsOfLocked(src) {
		k := t.key()
		if i := slices.Index(p.DeclinedTokenTreatments, k); i >= 0 {
			p.DeclinedTokenTreatments = slices.Delete(p.DeclinedTokenTreatments, i, i+1)
		} else {
			p.DeclinedTokenTreatments = append(p.DeclinedTokenTreatments, k)
			slices.Sort(p.DeclinedTokenTreatments)
		}
	}
	if len(p.DeclinedTokenTreatments) == 0 {
		p.DeclinedTokenTreatments = nil
	}
	// The layer-6 grant of the other kind's ability reads the choice.
	g.layerVersion.Add(1)
	g.EmitEvent(Event{
		Kind:   EventSpecialAction,
		Actor:  p.ID,
		CardID: cardID,
		Label:  offers[0].Label,
	})
	g.noteActionTakenLocked(p.ID)
	g.runStateChecksLocked()
	return nil
}

// matchesForLocked is matchesLocked as `asker` reads the query: a
// subtype the query names is read through SubtypeForEffect, so a token
// the asker treats as that subtype passes (a forage's or a "sacrifice a
// Food" payment's Food, chosen by its payer).
//
// Caller must hold g.mu (read or write).
func (q PermanentQuery) matchesForLocked(g *Game, asker uuid.UUID, c *Card) bool {
	if c == nil {
		return false
	}
	if len(q.Subtypes) == 0 || asker == uuid.Nil {
		return q.matchesLocked(g, c)
	}
	if !slices.ContainsFunc(q.Subtypes, func(s string) bool { return g.SubtypeForEffect(asker, *c, s) }) {
		return false
	}
	rest := q
	rest.Subtypes = nil
	return rest.matchesLocked(g, c)
}

// TokenTreatedAsLeftForEffect is TokenTreatedAsForEffect for the
// permanent an EventLTB names, read as it last existed on the battlefield
// (CR 603.10a): a token that had a subtype paired with sub, which
// `asker` treats as one of that subtype now. c is the card as it sits,
// consulted for an event that carries no last-known subtypes.
//
// Caller must hold g.mu (read or write).
func (g *Game) TokenTreatedAsLeftForEffect(asker uuid.UUID, ev Event, c Card, sub string) bool {
	if g == nil || asker == uuid.Nil || !c.IsToken() {
		return false
	}
	for _, t := range tokenTreatmentPairs {
		other := t.partner(sub)
		if other == "" {
			continue
		}
		was, known := ev.WasSubtype(other)
		if !known {
			was = c.HasSubtype(other)
		}
		if was && g.treatsTokensLocked(asker, t) {
			return true
		}
	}
	return false
}

// TokenTreatmentSourceForEffect is the first permanent on the battlefield
// (in battlefield order) that `player` controls whose static gives them
// the pair of a, b, or uuid.Nil: the one whose grant of the other kind's
// ability applies, so two Bin Chickens give a treated token that ability
// once.
//
// Caller must hold g.mu (read or write).
func (g *Game) TokenTreatmentSourceForEffect(player uuid.UUID, a, b string) uuid.UUID {
	if g == nil || g.Battlefield == nil {
		return uuid.Nil
	}
	want := TokenTreatment{A: a, B: b}.key()
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		for _, t := range tokenTreatmentsOfLocked(c) {
			if t.key() == want {
				return c.InstanceID
			}
		}
	}
	return uuid.Nil
}

// tokenTreatmentRows is CardDef.TokenTreatments' ability-row text: the
// printed sentence, one per pair.
func tokenTreatmentRows(v reflect.Value) []string {
	ts, _ := v.Interface().([]TokenTreatment)
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, "You may treat "+t.A+" tokens as though they were "+t.B+" tokens and vice versa.")
	}
	return out
}
