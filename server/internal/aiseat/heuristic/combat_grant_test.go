package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_grant_test.go pins #6637 (Config.GrantCombatSaves) on
// judged-1ac349a3-605-s2: Danitha, Sword of Hope 2/2 first strike (white)
// attacks the bot, which has Thalia, Heretic Cathar 3/2 first strike and
// an untapped Mother of Runes.

func noCombatGrants(c *heuristic.Config) { c.GrantCombatSaves = false }

func danithaBoard(motherTapped bool, thaliaBlocks bool) (protocol.CardView, protocol.CardView, protocol.CardView) {
	danitha := colored(creature(cardID(900), 1, "Danitha, Sword of Hope", 2, 2, keywords("first strike"), tapped(), attacking(0)), "W")
	thalia := colored(creature(cardID(2), 0, "Thalia, Heretic Cathar", 3, 2, keywords("first strike")), "W")
	if thaliaBlocks {
		thalia.BlockingTarget = danitha.InstanceID
	}
	mom := colored(motherOfRunes(cardID(1)), "W")
	mom.Tapped = motherTapped
	return danitha, thalia, mom
}

// The block: Thalia trades with Danitha, and Mother of Runes makes the
// trade free, so Thalia blocks. Mother tapped, or the switch off, and
// the trade is not taken at 40.
func TestAHeldGrantMakesABlockFree(t *testing.T) {
	decide := func(motherTapped bool, tweak func(*heuristic.Config)) string {
		danitha, thalia, mom := danithaBoard(motherTapped, false)
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(danitha, thalia, mom), withTurn(9, 1, "declare_blockers"))
		in := input(0, v, blockMove(t, 0, thalia.InstanceID, danitha.InstanceID), finishBlocksMove(0))
		if decideWith(t, in, tweak).Index == 0 {
			return "block"
		}
		return "no block"
	}
	if got := decide(false, nil); got != "block" {
		t.Fatalf("Mother untapped: %s, want Thalia to block", got)
	}
	if got := decide(true, nil); got != "no block" {
		t.Fatalf("Mother tapped: %s, want no block", got)
	}
	if got := decide(false, noCombatGrants); got != "no block" {
		t.Fatalf("GrantCombatSaves off: %s, want the old no block", got)
	}
}

// After blocks: Mother of Runes protects Thalia, who would die, not the
// Mother herself, who is not in combat; and the colour named is white.
func TestAGrantSavesABlockerFromCombatDamage(t *testing.T) {
	danitha, thalia, mom := danithaBoard(false, true)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(danitha, thalia, mom), withTurn(9, 1, "declare_blockers"))
	moves := []legal.Move{passMove(0), motherMove(t, mom.InstanceID, thalia.InstanceID), motherMove(t, mom.InstanceID, mom.InstanceID)}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 {
		t.Fatalf("picked %d (%s), want Mother of Runes on Thalia", i, why)
	}
	t.Logf("save: %s", why)

	pick := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(danitha, thalia, mom, colored(creature(cardID(901), 1, "Dragon", 6, 6), "R")),
		withTurn(9, 1, "declare_blockers"), withColorChoice(0, "protect"))
	if got := choseColor(t, pick); got != "choose W" {
		t.Fatalf("protection colour: %s, want white, Danitha's", got)
	}
}

func choseColor(t *testing.T, v protocol.GameView) string {
	t.Helper()
	moves := colorMoves(t, 0)
	i, _ := decideOn(t, heuristic.New(), v, moves...)
	return moves[i].Label
}
