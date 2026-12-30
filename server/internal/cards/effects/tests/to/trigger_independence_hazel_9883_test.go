package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_hazel_9883_test.go — #9883 (data144, 14410500
// r8–r11, 14410502 r8, 14411602 r10): Hazel of the Rootbloom's end step
// "create a token that's a copy of target token you control. If that token
// is a Squirrel, instead create two tokens that are copies of it" was a
// closure, so beside Brightcap Badger's Saproling and the monarch's draw it
// asked "The game can't yet compare Hazel of the Rootbloom's trigger". The
// target is chosen as the trigger is put on the stack (CR 603.3d), so a
// token made later in the batch can't become it. It is now a Do step that
// declares a token copy of its target, two for a Squirrel (ADR 0018's
// hundred and fifty-fifth amendment). Beside Soul's Attendant, whose "you
// may" watches the copies enter, it still asks. Beside Soul Warden it no
// longer does (#9791): the Warden's fixed gain for each copy commutes with
// the monarch's draw (CR 603.3b).

// t9883HazelTable is t72EndStepTableWith with Hazel, the named permanents,
// and one token of mine from template, at my end step.
func t9883HazelTable(t *testing.T, template game.Card, perms ...[3]string) (*game.Game, *game.Player) {
	t.Helper()
	perms = append([][3]string{{"Hazel of the Rootbloom", "Legendary Creature — Squirrel Druid", effectstest.OracleByName("Hazel of the Rootbloom")}}, perms...)
	return t72EndStepTableWith(t, 0, func(g *game.Game, me *game.Player) {
		if err := g.CreateTokenForEffect(me.ID, template, 1); err != nil {
			t.Fatalf("the token: %v", err)
		}
	}, perms...)
}

var t9883Badger = [3]string{"Brightcap Badger", "Creature — Badger Druid", effectstest.OracleByName("Brightcap Badger")}

func TestHazelOfTheRootbloomDeclaresItsFootprint9883(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Hazel of the Rootbloom"))
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintCreateTokenCopyOfTarget || rows[0].Footprint[0].Subtype != "Squirrel" {
		t.Fatalf("Hazel's footprint %+v, want a token copy of its target, two for a Squirrel", firstFootprint(rows))
	}
}

// Hazel beside Brightcap Badger's Saproling and the monarch's draw opens no
// prompt, and makes one copy of an Elf Warrior or two of a Squirrel.
func TestHazelBesideBrightcapBadgerAndTheMonarchDoesNotAsk9883(t *testing.T) {
	for _, c := range []struct {
		template game.Card
		name     string
		want     int
	}{
		{effects.TokenCard("1/1 green Squirrel"), "Squirrel", 3},
		{effects.TokenCard("1/1 green Elf Warrior"), "Elf Warrior", 2},
		// A noncreature token (seed 14410500, turn 8, beside Jadar's
		// Zombie): its toughness of 0 is no creature's.
		{effects.BloodToken(), "Blood", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me := t9883HazelTable(t, c.template, t9883Badger)
			hand := me.Hand.Size()
			if effectstest.OpenPickTarget(g) {
				effectstest.AnswerFirstPickTarget(t, g)
			}
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := effectstest.TokensNamedControlledBy(g, c.name, me.ID); n != c.want {
				t.Errorf("%d %s tokens, want %d (the first and Hazel's copies)", n, c.name, c.want)
			}
			if n := effectstest.TokensNamedControlledBy(g, "Saproling", me.ID); n != 1 {
				t.Errorf("%d Saprolings, want the Badger's 1", n)
			}
			if me.Hand.Size() != hand+1 {
				t.Errorf("hand %d → %d, want the monarch's draw", hand, me.Hand.Size())
			}
		})
	}
}

// The copies' entry is still read: Soul's Attendant's "you may" watches
// them enter, so the batch asks.
func TestHazelBesideSoulWardenStillAsks9883(t *testing.T) {
	// The Attendant goes in after the first Squirrel, so its "you may"
	// for that token doesn't hold the table before the end step.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Card", "Creature — Bear")
		}
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Hazel of the Rootbloom", "Legendary Creature — Squirrel Druid", effectstest.OracleByName("Hazel of the Rootbloom"), false)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 green Squirrel"), 1); err != nil {
			t.Fatalf("the token: %v", err)
		}
	})
	effectstest.PushCatalogPermanent(g, me.ID, "Soul's Attendant", "Creature — Human Cleric", effectstest.B07SoulsAttendantOracle, false)
	g.Monarch = me.ID
	effectstest.AdvanceToEndStep(t, g)
	if effectstest.OpenPickTarget(g) {
		effectstest.AnswerFirstPickTarget(t, g)
	}
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt: Soul's Attendant's \"you may\" watches the copies enter")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Fatalf("it asks only because Hazel has no footprint: %q", ch.TriggerOrderWhy)
	}
}

// #9791 (trig195): Soul Warden's fixed gain for each of Hazel's two Squirrel
// copies is read as more items of the batch, and commutes with the monarch's
// draw, so no order can show: no prompt, two life, three Squirrels, one card.
func TestHazelBesideSoulWardenDoesNotAsk9791(t *testing.T) {
	g, me := t9883HazelTable(t, effects.TokenCard("1/1 green Squirrel"),
		[3]string{"Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle})
	life, hand := me.Life, me.Hand.Size()
	if effectstest.OpenPickTarget(g) {
		effectstest.AnswerFirstPickTarget(t, g)
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.TokensNamedControlledBy(g, "Squirrel", me.ID); n != 3 {
		t.Errorf("%d Squirrels, want the first and Hazel's two copies", n)
	}
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want Soul Warden's 1 for each copy", life, me.Life)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want the monarch's draw", hand, me.Hand.Size())
	}
}
