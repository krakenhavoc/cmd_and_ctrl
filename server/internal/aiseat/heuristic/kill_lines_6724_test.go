package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_lines_6724_test.go is #6724's three kill-search switches:
// Config.KillCountsStandingGrants (standing_grants.go),
// Config.MenaceNeedsTwo (menace_two.go) and Config.KillLineTracks
// (kill_line_tracks.go).

// grantSpell is a permanent card in hand that declares a standing grant.
func grantSpell(id, name, cost string, g protocol.StandingGrantView) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Enchantment"
	c.Purpose = &protocol.PurposeView{StandingGrant: &g}
	return c
}

func grants(kw ...string) protocol.StandingGrantView {
	return protocol.StandingGrantView{Pump: protocol.PumpView{Keywords: kw}}
}

// castsForTheKill reports whether p, in its first main phase with card in
// hand and six Mountains, casts it as a kill line.
func castsForTheKill(t *testing.T, p *heuristic.Policy, card protocol.CardView, life int, board ...protocol.CardView) bool {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(card)), newSeat(1, withLife(life)), newSeat(2, withLife(40))},
		withBattlefield(append(mountains(6, 40), board...)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, card.InstanceID, "Cast "+card.Name)}
	i, why := decideOn(t, p, v, moves...)
	return i == 1 && strings.Contains(why, "lethal line")
}

func TestStandingGrantsMakeTheKill(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.KillCountsStandingGrants = false })
	bears := func(opts ...cardOpt) []protocol.CardView {
		return []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2, opts...), creature(cardID(2), 0, "Bear", 2, 2, opts...),
			creature(cardID(3), 0, "Bear", 2, 2, opts...)}
	}
	wall := creature(cardID(20), 1, "Wall", 0, 7)
	drake := creature(cardID(21), 1, "Drake", 2, 2, keywords("flying"))
	reach := creature(cardID(22), 1, "Spider", 2, 4, keywords("flying", "reach"))
	enchantment := func(g protocol.StandingGrantView) protocol.CardView {
		return grantSpell(cardID(10), "Grant", "{4}{R}", g)
	}
	anthem := enchantment(protocol.StandingGrantView{Pump: protocol.PumpView{Power: 1, Toughness: 1}})
	fly, tokens := grants("flying"), grants("flying")
	strip := grants("flying")
	strip.OpponentsLoseFlying = true
	tokens.TokensOnly = true
	undeclared := enchantment(fly)
	undeclared.Purpose = nil
	for _, tc := range []struct {
		name  string
		card  protocol.CardView
		life  int
		board []protocol.CardView
		want  bool
	}{
		{"an anthem", anthem, 6, append(bears(), wall), true},
		{"one short of it", anthem, 7, append(bears(), wall), false},
		{"flying", enchantment(fly), 6, append(bears(), wall), true},
		{"flying, and theirs lose it", enchantment(strip), 6, append(bears(), drake), true},
		{"a flier keeps blocking without the strip", enchantment(fly), 6, append(bears(), drake), false},
		{"a creature with reach still blocks", enchantment(strip), 6, append(bears(), reach), false},
		{"haste", enchantment(grants("haste")), 6, bears(sick()), true},
		{"tokens only, and these are cards", enchantment(tokens), 6, append(bears(), wall), false},
		{"tokens", enchantment(tokens), 6, append(bears(tokenOpt), wall), true},
		{"nothing declared", undeclared, 6, append(bears(), wall), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := castsForTheKill(t, heuristic.New(), tc.card, tc.life, tc.board...); got != tc.want {
				t.Errorf("cast for the kill: %v, want %v", got, tc.want)
			}
			if castsForTheKill(t, off, tc.card, tc.life, tc.board...) {
				t.Error("with the switch off it still casts for the kill")
			}
		})
	}
}

// Four 2/2s with menace at a seat with two blockers: one of them is
// blocked, so 6 connect.
func TestMenaceTakesTwoBlockers(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.MenaceNeedsTwo = false })
	card := grantSpell(cardID(10), "Goblin War Drums", "{2}{R}", grants("menace"))
	board := []protocol.CardView{creature(cardID(20), 1, "Wall", 0, 7), creature(cardID(21), 1, "Wall", 0, 7)}
	for i := 1; i <= 4; i++ {
		board = append(board, creature(cardID(i), 0, "Bear", 2, 2))
	}
	if !castsForTheKill(t, heuristic.New(), card, 6, board...) {
		t.Error("6 past two blockers at a seat on 6 is not seen as the kill")
	}
	if castsForTheKill(t, off, card, 6, board...) {
		t.Error("with the switch off it still sees the kill")
	}
	if castsForTheKill(t, heuristic.New(), card, 7, board...) {
		t.Error("counts 7 damage where the two blockers hold one Bear")
	}
	// A third blocker holds no second Bear, but the bound may not say
	// more than what connects.
	board = append(board, creature(cardID(22), 1, "Wall", 0, 7))
	if castsForTheKill(t, heuristic.New(), card, 7, board...) {
		t.Error("counts 7 damage past three blockers")
	}
}

// A 7/7 with infect at a seat with no creature: +3/+3 is ten poison.
func TestAPumpThatKillsByPoison(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.KillLineTracks = false })
	overrun := spell(cardID(10), 0, "Overrun", "{2}{G}{G}{G}")
	overrun.TypeLine = "Sorcery"
	overrun.ManaCost = "{4}{R}"
	overrun.Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample"}}}
	hydra := creature(cardID(1), 0, "Phyrexian Hydra", 7, 7, keywords("infect"))
	if !castsForTheKill(t, heuristic.New(), overrun, 38, hydra) {
		t.Error("ten poison is not seen as the kill")
	}
	if castsForTheKill(t, off, overrun, 38, hydra) {
		t.Error("with the switch off it still sees the kill")
	}
	hydra.Power = 6
	if castsForTheKill(t, heuristic.New(), overrun, 38, hydra) {
		t.Error("nine poison is no kill")
	}
	// A commander with 12 damage dealt so far needs 9 more.
	cmdr := creature(cardID(1), 0, "Commander", 6, 6, commander())
	v := newView([]protocol.PlayerView{newSeat(0, withHand(overrun)), newSeat(1, withLife(38)), newSeat(2, withLife(40))},
		withBattlefield(append(mountains(6, 40), cmdr)...), withTurn(9, 0, "precombat_main"))
	for _, tc := range []struct {
		dealt int
		want  bool
	}{{12, true}, {11, false}} {
		v.Seats[1].CommanderDamage = map[string]int{cardID(1): tc.dealt}
		i, why := decideOn(t, heuristic.New(), v, passMove(0), castMove(t, 0, cardID(10), "Cast Overrun"))
		if got := i == 1 && strings.Contains(why, "lethal line"); got != tc.want {
			t.Errorf("%d commander damage dealt: cast for the kill %v (%s), want %v", tc.dealt, got, why, tc.want)
		}
	}
}
