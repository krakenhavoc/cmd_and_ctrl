package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP7 batch f087 (#6479): Jon Irenicus, the two Klements and the three
// Lulus. Imoen, Honorable / Occult / Wily / Wise Trickster were already on
// develop (the specialize family).

const (
	f087Jon           = "14c344f3-8745-43ee-98da-3f28ba35ea96"
	f087KlementNature = "dd1960ae-7e67-42aa-a2eb-59205126aa11"
	f087KlementTempst = "7108939e-521f-4a1a-b148-d83e38708a6a"
	f087LuluCurious   = "34524530-250e-4fab-b363-d2176d0061e0"
	f087LuluHelpful   = "49f6e521-0624-4906-b88d-8a52d625e541"
	f087LuluInspiring = "3695c512-3dc3-4a3d-8eae-33914c0c79db"
)

func TestF087EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f087Jon:           "Jon Irenicus, the Exile",
		f087KlementNature: "Klement, Nature Acolyte",
		f087KlementTempst: "Klement, Tempest Acolyte",
		f087LuluCurious:   "Lulu, Curious Hollyphant",
		f087LuluHelpful:   "Lulu, Helpful Hollyphant",
		f087LuluInspiring: "Lulu, Inspiring Hollyphant",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF087PrintedKeywords(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		keywords     []string
	}{
		{"Klement, Tempest Acolyte", f087KlementTempst, []string{"double strike"}},
		{"Lulu, Curious Hollyphant", f087LuluCurious, []string{"flying"}},
		{"Lulu, Helpful Hollyphant", f087LuluHelpful, []string{"flying"}},
		{"Lulu, Inspiring Hollyphant", f087LuluInspiring, []string{"flying"}},
	} {
		g := effectstest.NewCatalogGame(t)
		id := effectstest.B12Push(g, g.Seats[0].ID, c.name, "Legendary Creature — Test", c.oracle, 2, 4)
		effectstest.AssertKeywords(t, g, id, c.keywords...)
	}
}

func f087Flyer(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bird", Power: 1, Toughness: 1,
		Owner: owner, Controller: owner, Keywords: []string{"flying"},
	})
}

// f087AttackWithFlyers puts a Lulu on the battlefield, attacks with `n` flyers
// and a ground creature and the Lulu itself, and settles the trigger.
func f087AttackWithFlyers(t *testing.T, g *game.Game, oracle, name string, n int) (lulu uuid.UUID, flyers []uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	lulu = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Legendary Creature — Elephant Angel", OracleID: oracle,
		Power: 2, Toughness: 4, Owner: me.ID, Controller: me.ID, Keywords: []string{"flying"},
	})
	for i := 0; i < n; i++ {
		flyers = append(flyers, f087Flyer(g, me.ID, "Flyer"))
	}
	ground := effectstest.B12Creature(g, me.ID, "Ground Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range append([]uuid.UUID{lulu, ground}, flyers...) {
		if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	return lulu, flyers
}

func TestF087LuluHelpfulGainsTwiceThatMuchLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	life := me.Life
	f087AttackWithFlyers(t, g, f087LuluHelpful, "Lulu, Helpful Hollyphant", 3)
	effectstest.PassPriorityAroundTable(t, g)
	// The trigger counts the three other flyers, not Lulu herself, and fires once.
	if me.Life != life+6 {
		t.Errorf("life %d, want %d (twice three other flyers)", me.Life, life+6)
	}
}

func TestF087LuluDoesNotTriggerWithoutOtherFlyers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	life := me.Life
	f087AttackWithFlyers(t, g, f087LuluHelpful, "Lulu, Helpful Hollyphant", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("life %d, want %d: Lulu attacking with a ground creature is not an attack with other flyers", me.Life, life)
	}
}

func TestF087LuluCuriousDrawsThatManyThenDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	f087AttackWithFlyers(t, g, f087LuluCurious, "Lulu, Curious Hollyphant", 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+2 {
		t.Errorf("hand %d, want %d (two drawn before the discard)", got, hand+2)
	}
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("no discard prompt")
	}
	effectstest.DiscardFromHand(t, g, me.ID)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d after the discard, want %d", got, hand+1)
	}
}

func TestF087LuluInspiringMakesThatManyTappedAttackingSoldiers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f087AttackWithFlyers(t, g, f087LuluInspiring, "Lulu, Inspiring Hollyphant", 2)
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	soldiers := effectstest.B33AttackingTokensNamed(g, me.ID, opp.ID, "Soldier")
	if len(soldiers) != 2 {
		t.Fatalf("%d Soldiers attacking, want 2 (one for each other flyer)", len(soldiers))
	}
	for _, id := range soldiers {
		c := effectstest.BattlefieldCardCopy(t, g, id)
		if !c.Tapped || !c.IsToken() {
			t.Errorf("Soldier: tapped %v, token %v; want a tapped token", c.Tapped, c.IsToken())
		}
	}
}

func TestF087KlementNatureLeavesAnOx(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	klement := effectstest.B12Push(g, me.ID, "Klement, Nature Acolyte", "Legendary Creature — Tiefling Cleric", f087KlementNature, 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Doom Blade", "Instant", effectstest.DoomBladeOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: klement}})
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Ox" && c.IsToken() && c.Controller == me.ID {
				n++
				if c.Power != 4 || c.Toughness != 4 {
					t.Errorf("Ox is %d/%d, want 4/4", c.Power, c.Toughness)
				}
			}
		}
	})
	if n != 1 {
		t.Errorf("%d Ox tokens, want 1", n)
	}
}

func TestF087KlementTempestReflectsTheDamageItWasDealt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	klement := effectstest.B12Push(g, me.ID, "Klement, Tempest Acolyte", "Legendary Creature — Tiefling Cleric", f087KlementTempst, 2, 8)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: klement}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d (the 3 damage Klement was dealt)", opp.Life, life-3)
	}
}

func f087PushJon(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.B12Push(g, g.Seats[0].ID, "Jon Irenicus, the Exile", "Legendary Creature — Elf Wizard", f087Jon, 3, 5)
}

func TestF087JonDrawsWhenMyLibraryIsLarger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f087PushJon(t, g)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	for opp.Library.Size() >= me.Library.Size() {
		opp.Library.Cards = opp.Library.Cards[1:]
	}
	hand := me.Hand.Size()
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
}

func TestF087JonMillsEachOpponentOtherwise(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f087PushJon(t, g)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	// Equal libraries are not "more": the otherwise branch.
	for me.Library.Size() > opp.Library.Size() {
		me.Library.Cards = me.Library.Cards[1:]
	}
	for opp.Library.Size() > me.Library.Size() {
		opp.Library.Cards = opp.Library.Cards[1:]
	}
	hand := me.Hand.Size()
	libs := map[uuid.UUID]int{}
	for _, p := range g.Seats[1:] {
		libs[p.ID] = p.Library.Size()
	}
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d: equal libraries do not draw", me.Hand.Size(), hand)
	}
	for _, p := range g.Seats[1:] {
		want := libs[p.ID] - 5
		if want < 0 {
			want = 0
		}
		if p.Library.Size() != want {
			t.Errorf("%s library %d, want %d (each opponent mills five)", p.Name, p.Library.Size(), want)
		}
	}
}
