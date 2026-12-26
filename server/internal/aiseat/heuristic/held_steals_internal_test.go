package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_steals_internal_test.go is #8307 (bot134): removal at an opponent's
// Sower of Temptation gives back the bot's own creature it holds
// (Config.PriceHeldSteals).
//
// Each window is a logged decision from bot134's games, where an
// opponent's Sower held the deciding seat's own creature:
//   - 13400103 turn 5, seat 0, its end step: Swords to Plowshares at its own
//     commander, Kamber, the Plunderer.
//   - 13400203 turn 5, seat 0: Abrade's 3 damage at its own Welcoming
//     Vampire.
//   - 13400203 turn 5, seat 1: Oko's +1 at its own commander, Atraxa, with
//     Generous Gift in hand.
//
// With the switch on, each aims at the Sower. A cast held for an
// opponent's turn aims where its hold says: since #8424
// (Config.KeepAnswersReadBareModes) Abrade's artifact mode is kept, so the
// 3 damage is held rather than cast through that mode's cheap pick.
func TestHeldStealRemovalAimsAtTheHolder(t *testing.T) {
	for _, tc := range []struct{ file, logged, want, own string }{
		{"testdata/bot134-swords-own-kamber.json.gz", "Cast Swords to Plowshares targeting Kamber, the Plunderer", "Cast Swords to Plowshares targeting Sower of Temptation", "Kamber, the Plunderer"},
		{"testdata/bot134-abrade-own-vampire.json.gz", "Cast Abrade (Abrade deals 3 damage to target creature) targeting Welcoming Vampire", "Cast Abrade (Abrade deals 3 damage to target creature) targeting Sower of Temptation", "Welcoming Vampire"},
		// Generous Gift is an instant the bot holds for an opponent's
		// turn, so Oko's +1 is used now; it no longer goes at Atraxa.
		{"testdata/bot134-oko-own-atraxa.json.gz", "Oko, Thief of Crowns: +1: Target artifact or creature loses all abilities and becomes a green Elk creature with base power and toughness 3/3. targeting Atraxa, Praetors' Voice", "", "Atraxa, Praetors' Voice"},
	} {
		in := loadTestdataInput(t, tc.file)
		chose := func(on bool) string {
			cfg := DefaultConfig()
			cfg.PriceHeldSteals = on
			d, err := NewWithConfig(cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			return heldOrChosen(in.Moves[d.Index].Label, d.Reason)
		}
		if got := chose(false); got != tc.logged {
			t.Errorf("%s, switch off: chose %q, want the logged %q, or the test shows nothing", tc.file, got, tc.logged)
		}
		got := chose(true)
		if strings.HasSuffix(got, "targeting "+tc.own) {
			t.Errorf("%s: chose %q, still at the bot's own %s", tc.file, got, tc.own)
		}
		if tc.want != "" && got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.file, got, tc.want)
		}
	}
}

// In the Oko window the held Generous Gift's best pick is the Sower, which
// gives Atraxa back, and Oko's +1 at Atraxa is priced below Oko's +1
// elsewhere.
func TestHeldStealOkoWindowPricesTheSowerFirst(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot134-oko-own-atraxa.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	best := map[string]string{}
	bestV := map[string]float64{}
	for _, m := range in.Moves {
		v, _ := p.valueOf(st, m)
		at := strings.LastIndex(m.Label, " targeting ")
		if at < 0 {
			continue
		}
		head := m.Label[:at]
		if _, ok := bestV[head]; !ok || v > bestV[head] {
			best[head], bestV[head] = m.Label[at+len(" targeting "):], v
		}
	}
	if got := best["Cast Generous Gift"]; got != "Sower of Temptation" {
		t.Errorf("Generous Gift's best pick is %q, want Sower of Temptation", got)
	}
	for head, pick := range best {
		if strings.HasPrefix(head, "Oko") && pick == "Atraxa, Praetors' Voice" {
			t.Errorf("Oko's +1 still goes at the bot's own Atraxa")
		}
	}
}

// heldTable is a board where seatB controls holder and the bot's (seatA's)
// own 5/5, plus a 2/2 of its own.
func heldTable(holder protocol.CardView, stolenOwner uuid.UUID) *state {
	p := NewWithConfig(DefaultConfig())
	a, b := seatA.String(), seatB.String()
	holder.Owner, holder.Controller = b, b
	stolen := protocol.CardView{InstanceID: "s", Name: "Big", Owner: stolenOwner.String(), Controller: b, TypeLine: "Creature — Beast", Power: 5, Toughness: 5}
	other := protocol.CardView{InstanceID: "x", Name: "Bear", Owner: a, Controller: a, TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 6, Number: 6, Step: "precombat_main"}}
	for i, id := range []uuid.UUID{seatA, seatB, seatC} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 30})
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: []protocol.CardView{holder, stolen, other}}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

func TestHeldReturnValueReadsOnlyALinkedSteal(t *testing.T) {
	cfg := DefaultConfig()
	sower := protocol.CardView{InstanceID: "h", Name: "Sower of Temptation", TypeLine: "Creature — Faerie Wizard", Power: 2, Toughness: 2,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Gain control of target creature for as long as this remains", Enters: true, Spent: true}}}
	st := heldTable(sower, seatA)
	if v := st.heldReturnValue(cfg, st.bf["h"]); v <= 0 {
		t.Fatalf("Sower holding the bot's 5/5: held return %.2f, want > 0", v)
	}
	cfg.PriceHeldSteals = false
	if v := st.heldReturnValue(cfg, st.bf["h"]); v != 0 {
		t.Errorf("switch off: held return %.2f, want 0", v)
	}

	// A steal that lasts for good (Keiga's, Thieving Skydiver's) holds
	// nothing: removing its source gives nothing back.
	keiga := protocol.CardView{InstanceID: "h", Name: "Keiga, the Tide Star", TypeLine: "Legendary Creature — Dragon Spirit", Power: 5, Toughness: 5,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature dies, gain control of target creature"}}}
	st = heldTable(keiga, seatA)
	if v := st.heldReturnValue(DefaultConfig(), st.bf["h"]); v != 0 {
		t.Errorf("Keiga: held return %.2f, want 0", v)
	}

	// A Sower holding a card of another opponent's gives the bot nothing.
	st = heldTable(sower, seatC)
	if v := st.heldReturnValue(DefaultConfig(), st.bf["h"]); v != 0 {
		t.Errorf("Sower holding another opponent's card: held return %.2f, want 0", v)
	}
}

// heldOrChosen is the move a decision aims at: the cast its hold names
// when it passes to hold one for an opponent's turn, else its own label.
func heldOrChosen(label, reason string) string {
	if held, ok := strings.CutPrefix(reason, "hold for an opponent's turn: "); ok && label == "Pass priority" {
		if i := strings.LastIndex(held, " (+"); i >= 0 {
			return held[:i]
		}
	}
	return label
}
