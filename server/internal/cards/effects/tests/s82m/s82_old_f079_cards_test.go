package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f079_cards_test.go — gap7 batch f079 (S82, #6479), Unknown Event
// cards. Each test plays the real catalog entry.

const (
	f079ThrosCharm = "eb479236-e08f-4b9d-be21-dea3e2be4e15"
	f079Helmet     = "fd254cdd-746b-4b03-ac82-76b6d8525470"
	f079Tragda     = "f4fd0f03-dc91-4bf8-96bc-8e2233223a48"
)

func f079Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func f079Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestF079TherosCharmTutorsAnEnchantment(t *testing.T) {
	f079Full(t, f079ThrosCharm, "Theros Charm")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f079Seats(g)
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Wanted Aura", TypeLine: "Enchantment — Aura"},
		game.Card{Name: "Wrong", TypeLine: "Creature — Bear"},
	)
	effectstest.CastModal(t, g, "Theros Charm", "Instant", f079ThrosCharm, []int{0}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Wrong") != uuid.Nil {
		t.Error("the search offered a non-enchantment")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Wanted Aura")
	if !effectstest.B02bHandHasNamed(me, "Wanted Aura") {
		t.Error("the enchantment did not reach the hand")
	}
}

func TestF079TherosCharmExilesAnArtifactOrEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	_, opp := f079Seats(g)
	rock := effectstest.SeedPermanentFor(g, opp.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastModal(t, g, "Theros Charm", "Instant", f079ThrosCharm, []int{1}, []game.TargetRef{{Kind: game.TargetCard, ID: rock, Mode: 0}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact is still on the battlefield")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("an untargeted creature left")
	}
	if _, err := effectstest.CastModalErr(t, g, "Theros Charm", "Instant", f079ThrosCharm, []int{1}, []game.TargetRef{{Kind: game.TargetCard, ID: bear, Mode: 0}}); err == nil {
		t.Error("a creature was a legal target for the exile bullet")
	}
}

func TestF079TherosCharmDestroysOnlyAPowerFourCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	_, opp := f079Seats(g)
	small := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	if _, err := effectstest.CastModalErr(t, g, "Theros Charm", "Instant", f079ThrosCharm, []int{2}, []game.TargetRef{{Kind: game.TargetCard, ID: small, Mode: 0}}); err == nil {
		t.Error("a power 3 creature was a legal target")
	}
	effectstest.CastModal(t, g, "Theros Charm", "Instant", f079ThrosCharm, []int{2}, []game.TargetRef{{Kind: game.TargetCard, ID: big, Mode: 0}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(big) {
		t.Error("the power 4 creature survived")
	}
	if !g.Battlefield.Contains(small) {
		t.Error("the power 3 creature died")
	}
}

func TestF079ToeBreakingHelmetPumpsAndBreaksToes(t *testing.T) {
	f079Full(t, f079Helmet, "Toe-Breaking Helmet")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f079Seats(g)
	helmet := effectstest.PushCatalogPermanent(g, me.ID, "Toe-Breaking Helmet", "Artifact — Equipment", f079Helmet, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	const sac, equip = 0, 1
	// Equip {1} gives +1/+1.
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, helmet, equip, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("equipped Bear is %d/%d, want 3/3", p, tough)
	}
	// {2}, {T}, sacrifice: two -1/-1 counters on target creature.
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, helmet, sac, game.ActivateAbilityParams{Targets: effectstest.CardRefs(victim), Strict: true}); err != nil {
		t.Fatalf("sacrifice ability: %v", err)
	}
	if g.Battlefield.Contains(helmet) {
		t.Error("the sacrifice is a cost: the helmet should already be gone")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, victim, game.CounterMinusOne); n != 2 {
		t.Errorf("%d -1/-1 counters on the target, want 2", n)
	}
	if p, tough := effectstest.PtOf(t, g, victim); p != 1 || tough != 1 {
		t.Errorf("target is %d/%d, want 1/1", p, tough)
	}
}

func TestF079ToeBreakingHelmetIsSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f079Seats(g)
	helmet := effectstest.PushCatalogPermanent(g, me.ID, "Toe-Breaking Helmet", "Artifact — Equipment", f079Helmet, false)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	// With a spell on the stack the sorcery-speed ability is refused.
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", "4457ed35-7c10-48c8-9776-456485fdf070", []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	if err := g.ActivateCatalogAbility(me.ID, helmet, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(victim), Strict: true}); err == nil {
		t.Fatal("the sacrifice ability was activated with a spell on the stack")
	}
	if !g.Battlefield.Contains(helmet) {
		t.Error("the helmet was sacrificed for a refused activation")
	}
}

func TestF079TragdaGrowsOnEveryLandCardPutIntoAGraveyard(t *testing.T) {
	f079Full(t, f079Tragda, "Tragda, the Burner")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f079Seats(g)
	tragda := effectstest.PushCatalogPermanent(g, me.ID, "Tragda, the Burner", "Legendary Creature — Dragon Human", f079Tragda, false)
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
	for _, land := range []struct {
		id    uuid.UUID
		owner *game.Player
	}{{mine, me}, {theirs, opp}} {
		before := effectstest.CountersOn(g, tragda, game.CounterPlusOne)
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: land.owner.ID}, land.id); err != nil {
			t.Fatalf("move: %v", err)
		}
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CountersOn(g, tragda, game.CounterPlusOne); got != before+2 {
			t.Errorf("counters %d -> %d, want +2", before, got)
		}
	}
	// A land card milled from the library and one discarded from the hand count
	// too, through the engine's own mill and discard (one trigger each).
	for _, route := range []string{"mill", "discard"} {
		id := uuid.New()
		c := game.Card{InstanceID: id, Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: me.ID, Controller: me.ID}
		before := effectstest.CountersOn(g, tragda, game.CounterPlusOne)
		var err error
		if route == "mill" {
			me.Library.PushTop(c)
			err = g.MillNForEffect(me.ID, 1)
		} else {
			me.Hand.PushTop(c)
			err = g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{id}, tragda, game.KeyedTail{})
		}
		if err != nil {
			t.Fatalf("%s: %v", route, err)
		}
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CountersOn(g, tragda, game.CounterPlusOne); got != before+2 {
			t.Errorf("%s: counters %d -> %d, want +2", route, before, got)
		}
	}
	// A nonland card does not trigger it.
	before := effectstest.CountersOn(g, tragda, game.CounterPlusOne)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, opp.ID, bear)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, tragda, game.CounterPlusOne); got != before {
		t.Errorf("a creature dying moved the counters %d -> %d", before, got)
	}
}

func TestF079TragdaAttackBurnsAVillageOrThePeasants(t *testing.T) {
	for _, mode := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		tragda := effectstest.B12Push(g, me.ID, "Tragda, the Burner", "Legendary Creature — Dragon Human", f079Tragda, 6, 6)
		land := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(tragda, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		effectstest.LockInAttacks(t, g)
		c := effectstest.ModePickChoiceFor(g, me.ID)
		if c == nil {
			t.Fatal("no mode prompt on attack")
		}
		effectstest.AnswerMode(t, g, c, me.ID, mode)
		if mode == 0 {
			effectstest.PickCard(t, g, me.ID, land)
		} else {
			effectstest.PickCard(t, g, me.ID, bear)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if mode == 0 && (g.Battlefield.Contains(land) || !g.Battlefield.Contains(bear)) {
			t.Error("Burn the village: want the land destroyed and the Bear untouched")
		}
		if mode == 1 && (!g.Battlefield.Contains(land) || g.Battlefield.Contains(bear)) {
			t.Error("Burn the peasants: want the Bear dead and the land untouched")
		}
	}
}
