package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_cast_pump_internal_test.go — Config.AttackReadsCastPumps
// (#10067): an attack prices a blocker that pumps itself on its
// controller's instant as pumped once, times its trigger doublers.

// magecraftRow is a magecraft self pump as the catalog declares it.
func magecraftRow(pow, tough int) protocol.AbilityRowView {
	return protocol.AbilityRowView{Kind: "triggered", Label: "gets +1/+1 until end of turn",
		Purpose: &protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery",
			Pump: &protocol.PumpView{Power: pow, Toughness: tough}}}
}

// castPumpBoard is game 3193006's round-5 board, cut to the exchange:
// the bot's commander Grumgully, the Generous 3/3 at "them", whose
// Veyran, Voice of Duality 2/2 stands untapped beside an untapped Island,
// with hand cards in hand. veyran edits Veyran before the board is built.
func castPumpBoard(hand int, islandTapped bool, veyran func(*protocol.CardView)) (*state, *SeatEval, *protocol.CardView, []*protocol.CardView) {
	view := &protocol.GameView{}
	view.Seats = []protocol.PlayerView{{ID: "me"}, {ID: "them"}}
	v := protocol.CardView{InstanceID: "veyran", Name: "Veyran, Voice of Duality", Controller: "them", Owner: "them",
		TypeLine: "Legendary Creature — Efreet Wizard", Colors: []string{"U", "R"}, Power: 2, Toughness: 2,
		IsCommander: true, Purpose: &protocol.PurposeView{InstantSorceryExtraTriggers: 1},
		AbilityRows: []protocol.AbilityRowView{magecraftRow(1, 1)}}
	if veyran != nil {
		veyran(&v)
	}
	view.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "grumgully", Name: "Grumgully, the Generous", Controller: "me", Owner: "me",
			TypeLine: "Legendary Creature — Goblin Shaman", Colors: []string{"R", "G"}, Power: 3, Toughness: 3, IsCommander: true},
		v,
		{InstanceID: "island", Name: "Island", Controller: "them", Owner: "them", TypeLine: "Basic Land — Island",
			Tapped: islandTapped, ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}},
	}
	def, me := &SeatEval{ID: "them", Life: 30, Hand: hand}, &SeatEval{ID: "me", Life: 30}
	st := &state{me: "me", myTurn: true, step: "declare_attackers", view: view, w: DefaultWeights(),
		opps: []*SeatEval{def}, evals: map[string]*SeatEval{"them": def, "me": me}, myEval: me, bf: map[string]*protocol.CardView{}}
	bf := view.Battlefield.Cards
	for i := range bf {
		st.bf[bf[i].InstanceID] = &bf[i]
	}
	return st, def, &bf[0], []*protocol.CardView{&bf[1]}
}

func castPumpPrices(st *state, def *SeatEval, atk *protocol.CardView, defenders []*protocol.CardView) (on, off float64, onWhy, offWhy string) {
	cfg := DefaultConfig()
	cfg.AttackReadsCastPumps = true
	on, onWhy = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	cfg.AttackReadsCastPumps = false
	off, offWhy = NewWithConfig(cfg).attackValueOf(st, atk, def, defenders, 0, 0)
	return on, off, onWhy, offWhy
}

// Grumgully into Veyran is free while Veyran reads as a 2/2; with an
// instant and mana open, magecraft twice makes Veyran a 4/4 that kills
// the commander and lives.
func TestAttackReadsVeyransMagecraftPump(t *testing.T) {
	st, def, atk, defenders := castPumpBoard(6, false, nil)
	on, off, onWhy, offWhy := castPumpPrices(st, def, atk, defenders)
	if offWhy != "blockers can't profit" {
		t.Fatalf("switch off: %q (%.2f), want Veyran read at its printed 2/2", offWhy, off)
	}
	if !(on < off) || onWhy != "blocked at a loss" {
		t.Errorf("switch on: %q %.2f against %.2f off; want the pumped block priced at a loss", onWhy, on, off)
	}
	if on >= 0 {
		t.Errorf("switch on: Grumgully's attack at %.2f; want it below nothing, as it dies for nothing", on)
	}
}

// castPumped counts each firing: Veyran's own doubler fires the row
// twice, prowess is read as a cast pump, and an undeclared row is not.
func TestCastPumpedCountsDoublersAndProwess(t *testing.T) {
	for _, c := range []struct {
		name         string
		edit         func(*protocol.CardView)
		power, tough int
	}{
		{"Veyran, doubled", nil, 4, 4},
		{"no doubler", func(v *protocol.CardView) { v.Purpose = nil }, 3, 3},
		{"prowess beside it", func(v *protocol.CardView) { v.Abilities = []string{"prowess"} }, 6, 6},
		{"a +2/+2 Lumimancer row, no doubler", func(v *protocol.CardView) {
			v.Purpose, v.AbilityRows = nil, []protocol.AbilityRowView{magecraftRow(2, 2)}
		}, 4, 4},
		{"a creature-cast row", func(v *protocol.CardView) {
			v.AbilityRows[0].Purpose.CastSpells = "creature"
		}, 2, 2},
		{"an undeclared row", func(v *protocol.CardView) { v.AbilityRows[0].Purpose = nil }, 2, 2},
		{"unimplemented", func(v *protocol.CardView) { v.Unimplemented = true }, 2, 2},
	} {
		st, def, _, defenders := castPumpBoard(6, false, c.edit)
		cfg := DefaultConfig()
		cfg.AttackReadsCastPumps = true
		got := NewWithConfig(cfg).castPumped(st, defenders[0], def)
		if got.Power != c.power || got.Toughness != c.tough {
			t.Errorf("%s: %d/%d, want %d/%d", c.name, got.Power, got.Toughness, c.power, c.tough)
		}
	}
}

// Without a card in hand or mana open the pump can't come, and the
// attack is priced as before.
func TestAttackCastPumpNeedsACardAndMana(t *testing.T) {
	for _, c := range []struct {
		name         string
		hand         int
		islandTapped bool
	}{
		{"empty hand", 0, false},
		{"no mana open", 6, true},
	} {
		st, def, atk, defenders := castPumpBoard(c.hand, c.islandTapped, nil)
		on, off, onWhy, _ := castPumpPrices(st, def, atk, defenders)
		if on != off {
			t.Errorf("%s: %.2f on (%q), %.2f off; want no pump read", c.name, on, onWhy, off)
		}
	}
}
