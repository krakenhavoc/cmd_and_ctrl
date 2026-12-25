package cards

import (
	"sort"

	"github.com/google/uuid"
)

// soleReversibles is Load's pass for a card whose only printing in the
// dump is a reversible_card (ADR 0034, amendment of #8282).
//
// A reversible_card record is a placeholder (isPlayablePrint): its
// oracle_id, mana_cost and type_line are null, and the card is on its
// faces. Scryfall's full default_cards file always has an ordinary
// printing of such a card too, and that printing stands for it. A
// reduced dump can lack it: work/s82-cards holds Anointed Procession
// and Dragonlord Ojutai only as Secret Lair reversibles, so the name
// resolved to the placeholder with a zero oracle ID and three shipped
// decks would not load.
//
// So a reversible whose two faces are one ordinary card (one oracle
// ID, layout "normal", the same name, type line, cost and text) is read
// as that card, from face 0, but only when no other record of that
// oracle ID is playable. The faces are the printed card, so nothing is
// stronger or weaker than printed. A dump with an ordinary printing
// resolves exactly as before: the record stays a placeholder in every
// map. A reversible of anything else (an omen or adventure, whose
// faces repeat one half's text; a token) stays a placeholder.
//
// It runs after every record is read, so the answer does not depend on
// the order of the dump (#7509), and walks the candidates in ID order
// for the same reason.
func soleReversibles(loaded map[uuid.UUID]Card, byName, byAlias map[string]Card, byOracle map[uuid.UUID]Card) {
	var flat []Card
	for _, c := range loaded {
		if f, ok := reversibleAsCard(c); ok {
			flat = append(flat, f)
		}
	}
	if len(flat) == 0 {
		return
	}
	sort.Slice(flat, func(a, b int) bool { return flat[a].ID.String() < flat[b].ID.String() })
	// An oracle ID some ordinary record already stands for is left
	// alone; decide that before any reversible is filed.
	taken := make(map[uuid.UUID]bool, len(flat))
	for _, f := range flat {
		if existing, ok := byOracle[f.OracleID]; ok && isPlayablePrint(existing) {
			taken[f.OracleID] = true
		}
	}
	for _, f := range flat {
		if taken[f.OracleID] {
			continue
		}
		loaded[f.ID] = f
		if existing, ok := byOracle[f.OracleID]; !ok || preferIncoming(existing, f) {
			byOracle[f.OracleID] = f
		}
		indexName(byName, f)
		indexAliases(byAlias, f)
	}
}

// reversibleAsCard returns the one card a reversible_card record prints
// on both its sides, read from face 0, with the printing's own data
// (ID, set, legalities, colour identity, keywords) kept. ok is false
// when c is not a reversible of one ordinary card.
func reversibleAsCard(c Card) (Card, bool) {
	if c.Layout != "reversible_card" || len(c.CardFaces) != 2 {
		return Card{}, false
	}
	f, b := c.CardFaces[0], c.CardFaces[1]
	id, err := uuid.Parse(f.OracleID)
	if err != nil || id == uuid.Nil || f.OracleID != b.OracleID {
		return Card{}, false
	}
	if f.Layout != "normal" || b.Layout != "normal" ||
		f.Name != b.Name || f.TypeLine != b.TypeLine ||
		f.ManaCost != b.ManaCost || f.OracleText != b.OracleText {
		return Card{}, false
	}
	out := c
	out.OracleID = id
	out.Name = f.Name
	out.FlavorName = f.FlavorName
	out.Layout = "normal"
	out.TypeLine = f.TypeLine
	out.OracleText = f.OracleText
	out.ManaCost = f.ManaCost
	out.Colors = f.Colors
	out.Power, out.Toughness = f.Power, f.Toughness
	out.Loyalty, out.Defense = f.Loyalty, f.Defense
	out.ImageURIs = f.ImageURIs
	out.IllustrationID = f.IllustrationID
	if f.Artist != "" {
		out.Artist = f.Artist
	}
	out.CardFaces = nil
	if !isPlayablePrint(out) {
		return Card{}, false
	}
	return out, true
}
