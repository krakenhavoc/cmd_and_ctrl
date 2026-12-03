package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f040_cards_test.go — gap7 batch f040 (S82, #6479), Mystery Booster 2
// playtest cards. Each test plays the real catalog entry.

func f040Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func f040Active(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

func f040Opp(g *game.Game) *game.Player { return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)] }

const (
	f040IsleOracle    = "02b91673-48f0-44ad-b7dd-5ee81affbd67"
	f040KhodOracle    = "577e85a9-a24c-44f9-99dc-0a0533f5b032"
	f040KrosanOracle  = "6121d856-2dc9-4a43-b2b3-16af889eaa1f"
	f040LanternOracle = "5255bad8-23a8-4ec5-860f-b44ca88a5536"
	f040LearnerOracle = "9af031ca-2aef-4c11-982d-83c463615bf1"
	f040ColtOracle    = "93bc4e17-bd0e-4516-af6f-09a25712a323"
)

func TestF040LanternOfUndersightDrawsFromTheBottom(t *testing.T) {
	f040Full(t, f040LanternOracle, "Lantern of Undersight")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f040Active(g)
	effectstest.SeedLibrary(me, "Top", "Middle", "Bottom")
	top := effectstest.LibraryTopIDs(me, 1)[0]
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !me.Hand.Contains(top) {
		t.Fatal("without the Lantern the top card is not drawn")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Lantern of Undersight", "Artifact", f040LanternOracle, false)
	top = effectstest.LibraryTopIDs(me, 1)[0]
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Hand.Contains(top) {
		t.Error("with the Lantern the top card was drawn")
	}
}

func TestF040KhodMakesEveryLandAnIslandAndPumpsItsTribes(t *testing.T) {
	f040Full(t, f040KhodOracle, "Khod, Etlan Shiis Envoy")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f040Active(g), f040Opp(g)
	mine := effectstest.B12Creature(g, me.ID, "Merfolk Friend", "Creature — Merfolk", 1, 1)
	cephalid := effectstest.B12Creature(g, me.ID, "Cephalid Friend", "Creature — Cephalid", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Merfolk", "Creature — Merfolk", 1, 1)
	forest := effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	khod := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Khod, Etlan Shiis Envoy",
		TypeLine: "Legendary Creature — Homarid Warrior", OracleID: f040KhodOracle, Power: 2, Toughness: 3, Owner: me.ID, Controller: me.ID})
	if c := effectstest.BattlefieldCardCopy(t, g, forest); !c.HasSubtype("Island") || !c.HasSubtype("Forest") {
		t.Errorf("an opponent's Forest is %q, want an Island in addition", c.TypeLine)
	}
	for name, want := range map[string]struct {
		id uuid.UUID
		p  int
	}{"Merfolk": {mine, 2}, "Cephalid": {cephalid, 2}, "Bear": {bear, 1}, "their Merfolk": {theirs, 1}, "Khod itself": {khod, 2}} {
		if p, _ := effectstest.PtOf(t, g, want.id); p != want.p {
			t.Errorf("%s has power %d, want %d", name, p, want.p)
		}
	}
}

func TestF040JasconianIsleEntersTappedIsBlueAndStaysTappedUnlessPaid(t *testing.T) {
	f040Full(t, f040IsleOracle, "Jasconian Isle")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f040Active(g)
	seat := g.Turn.ActiveSeat
	isle := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Jasconian Isle", TypeLine: "Land Creature — Island Fish",
		OracleID: f040IsleOracle, Power: 3, Toughness: 4})
	if !effectstest.IsTapped(g, isle) {
		t.Fatal("it entered untapped")
	}
	c := effectstest.BattlefieldCardCopy(t, g, isle)
	if !c.HasColor("U") || !c.IsLand() || !c.IsCreature() {
		t.Errorf("it is %q with colours %v, want a blue land creature", c.TypeLine, c.Colors)
	}
	// Its controller's next untap step leaves it tapped; the upkeep offers {U}{U}.
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	if !effectstest.IsTapped(g, isle) {
		t.Fatal("it untapped in the untap step")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, isle) {
		t.Error("it untapped without paying")
	}
}

func TestF040LightningColtIsCastAtInstantSpeedAndShocksOnEntering(t *testing.T) {
	f040Full(t, f040ColtOracle, "Lightning Colt")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f040Active(g), f040Opp(g)
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.FloatForTest(g, me, "CCCRR")
	id := effectstest.HandCardOf(g, me, "Lightning Colt", "Instant Creature — Horse", "{3}{R}{R}", f040ColtOracle)
	life := opp.Life
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast on an opponent's upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, id) {
		t.Fatal("the Colt did not enter the battlefield")
	}
	if opp.Life != life-3 {
		t.Errorf("life %d -> %d, want -3", life, opp.Life)
	}
}

func TestF040KrosanAdaptationPumpsAndGivesVigilanceAndStormCopies(t *testing.T) {
	f040Full(t, f040KrosanOracle, "Krosan Adaptation")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f040Active(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Enchant(t, g, "Krosan Adaptation", f040KrosanOracle, bear)
	if p, _ := effectstest.PtOf(t, g, bear); p != 3 {
		t.Errorf("power %d, want 3", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "vigilance") {
		t.Error("no vigilance")
	}
	// Storm: the first Aura and the spell below were cast before it, so two copies.
	effectstest.CastCatalogSpell(t, g, "Gorilla Cast", "Instant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	other := effectstest.B12Creature(g, me.ID, "Second Bear", "Creature — Bear", 2, 2)
	id := effectstest.HandCardOf(g, me, "Krosan Adaptation", "Enchantment — Aura", "{G}", f040KrosanOracle)
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(other)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for i := 0; i < 8 && g.Stack.Size() > 0; i++ {
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickTriggerTarget(t, g, me.ID, other)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, _ := effectstest.PtOf(t, g, other); p != 5 {
		t.Errorf("the second Bear has power %d, want 5 (the Aura and two storm copies: two spells were cast before it)", p)
	}
}

func TestF040LearnedLearnerDrawsOnlyWithAMaximumHandSizeOtherThanSeven(t *testing.T) {
	f040Full(t, f040LearnerOracle, "Learned Learner")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f040Active(g)
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Learned Learner",
		TypeLine: "Creature — Cephalid Wizard", OracleID: f040LearnerOracle, Power: 0, Toughness: 3, Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("it drew with a maximum hand size of seven")
	}
	g.WithWriteLock(func() {
		if err := g.SetMaxHandSizeForEffect(me.ID, 3); err != nil {
			t.Fatalf("set hand size: %v", err)
		}
	})
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with a maximum hand size of three: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want one card drawn", hand, me.Hand.Size())
	}
}
