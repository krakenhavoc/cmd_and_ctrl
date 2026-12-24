package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7654_test.go: three #7654 windows whose frozen views predate the
// declarations that fix them, so as captured they stay known misses. Each
// test stamps the declarations a live view carries now.

// stamp7654 runs stamp on every card named name in the bot's hand and on
// the battlefield, and wants exactly one.
func stamp7654(t *testing.T, pos Position, name string, stamp func(*protocol.CardView)) {
	t.Helper()
	n := 0
	each := func(cards []protocol.CardView) {
		for i := range cards {
			if cards[i].Name == name {
				stamp(&cards[i])
				n++
			}
		}
	}
	for s := range pos.Input.View.Seats {
		each(pos.Input.View.Seats[s].Hand.Cards)
	}
	each(pos.Input.View.Battlefield.Cards)
	if n != 1 {
		t.Fatalf("%s: stamped %d copies of %s, want 1", pos.ID, n, name)
	}
}

// TestParallelLivesPosition7654WithTheRowsStamped: with Felidar Retreat
// out, Parallel Lives beats Voice of Victory once the Retreat declares its
// Cat Beast and Parallel Lives its doubling.
func TestParallelLivesPosition7654WithTheRowsStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-7ddcad76-1364-s3")
	stamp7654(t, pos, "Parallel Lives", func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{DoublesTokens: true}
	})
	stamp7654(t, pos, "Felidar Retreat", func(c *protocol.CardView) {
		c.AbilityRows[0].Purpose = &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1, TokenPower: 2, TokenToughness: 2}}
	})
	check7652(t, pos, func(c *heuristic.Config) { c.PriceTokenDoublers = false })
}

// TestBlackMarketConnectionsPosition7654WithTheRowStamped: the Connections
// beat Garruk's Uprising once their row says when it fires.
func TestBlackMarketConnectionsPosition7654WithTheRowStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-56b7c265-707-s3")
	stamp7654(t, pos, "Black Market Connections", func(c *protocol.CardView) {
		c.AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "your_first_main", Draws: 1, Tokens: 2, CreatureTokens: 1,
			CreatureTokenPower: 3, CreatureTokenToughness: 2, ControllerLosesLife: 6}
	})
	check7652(t, pos, func(c *heuristic.Config) { c.PriceFirstMainRows = false })
}

// TestThievingSkydiverPosition7654WithTheStealStamped: kicked for X=4, the
// Skydiver takes Thran Dynamo.
func TestThievingSkydiverPosition7654WithTheStealStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-6bcbd4d5-803-s1")
	stamp7654(t, pos, "Thieving Skydiver", func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{Kicked: &protocol.PurposeView{EntersSteals: "artifact", EntersStealsUpToX: true}}
	})
	check7652(t, pos, func(c *heuristic.Config) { c.PriceEnterSteals = false })
}
