package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_fight_row_test.go is Config.FightRowsHarmOwn and
// Config.IdleKeywordGrants (#7274, #3615 judged27).

const waytaRow = "{2}{G}, {T}: Target creature you control fights another target creature."

func wayta(id string) protocol.CardView {
	c := creature(id, 0, "Wayta, Trainer Prodigy", 1, 5)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: waytaRow, TapCost: true, ManaCost: "{2}{G}"}}
	return c
}

func waytaFight(t *testing.T, src, a, aName, b, bName string) legal.Move {
	return activateMove(t, 0, src, "Wayta, Trainer Prodigy: "+waytaRow+" targeting "+aName+" and "+bName, nil,
		map[string]string{"kind": "card", "id": a}, map[string]string{"kind": "card", "id": b})
}

func waytaBoard(extra ...protocol.CardView) (protocol.CardView, protocol.CardView, []protocol.CardView) {
	w := wayta(cardID(1))
	pantlaza := creature(cardID(2), 0, "Pantlaza, Sun-Favored", 4, 4)
	cards := append([]protocol.CardView{w, pantlaza}, manaLands(3, 0, 100)...)
	return w, pantlaza, append(cards, extra...)
}

// judged-c55638c9-1273-s1 (seed 285202, round 7) cut down: Wayta's only
// fight is between the bot's own Pantlaza and Wayta, and nothing of the
// bot's pays for the damage. It passes. Off, it fights.
func TestWaytaDoesNotFightItsOwnCreaturesForNothing(t *testing.T) {
	w, pantlaza, cards := waytaBoard()
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(7, 0, "postcombat_main")),
		passMove(0),
		waytaFight(t, w.InstanceID, pantlaza.InstanceID, pantlaza.Name, w.InstanceID, w.Name),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.FightRowsHarmOwn = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with FightRowsHarmOwn off the heuristic passed too; the test shows nothing")
	}
}

// With an enrage payoff of the bot's on the board the fight is the point,
// and the row keeps its price.
func TestWaytaStillFightsItsOwnCreaturesForAnEnragePayoff(t *testing.T) {
	reckoner := creature(cardID(3), 0, "Boros Reckoner", 3, 3)
	reckoner.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Boros Reckoner — Whenever this creature is dealt damage, it deals that much damage to any target."}}
	w, pantlaza, cards := waytaBoard(reckoner)
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(7, 0, "postcombat_main")),
		passMove(0),
		waytaFight(t, w.InstanceID, pantlaza.InstanceID, pantlaza.Name, w.InstanceID, w.Name),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("the heuristic passed with an enrage payoff on the board")
	}
}

const reckonerRow = "{R/W}: This creature gains first strike until end of turn."

func reckonerIn(t *testing.T, step string) (in struct {
	m   legal.Move
	src protocol.CardView
}, v protocol.GameView) {
	r := creature(cardID(1), 0, "Boros Reckoner", 3, 3)
	r.Tapped = true
	r.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: reckonerRow, ManaCost: "{R/W}", Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{r}, manaLands(1, 0, 100)...)...), withTurn(6, 0, step))
	in.src = r
	in.m = activateMove(t, 0, r.InstanceID, "Boros Reckoner: "+reckonerRow, nil)
	return in, v
}

// judged-224d5b5e-877-s1 (seed 286011, round 6) cut down: first strike
// in the bot's own postcombat main phase changes nothing, so it passes.
// Off, it spends the mana on it.
func TestFirstStrikeAfterCombatWaits(t *testing.T) {
	r, v := reckonerIn(t, "postcombat_main")
	in := input(0, v, passMove(0), r.m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.IdleKeywordGrants = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with IdleKeywordGrants off the heuristic passed too; the test shows nothing: %s", decide(t, off, in).Reason)
	}
}

// Before combat the grant can still change a fight, and the rule has no
// opinion.
func TestFirstStrikeBeforeCombatIsNotHeldByTheRule(t *testing.T) {
	r, v := reckonerIn(t, "precombat_main")
	in := input(0, v, passMove(0), r.m)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.IdleKeywordGrants = false }), in))
	if on != off {
		t.Errorf("before combat the switch moved the pick: %q on, %q off", on, off)
	}
}
