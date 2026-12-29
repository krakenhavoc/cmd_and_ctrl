package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_defender_grant_internal_test.go — Config.AttackReadsDefenderGrants
// (#10066): an attack reads the protection a defender's untapped Mother
// of Runes can give its blocker after blocks.

// motherGrant is Mother of Runes' activation as the wire carries it to
// an opponent: a tap, a target among targets, protection until end of
// turn.
func motherGrant(targets ...string) protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{
		Label:   "{T}: Target creature you control gains protection from the color of your choice until end of turn.",
		TapCost: true, TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Cards: targets, Min: 1, Max: 1},
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
			UntilEndOfTurn: targetBenefit, Pump: &protocol.PumpView{Keywords: []string{"protection"}},
		}}},
	}
}

// grantBoard is game 3192008's round-8 board, cut to the exchange: the
// bot's Hornet Queen 2/2 (flying, deathtouch, green) at "them", whose
// Aurelia, the Law Above 5/5 flier would trade with it, beside a Mother
// of Runes. mother edits Mother before the board is built.
func grantBoard(atkColors []string, mother func(*protocol.CardView)) (*state, *SeatEval, *protocol.CardView, []*protocol.CardView) {
	view := &protocol.GameView{}
	view.Seats = []protocol.PlayerView{{ID: "me"}, {ID: "them"}}
	mom := protocol.CardView{InstanceID: "mother", Name: "Mother of Runes", Controller: "them", Owner: "them",
		TypeLine: "Creature — Human Cleric", Colors: []string{"W"}, Power: 2, Toughness: 2,
		ActivatedAbilities: []protocol.ActivatedAbilityView{motherGrant("mother", "aurelia")}}
	if mother != nil {
		mother(&mom)
	}
	view.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "queen", Name: "Hornet Queen", Controller: "me", Owner: "me", TypeLine: "Creature — Insect",
			Colors: atkColors, Power: 2, Toughness: 2, Abilities: []string{"flying", "deathtouch"}},
		{InstanceID: "aurelia", Name: "Aurelia, the Law Above", Controller: "them", Owner: "them",
			TypeLine: "Legendary Creature — Angel", Colors: []string{"R", "W"}, Power: 5, Toughness: 5,
			Abilities: []string{"flying", "vigilance", "haste"}, IsCommander: true},
		mom,
	}
	def, me := &SeatEval{ID: "them", Life: 37, Hand: 3}, &SeatEval{ID: "me", Life: 20}
	st := &state{me: "me", myTurn: true, step: "declare_attackers", view: view, w: DefaultWeights(),
		opps: []*SeatEval{def}, evals: map[string]*SeatEval{"them": def, "me": me}, myEval: me, bf: map[string]*protocol.CardView{}}
	bf := view.Battlefield.Cards
	for i := range bf {
		st.bf[bf[i].InstanceID] = &bf[i]
	}
	// Mother can't block a flier: Aurelia is the only blocker.
	return st, def, &bf[0], []*protocol.CardView{&bf[1], &bf[2]}
}

func grantPrices(st *state, def *SeatEval, atk *protocol.CardView, defenders []*protocol.CardView) (on, off float64, onWhy, offWhy string) {
	cfg := DefaultConfig()
	cfg.AttackReadsDefenderGrants = true
	on, onWhy = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	cfg.AttackReadsDefenderGrants = false
	off, offWhy = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	return on, off, onWhy, offWhy
}

// Hornet Queen into Aurelia is a trade the defender won't take, until
// Mother of Runes can give Aurelia protection from green: then Aurelia
// blocks and kills the Queen for nothing.
func TestAttackReadsTheDefendersMotherOfRunes(t *testing.T) {
	st, def, atk, defenders := grantBoard([]string{"G"}, nil)
	on, off, onWhy, offWhy := grantPrices(st, def, atk, defenders)
	if offWhy != "blockers can't profit" {
		t.Fatalf("switch off: %q (%.2f), want the trade read as no profit to the defender", offWhy, off)
	}
	if !(on < off) || onWhy != "blocked at a loss" {
		t.Errorf("switch on: %q %.2f against %.2f off; want the protected block priced at a loss", onWhy, on, off)
	}
	if on >= 0 {
		t.Errorf("switch on: the Queen's attack at %.2f; want it below nothing, as it dies for no gain", on)
	}
}

// The grant is read only where the defender can use it and it saves the
// blocker.
func TestAttackDefenderGrantNeedsAUsableGrant(t *testing.T) {
	for _, c := range []struct {
		name   string
		colors []string
		mother func(*protocol.CardView)
	}{
		{"Mother tapped", []string{"G"}, func(m *protocol.CardView) { m.Tapped = true }},
		{"Mother summoning sick", []string{"G"}, func(m *protocol.CardView) { m.SummoningSick = true }},
		{"Aurelia not a legal target", []string{"G"}, func(m *protocol.CardView) {
			m.ActivatedAbilities = []protocol.ActivatedAbilityView{motherGrant("mother")}
		}},
		{"a colourless attacker", nil, nil},
		{"Mother's grant costs mana they don't have", []string{"G"}, func(m *protocol.CardView) {
			m.ActivatedAbilities[0].ManaCost = "{W}"
		}},
	} {
		st, def, atk, defenders := grantBoard(c.colors, c.mother)
		on, off, onWhy, _ := grantPrices(st, def, atk, defenders)
		if on != off {
			t.Errorf("%s: %.2f on (%q), %.2f off; want no grant read", c.name, on, onWhy, off)
		}
	}
}
