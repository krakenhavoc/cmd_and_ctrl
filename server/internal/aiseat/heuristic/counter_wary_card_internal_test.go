package heuristic

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBaitHoldsTheWholeModalCard is #8720 (counter_wary_card.go), after
// bot222's seed 222214, turn 6: the bot holds a seven-mana key spell into
// a blue seat's open Islands, and a four-mana modal spell offers three
// casts. Its two best are key spells the wait test holds; its weakest is
// priced under counterKeyValue. Before, that weakest cast was the bait.
func TestBaitHoldsTheWholeModalCard(t *testing.T) {
	me, opp := uuid.MustParse("00000000-0000-0000-0000-000000000000"), uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id := func(n int) string { return fmt.Sprintf("10000000-0000-0000-0000-%012d", n) }
	wurm := protocol.CardView{InstanceID: id(1), Name: "Ancient Greenwarden", Owner: me.String(), Controller: me.String(),
		TypeLine: "Creature — Elemental", ManaCost: "{4}{G}{G}{G}", Power: 5, Toughness: 7, KnownByYou: true}
	command := protocol.CardView{InstanceID: id(2), Name: "Titania's Command", Owner: me.String(), Controller: me.String(),
		TypeLine: "Sorcery", ManaCost: "{2}{G}{G}", KnownByYou: true}
	bear := protocol.CardView{InstanceID: id(3), Name: "Grizzly Bears", Owner: me.String(), Controller: me.String(),
		TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, KnownByYou: true}
	oppCmdr := protocol.CardView{InstanceID: id(4), Name: "Opposing Commander", Owner: opp.String(), Controller: opp.String(),
		TypeLine: "Legendary Creature — Human", ManaCost: "{W}{U}", Colors: []string{"W", "U"}, IsCommander: true, KnownByYou: true}
	var bf []protocol.CardView
	for i := range 8 {
		bf = append(bf, protocol.CardView{InstanceID: id(100 + i), Name: "Forest", Owner: me.String(), Controller: me.String(),
			TypeLine: "Basic Land — Forest", KnownByYou: true, ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}})
	}
	for i := range 3 {
		bf = append(bf, protocol.CardView{InstanceID: id(200 + i), Name: "Island", Owner: opp.String(), Controller: opp.String(),
			TypeLine: "Basic Land — Island", KnownByYou: true, ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}})
	}
	seat := func(id uuid.UUID, i int) protocol.PlayerView {
		return protocol.PlayerView{ID: id.String(), Seat: i, Life: 30, MaxHandSize: 7,
			Library: protocol.ZoneView{Kind: "library", Count: 40}, Hand: protocol.ZoneView{Kind: "hand"},
			Graveyard: protocol.ZoneView{Kind: "graveyard"}, Command: protocol.ZoneView{Kind: "command"}}
	}
	mine := seat(me, 0)
	mine.Hand = protocol.ZoneView{Kind: "hand", Count: 3, Cards: []protocol.CardView{wurm, command, bear}}
	theirs := seat(opp, 1)
	theirs.Hand = protocol.ZoneView{Kind: "hand", Count: 6}
	theirs.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	view := protocol.GameView{ID: uuid.Nil.String(), State: "active",
		Seats:       []protocol.PlayerView{mine, theirs},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: len(bf), Cards: bf},
		Stack:       protocol.ZoneView{Kind: "stack"},
		Exile:       protocol.ZoneView{Kind: "exile"},
		Log:         []protocol.LogEvent{{Seq: 10, Kind: protocol.LogCounter, Seat: 1}},
		Turn:        protocol.TurnView{Seq: 6, Number: 6, ActiveSeat: 0, PriorityHolder: 0, Step: "precombat_main"}}
	cast := func(c protocol.CardView, label string, target string) legal.Move {
		params := map[string]any{"instance_id": c.InstanceID, "from_zone": "hand"}
		if target != "" {
			params["targets"] = []map[string]string{{"kind": "player", "id": target}}
		}
		raw, _ := json.Marshal(params)
		return legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast, Label: label,
			Source: uuid.MustParse(c.InstanceID), Params: raw}
	}
	moves := []legal.Move{
		{Type: legal.TypePassPriority, Player: me, Kind: legal.KindPass, Label: "Pass priority"},
		cast(wurm, "Cast Ancient Greenwarden", ""),
		cast(command, "Cast Titania's Command (best)", opp.String()),
		cast(command, "Cast Titania's Command (middle)", opp.String()),
		cast(command, "Cast Titania's Command (weakest)", me.String()),
	}
	vals := []float64{0, 7.40, 6.48, 5.52, 3.96}
	decideWith := func(cfg Config) string {
		cfg.CounterRiskSpent = false // the held chance is the risk here
		p := NewWithConfig(cfg)
		in := aiseat.Input{View: view, Seat: me, Moves: moves}
		st := p.newState(in)
		p.noteCounters(st)
		st.generalVals = vals
		d, ok := p.counterWary(st, moves, aiseat.Decision{Index: 1})
		if !ok {
			return moves[1].Label
		}
		t.Logf("%s", d.Reason)
		return moves[d.Index].Label
	}
	off := DefaultConfig()
	off.BaitHoldsWholeCard = false
	if got := decideWith(off); got != "Cast Titania's Command (weakest)" {
		t.Fatalf("off: chose %q, want the weakest Command as bait: the test shows nothing", got)
	}
	if got := decideWith(DefaultConfig()); got == "Cast Titania's Command (weakest)" || got == "Cast Titania's Command (middle)" {
		t.Errorf("on: chose %q, want no lesser variant of the held Command", got)
	}
	// Another card under the bar is still bait.
	moves = append(moves, cast(bear, "Cast Grizzly Bears", ""))
	vals = append(vals, 1.20)
	if got := decideWith(DefaultConfig()); got != "Cast Grizzly Bears" {
		t.Errorf("on, with a Bear in hand: chose %q, want the Bear as bait", got)
	}
	if BaselineConfig().BaitHoldsWholeCard {
		t.Fatal("BaselineConfig must leave BaitHoldsWholeCard off")
	}
}
