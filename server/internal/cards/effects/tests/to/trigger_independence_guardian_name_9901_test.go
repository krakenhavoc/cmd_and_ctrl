package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_guardian_name_9901_test.go — #9901 (data146):
// Guardian Project's "if it doesn't have the same name as another creature
// you control or a creature card in your graveyard" was read as a
// whole-board condition, so a draw (seed 14610603 t9, Garruk's Uprising)
// or a token of another name (14611301 t8, Broodmate Tyrant's Dragon)
// beside it asked. It now declares a read of names only: a token named
// like the creature that entered still asks.

const (
	t9901TwinProbe  = "test-9901-twin-token-probe"
	t9901OtherProbe = "test-9901-other-token-probe"
)

func t9901TokenProbe(oracle, name, token string) {
	effects.Register(effects.Spec{
		OracleID: oracle,
		Name:     name,
		Triggered: []game.TriggeredAbility{
			effects.WithEntryNontoken(effects.WithEntryCreature(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && c.IsCreature() && !effects.IsToken(c)
			}, name+" — create a "+token, effects.Do(effects.CreateToken{Template: game.Card{
				Name: token, TypeLine: "Token Creature — Bear", Power: 1, Toughness: 1,
			}, N: 1})), true)),
		},
	})
}

func init() {
	// "Whenever another nontoken creature you control enters, create a 1/1
	// Bear token named Twin Bear": the name of the creature the tests
	// put onto the battlefield.
	t9901TokenProbe(t9901TwinProbe, "Twin Token Probe", "Twin Bear")
	// The same, with a token of another name.
	t9901TokenProbe(t9901OtherProbe, "Other Token Probe", "Other Bear")
}

func TestGuardianProjectDeclaresANameCondition(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Guardian Project"))
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	found := false
	for _, s := range rows[0].Footprint {
		if s.Kind == game.FootprintCondition {
			if s.Cond != game.FootprintCondEnteredNameUnshared {
				t.Errorf("condition %q, want %q", s.Cond, game.FootprintCondEnteredNameUnshared)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("footprint %+v declares no condition", rows[0].Footprint)
	}
}

// t9901Enter puts Guardian Project and the named permanents under me, then
// puts the card c onto the battlefield under me, settles the stack and
// returns the first order prompt and my hand size before and after.
func t9901Enter(t *testing.T, c game.Card, beside ...string) (*game.Game, *game.Player, int, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Guardian Project", "Enchantment", effectstest.OracleByName("Guardian Project"), false)
	for _, o := range beside {
		name, typeLine := "Probe", "Enchantment"
		switch o {
		case effectstest.OracleByName("Garruk's Uprising"):
			name = "Garruk's Uprising"
		case effectstest.OracleByName("Kagemaro, First to Suffer"):
			name, typeLine = "Kagemaro, First to Suffer", "Legendary Creature — Demon Spirit"
		}
		effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, o, false)
	}
	hand := len(me.Hand.Cards)
	effectstest.EnterCard(t, g, me.ID, c)
	first := t8341Settle(t, g)
	return g, me, hand, first
}

// Seed 14610603 t9: Guardian Project's draw beside Garruk's Uprising's,
// for a 4/4 that entered. Two draws, and no name changes, even with a
// static that reads a hand (Kagemaro, First to Suffer's size), which a
// board condition takes a draw to change.
func TestGuardianProjectBesideADrawDoesNotAsk(t *testing.T) {
	for _, kagemaro := range []bool{false, true} {
		name := "plain"
		if kagemaro {
			name = "beside Kagemaro"
		}
		t.Run(name, func(t *testing.T) {
			beside := []string{effectstest.OracleByName("Garruk's Uprising")}
			if kagemaro {
				beside = append(beside, effectstest.OracleByName("Kagemaro, First to Suffer"))
			}
			_, me, hand, first := t9901Enter(t, game.Card{Name: "Twin Bear", TypeLine: "Creature — Bear", Power: 4, Toughness: 4}, beside...)
			if first != nil {
				t.Fatalf("Guardian Project beside Garruk's Uprising asked: %q", first.TriggerOrderWhy)
			}
			if got := len(me.Hand.Cards) - hand; got != 2 {
				t.Errorf("drew %d, want 2", got)
			}
		})
	}
}

// Seed 14611301 t8: Broodmate Tyrant's Dragon beside Guardian Project's
// draw for the Tyrant. The Dragon isn't named Broodmate Tyrant.
func TestGuardianProjectBesideATokenOfAnotherNameDoesNotAsk(t *testing.T) {
	t.Run("Broodmate Tyrant", func(t *testing.T) {
		g, me, hand, first := t9901Enter(t, game.Card{Name: "Broodmate Tyrant", TypeLine: "Creature — Dragon", Power: 5, Toughness: 5,
			OracleID: effectstest.OracleByName("Broodmate Tyrant")})
		if first != nil {
			t.Fatalf("Guardian Project beside Broodmate Tyrant's Dragon asked: %q", first.TriggerOrderWhy)
		}
		if got := len(me.Hand.Cards) - hand; got != 1 {
			t.Errorf("drew %d, want 1", got)
		}
		if n := len(effectstest.BattlefieldIDsNamed(g, "Dragon")); n != 1 {
			t.Errorf("%d Dragons, want 1", n)
		}
	})
	t.Run("a probe's Other Bear", func(t *testing.T) {
		_, me, hand, first := t9901Enter(t, game.Card{Name: "Twin Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, t9901OtherProbe)
		if first != nil {
			t.Fatalf("Guardian Project beside an Other Bear token asked: %q", first.TriggerOrderWhy)
		}
		if got := len(me.Hand.Cards) - hand; got != 1 {
			t.Errorf("drew %d, want 1", got)
		}
	})
}

// A token with the entered creature's name: before the draw it shares the
// name and Guardian Project draws nothing, after it Guardian Project has
// drawn. That still asks.
func TestGuardianProjectStillAsksBesideATokenOfTheSameName(t *testing.T) {
	_, _, _, first := t9901Enter(t, game.Card{Name: "Twin Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, t9901TwinProbe)
	if first == nil {
		t.Fatal("Guardian Project beside a Twin Bear token for a Twin Bear did not ask")
	}
	if !strings.Contains(first.TriggerOrderWhy, "Guardian Project") {
		t.Errorf("why %q, want it to name Guardian Project", first.TriggerOrderWhy)
	}
}

// #9897 (13902 t11) and #9903 (91008 t12, 91012 t13): Rumbleweed's "other
// creatures you control get +3/+3 and gain trample until end of turn" was
// a closure, so it asked beside Guardian Project's draw for it. It is now
// a declared team pump and trample grant, and Guardian Project's "if"
// reads names, not power. Beside Garruk's Uprising's draw it doesn't ask
// either: the Uprising's "creatures you control have trample" now declares
// that it reads no keyword. Beside Avenger of Zendikar's Plants it still does: a Plant made
// first is pumped, one made after is not.
func TestRumbleweedDeclaresATeamPump(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Rumbleweed"))
	if len(rows) != 1 || len(rows[0].Footprint) != 2 ||
		rows[0].Footprint[0].Kind != game.FootprintPumpEachCreature || rows[0].Footprint[1].Kind != game.FootprintKeywordsOnYourCreatures {
		t.Fatalf("rows %+v, want one declaring a team pump and a keyword grant", rows)
	}
}

func TestRumbleweedBesideADrawDoesNotAsk(t *testing.T) {
	for _, beside := range [][]string{
		nil,
		{effectstest.OracleByName("Garruk's Uprising")},
	} {
		g, me, hand, first := t9901Enter(t, game.Card{Name: "Rumbleweed", TypeLine: "Creature — Elemental", Power: 6, Toughness: 6,
			OracleID: effectstest.OracleByName("Rumbleweed")}, beside...)
		if first != nil {
			t.Fatalf("Rumbleweed beside %d draws asked: %q", len(beside)+1, first.TriggerOrderWhy)
		}
		if got := len(me.Hand.Cards) - hand; got != 1+len(beside) {
			t.Errorf("drew %d, want %d", got, 1+len(beside))
		}
		_ = g
	}
}

func TestRumbleweedPumpsOnlyTheOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	weed := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Rumbleweed", TypeLine: "Creature — Elemental", Power: 6, Toughness: 6,
		OracleID: effectstest.OracleByName("Rumbleweed")})
	t8341Settle(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 5 {
		t.Errorf("Grizzly Bears' power %d, want 5", p)
	}
	if p := effectstest.EffectivePower(t, g, weed); p != 6 {
		t.Errorf("Rumbleweed's power %d, want 6: it pumps the others", p)
	}
	c, _ := g.LookupCardForEffect(bear)
	if !game.HasKeyword(&c, "trample") {
		t.Error("Grizzly Bears has no trample")
	}
}

func TestRumbleweedStillAsksBesideATokenForTheTeam(t *testing.T) {
	_, _, _, first := t9901Enter(t, game.Card{Name: "Rumbleweed", TypeLine: "Creature — Elemental", Power: 6, Toughness: 6,
		OracleID: effectstest.OracleByName("Rumbleweed")}, t9901OtherProbe)
	if first == nil {
		t.Fatal("Rumbleweed beside a Bear token for the team did not ask")
	}
}
