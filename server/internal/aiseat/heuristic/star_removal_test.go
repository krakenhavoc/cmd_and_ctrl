package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_removal_test.go is #9888's Config.StarAllyRemoval (star_removal.go).

func starRemovalPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.KeepAnswers = false
	c.StarAllyRemoval = on
	return heuristic.NewWithConfig(c)
}

const (
	killAlly  = "Cast Wild Slash targeting Knight of the White Orchid"
	killEnemy = "Cast Wild Slash targeting Viscera Seer"
)

// starRemovalInput is seed 12500402's turn-2 pick: the bot on seat 0
// (enemies 2 and 3) can aim Wild Slash's 2 damage at its ally's (seat 1)
// Knight of the White Orchid, a 2/2 first striker, or at its enemy's
// (seat 2) Viscera Seer, a 1/1.
func starRemovalInput(t *testing.T, seats []protocol.PlayerView) aiseat.Input {
	t.Helper()
	kill := spell(cardID(30), 0, "Wild Slash", "{R}")
	kill.Colors = []string{"R"}
	kill.Purpose = targetEntries(protocol.TargetPurposeView{Slot: 0, Damage: 2})
	seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: 1, Cards: []protocol.CardView{kill}}
	knight := creature(cardID(1), 1, "Knight of the White Orchid", 2, 2, keywords("first strike"))
	seer := creature(cardID(2), 2, "Viscera Seer", 1, 1)
	v := newView(seats, withBattlefield(append(manaLands(2, 0, 100), knight, seer)...), withTurn(2, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(30), killAlly, cardTarget(cardID(1))),
		castMove(t, 0, cardID(30), killEnemy, cardTarget(cardID(2))))
}

// At a Star table the removal goes at the enemy's Viscera Seer, or is
// held, not at the ally's Knight. With the switch off it went at the
// Knight, the bigger body.
func TestStarRemovalGoesAtAnEnemyNotAnAlly(t *testing.T) {
	in := starRemovalInput(t, starSeats())
	if got := chose(t, in, decide(t, starRemovalPolicy(false), in)); got != killAlly {
		t.Fatalf("with StarAllyRemoval off chose %q: the test shows nothing", got)
	}
	d := decide(t, starRemovalPolicy(true), in)
	if got := chose(t, in, d); got == killAlly {
		t.Errorf("chose %q (%s), want the enemy's Viscera Seer or a hold", got, d.Reason)
	}
	if ally, enemy := rankValue(t, starRemovalPolicy(true), in, killAlly), rankValue(t, starRemovalPolicy(true), in, killEnemy); ally >= enemy {
		t.Errorf("the ally's Knight scores %.2f, the enemy's Seer %.2f: want the enemy's higher", ally, enemy)
	}
}

// An ally one departure from winning (its enemy on seat 3 is out) is no
// ally of convenience: its pick keeps its price.
func TestStarRemovalAtARacingAllyIsUnchanged(t *testing.T) {
	seats := starSeats()
	seats[3].Eliminated = true
	in := starRemovalInput(t, seats)
	if on, off := rankValue(t, starRemovalPolicy(true), in, killAlly), rankValue(t, starRemovalPolicy(false), in, killAlly); on != off {
		t.Errorf("the racing ally's Knight scores %.2f with the switch, %.2f without: want the same", on, off)
	}
}

// Away from a Star table nothing changes.
func TestStarRemovalIsInertAtAFreeForAll(t *testing.T) {
	seats := starSeats()
	for i := range seats {
		seats[i].StarEnemies = nil
	}
	in := starRemovalInput(t, seats)
	if on, off := rankValue(t, starRemovalPolicy(true), in, killAlly), rankValue(t, starRemovalPolicy(false), in, killAlly); on != off {
		t.Errorf("at a free-for-all the Knight scores %.2f with the switch, %.2f without: want the same", on, off)
	}
}

func TestStarAllyRemovalIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().StarAllyRemoval || !heuristic.DefaultConfig().StarAllyRemoval {
		t.Error("StarAllyRemoval: want on in DefaultConfig and off in BaselineConfig")
	}
}
