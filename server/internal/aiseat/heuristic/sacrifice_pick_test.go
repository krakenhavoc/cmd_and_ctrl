package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7241 (#3615 judged24, judged-03cd5e05-1125-s3): the bot's own
// Fleshbag Marauder asks it to sacrifice a creature. Vindictive Vampire
// (2/3, "whenever another creature you control dies") and Syr Konrad
// both pay on the spent 3/1 Marauder's death; sacrificing the Vampire
// loses its payout. Config.SacrificePickPayoffs gives up the Marauder.
func TestASacrificePickKeepsTheDeathPayoff(t *testing.T) {
	vampire := creature(cardID(1), 0, "Vindictive Vampire", 2, 3)
	vampire.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent, gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1, LifeGain: 1}}}
	konrad := creature(cardID(2), 0, "Syr Konrad, the Grim", 5, 4)
	konrad.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}
	marauder := creature(cardID(3), 0, "Fleshbag Marauder", 3, 1)
	marauder.SummoningSick = true
	marauder.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each player sacrifices a creature",
		Purpose: &protocol.PurposeView{}}}
	const choiceID = "c-7241"
	pick := func(cfg heuristic.Config, kind string) string {
		t.Helper()
		ch := protocol.PendingChoiceView{ID: choiceID, Kind: kind, Chooser: seatID(0).String(), Reason: "Sacrifice a creature"}
		if kind == "choose_cards" {
			ch.FromPlayer = seatID(0).String()
			ch.Options = []protocol.CardView{vampire, konrad, marauder}
			ch.ChooseMin, ch.ChooseMax, ch.Count = 1, 1, 1
			ch.ChooseDestination = "sacrifice"
		}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(vampire, konrad, marauder), withChoice(ch))
		in := input(0, v,
			choiceMove(t, 0, choiceID, "sacrifice the Vampire", map[string]any{"card_ids": []string{cardID(1)}}),
			choiceMove(t, 0, choiceID, "sacrifice Konrad", map[string]any{"card_ids": []string{cardID(2)}}),
			choiceMove(t, 0, choiceID, "sacrifice the Marauder", map[string]any{"card_ids": []string{cardID(3)}}),
		)
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	off := heuristic.DefaultConfig()
	off.SacrificePickPayoffs = false
	// #7401's engine term prices the Vampire's death drain too.
	off.SacrificeKeepsEngines = false
	for _, kind := range []string{"choose_cards", "sacrifice_choice"} {
		if got := pick(heuristic.DefaultConfig(), kind); got != "sacrifice the Marauder" {
			t.Errorf("%s: chose %q, want the spent Marauder", kind, got)
		}
		if got := pick(off, kind); got != "sacrifice the Vampire" {
			t.Errorf("%s, switch off: chose %q, want the old pick (the Vampire)", kind, got)
		}
	}
}
