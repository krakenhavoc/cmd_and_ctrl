package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_tokens_bank_test.go is #8006's Config.SacrificeReadsCountedTokens
// (counted_tokens_bank.go).

const crowdedCryptLabel = "{4}{B}{B}, {T}, Sacrifice this artifact: Create a 2/2 black Zombie creature token with decayed for each corpse counter on this artifact."

// crowdedCrypt is a Crypt with n corpse counters, its Zombie row declared
// as the catalog declares it.
func crowdedCrypt(id string, n int) protocol.CardView {
	c := rock(id, 0, "Crowded Crypt", "{2}{B}", protocol.ManaAbilityView{Index: 0, Label: "Add {B}", TapCost: true, Produced: "{B}"})
	if n > 0 {
		c.Counters = map[string]int{"corpse": n}
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: crowdedCryptLabel, ManaCost: "{4}{B}{B}", TapCost: true, SacrificeSelf: true,
		Purpose: &protocol.PurposeView{TokensCounted: "source_counters", CreatureTokenPower: 2, CreatureTokenToughness: 2,
			CreatureTokenKeywords: "decayed"},
	}}
	return c
}

func countedTokensBankOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SacrificeReadsCountedTokens = false
	return heuristic.NewWithConfig(cfg)
}

// data76, seed 7676104, round 11: a Crypt with 13 corpse counters went to
// Trading Post for a card at +0.70. With the switch it is not sold; a
// Crypt with no counters still is, as before.
func TestCrowdedCryptIsNotSoldToTradingPostWithItsZombiesBanked(t *testing.T) {
	board := func(counters int) aiseat.Input {
		return wantedRockBoard(t, 8, tradingPost(cardID(1)), crowdedCrypt(cardID(2), counters), true, tradingPostDraw)
	}
	in := board(13)
	on, off := heuristic.New(), countedTokensBankOff()
	t.Logf("13 counters: on %.2f, off %.2f", rankValue(t, on, in, tradingPostDraw), rankValue(t, off, in, tradingPostDraw))
	if d := decide(t, on, in); d.Index != 0 {
		t.Errorf("13 counters: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, off, in); d.Index != 1 {
		t.Errorf("switch off: chose %q (%s), want the old sale", in.Moves[d.Index].Label, d.Reason)
	}
	if got, want := rankValue(t, on, board(0), tradingPostDraw), rankValue(t, off, board(0), tradingPostDraw); got != want {
		t.Errorf("no counters: %.2f with the switch, %.2f without; want the same", got, want)
	}
}

// The Crypt's own row is priced by its Zombies (victim_dies.go's
// countedTokensRowValue, the catalog's #8006 declaration): with 13 corpse
// counters and the mana it is cracked after combat.
func TestCrowdedCryptMakesItsZombies(t *testing.T) {
	crypt := crowdedCrypt(cardID(2), 13)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(7, 0, 100), crypt)...), withTurn(6, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), activateMove(t, 0, cardID(2), "Crowded Crypt: "+crowdedCryptLabel, nil))
	d := decide(t, heuristic.New(), in)
	t.Logf("13 counters %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("chose %q (%s), want the Zombies", in.Moves[d.Index].Label, d.Reason)
	}
}
