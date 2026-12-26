package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSignatureSpellIsAHoldCard is #8522's second half
// (signatureHoldCast): an Oathbreaker's instant signature spell in the
// command zone is a sure hold card for holdup.go, as an instant in hand
// would be, at half its price now. With Config.SignatureSpellWaits off,
// or for a spell that is no signature spell, it is none.
func TestSignatureSpellIsAHoldCard(t *testing.T) {
	me, opp := uuid.MustParse("00000000-0000-0000-0000-000000000000"), uuid.MustParse("00000000-0000-0000-0000-000000000001")
	boltID, bearID := "10000000-0000-0000-0000-000000000020", "10000000-0000-0000-0000-000000000001"
	bolt := protocol.CardView{InstanceID: boltID, Name: "Lightning Bolt", Owner: me.String(), Controller: me.String(),
		TypeLine: "Instant", ManaCost: "{R}", KnownByYou: true, IsCommander: true, IsSignatureSpell: true,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}, Answers: &[]string{"remove"}}}
	bear := protocol.CardView{InstanceID: bearID, Name: "Bear", Owner: opp.String(), Controller: opp.String(),
		TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, KnownByYou: true}
	mountain := protocol.CardView{InstanceID: "10000000-0000-0000-0000-000000000100", Name: "Mountain", Owner: me.String(), Controller: me.String(),
		TypeLine: "Basic Land — Mountain", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, Produced: "{R}"}}}
	seat := func(id uuid.UUID, i int) protocol.PlayerView {
		return protocol.PlayerView{ID: id.String(), Seat: i, Life: 20, MaxHandSize: 7,
			Library: protocol.ZoneView{Kind: "library", Count: 40}, Hand: protocol.ZoneView{Kind: "hand"},
			Graveyard: protocol.ZoneView{Kind: "graveyard"}, Command: protocol.ZoneView{Kind: "command"}}
	}
	view := func(sig bool) protocol.GameView {
		b := bolt
		b.IsSignatureSpell = sig
		mine := seat(me, 0)
		mine.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{b}}
		return protocol.GameView{ID: uuid.Nil.String(), State: "active",
			Seats:       []protocol.PlayerView{mine, seat(opp, 1)},
			Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 2, Cards: []protocol.CardView{bear, mountain}},
			Stack:       protocol.ZoneView{Kind: "stack"},
			Exile:       protocol.ZoneView{Kind: "exile"},
			Turn:        protocol.TurnView{Seq: 5, Number: 5, ActiveSeat: 0, PriorityHolder: 0, Step: "precombat_main"}}
	}
	params, _ := json.Marshal(map[string]any{"instance_id": boltID, "from_zone": "command",
		"targets": []map[string]string{{"kind": "card", "id": bearID}}})
	cast := legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast, Label: "Cast Lightning Bolt",
		Source: uuid.MustParse(boltID), Params: params}

	holds := func(cfg Config, sig bool) []holdCard {
		p := &Policy{cfg: cfg}
		in := aiseat.Input{View: view(sig), Seat: me, Moves: []legal.Move{cast}}
		st := p.newState(in)
		vals := []float64{p.cfg.PassThreshold + 1}
		st.generalVals = vals
		return p.holdCards(st, in.Moves, vals)
	}
	on := DefaultConfig()
	got := holds(on, true)
	if len(got) != 1 || got[0].card.InstanceID != boltID || got[0].kind != holdSure || got[0].chance != 1 {
		t.Fatalf("hold cards %+v, want the signature spell as one sure hold", got)
	}
	if want := holdRemovalShare * (on.PassThreshold + 1); got[0].value != want {
		t.Errorf("hold value %.2f, want %.2f (half its price now)", got[0].value, want)
	}
	off := on
	off.SignatureSpellWaits = false
	if got := holds(off, true); len(got) != 0 {
		t.Errorf("switch off: hold cards %+v, want none", got)
	}
	if got := holds(on, false); len(got) != 0 {
		t.Errorf("a Bolt in the command zone that is no signature spell: hold cards %+v, want none", got)
	}
}
