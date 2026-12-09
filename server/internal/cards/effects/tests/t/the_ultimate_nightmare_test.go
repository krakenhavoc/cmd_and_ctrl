package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const ultimateNightmareOracle = "9adc9df1-bab0-4458-9453-7028f23693b8"

func TestTheUltimateNightmareRegistered(t *testing.T) {
	effectstest.StdRegisteredFull(t, ultimateNightmareOracle, "The Ultimate Nightmare of Wizards of the Coast® Customer Service")
}

// ultimateNightmareTable is seat 0 in its main phase holding the card.
func ultimateNightmareTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.HandCardFull(me, "The Ultimate Nightmare of Wizards of the Coast® Customer Service", "Sorcery", "{X}{Y}{Z}{R}{R}", ultimateNightmareOracle, []string{"R"})
	return g, me, id
}

// Off the stack {Y} and {Z} are 0, like {X}: its mana value is 2, and its
// {Z} is a variable, not rainbow mana.
func TestTheUltimateNightmareCostParse(t *testing.T) {
	cost, err := game.ParseCost("{X}{Y}{Z}{R}{R}")
	if err != nil {
		t.Fatal(err)
	}
	if cost.ManaValue() != 2 || cost.XSlots != 1 || cost.VarSlots != 2 || len(cost.Required) != 2 {
		t.Errorf("parsed %+v: want mana value 2, one X, two variables, {R}{R}", cost)
	}
	rainbow, err := game.ParseCost("{3}{Z}")
	if err != nil || rainbow.VarSlots != 0 || len(rainbow.Required) != 1 || !rainbow.Required[0].Rainbow {
		t.Errorf("{3}{Z} without {Y}: %+v %v, want rainbow mana", rainbow, err)
	}
}

// X = 2, two target creatures (Y = 2) and one target player (Z = 1): the
// cast costs 2 + 2 + 1 + {R}{R} = 7, its mana value on the stack is 7, and
// each target is dealt 2 damage.
func TestTheUltimateNightmareDamagesEachTargetAndPaysForTheCounts(t *testing.T) {
	g, me, id := ultimateNightmareTable(t)
	opp := g.Seats[1]
	a := effectstest.B27Push(g, opp.ID, "Bear A", "Creature — Bear", "", "{1}{G}", 2, 3, "G")
	b := effectstest.B27Push(g, opp.ID, "Bear B", "Creature — Bear", "", "{1}{G}", 2, 3, "G")
	targets := []game.TargetRef{
		{Kind: game.TargetCard, ID: a, Slot: 0},
		{Kind: game.TargetCard, ID: b, Slot: 0},
		{Kind: game.TargetPlayer, ID: opp.ID, Slot: 1},
	}
	effectstest.FloatMana(t, g, me, "{R}{R}{R}{R}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Targets: targets}); err == nil {
		t.Fatal("six mana cannot pay X=2, Y=2, Z=1 and {R}{R}")
	}
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Targets: targets}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatal("the spell should be on the stack")
		}
		if mv, _ := g.ManaValueForEffect(c); mv != 7 {
			t.Errorf("mana value on the stack %d, want 7 (X+Y+Z+2)", mv)
		}
	})
	life := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		for _, bear := range []uuid.UUID{a, b} {
			c, ok := effectstest.BattlefieldCard(g, bear)
			if !ok || c.DamageMarked != 2 {
				t.Errorf("bear %v: damage %d, want 2", bear, c.DamageMarked)
			}
		}
	})
	if opp.Life != life-2 {
		t.Errorf("player life %d, want %d", opp.Life, life-2)
	}
}

// No targets is Y = Z = 0: the cast costs X + {R}{R}.
func TestTheUltimateNightmareWithNoTargets(t *testing.T) {
	g, me, id := ultimateNightmareTable(t)
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 1}); err != nil {
		t.Fatalf("cast with Y = Z = 0: %v", err)
	}
}
