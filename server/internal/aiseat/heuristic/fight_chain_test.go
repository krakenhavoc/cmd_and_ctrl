package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_chain_test.go is #6763's Config.PriceFightChains: a fight counts
// the enrage and death triggers it sets off. Each test checks that the
// price without them still picks the other move.

func flatFights() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceFightChains = false
	return heuristic.NewWithConfig(c)
}

func triggered(label string, edit ...func(*protocol.AbilityRowView)) func(*protocol.CardView) {
	return func(c *protocol.CardView) {
		r := protocol.AbilityRowView{Kind: "triggered", Label: label}
		for _, e := range edit {
			e(&r)
		}
		c.AbilityRows = append(c.AbilityRows, r)
	}
}

func whenItDies(r *protocol.AbilityRowView) { r.Dies = true }

// chainPick offers src's fight at each of foes, and fails unless the
// heuristic picks want and the price without chains picks flat.
func chainPick(t *testing.T, life int, src protocol.CardView, want, flat string, foes ...protocol.CardView) {
	t.Helper()
	view := outcomeView(src.InstanceID, src.Name+" — it fights up to one target creature you don't control",
		[]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)}, append([]protocol.CardView{src}, foes...)...)
	in := input(0, view)
	for _, f := range foes {
		in.Moves = append(in.Moves, choiceMove(t, len(in.Moves), "pick", f.Name, map[string]any{"target": cardTarget(f.InstanceID)}))
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("the heuristic fights %q, want %q", got, want)
	}
	if got := chose(t, in, decide(t, flatFights(), in)); got != flat {
		t.Errorf("with PriceFightChains off the heuristic fights %q, want %q; the test no longer shows the difference", got, flat)
	}
}

func altisaur() protocol.CardView {
	return creature(cardID(1), 0, "Apex Altisaur", 10, 10,
		triggered("it fights up to one target creature you don't control"),
		triggered("Enrage: it fights up to one target creature you don't control"))
}

// A 0/9 is the biggest kill and ends the chain. A 2/2 hits the Altisaur
// back, so its enrage takes the 0/9 next.
func TestAnEnrageFightStartsOnTheVictimThatHitsBack(t *testing.T) {
	chainPick(t, 40, altisaur(), "Bear", "Wall",
		creature(cardID(2), 1, "Wall", 0, 9),
		creature(cardID(3), 1, "Bear", 2, 2))
}

// The chain counts the damage already taken: after the 9/2 the Altisaur
// has 1 toughness left and cannot fight on, after the 1/1 it can.
func TestAnEnrageChainCarriesItsDamage(t *testing.T) {
	chainPick(t, 40, altisaur(), "Cat", "Glass Giant",
		creature(cardID(2), 1, "Glass Giant", 9, 2),
		creature(cardID(3), 1, "Cat", 1, 1),
		creature(cardID(4), 1, "Ogre", 5, 5),
		creature(cardID(5), 1, "Hill Giant", 3, 3))
}

func TestAFightAvoidsTheCreatureWhoseEnragePaysMore(t *testing.T) {
	src := creature(cardID(1), 0, "Voracious Hydra", 6, 6)
	chainPick(t, 40, src, "Centaur", "Ripjaw Raptor",
		creature(cardID(2), 1, "Ripjaw Raptor", 4, 5, triggered("Enrage: draw a card")),
		creature(cardID(3), 1, "Centaur", 4, 4))
}

func TestAFightAvoidsTheCreatureWhoseDeathPaysMore(t *testing.T) {
	src := creature(cardID(1), 0, "Voracious Hydra", 6, 6)
	chainPick(t, 40, src, "Centaur", "Archivist",
		creature(cardID(2), 1, "Archivist", 4, 5, triggered("draw two cards", whenItDies)),
		creature(cardID(3), 1, "Centaur", 4, 4))
}

// Ten damage into Brash Taunter comes back at the bot, on 8 life.
func TestAFightDoesNotReflectLethalDamageAtTheBot(t *testing.T) {
	chainPick(t, 8, altisaur(), "Drakuseth", "Brash Taunter",
		creature(cardID(2), 1, "Brash Taunter", 1, 1, triggered("it deals that much damage to target opponent"),
			func(c *protocol.CardView) { c.Abilities = []string{"indestructible"} }),
		creature(cardID(3), 1, "Drakuseth", 21, 21))
}

// Grothama's prompt: the fight kills neither, and Ripjaw Raptor draws.
func TestAFightPromptIsTakenForTheEnrageCard(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		p           *heuristic.Policy
		want        string
	}{
		{"enrage", "Enrage: draw a card", heuristic.New(), "yes"},
		{"enrage, switch off", "Enrage: draw a card", flatFights(), "no"},
		{"a drawback", "it deals that much damage to you", heuristic.New(), "no"},
	} {
		raptor := creature(cardID(1), 0, "Ripjaw Raptor", 4, 5, triggered(tc.label))
		foe := creature(cardID(2), 1, "Grothama, All-Devouring", 3, 8)
		in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(raptor, foe), withTurn(8, 0, "declare_attackers"),
			withChoice(protocol.PendingChoiceView{ID: "may", Kind: "trigger_prompt", Chooser: seatID(0).String(), Source: raptor.InstanceID,
				Reason: "Ripjaw Raptor — you may have it fight Grothama, All-Devouring?"})),
			choiceMove(t, 0, "may", "yes", map[string]any{"apply": true}),
			choiceMove(t, 0, "may", "no", map[string]any{"apply": false}))
		if got := chose(t, in, decide(t, tc.p, in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
