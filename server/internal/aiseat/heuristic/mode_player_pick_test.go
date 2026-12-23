package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_player_pick_test.go covers Config.UndeclaredModePicks (#7421,
// judged39's judged-58d72452-925-s2): Survivor's Med Kit's RadAway, a
// bullet that declares nothing on a row declared `value`, was priced as
// damage at the player it picks, and the bot sacrificed the Med Kit with
// no rad counter anywhere over drawing a card.

const (
	medKitRow      = "{1}, {T}: Choose one that hasn't been chosen"
	medKitStimpak  = "Stimpak — Draw a card."
	medKitSnacks   = "Fancy Lads Snack Cakes — Create a Food token."
	medKitRadAway  = "RadAway — Target player loses all rad counters. Sacrifice this artifact."
	medKitSeats    = 4
	medKitSourceID = 1
)

func medKit(rowPurpose *protocol.PurposeView) protocol.CardView {
	c := protocol.CardView{InstanceID: cardID(medKitSourceID), Name: "Survivor's Med Kit", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String()}
	players := make([]string, 0, medKitSeats)
	for i := 0; i < medKitSeats; i++ {
		players = append(players, seatID(i).String())
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: medKitRow, ManaCost: "{1}", TapCost: true, Purpose: rowPurpose,
		Modes: &protocol.ModeSpecView{Prompt: "Choose one that hasn't been chosen", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
			{Label: medKitStimpak},
			{Label: medKitSnacks},
			{Label: medKitRadAway, TargetMode: "player", LegalTargets: &protocol.LegalTargetsView{Players: players, Min: 1, Max: 1}},
		}},
	}}
	return c
}

func medKitMove(t *testing.T, mode int, bullet string, target int) legal.Move {
	params := map[string]any{"source_card_id": cardID(medKitSourceID), "ability_index": 0, "ref": "own:0", "modes": []int{mode}}
	label := "Survivor's Med Kit: " + medKitRow + " (" + strings.TrimSuffix(bullet, ".") + ")"
	if target >= 0 {
		params["targets"] = []map[string]any{{"kind": "player", "id": seatID(target).String()}}
		label += " targeting Seat" + string(rune('0'+target))
	}
	return legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(cardID(medKitSourceID)), Cost: &legal.MoveCost{Mana: "{1}"}, Params: mustJSON(t, params)}
}

// medKitWindow is the bot's main phase with the Med Kit and three lands,
// seat 1 the table's leader with two Dragons, no rad counter anywhere.
func medKitWindow(t *testing.T, rowPurpose *protocol.PurposeView) ([]legal.Move, protocol.GameView) {
	board := append(manaLands(3, 0, 100), medKit(rowPurpose),
		creature(cardID(11), 1, "Shivan Dragon", 5, 5), creature(cardID(12), 1, "Shivan Dragon", 5, 5))
	seats := make([]protocol.PlayerView, 0, medKitSeats)
	for i := 0; i < medKitSeats; i++ {
		seats = append(seats, newSeat(i))
	}
	v := newView(seats, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), medKitMove(t, 0, medKitStimpak, -1), medKitMove(t, 1, medKitSnacks, -1)}
	for _, s := range []int{1, 2, 3, 0} {
		moves = append(moves, medKitMove(t, 2, medKitRadAway, s))
	}
	return moves, v
}

func valueRow() *protocol.PurposeView { return &protocol.PurposeView{Answers: &[]string{"value"}} }

func TestTheMedKitDrawsOverAnUndeclaredRadAway(t *testing.T) {
	moves, v := medKitWindow(t, valueRow())
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != moves[1].Label {
		t.Errorf("the bot chose %q, want Stimpak's draw: RadAway removes no rad counter and sacrifices the Med Kit (#7421)", got)
	}
	pol := heuristic.New()
	draw := rankValue(t, pol, in, moves[1].Label)
	for _, m := range moves[3:] {
		if got := rankValue(t, pol, in, m.Label); got >= draw {
			t.Errorf("%q is priced %.2f, at or above the draw's %.2f", m.Label, got, draw)
		}
	}
	if got := rankValue(t, pol, in, moves[3].Label); got >= 0 {
		t.Errorf("RadAway at the leader is priced %.2f: the bullet sacrifices its source for nothing, so it is below passing", got)
	}
}

func TestUndeclaredModePicksOffPricesRadAwayAsDamage(t *testing.T) {
	moves, v := medKitWindow(t, valueRow())
	in := input(0, v, moves...)
	cfg := heuristic.DefaultConfig()
	cfg.UndeclaredModePicks = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); !strings.Contains(got, "RadAway") {
		t.Errorf("with UndeclaredModePicks off the bot chose %q: the switch is not what moves it off RadAway", got)
	}
}

// A row that declares no purpose is not known to be a value row, so its
// undeclared player pick keeps the damage price it had.
func TestAnUndeclaredRowKeepsItsPlayerPickPrice(t *testing.T) {
	moves, v := medKitWindow(t, nil)
	in := input(0, v, moves...)
	on := rankValue(t, heuristic.New(), in, moves[3].Label)
	cfg := heuristic.DefaultConfig()
	cfg.UndeclaredModePicks = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, moves[3].Label)
	if on != off {
		t.Errorf("an undeclared row's player pick moved from %.2f to %.2f; the switch reads only rows declared value", off, on)
	}
}

func TestUndeclaredModePicksIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().UndeclaredModePicks {
		t.Error("DefaultConfig: UndeclaredModePicks off")
	}
	if heuristic.BaselineConfig().UndeclaredModePicks {
		t.Error("BaselineConfig: UndeclaredModePicks on")
	}
}
