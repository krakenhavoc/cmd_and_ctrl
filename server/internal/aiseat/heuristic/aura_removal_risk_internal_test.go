package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// aura_removal_risk_internal_test.go — Config.AuraRemovalRisk (#9626): a
// buff Aura cast on the bot's own creature into an opponent's open
// removal.

// auraBoard is the bot's main phase: its Courser, an opponent with hand
// cards and a Plains (tapped or not), and the opponent's graveyard.
func auraBoard(hand int, tapped bool, grave ...protocol.CardView) *state {
	st, _, _, _ := trickBoard(hand, trickLand("Plains", "{W}", tapped), "")
	st.step, st.sorcerySpeed = "main1", true
	st.view.Seats[1].Graveyard.Cards = grave
	return st
}

func buffAura(opts ...func(*protocol.CardView)) *protocol.CardView {
	c := &protocol.CardView{InstanceID: "aura", Name: "Ethereal Armor", Owner: "me", Controller: "me",
		TypeLine: "Enchantment — Aura", ManaCost: "{W}", Purpose: &protocol.PurposeView{Aura: auraBenefit}}
	for _, o := range opts {
		o(c)
	}
	return c
}

// swordsToPlowshares is an instant exile in seat them's graveyard.
func swordsToPlowshares(id string) protocol.CardView {
	answers := []string{"remove"}
	return protocol.CardView{InstanceID: id, Name: "Swords to Plowshares", Owner: "them", TypeLine: "Instant", ManaCost: "{W}",
		Purpose: &protocol.PurposeView{Answers: &answers, RemovesByExile: true}}
}

func auraCharge(st *state, aura *protocol.CardView) float64 {
	cfg := DefaultConfig()
	cfg.AuraRemovalRisk = true
	p := NewWithConfig(cfg)
	p.noteRemovals(st)
	return p.auraRemovalCharge(st, aura, castParams{FromZone: "hand"}, []targetRef{{Kind: "card", ID: "courser"}}, 4)
}

func TestAuraRemovalRiskCharges(t *testing.T) {
	miss := 1 - auraRemovalCardShare
	want := 4 * (1 - miss*miss)
	if got := auraCharge(auraBoard(2, false), buffAura()); math.Abs(got-want) > 1e-9 {
		t.Errorf("two cards, white open: charge %.4f, want %.4f", got, want)
	}
	seen := auraCharge(auraBoard(2, false, swordsToPlowshares("stp1"), swordsToPlowshares("stp2")), buffAura())
	missSeen := 1 - auraRemovalCardShare - 2*auraRemovalSeenShare
	if wantSeen := 4 * (1 - missSeen*missSeen); math.Abs(seen-wantSeen) > 1e-9 {
		t.Errorf("two removal spells shown: charge %.4f, want %.4f", seen, wantSeen)
	}
	if got := auraCharge(auraBoard(2, true), buffAura()); got != 0 {
		t.Errorf("tapped out: charge %.4f, want 0", got)
	}
	if got := auraCharge(auraBoard(0, false), buffAura()); got != 0 {
		t.Errorf("no cards in hand: charge %.4f, want 0", got)
	}
	st := auraBoard(2, false)
	st.bf["courser"].Abilities = []string{"Hexproof"}
	if got := auraCharge(st, buffAura()); got != 0 {
		t.Errorf("hexproof host: charge %.4f, want 0", got)
	}
	rancor := buffAura(func(c *protocol.CardView) {
		c.Name = "Rancor"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When Rancor is put into a graveyard from the battlefield, return Rancor to its owner's hand."}}
	})
	if got := auraCharge(auraBoard(2, false), rancor); got != 0 {
		t.Errorf("Rancor: charge %.4f, want 0", got)
	}
	umbra := buffAura(func(c *protocol.CardView) { c.Name, c.Abilities = "Snake Umbra", []string{"Umbra armor"} })
	if got := auraCharge(auraBoard(2, false), umbra); got != 0 {
		t.Errorf("umbra armor: charge %.4f, want 0", got)
	}
	st = auraBoard(2, false)
	st.myTurn = false
	if got := auraCharge(st, buffAura()); got != 0 {
		t.Errorf("another seat's turn: charge %.4f, want 0", got)
	}
	cfg := DefaultConfig()
	if got := NewWithConfig(cfg).auraRemovalCharge(auraBoard(2, false), buffAura(), castParams{FromZone: "hand"}, []targetRef{{Kind: "card", ID: "courser"}}, 4); got != 0 {
		t.Errorf("switch off: charge %.4f, want 0", got)
	}
}
