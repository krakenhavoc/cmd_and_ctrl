package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// granted_mana_test.go is #9899's Config.SacrificeReadsGrantedMana
// (granted_mana.go).

// ringGrant is Ring of Unity's granted "{T}: Add {C}{C}." row.
func ringGrant(ring string) protocol.ManaAbilityView {
	return protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}", GrantedBy: &protocol.GrantedByView{ID: ring, Name: "Ring of Unity"}}
}

// ringSignet is a Signet of seat 0's under Ring of Unity: its own filter
// row and the Ring's grant.
func ringSignet(id, ring string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Arcane Signet", TypeLine: "Artifact", ManaCost: "{2}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, ManaCost: "{1}", Produced: "{U}{G}"}, ringGrant(ring)}}
}

// ringDispute is seed 2930701, turn 11, seat 1: Deadly Dispute may
// sacrifice Ring of Unity or one of two Signets that carry its grant.
func ringDispute(t *testing.T) aiseat.Input {
	t.Helper()
	ring := protocol.CardView{InstanceID: cardID(1), Name: "Ring of Unity", TypeLine: "Artifact", ManaCost: "{7}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{ringGrant(cardID(1))}}
	dispute := spell(cardID(20), 0, "Deadly Dispute", "{1}{B}")
	dispute.TypeLine = "Instant"
	dispute.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 1}
	bf := append(manaLands(4, 0, 100), ring, ringSignet(cardID(2), cardID(1)), ringSignet(cardID(3), cardID(1)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(dispute)), newSeat(1, withHandCount(4))},
		withBattlefield(bf...), withTurn(11, 0, "precombat_main"))
	cast := func(label, sac string) legal.Move {
		return legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: label, Source: uuid.MustParse(cardID(20)),
			Params: mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "sacrifice_ids": []string{sac}})}
	}
	return input(0, v, passMove(0), cast("Cast Deadly Dispute sacrificing Ring of Unity", cardID(1)), cast("Cast Deadly Dispute sacrificing Arcane Signet", cardID(2)))
}

func grantedManaPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SacrificeReadsGrantedMana = on
	return heuristic.NewWithConfig(c)
}

// Losing the Ring costs its own {C}{C} and each Signet's granted {C}{C}
// past its own mana; losing a Signet costs that Signet's. With the switch
// the Signet goes; without it the two tied.
func TestSacrificingAManaGrantorCostsTheGrants(t *testing.T) {
	in := ringDispute(t)
	const ring, signet = 1, 2
	if r, s := valueOfMove(t, grantedManaPolicy(false), in, ring), valueOfMove(t, grantedManaPolicy(false), in, signet); r < s {
		t.Fatalf("switch off: the Ring's sacrifice %.2f, the Signet's %.2f; want no lower for the Ring (the bug)", r, s)
	}
	r, s := valueOfMove(t, grantedManaPolicy(true), in, ring), valueOfMove(t, grantedManaPolicy(true), in, signet)
	if r >= s-0.5 {
		t.Errorf("the Ring's sacrifice %.2f, the Signet's %.2f: want the Ring's lower by its grants", r, s)
	}
	if got := chose(t, in, decide(t, grantedManaPolicy(true), in)); got == "Cast Deadly Dispute sacrificing Ring of Unity" {
		t.Errorf("chose %q, want the Signet or a pass", got)
	}
}

// With no permanent carrying its grant, the Ring is priced as before.
func TestALoneManaGrantorCostsItsOwnMana(t *testing.T) {
	in := ringDispute(t)
	var bf []protocol.CardView
	for _, c := range in.View.Battlefield.Cards {
		if c.Name != "Arcane Signet" {
			bf = append(bf, c)
		}
	}
	in.View.Battlefield.Cards = bf
	if on, off := valueOfMove(t, grantedManaPolicy(true), in, 1), valueOfMove(t, grantedManaPolicy(false), in, 1); on != off {
		t.Errorf("a lone Ring's sacrifice %.2f with the switch, %.2f without: want the same", on, off)
	}
}

func TestSacrificeReadsGrantedManaIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().SacrificeReadsGrantedMana || !heuristic.DefaultConfig().SacrificeReadsGrantedMana {
		t.Error("SacrificeReadsGrantedMana: want on in DefaultConfig and off in BaselineConfig")
	}
}
