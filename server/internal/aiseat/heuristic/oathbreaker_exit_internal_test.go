package heuristic

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSignatureBeforeOathbreakerExit pins Config.SignatureBeforeOathbreakerExit
// (#8690, oathbreaker_guard.go), the shape of seed 85631 round 7: Rowan
// Kenrith on 2 loyalty, his −2 the decision, and Lightning Bolt (his
// signature spell) castable from the command zone. The −2 sends Rowan to the
// command zone (CR 704.5i, rule 906.10) and locks the Bolt (rule 906.11),
// so the Bolt is cast first. It is left alone with the switch off, for a
// minus that leaves loyalty, for a Bolt below the bar, inside a turn plan,
// and while another Oathbreaker of the Bolt's colour stays.
func TestSignatureBeforeOathbreakerExit(t *testing.T) {
	me, opp := uuid.MustParse("00000000-0000-0000-0000-000000000000"), uuid.MustParse("00000000-0000-0000-0000-000000000001")
	rowanID, boltID, bearID := "10000000-0000-0000-0000-000000000021", "10000000-0000-0000-0000-000000000020", "10000000-0000-0000-0000-000000000001"
	willID := "10000000-0000-0000-0000-000000000022"
	walker := func(id, name, colour string, loyalty int) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, Owner: me.String(), Controller: me.String(),
			TypeLine: "Legendary Planeswalker — Rowan", Colors: []string{colour}, KnownByYou: true, IsCommander: true,
			Counters: map[string]int{"loyalty": loyalty}}
	}
	bolt := protocol.CardView{InstanceID: boltID, Name: "Lightning Bolt", Owner: me.String(), Controller: me.String(),
		TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}, KnownByYou: true, IsCommander: true, IsSignatureSpell: true,
		TargetMode: "any", Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}}
	bear := protocol.CardView{InstanceID: bearID, Name: "Bear", Owner: opp.String(), Controller: opp.String(),
		TypeLine: "Creature — Bear", Power: 2, Toughness: 2, KnownByYou: true}
	seat := func(id uuid.UUID, i int) protocol.PlayerView {
		return protocol.PlayerView{ID: id.String(), Seat: i, Life: 20, MaxHandSize: 7,
			Library: protocol.ZoneView{Kind: "library", Count: 40}, Hand: protocol.ZoneView{Kind: "hand"},
			Graveyard: protocol.ZoneView{Kind: "graveyard"}, Command: protocol.ZoneView{Kind: "command"}}
	}
	params, _ := json.Marshal(map[string]any{"instance_id": boltID, "from_zone": "command",
		"targets": []map[string]string{{"kind": "card", "id": bearID}}})
	cast := legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast, Label: "Cast Lightning Bolt from the command zone targeting Bear",
		Source: uuid.MustParse(boltID), Params: params}
	minus := legal.Move{Type: legal.TypeActivateAbility, Player: me, Kind: legal.KindActivate, Label: "Rowan Kenrith: −2",
		Source: uuid.MustParse(rowanID), Cost: &legal.MoveCost{Loyalty: -2}}
	pass := legal.Move{Type: legal.TypePassPriority, Player: me, Kind: legal.KindPass, Label: "Pass priority"}

	type window struct {
		cfg      func(*Config)
		loyalty  int
		boltVal  float64
		plan     []aiseat.PlanMember
		partner  string // the colour of a second Oathbreaker on the battlefield
		wantBolt bool
	}
	run := func(w window) aiseat.Decision {
		cfg := DefaultConfig()
		if w.cfg != nil {
			w.cfg(&cfg)
		}
		p := &Policy{cfg: cfg}
		mine := seat(me, 0)
		mine.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{bolt}}
		cards := []protocol.CardView{walker(rowanID, "Rowan Kenrith", "R", w.loyalty), bear}
		if w.partner != "" {
			cards = append(cards, walker(willID, "Will Kenrith", w.partner, 5))
		}
		view := protocol.GameView{ID: uuid.Nil.String(), State: "active",
			Seats:       []protocol.PlayerView{mine, seat(opp, 1)},
			Battlefield: protocol.ZoneView{Kind: "battlefield", Count: len(cards), Cards: cards},
			Stack:       protocol.ZoneView{Kind: "stack"}, Exile: protocol.ZoneView{Kind: "exile"},
			Turn: protocol.TurnView{Seq: 27, Number: 7, ActiveSeat: 0, PriorityHolder: 0, Step: "precombat_main"}}
		in := aiseat.Input{View: view, Seat: me, Moves: []legal.Move{pass, cast, minus}}
		st := p.newState(in)
		st.generalVals = []float64{0, w.boltVal, 4.58}
		d, _ := p.signatureBeforeExit(st, in.Moves, aiseat.Decision{Index: 2, Reason: "activate"}, w.plan)
		return d
	}
	bar := DefaultConfig().PassThreshold
	cases := map[string]window{
		"the −2 takes Rowan to 0":         {loyalty: 2, boltVal: 7.2, wantBolt: true},
		"the −2 takes Rowan below 0":      {loyalty: 1, boltVal: 7.2, wantBolt: true},
		"a blue partner stays":            {loyalty: 2, boltVal: 7.2, partner: "U", wantBolt: true},
		"switch off":                      {cfg: func(c *Config) { c.SignatureBeforeOathbreakerExit = false }, loyalty: 2, boltVal: 7.2},
		"Rowan keeps a counter":           {loyalty: 3, boltVal: 7.2},
		"the Bolt is below the bar":       {loyalty: 2, boltVal: bar},
		"a turn plan":                     {loyalty: 2, boltVal: 7.2, plan: []aiseat.PlanMember{{Index: 2}, {Index: 1}}},
		"a red partner keeps it castable": {loyalty: 2, boltVal: 7.2, partner: "R"},
	}
	for name, w := range cases {
		d := run(w)
		if got := d.Index == 1; got != w.wantBolt {
			t.Errorf("%s: decided %d (%s), want the Bolt first: %v", name, d.Index, d.Reason, w.wantBolt)
		}
		if w.wantBolt && !strings.Contains(d.Reason, "before its Oathbreaker leaves") {
			t.Errorf("%s: reason %q", name, d.Reason)
		}
	}
}
