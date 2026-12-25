package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dreadsire_token_body_test.go — #8075 (data82): Ulamog's Dreadsire's
// "{T}: Create a 10/10 colorless Eldrazi creature token." declared no
// body, so the 10/10 was priced at the flat TokenWeight: +0.20 in its
// controller's upkeep, never taken in 39 offers at 6 life (seed 8082301).

const dreadsireLabel = "Ulamog's Dreadsire: {T}: Create a 10/10 colorless Eldrazi creature token."

// dreadsireUpkeep is seed 8082301's round-7 upkeep for seat 0: the
// Dreadsire untapped and past summoning sickness, at 6 life, against
// 5/5s. body is the row's declared power and toughness, 0 for none.
func dreadsireUpkeep(t *testing.T, body int) aiseat.Input {
	t.Helper()
	ds := creature(cardID(1), 0, "Ulamog's Dreadsire", 10, 10, keywords("vigilance"))
	ds.ManaCost = "{10}"
	ds.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "{T}: Create a 10/10 colorless Eldrazi creature token.", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, Tokens: 1, CreatureTokens: 1,
			CreatureTokenPower: body, CreatureTokenToughness: body},
	}}
	board := append(manaLands(6, 0, 100), ds,
		creature(cardID(2), 1, "Gonti, Canny Acquisitor", 5, 5),
		creature(cardID(3), 1, "Felix Five-Boots", 5, 4),
		creature(cardID(4), 2, "Ms. Bumbleflower", 10, 14),
		creature(cardID(5), 3, "Gadrak, the Crown-Scourge", 5, 4, keywords("flying")))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(6), withHandCount(7)), newSeat(1, withLife(27)), newSeat(2, withLife(36)), newSeat(3, withLife(40))},
		withBattlefield(board...), withTurn(25, 0, "upkeep"),
	)
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: dreadsireLabel, Source: uuid.MustParse(ds.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": ds.InstanceID, "ability_index": 0}),
	}
	return input(0, v, passMove(0), m)
}

func TestDreadsireMakesItsTenTen(t *testing.T) {
	flat := dreadsireUpkeep(t, 0)
	if got := chose(t, flat, decide(t, heuristic.New(), flat)); got != "Pass priority" {
		t.Fatalf("no declared body: chose %q; want the logged pass, or the test shows nothing", got)
	}
	in := dreadsireUpkeep(t, 10)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != dreadsireLabel {
		t.Errorf("a declared 10/10: chose %q (%s); want the token", chose(t, in, d), d.Reason)
	}
}
