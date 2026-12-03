package effects

import (
	"encoding/json"
	"sort"
	"sync"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// specialize.go — the catalog side of S82 GAP7 seam S7-07 (#6479):
// specialize. The engine half is game/specialize.go.
//
//	Specialize("{2}")                    "Specialize {2}" — {2}, Discard a card:
//	                                     this perpetually specializes by the
//	                                     discarded card's color. Sorcery speed.
//	WhenThisSpecializes(label, effect)   "When this creature specializes, …"
//	RegisterSpecializeFamily(…)          the five specialized cards, from the
//	                                     dump's own records
//
// A specialize card registers its family from its own init, so the
// records live beside the card (merge-friendly: each family is its own
// file), and each specialized card is its own catalog card under its own
// oracle ID. TestSpecializeFamiliesMatchTheDump (cards/coverage) holds
// every record to the dump and every family to the parent's all_parts.

// SpecializeLabel is the activated row's label, "Specialize": an on-disk
// identity (ADR 0041 P9), never renamed.
const SpecializeLabel = "Specialize"

// Specialize is "Specialize <cost>": "<cost>, Discard a card: This card
// perpetually specializes into the specialized card of the discarded
// card's color. Activate only as a sorcery." `mana` is the cost's mana
// symbols ("{2}"). A colorless nonland card specializes it into nothing
// (the cost is paid); a land card is read by its color identity; a
// multicolored card lets the activator choose one of its colors.
func Specialize(mana string) ActivatedAbility {
	return ActivatedAbility{
		Label: SpecializeLabel,
		Cost: game.AbilityCost{
			Mana:         mana,
			DiscardCards: &game.DiscardCost{N: 1, Label: "a card"},
		},
		SorcerySpeed: true,
		Effect:       specializeByTheDiscardedCard,
	}
}

// specializeByTheDiscardedCard is Specialize's effect: the colors of the
// card the cost discarded, then the specialization (asked first when
// there is more than one).
func specializeByTheDiscardedCard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if g.AbilitySourceGoneForEffect(item) || !g.CanSpecialize(ctx.Source()) {
		return nil
	}
	discarded, ok := ctx.DiscardedCard()
	if !ok {
		return nil
	}
	colors := game.SpecializeColorsOf(discarded)
	switch len(colors) {
	case 0:
		return nil
	case 1:
		g.SpecializeForEffect(ctx.Source(), colors[0])
		return nil
	}
	then := ctx.ItemTail(specializeIntoChosenColor)
	then.Carry = []uuid.UUID{ctx.Source()}
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:  item.Controller,
		Source:   ctx.Source(),
		Question: "Specialize — choose one of the discarded card's colors",
		Options:  colors,
		Purpose:  game.ColorForBenefit,
		ThenTail: then,
	})
	return nil
}

// specializeIntoChosenColor is the answer to a multicolored discard's
// "choose one of its colors": the source (the tail's one carried ID)
// specializes by that color, if it is still the object that activated
// the ability. Run against the asking item. An on-disk key.
var specializeIntoChosenColor = CardTail("then/specialize-into-chosen-color", func(ctx *Context, o game.TailOutcome) error {
	if o.Tail.Word == "" || len(o.Tail.Carry) == 0 {
		return nil
	}
	if ctx.Item != nil && ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
		return nil
	}
	ctx.Game.SpecializeForEffect(o.Tail.Carry[0], o.Tail.Word)
	return nil
})

// WhenThisSpecializes is a specialized card's "When this creature
// specializes, <effect>": the source just specialized (EventSpecialize)
// into this card, wherever it is.
func WhenThisSpecializes(label string, effect func(*game.Game, *game.StackItem) error) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventSpecialize}, Key: label,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID
		},
		Effect: effect,
	}
}

var (
	specializeRecordsMu sync.Mutex
	specializeRecords   = map[string][]cards.Card{}
)

// RegisterSpecializeFamily files the specialize card `parentOracleID`'s
// five specialized cards with the engine. `recordsJSON` is the dump's own
// JSON for one printing of each (the conjurable_cards.go shape), and
// `byColor` names the specialized card of each color letter ("W" …
// "G"). Called from the specialize card's init. A record that does not
// parse, a color naming no record, or a record no color names panics at
// boot.
func RegisterSpecializeFamily(parentOracleID, recordsJSON string, byColor map[string]string) {
	var recs []cards.Card
	if err := json.Unmarshal([]byte(recordsJSON), &recs); err != nil {
		panic("effects: specialize records for " + parentOracleID + " do not parse: " + err.Error())
	}
	byName := make(map[string]cards.Card, len(recs))
	for _, r := range recs {
		byName[r.Name] = r
	}
	forms := make(map[string]game.Card, len(byColor))
	used := map[string]bool{}
	for color, name := range byColor {
		r, ok := byName[name]
		if !ok {
			panic("effects: specialize family " + parentOracleID + " names " + name + ", which has no record")
		}
		forms[color] = deck.ToGameCard(r, false)
		used[name] = true
	}
	if len(used) != len(recs) {
		panic("effects: specialize family " + parentOracleID + " has a record no color names")
	}
	game.RegisterSpecializeFamily(parentOracleID, forms)
	specializeRecordsMu.Lock()
	defer specializeRecordsMu.Unlock()
	specializeRecords[parentOracleID] = recs
}

// SpecializeRecords is every specialize family's records, by the
// specialize card's oracle ID, for the audit that holds them to the dump.
func SpecializeRecords() map[string][]cards.Card {
	specializeRecordsMu.Lock()
	defer specializeRecordsMu.Unlock()
	out := make(map[string][]cards.Card, len(specializeRecords))
	for id, recs := range specializeRecords {
		out[id] = append([]cards.Card(nil), recs...)
	}
	return out
}

// SpecializeFamilyParents is the oracle IDs of every registered
// specialize card, sorted.
func SpecializeFamilyParents() []string {
	ids := game.SpecializeParents()
	sort.Strings(ids)
	return ids
}
