package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8385: Sanctum Seeker's drain for each attacking Vampire and Deeproot
// Waters' token for each Merfolk spell are priced by the tribe.

func seekerRow() *protocol.PurposeView {
	return &protocol.PurposeView{Fires: "creature_attacks", FiresSubtype: "Vampire", LoseLifeEachOpponent: 1, LifeGain: 1}
}

// seekerInput is championInput with the Champion of Dusk in hand turned
// into Sanctum Seeker carrying its declared row.
func seekerInput(t *testing.T, keep int) aiseat.Input {
	t.Helper()
	in := championInput(t, keep)
	me := in.Seat.String()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != me {
			continue
		}
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; c.Name == "Champion of Dusk" {
				c.Name = "Sanctum Seeker"
				c.TypeLine = "Creature — Vampire Knight"
				c.Purpose = nil
				c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: seekerRow()}}
			}
		}
	}
	return in
}

func seekerYield(t *testing.T, cfg Config, keep int) float64 {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(seekerInput(t, keep))
	for _, c := range st.mine {
		if c.Name == "Sanctum Seeker" {
			return p.engineYieldValue(st, c)
		}
	}
	t.Fatal("no Sanctum Seeker in hand")
	return 0
}

func TestSanctumSeekerIsPricedByTheVampires(t *testing.T) {
	alone := seekerYield(t, DefaultConfig(), 0)
	three := seekerYield(t, DefaultConfig(), 3)
	if alone <= 0 || three < 3.5*alone || three > 4.5*alone {
		t.Errorf("yield %.2f alone, %.2f beside three Vampires: want about four times as much beside them (the Seeker counts itself)", alone, three)
	}
	off := DefaultConfig()
	off.PriceSubtypeTriggers = false
	if v := seekerYield(t, off, 3); v != 0 {
		t.Errorf("switch off: the Seeker's row yields %.2f, want 0 as before it was declared", v)
	}
	if !DefaultConfig().PriceSubtypeTriggers || BaselineConfig().PriceSubtypeTriggers {
		t.Error("want PriceSubtypeTriggers on in DefaultConfig, off in BaselineConfig")
	}
}

// Each attacking Vampire drains the defender for 1, life loss that no
// damage amplifier touches; another creature drains nothing.
func TestSanctumSeekerDrainsInTheSwing(t *testing.T) {
	seeker := protocol.CardView{InstanceID: "s", Name: "Sanctum Seeker", Controller: "me", TypeLine: "Creature — Vampire Knight", Power: 3, Toughness: 4, Colors: []string{"B"},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: seekerRow()}}}
	vamp := &protocol.CardView{InstanceID: "v", Controller: "me", TypeLine: "Creature — Vampire", Power: 2, Toughness: 2}
	gob := &protocol.CardView{InstanceID: "g", Controller: "me", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1}
	torbran := protocol.CardView{InstanceID: "t", Controller: "me", TypeLine: "Creature", Colors: []string{"B"},
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "B"}}}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{seeker, *vamp, *gob, torbran}}}
	st := &state{me: "me", myTurn: true, attackPings: true, damageAmps: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{}, stack: map[string]*protocol.CardView{}}
	if got := attackPings(st, []*protocol.CardView{&v.Battlefield.Cards[0], vamp, gob}, nil); got != 2 {
		t.Errorf("the Seeker, a Vampire and a Goblin attack: %d, want 2 (one per Vampire, unamplified)", got)
	}
	if got := attackPings(st, []*protocol.CardView{gob}, nil); got != 0 {
		t.Errorf("a Goblin alone: %d, want 0", got)
	}
}

// With the Waters out a Merfolk spell is worth the token and a Goblin is
// not; switched off the Waters reads as undeclared.
func TestDeeprootWatersPaysOnMerfolkSpells(t *testing.T) {
	waters := protocol.CardView{InstanceID: "w", Name: "Deeproot Waters", Controller: "me", Owner: "me", TypeLine: "Enchantment",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "you_cast", FiresSubtype: "Merfolk",
			Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "hexproof"}}}}
	merfolk := &protocol.CardView{InstanceID: "m", Name: "Merrow Reejerey", TypeLine: "Creature — Merfolk Soldier", ManaCost: "{2}{U}", Power: 2, Toughness: 2}
	gob := &protocol.CardView{InstanceID: "g", Name: "Goblin Guide", TypeLine: "Creature — Goblin Scout", ManaCost: "{R}", Power: 2, Toughness: 2}
	view := func(cfg Config) *state {
		in := aiseat.Input{Seat: uuid.MustParse("11111111-1111-1111-1111-111111111111"), View: protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{waters}}}}
		in.View.Battlefield.Cards[0].Controller = in.Seat.String()
		p := NewWithConfig(cfg)
		return p.newState(in)
	}
	cfg := DefaultConfig()
	st := view(cfg)
	if v := st.castPayoffs(cfg, merfolk); v <= 0 {
		t.Errorf("a Merfolk spell with the Waters out is worth %.2f, want the token", v)
	}
	if v := st.castPayoffs(cfg, gob); v != 0 {
		t.Errorf("a Goblin spell is worth %.2f off the Waters, want 0", v)
	}
	row := castEngineRowValue{kind: "", sub: "Merfolk", once: 1}
	if !row.matches(merfolk) || row.matches(gob) {
		t.Error("the plan's engine row should match the Merfolk and not the Goblin")
	}
	off := DefaultConfig()
	off.PriceSubtypeTriggers = false
	sto := view(off)
	if v := sto.castPayoffs(off, merfolk); v != 0 {
		t.Errorf("switch off: a Merfolk spell is worth %.2f off the Waters, want 0 as before it was declared", v)
	}
}
