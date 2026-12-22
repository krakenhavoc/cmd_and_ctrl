package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// owner_leaves_test.go is #7022's Config.ReanimateLeavesWithOwner. 52012
// B turn 27: the bot reanimated baseline2's Consecrated Sphinx, then
// swung all-in and killed baseline2 at 5; the Sphinx left the game with
// its owner (CR 800.4a). Here Reanimate stays in hand while the bot's
// board kills the Sphinx's owner this turn, and is cast when it does not.
func TestReanimateNotCastOnTheCardOfTheSeatItKills(t *testing.T) {
	re := spell(cardID(1), 0, "Reanimate", "{B}")
	re.TypeLine = "Sorcery"
	re.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true}}}
	sphinx := creature(cardID(3), 1, "Consecrated Sphinx", 4, 6, keywords("flying"))
	sphinx.ManaCost = "{4}{U}{U}"
	sphinx.Owner = seatID(1).String()
	konrad := creature(cardID(10), 0, "Syr Konrad", 5, 4)
	build := func(life int, cfg heuristic.Config) string {
		v := newView([]protocol.PlayerView{
			newSeat(0, withHand(re), withLife(26)),
			newSeat(1, withLife(life), withGraveyardCards(sphinx)),
		}, withBattlefield(append([]protocol.CardView{konrad}, manaLands(3, 0, 100)...)...),
			withTurn(27, 0, "precombat_main"))
		m := castMove(t, 0, re.InstanceID, "Cast Reanimate targeting Consecrated Sphinx")
		m.Params = mustJSON(t, map[string]any{"instance_id": re.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(sphinx.InstanceID)}})
		in := input(0, v, []legal.Move{passMove(0), m}...)
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := build(40, heuristic.DefaultConfig()); got == "Pass priority" {
		t.Fatalf("with the Sphinx's owner at 40 the heuristic passed; the test shows nothing")
	}
	if got := build(5, heuristic.DefaultConfig()); got != "Pass priority" {
		t.Errorf("with the Sphinx's owner at 5 against an open 5-power swing the heuristic chose %q, want Reanimate kept", got)
	}
	off := heuristic.DefaultConfig()
	off.ReanimateLeavesWithOwner = false
	if got := build(5, off); got == "Pass priority" {
		t.Errorf("with ReanimateLeavesWithOwner off the heuristic passed; the test no longer shows the difference")
	}
}

// #7022, the steals: Entrancing Melody and Mind Control are not cast on,
// Vedalken Shackles not used on, and Agent of Treachery's trigger does not
// pick, a permanent of the opponent the swing kills this turn.
func TestStealNotSpentOnTheSeatItKills(t *testing.T) {
	konrad := creature(cardID(10), 0, "Syr Konrad", 5, 4)
	doomed := creature(cardID(3), 1, "Consecrated Sphinx", 4, 6, keywords("flying"))
	doomed.Owner, doomed.Tapped = seatID(1).String(), true
	other := creature(cardID(4), 2, "Ogre", 3, 3)
	other.Owner = seatID(2).String()
	steal := &protocol.PurposeView{Steals: true}
	melody := spell(cardID(1), 0, "Entrancing Melody", "{2}{U}")
	melody.TypeLine, melody.Purpose = "Sorcery", steal
	shackles := artifact(cardID(5), 0, "Vedalken Shackles")
	const row = "{2}, {T}: Gain control of target creature for as long as this artifact remains tapped."
	shackles.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: row, TapCost: true}}
	agent := creature(cardID(6), 0, "Agent of Treachery", 2, 3)
	agent.SummoningSick = true
	agent.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Agent of Treachery — gain control of target permanent",
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}}}
	off := withConfig(func(c *heuristic.Config) { c.StealLeavesWithOwner = false })
	view := func(life int, opts ...viewOpt) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(melody)), newSeat(1, withLife(life)), newSeat(2, withLife(40))},
			append([]viewOpt{withBattlefield(append([]protocol.CardView{konrad, doomed, other, shackles, agent}, manaLands(6, 0, 100)...)...),
				withTurn(27, 0, "precombat_main")}, opts...)...)
	}
	cast := castMove(t, 0, melody.InstanceID, "melody", cardTarget(doomed.InstanceID))
	use := activateMove(t, 0, shackles.InstanceID, "shackles", nil)
	use.Params = mustJSON(t, map[string]any{"source_card_id": shackles.InstanceID, "ability_index": 0,
		"targets": []map[string]string{cardTarget(doomed.InstanceID)}})
	for name, m := range map[string]legal.Move{"spell": cast, "row": use} {
		moves := []legal.Move{passMove(0), m}
		if got := valueOf(t, heuristic.New(), view(40), 1, moves...); got <= 0 {
			t.Errorf("%s: scored %.2f with the owner at 40, want a steal worth making", name, got)
		}
		if got := valueOf(t, heuristic.New(), view(5), 1, moves...); got >= 0 {
			t.Errorf("%s: scored %.2f with the owner dying to the attack, want below passing", name, got)
		}
		if got := valueOf(t, off, view(5), 1, moves...); got <= 0 {
			t.Errorf("%s: scored %.2f with the switch off; the test shows no difference", name, got)
		}
	}
	const choiceID = "00000000-0000-4000-8000-000000000009"
	ask := withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
		Source: agent.InstanceID, PickTarget: &protocol.LegalTargetsView{}})
	picks := []legal.Move{
		choiceMove(t, 0, choiceID, "sphinx", map[string]any{"targets": []map[string]string{cardTarget(doomed.InstanceID)}}),
		choiceMove(t, 0, choiceID, "ogre", map[string]any{"targets": []map[string]string{cardTarget(other.InstanceID)}}),
	}
	for _, tc := range []struct {
		p    *heuristic.Policy
		life int
		want string
	}{{heuristic.New(), 40, "sphinx"}, {heuristic.New(), 5, "ogre"}, {off, 5, "sphinx"}} {
		in := input(0, view(tc.life, ask), picks...)
		if got := chose(t, in, decide(t, tc.p, in)); got != tc.want {
			t.Errorf("Agent of Treachery with the owner at %d took the %s, want the %s", tc.life, got, tc.want)
		}
	}
}
