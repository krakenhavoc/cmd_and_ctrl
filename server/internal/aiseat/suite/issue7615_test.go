package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stampBattlefield returns pos with set applied to a copy of each
// battlefield card, and fails unless it reports a change to want of them;
// the frozen position is left alone.
func stampBattlefield(t *testing.T, pos Position, want int, set func(*protocol.CardView) bool) Position {
	t.Helper()
	cards := append([]protocol.CardView(nil), pos.Input.View.Battlefield.Cards...)
	n := 0
	for i := range cards {
		if cards[i].Controller == pos.Input.Seat.String() {
			cards[i].AbilityRows = append([]protocol.AbilityRowView(nil), cards[i].AbilityRows...)
			if set(&cards[i]) {
				n++
			}
		}
	}
	if n != want {
		t.Fatalf("%s: stamped %d cards, want %d", pos.ID, n, want)
	}
	pos.Input.View.Battlefield.Cards = cards
	return pos
}

// TestOwnGiveUpsOnTheirWindows pins the #7615 windows whose frozen views
// predate a field. With what a live view now carries
// (aiseat/give_up_view_test.go builds it from the engine) the heuristic
// makes the judge's pick, and with the switch off it does not.
func TestOwnGiveUpsOnTheirWindows(t *testing.T) {
	butler := func(c *protocol.CardView) bool {
		if c.Name != "Undead Butler" {
			return false
		}
		c.AbilityRows[1].Dies = true
		c.AbilityRows[1].Purpose = &protocol.PurposeView{Fires: "self_dies",
			GraveyardReturn: &protocol.GraveyardReturnView{Kind: "creature", Cards: 1, ToHand: true}}
		return true
	}
	cases := map[string]struct {
		stamp func(Position) Position
		off   func(*heuristic.Config)
	}{
		"judged-bac0c0dc-495-s3": {func(p Position) Position {
			return stampBattlefield(t, p, 2, func(c *protocol.CardView) bool {
				if c.Name == "Plaguecrafter" {
					c.AbilityRows[0].Enters = true
					return true
				}
				return butler(c)
			})
		}, func(c *heuristic.Config) { c.DeathsReadReturns = false }},
		"judged-d9191e48-369-s0": {func(p Position) Position {
			return stampBattlefield(t, p, 1, butler)
		}, func(c *heuristic.Config) { c.ShrinkPicksCreditDeaths = false }},
		"judged-539f16f6-1304-s3": {func(p Position) Position {
			tree := ""
			for _, c := range p.Input.View.Battlefield.Cards {
				if c.Name == "Treebeard, Gracious Host" {
					tree = c.InstanceID
				}
			}
			return stampBattlefield(t, p, 1, func(c *protocol.CardView) bool {
				if c.Name != "Ainok Bond-Kin" {
					return false
				}
				c.KeywordGrants = []protocol.KeywordGrantView{{Keyword: "first strike", Creatures: []string{tree}}}
				return true
			})
		}, func(c *heuristic.Config) { c.SacrificePicksReadBoard = false }},
		"judged-c340ace4-642-s3": {func(p Position) Position {
			return stampHand(t, p, "Vihaan, Goldwaker", func(c *protocol.CardView) {
				// One printed ability gives both keywords.
				rows := append([]protocol.AbilityRowView(nil), c.AbilityRows[:2]...)
				rows[1].Label = "Other Assassins and Mercenarys and Pirates and Rogues and Warlocks you control have vigilance and haste."
				c.AbilityRows = rows
			})
		}, func(c *heuristic.Config) { c.ShortPaysPipsOnce = false }},
	}
	cases["judged-6e9833c9-2285-s2"] = struct {
		stamp func(Position) Position
		off   func(*heuristic.Config)
	}{func(p Position) Position {
		// #7242: its upkeep row returns it to hand for 1 life.
		return stampHand(t, p, "Master of Death", func(c *protocol.CardView) {
			c.AbilityRows = append([]protocol.AbilityRowView(nil), c.AbilityRows...)
			for i := range c.AbilityRows {
				if strings.Contains(strings.ToLower(c.AbilityRows[i].Label), "return it to your hand") {
					c.AbilityRows[i].Purpose = &protocol.PurposeView{SelfReturn: &protocol.SelfReturnView{To: "hand", Life: 1}}
				}
			}
		})
	}, func(c *heuristic.Config) { c.DiscardSeesReturn = false }}
	seen := 0
	for _, p := range loadStrength(t) {
		tc, ok := cases[p.ID]
		if !ok {
			continue
		}
		seen++
		live := []Position{tc.stamp(p)}
		if r := Run(context.Background(), live, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s with the live fields: the heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		off := heuristic.DefaultConfig()
		tc.off(&off)
		if r := Run(context.Background(), live, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with its switch off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(cases) {
		t.Fatalf("found %d of %d #7615 positions in %s", seen, len(cases), strengthDir)
	}
}
