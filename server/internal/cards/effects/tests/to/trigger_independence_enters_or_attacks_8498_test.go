package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_or_attacks_8498_test.go — #8498's first
// item: Omo, Queen of Vesuva's "whenever Omo enters or attacks"
// (WhenThisEntersOrAttacks) didn't declare that its entry half sees only
// Omo, so a token entering beside Omo read as a reaction (trig72's seed
// 10810300: Brightcap Badger's Saproling beside Arvinox and the monarch).

const t75OmoOracle = "021b91ea-18d8-4b50-97da-dd003380cd68"

var t75Omo = [3]string{"Omo, Queen of Vesuva", "Legendary Creature — Shapeshifter Noble", t75OmoOracle}

// Omo is already on the battlefield, so the Warrior entering can't
// trigger it: Beskir Shieldmate's token and Blood Artist's drain give the
// same game in every order.
func TestATokenEnteringBesideOmoDoesNotAsk(t *testing.T) {
	g := t75ShieldmateDies(t, t75Omo)
	me, opp := g.Seats[0], g.Seats[1]
	life, oppLife := me.Life, opp.Life
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Beskir Shieldmate's Warrior and Blood Artist's drain beside Omo asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+1 || opp.Life != oppLife-1 {
		t.Errorf("life %d → %d and %d → %d, want +1 and -1", life, me.Life, oppLife, opp.Life)
	}
}

// The token still matters to a "whenever a creature enters" watcher
// beside Omo: Soul's Attendant sees the Warrior, and its "you may" keeps
// the order showing. (Soul Warden's fixed gain for it commutes with the
// batch and is read as one of its items, #9791.)
func TestATokenEnteringBesideOmoAndSoulWardenStillAsks(t *testing.T) {
	g := t75ShieldmateDies(t, t75Omo, [3]string{"Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant")})
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Beskir Shieldmate's Warrior beside Soul's Attendant and Omo did not ask")
	}
}

func TestEntersOrAttacksRowsDeclareTheirOwnEntry(t *testing.T) {
	d := effects.Defs[t75OmoOracle]
	if d == nil {
		t.Fatal("Omo: no catalog definition")
	}
	for i, r := range d.Triggered {
		if len(r.Watches) == 2 && r.Watches[0] == game.EventETB && r.Watches[1] == game.EventAttack && !r.OwnEntry {
			t.Errorf("Omo row %d watches entering and attacking without OwnEntry", i)
		}
		if r.Enters {
			t.Errorf("Omo row %d sets Enters: the bot would read it as used up on the battlefield", i)
		}
	}
}
