package heuristic_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reanimation_setup_test.go pins Config.ReanimationWaitsForSetup (#8549,
// reanimation_setup.go): a reanimation waits for the better creature a card
// the bot can use now would put into its graveyard, and that card is
// credited with it.

const (
	ritesOnBirds = "Flash back Unburial Rites on Birds of Paradise"
	castBuried   = "Cast Buried Alive"
)

// ritesDeck still holds two bombs Unburial Rites could return, one of them
// legendary, which Persist could not.
func ritesDeck() []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Archon of Cruelty", ManaValue: 8, Creature: true, Power: 6, Toughness: 6, Keywords: []string{"flying"}, ReturnedBy: []string{"Persist", "Unburial Rites"}, Count: 1},
		{Name: "Buried Alive", ManaValue: 3, Count: 1},
		{Name: "Sheoldred, Whispering One", ManaValue: 7, Creature: true, Power: 6, Toughness: 6, ReturnedBy: []string{"Unburial Rites"}, Count: 1},
		{Name: "Swamp", Land: true, Count: 60},
		{Name: "Unburial Rites", ManaValue: 5, Count: 1},
	}
}

// ritesInput is bot194's seed 19400007 turn 5 in small: Unburial Rites in
// the graveyard with Birds of Paradise, five lands, and `hand`.
func ritesInput(t *testing.T, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	birds := graveyardCardView(cardID(30), 0, "Birds of Paradise", "Creature — Bird", "{G}", withPT(0, 1))
	birds.Abilities = []string{"flying"}
	targets := &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{birds.InstanceID}}
	rites := graveyardCardView(cardID(31), 0, "Unburial Rites", "Sorcery", "{4}{B}")
	rites.Purpose, rites.LegalTargets = reanimateBack, targets
	rites.AlternativeCosts = []protocol.AlternativeCostView{{Key: "flashback", ManaCost: "{3}{W}", LegalTargets: targets}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), withGraveyard(birds, rites)), newSeat(1)},
		withBattlefield(manaLandsAnyColour(5)...), withTurn(5, 0, "precombat_main"))
	params, err := json.Marshal(map[string]any{"instance_id": rites.InstanceID, "from_zone": "graveyard", "alternative_cost": "flashback",
		"targets": []map[string]string{cardTarget(birds.InstanceID)}})
	if err != nil {
		t.Fatal(err)
	}
	moves := []legal.Move{passMove(0), {Kind: legal.KindCast, Label: ritesOnBirds, Params: params}}
	for _, h := range hand {
		moves = append(moves, stampedCast(t, h.InstanceID, "Cast "+h.Name, h.ManaCost))
	}
	return input(0, v, moves...)
}

func buriedAlive() protocol.CardView {
	return sorcery(cardID(40), 0, "Buried Alive", "{2}{B}", &protocol.PurposeView{SearchesLibrary: true, SelfMillTutor: 3})
}

func setupPolicy(on bool, deck []aiseat.DeckCard) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ReanimationWaitsForSetup = on
	pol := heuristic.NewWithConfig(cfg)
	pol.SetOwnDeck(seatID(0), deck)
	return pol
}

// Row 2 of #8549: Buried Alive this turn and the flashback next turn return
// a bomb, so the bot casts Buried Alive and keeps the Rites.
func TestAReanimationWaitsForBuriedAlive(t *testing.T) {
	in := ritesInput(t, buriedAlive())
	if got := chose(t, in, decide(t, setupPolicy(true, ritesDeck()), in)); got != castBuried {
		t.Errorf("chose %q, want %q", got, castBuried)
	}
	if got := chose(t, in, decide(t, setupPolicy(false, ritesDeck()), in)); got != ritesOnBirds {
		t.Errorf("switch off: chose %q, want %q, as before", got, ritesOnBirds)
	}
}

// Each case leaves the flashback on Birds at the price it had before.
func TestAReanimationWithNothingToWaitForKeepsItsPrice(t *testing.T) {
	spent := ritesDeck()
	spent = append(spent[1:2], spent[3:]...) // no bomb left on the list
	unreturnable := ritesDeck()
	for i := range unreturnable {
		unreturnable[i].ReturnedBy = nil // no spell of the deck returns them
	}
	for name, tc := range map[string]struct {
		deck []aiseat.DeckCard
		hand []protocol.CardView
	}{
		"no enabler, a bomb stuck in hand": {ritesDeck(), []protocol.CardView{eleshNorn()}},
		"no bomb left in the library":      {spent, []protocol.CardView{buriedAlive()}},
		"no spell returns them":            {unreturnable, []protocol.CardView{buriedAlive()}},
	} {
		t.Run(name, func(t *testing.T) {
			in := ritesInput(t, tc.hand...)
			on, off := rankValue(t, setupPolicy(true, tc.deck), in, ritesOnBirds), rankValue(t, setupPolicy(false, tc.deck), in, ritesOnBirds)
			if !nearly(on, off) {
				t.Errorf("priced %+.2f, want %+.2f as with the switch off", on, off)
			}
		})
	}
}

// An enabler the bot has no legal cast of now is nothing to wait for.
func TestAReanimationDoesNotWaitForAnEnablerItCannotCast(t *testing.T) {
	in := ritesInput(t, buriedAlive())
	in.Moves = in.Moves[:2]
	on, off := rankValue(t, setupPolicy(true, ritesDeck()), in, ritesOnBirds), rankValue(t, setupPolicy(false, ritesDeck()), in, ritesOnBirds)
	if !nearly(on, off) {
		t.Errorf("priced %+.2f, want %+.2f as with the switch off", on, off)
	}
}

// A discard outlet on the battlefield and a creature in hand the spell
// returns are an enabler too: Survival of the Fittest and Sheoldred.
func TestAReanimationWaitsForADiscardOutlet(t *testing.T) {
	sheo, mystic := sheoldredInHand(cardID(40)), graveyardCardView(cardID(50), 1, "Elvish Mystic", "Creature — Elf", "{G}", withPT(1, 1))
	animate := sorcery(cardID(41), 0, "Animate Dead", "{1}{B}", reanimateBack)
	animate.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{mystic.InstanceID}}
	const label = "Cast Animate Dead on Elvish Mystic"
	price := func(on, listed bool) float64 {
		bf := append([]protocol.CardView{survival(cardID(1))}, manaLandsAnyColour(5)...)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(sheo, animate)), newSeat(1, withGraveyard(mystic))},
			withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
		if listed {
			v.Seats[0].HandFromGraveyard = []protocol.HandFromGraveyardView{{Card: sheo.InstanceID, ReturnedBy: []string{animate.InstanceID}}}
		}
		in := input(0, v, passMove(0), castMove(t, 0, animate.InstanceID, label, cardTarget(mystic.InstanceID)),
			discardActivation(t, 0, cardID(1), survivalLabel, sheo.InstanceID))
		return rankValue(t, setupPolicy(on, ritesDeck()), in, label)
	}
	if on, off := price(true, true), price(false, true); on >= off {
		t.Errorf("priced %+.2f with Sheoldred to discard, want less than %+.2f", on, off)
	}
	if on, off := price(true, false), price(false, false); !nearly(on, off) {
		t.Errorf("priced %+.2f when it can't return Sheoldred, want %+.2f", on, off)
	}
}

func TestReanimationWaitsForSetupIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().ReanimationWaitsForSetup || heuristic.BaselineConfig().ReanimationWaitsForSetup {
		t.Error("want ReanimationWaitsForSetup on in DefaultConfig and off in BaselineConfig")
	}
}
