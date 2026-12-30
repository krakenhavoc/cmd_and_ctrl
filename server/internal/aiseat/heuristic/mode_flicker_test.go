package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_flicker_test.go is #8029's Config.ModeFlickerPicks: Charming
// Prince's third bullet, "Exile another target creature you own. Return
// it ... at the beginning of the next end step", declares its delayed
// flicker, and the bot prices it by its best pick when it chooses the
// bullet and when it chooses the bullet's target.

const princeFlicker = "Exile another target creature you own. Return it to the battlefield under your control at the beginning of the next end step."

func noModeFlickers() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ModeFlickerPicks = false
	return heuristic.NewWithConfig(c)
}

// princeFlickerPurpose is what the catalog declares for the bullet.
func princeFlickerPurpose() *protocol.PurposeView {
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, FlickersLater: true}}}
}

// cloudblazer is the bot's own creature whose enters trigger ("you gain 2
// life and draw two cards") the end-step return sets off again.
func cloudblazer(id string) protocol.CardView {
	c := creature(id, 0, "Cloudblazer", 2, 2)
	c.ManaCost = "{3}{W}{U}"
	c.TypeLine = "Creature — Human Scout"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature enters, you gain 2 life and draw two cards.", Enters: true}}
	c.Purpose = &protocol.PurposeView{Draws: 2, LifeGain: 2}
	return c
}

func princeToken(id string) protocol.CardView {
	return creature(id, 0, "Soldier", 1, 1, func(c *protocol.CardView) {
		c.IsToken = true
		c.TypeLine = "Token Creature — Soldier"
	})
}

// princeBullets is Charming Prince's choose one, the flicker over picks.
func princeBullets(picks ...string) []bullet {
	flicker := targeting(princeFlicker, false, nil, picks...)
	flicker.Purpose = princeFlickerPurpose()
	return []bullet{
		{0, untargeted("Scry 2.", &protocol.PurposeView{Scry: 2})},
		{1, untargeted("You gain 3 life.", nil)},
		{2, flicker},
	}
}

// With Cloudblazer to flicker the bullet draws two again; off, it is worth
// nothing and the bot scries.
func TestCharmingPrinceFlickersAnEntersTrigger(t *testing.T) {
	blazer, soldier := cloudblazer(cardID(12)), princeToken(cardID(13))
	in := modePickInput(t, 1, 1, princeBullets(blazer.InstanceID, soldier.InstanceID), withBattlefield(blazer, soldier))
	if got := pickWith(t, noModeFlickers(), in); got == princeFlicker {
		t.Fatalf("with ModeFlickerPicks off the bot already flickers (%q): the test shows nothing", got)
	}
	if got := pickWith(t, heuristic.New(), in); got != princeFlicker {
		t.Errorf("chose %q, want the flicker: Cloudblazer's enters trigger draws two again", got)
	}
}

// With only a token and a vanilla creature to pick, the flicker gains
// nothing (the token never comes back, CR 111.7), so the bot doesn't
// choose it.
func TestCharmingPrinceFlickersNothingWorthIt(t *testing.T) {
	bear, soldier := creature(cardID(12), 0, "Grizzly Bears", 2, 2), princeToken(cardID(13))
	in := modePickInput(t, 1, 1, princeBullets(bear.InstanceID, soldier.InstanceID), withBattlefield(bear, soldier))
	if got := pickWith(t, heuristic.New(), in); got == princeFlicker {
		t.Errorf("chose the flicker over a token and a vanilla 2/2, which gains nothing")
	}
}

// princeTargetInput is the trigger's pick_target once the flicker bullet is
// chosen: the prompt names the bullet and its declared purpose.
func princeTargetInput(t *testing.T, declared bool, bf ...protocol.CardView) aiseat.Input {
	t.Helper()
	prince := creature(cardID(1), 0, "Charming Prince", 2, 2)
	ch := protocol.PendingChoiceView{
		ID: "prince", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "another target creature you own",
		Source: prince.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		TargetModeLabel: princeFlicker,
	}
	if declared {
		ch.TargetModePurpose = princeFlickerPurpose()
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{prince}, bf...)...),
		withTurn(6, 0, "precombat_main"), withChoice(ch))
	var moves []legal.Move
	for _, c := range bf {
		ch.PickTarget.Cards = append(ch.PickTarget.Cards, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, "prince", "flicker "+c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	v.PendingChoices[0].PickTarget.Cards = ch.PickTarget.Cards
	return input(0, v, moves...)
}

// The pick goes at Cloudblazer, whose enters trigger draws two again, not
// at a Serra Angel (which repeats nothing) or the Soldier token (which
// never comes back, CR 111.7). Off, the pick is the most valuable creature,
// the Angel.
func TestCharmingPrincesPickIsTheEntersTrigger(t *testing.T) {
	bf := []protocol.CardView{princeToken(cardID(13)), creature(cardID(15), 0, "Serra Angel", 4, 4, keywords("flying")), cloudblazer(cardID(12))}
	in := princeTargetInput(t, true, bf...)
	if got := chose(t, in, decide(t, noModeFlickers(), in)); got == "flicker Cloudblazer" {
		t.Fatalf("with ModeFlickerPicks off the bot already picks %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "flicker Cloudblazer" {
		t.Errorf("chose %q (%q), want Cloudblazer", chose(t, in, d), d.Reason)
	}
	// A prompt that names no purpose for the bullet is priced as before.
	plain := princeTargetInput(t, false, bf...)
	if on, off := chose(t, plain, decide(t, heuristic.New(), plain)), chose(t, plain, decide(t, noModeFlickers(), plain)); on != off {
		t.Errorf("undeclared bullet: chose %q with the switch, %q without", on, off)
	}
}

func TestBaselineDoesNotPriceModeFlickers(t *testing.T) {
	if heuristic.BaselineConfig().ModeFlickerPicks {
		t.Error("BaselineConfig sets ModeFlickerPicks")
	}
	if !heuristic.DefaultConfig().ModeFlickerPicks {
		t.Error("DefaultConfig does not set ModeFlickerPicks (#8029)")
	}
}
