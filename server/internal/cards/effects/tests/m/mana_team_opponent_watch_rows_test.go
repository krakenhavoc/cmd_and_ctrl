package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_opponent_watch_rows_test.go — data127 (#8738). "Whenever a creature
// an opponent controls enters / becomes tapped" reads CR 102.3's opponent:
// at a team table a teammate is not one. These rows compared the permanent's
// controller with their own ("another player"), so at an Emperor table
// (seed 12710903, rounds 4–8) the bot's Blood Seeker drained its own
// teammate four times. The same check as tap73's #8696.

type teamWatchRow struct {
	name, typeLine, oracle string
	// enters is a row that watches an entry; the others watch a tap.
	enters bool
	// watched is what the row watches for: the type line of the
	// permanent that enters or is tapped under another player.
	watched string
}

var teamWatchRows = []teamWatchRow{
	{"Blood Seeker", "Creature — Vampire Shaman", "41087db6-34c4-4e2b-9f54-5e4488ca9c0b", true, "Creature — Bear"},
	{"Suture Priest", "Creature — Phyrexian Cleric", "c4d36522-3ace-4bfb-bf2d-1a366f458698", true, "Creature — Bear"},
	{"Faerie Artisans", "Creature — Faerie Artificer", "7dda40f2-7b5f-479c-86b6-8bc11fff9f4a", true, "Creature — Bear"},
	{"Kambal, Profiteering Mayor", "Legendary Creature — Human Advisor", "619e0686-e88c-4238-8364-75395e733533", true, "token"},
	{"Verity Circle", "Enchantment", "1b80b910-c0e6-42e3-929c-2b4c85c850fe", false, "Creature — Bear"},
	{"Gideon's Avenger", "Creature — Human Soldier", "5ca79852-d90d-47b0-8427-4da90779e205", false, "Creature — Bear"},
	{"Thoughtleech", "Enchantment", "b74d3768-74bb-413c-b7c7-41028ff48225", false, "Basic Land — Island"},
	{"Lifetap", "Enchantment", "52ac09af-2aa7-4d80-be26-3e6a6efd5c23", false, "Basic Land — Forest"},
}

// A teammate's creature entering or a teammate's permanent becoming
// tapped triggers none of the rows; an opponent's does (the guard that the
// board can tell).
func TestOpponentWatchRowsIgnoreATeammate(t *testing.T) {
	for _, row := range teamWatchRows {
		for _, who := range []string{"mate", "opp"} {
			g := newTeamTollGame(t)
			me, mate, opp := teamTollSides(t, g)
			src := effectstest.PushCatalogPermanent(g, me.ID, row.name, row.typeLine, row.oracle, false)
			other := mate
			if who == "opp" {
				other = opp
			}
			switch {
			case row.enters && row.watched == "token":
				g.WithWriteLock(func() {
					if err := g.CreateTokenForEffect(other.ID, game.Card{Name: "Their Token", TypeLine: "Token Creature — Bear", Power: 1, Toughness: 1}, 1); err != nil {
						t.Fatal(err)
					}
				})
				g.RunStateChecksForTest()
			case row.enters:
				effectstest.Pr8Enter(t, g, other, "Bear", row.watched, "")
			default:
				id := effectstest.PushCatalogPermanent(g, other.ID, "Watched", row.watched, "", false)
				if row.watched != "Creature — Bear" {
					id = effectstest.PushLandFor(g, other.ID, row.watched[len("Basic Land — "):], row.watched)
				}
				effectstest.ArnTap(t, g, id)
				g.RunStateChecksForTest()
			}
			got := effectstest.LilianaPendingTriggersFrom(g, src)
			if want := map[string]int{"mate": 0, "opp": 1}[who]; got != want {
				t.Errorf("%s: the %s's %s gave %d triggers, want %d", row.name, who, row.watched, got, want)
			}
		}
	}
}

const twilightProphet8738 = "a3afd8b9-d499-40f7-be41-f8fee6636a1d"

// Twilight Prophet's "each opponent loses X life and you gain X life" took
// X from every other player, its teammate included (Emperor seed 12710903,
// round 6: 4 life). At a Two-Headed Giant table the team shares a life
// total (CR 810.9a), so the team ends X up, not even.
func TestTwilightProphetSparesATeammate(t *testing.T) {
	g := newTeamTollGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	var me, mate *game.Player
	for _, p := range g.Seats {
		if g.IsOpponent(active.ID, p.ID) {
			if me == nil {
				me = p
			} else {
				mate = p
			}
		}
	}
	if me == nil || mate == nil {
		t.Fatal("no second team at the table")
	}
	effectstest.PushPermanentForTest(g, me.ID, "Twilight Prophet", twilightProphet8738, "Creature — Vampire Cleric")
	effectstest.GrantBlessing(g, me)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Flipped", TypeLine: "Creature — Bear", ManaCost: "{2}{B}", Owner: me.ID, Controller: me.ID})
	ours, theirs := me.Life, active.Life
	seat := 0
	for i, p := range g.Seats {
		if p == me {
			seat = i
		}
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != ours+3 || mate.Life != me.Life {
		t.Errorf("our team's life %d -> %d (teammate %d), want +3: the teammate is no opponent", ours, me.Life, mate.Life)
	}
	if active.Life >= theirs {
		t.Errorf("the other team's life %d -> %d, want it lower", theirs, active.Life)
	}
}
