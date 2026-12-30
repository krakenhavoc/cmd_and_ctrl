package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_self_enters_or_9969_test.go — #9969: a "whenever
// ~ enters or attacks" row a card file spells as a literal (Watches
// EventETB and EventAttack, AppliesTo Self) didn't declare OwnEntry, as
// WhenThisEntersOrAttacks's rows do since #8498. Once its permanent was in
// play, the trigger-order check read it as watching every token a batch
// makes (data151's seed 15110200, turn 12: Skysovereign beside Tataru
// Taru's Treasure and Exemplar of Light's draw). The registry now reads
// the condition the way it reads Self for Enters (#8019).

const (
	d151SkysovereignOracle = "50b14338-9318-4327-a1dd-c0ef38903cc4"
	d151ArchonOracle       = "aa1a6646-c1e6-4bff-9092-43ee3e137914"
)

var (
	d151Skysovereign = [3]string{"Skysovereign, Consul Flagship", "Legendary Artifact — Vehicle", d151SkysovereignOracle}
	d151Archon       = [3]string{"Archon of Cruelty", "Creature — Archon", d151ArchonOracle}
)

// Skysovereign is already on the battlefield, so the Warrior entering
// can't trigger it: Beskir Shieldmate's token and Blood Artist's drain
// give the same game in every order.
func TestATokenEnteringBesideSkysovereignDoesNotAsk(t *testing.T) {
	for _, row := range [][3]string{d151Skysovereign, d151Archon} {
		g := t75ShieldmateDies(t, row)
		me, opp := g.Seats[0], g.Seats[1]
		life, oppLife := me.Life, opp.Life
		if ch := t61Settle(t, g); ch != nil {
			t.Fatalf("Beskir Shieldmate's Warrior and Blood Artist's drain beside %s asked: %q", row[0], ch.TriggerOrderWhy)
		}
		if me.Life != life+1 || opp.Life != oppLife-1 {
			t.Errorf("%s: life %d → %d and %d → %d, want +1 and -1", row[0], life, me.Life, oppLife, opp.Life)
		}
	}
}

// The token still matters to a "whenever a creature enters" watcher
// beside Skysovereign: Soul's Attendant's "you may" sees the Warrior, so the order still
// shows.
func TestATokenEnteringBesideSkysovereignAndSoulsAttendantStillAsks(t *testing.T) {
	g := t75ShieldmateDies(t, d151Skysovereign, [3]string{"Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant")})
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Beskir Shieldmate's Warrior beside Soul's Attendant and Skysovereign did not ask")
	}
}

func TestSelfEntersOrRowsDeclareTheirOwnEntry(t *testing.T) {
	for _, oracle := range []string{d151SkysovereignOracle, d151ArchonOracle} {
		d := effects.Defs[oracle]
		if d == nil {
			t.Fatalf("%s: no catalog definition", oracle)
		}
		if !d.Triggered[0].OwnEntry {
			t.Errorf("%s row 0 watches %v with Self and no OwnEntry", d.Triggered[0].Key, d.Triggered[0].Watches)
		}
		if d.Triggered[0].Enters {
			t.Errorf("%s row 0 sets Enters: the bot would read it as used up on the battlefield", d.Triggered[0].Key)
		}
	}
}

func TestIsWhenThisEntersOrRow(t *testing.T) {
	for _, c := range []struct {
		name string
		row  game.TriggeredAbility
		want bool
	}{
		{"Self, enters or attacks", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventAttack}, AppliesTo: effects.Self}, true},
		{"B06SelfETB, enters or dies", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventLTB}, AppliesTo: effects.B06SelfETB}, true},
		{"Self, enters alone (Enters, not OwnEntry)", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, AppliesTo: effects.Self}, false},
		{"another creature enters or attacks", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventAttack}, AppliesTo: effects.AnotherCreatureEntered}, false},
		{"Self, attacks and dies (no entry)", game.TriggeredAbility{Watches: []game.EventKind{game.EventAttack, game.EventLTB}, AppliesTo: effects.Self}, false},
		{"no condition", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventAttack}}, false},
	} {
		if got := effects.IsWhenThisEntersOrRow(c.row); got != c.want {
			t.Errorf("%s: IsWhenThisEntersOrRow = %v, want %v", c.name, got, c.want)
		}
	}
}
