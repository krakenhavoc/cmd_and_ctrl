package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d047_test.go — gap batch d047 (S82 OLD, #5610). Every card is the real
// catalog entry played through the engine.

const (
	d047Echoes    = "369e90e5-a31b-49cc-b594-8a853f244be1"
	d047Ogre      = "8efcd591-c576-4d25-9670-578c5e3263a1"
	d047Charm     = "46aa8dca-2a7d-4bff-9323-5f6933ca95f2"
	d047Dreamer   = "5c679c43-5990-4dcf-a36e-865c17bdea32"
	d047Mask      = "bbb2ac2e-de5c-441a-9707-5ced64df43a6"
	d047Mutant    = "0f4350e2-48c7-4d2b-9384-4864232756ad"
	d047Shrieker  = "50fe31e9-473e-4d2f-b1b5-3eef3c7bb0e6"
	d047Skyreaver = "6a291cf5-13cc-4e04-a565-f36650fbe5a1"
	d047Stalker   = "0f9c4b56-7ad7-4262-8079-3eee5f0cdd3b"
	d047Wall      = "02c4abd0-9a68-4a85-954b-3f64666c1f8d"
)

func TestS82OldD047EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d047Echoes: "Mana Echoes", d047Ogre: "Menacing Ogre", d047Charm: "Misery Charm",
		d047Dreamer: "Mistform Dreamer", d047Mask: "Mistform Mask", d047Mutant: "Mistform Mutant",
		d047Shrieker: "Mistform Shrieker", d047Skyreaver: "Mistform Skyreaver", d047Stalker: "Mistform Stalker",
		d047Wall: "Mistform Wall",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

// d047Type is the creature types of a permanent through the layered view.
func d047Type(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	return effectstest.LayeredCard(t, g, id)
}

func TestS82OldD047MistformCreaturesBecomeTheChosenType(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		p, tough               int
	}{
		{"Mistform Dreamer", "Creature — Illusion", d047Dreamer, 2, 1},
		{"Mistform Skyreaver", "Creature — Illusion", d047Skyreaver, 6, 6},
		{"Mistform Shrieker", "Creature — Illusion", d047Shrieker, 3, 3},
		{"Mistform Stalker", "Creature — Illusion", d047Stalker, 1, 1},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, tc.p, tc.tough)
		effectstest.ApaMana(me, "C")
		effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
		effectstest.PassPriorityAroundTable(t, g)
		c := d047Type(t, g, id)
		if !c.HasSubtypeWord("Goblin") || c.HasSubtypeWord("Illusion") {
			t.Errorf("%s: type line %q, want Goblin and no longer Illusion", tc.name, c.TypeLine)
		}
	}
}

func TestS82OldD047MistformCardsKeepTheirPrintedKeywordsAndMorph(t *testing.T) {
	for _, tc := range []struct {
		oracle string
		flying bool
		morph  string
	}{
		{d047Dreamer, true, ""}, {d047Skyreaver, true, ""}, {d047Shrieker, true, "{3}{U}{U}"},
	} {
		g := effectstest.NewCatalogGame(t)
		id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Mistform", "Creature — Illusion", tc.oracle, false)
		if got := effectstest.HasEffectiveKeyword(t, g, id, "flying"); got != tc.flying {
			t.Errorf("%s: flying=%v, want %v", tc.oracle, got, tc.flying)
		}
		if tc.morph == "" {
			continue
		}
		spec, _ := effects.Lookup(tc.oracle)
		found := false
		for _, ac := range spec.AlternativeCosts {
			if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == tc.morph && ac.ManaCost == "{3}" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no Morph %s", spec.Name, tc.morph)
		}
	}
}

func TestS82OldD047MistformStalkerPumpsAndGainsFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Mistform Stalker", "Creature — Illusion", d047Stalker, 1, 1)
	effectstest.ApaMana(me, "C", "C", "U", "U")
	effectstest.B16Activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if p, to := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 3 || to != 3 {
		t.Errorf("%d/%d, want 3/3", p, to)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
		t.Error("no flying")
	}
}

func TestS82OldD047MistformWallHasDefenderOnlyWhileItIsAWall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanent(g, me.ID, "Mistform Wall", "Creature — Illusion Wall", d047Wall, false)
	if !effectstest.HasEffectiveKeyword(t, g, id, "defender") {
		t.Fatal("a Wall has no defender")
	}
	effectstest.ApaMana(me, "C")
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasEffectiveKeyword(t, g, id, "defender") {
		t.Error("a Goblin Mistform Wall still has defender")
	}
	effectstest.ApaMana(me, "C")
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Wall")
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, id, "defender") {
		t.Error("named a Wall again, it has no defender")
	}
}

func TestS82OldD047MistformMutantMakesTargetTheTypeButNeverAWall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mutant := effectstest.B12Push(g, me.ID, "Mistform Mutant", "Creature — Illusion Mutant", d047Mutant, 3, 4)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaMana(me, "C", "U")
	effectstest.B16Activate(t, g, me.ID, mutant, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceCreatureType); c == nil || len(c.ExcludedTypes) == 0 || c.ExcludedTypes[0] != "Wall" {
		t.Fatalf("no creature-type prompt excluding Wall: %+v", c)
	}
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	if c := d047Type(t, g, bear); !c.HasSubtypeWord("Elf") || c.HasSubtypeWord("Bear") {
		t.Errorf("type line %q, want Elf and not Bear", c.TypeLine)
	}
}

func TestS82OldD047MistformMaskChangesTheEnchantedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	mask := effectstest.AuraCast(t, g, "Mistform Mask", d047Mask, bear)
	effectstest.ApaMana(me, "C")
	effectstest.B16Activate(t, g, me.ID, mask, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Zombie")
	effectstest.PassPriorityAroundTable(t, g)
	if c := d047Type(t, g, bear); !c.HasSubtypeWord("Zombie") || c.HasSubtypeWord("Bear") {
		t.Errorf("type line %q, want Zombie and not Bear", c.TypeLine)
	}
}

func TestS82OldD047ManaEchoesAddsOneColorlessPerCreatureSharingATypeWithTheOneThatEntered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Mana Echoes", "Enchantment", d047Echoes, false)
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, me.ID, "Elf B", "Creature — Elf Druid", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Elf", "Creature — Elf", 1, 1)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.EnterFromHand(t, g, me.ID, "Elf C", "Creature — Elf Shaman", "")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PoolSize(g, me.ID); got != 3 {
		t.Errorf("added %d mana, want 3 (Elf A, Elf B and the new Elf C)", got)
	}
}

func TestS82OldD047ManaEchoesMayBeDeclinedAndIgnoresAnUnrelatedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Mana Echoes", "Enchantment", d047Echoes, false)
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf Warrior", 1, 1)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.EnterFromHand(t, g, me.ID, "Elf C", "Creature — Elf Shaman", "")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PoolSize(g, me.ID); got != 0 {
		t.Errorf("declined but added %d mana", got)
	}
}

func TestS82OldD047MiseryCharmModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cleric := effectstest.B12Creature(g, opp.ID, "Cleric", "Creature — Human Cleric", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	// A non-Cleric is not a legal target of mode 0.
	if effectstest.B03CastRefused(t, g, "Misery Charm", "Instant", d047Charm, game.CastSpellParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardRefs(bear)}) == false {
		t.Error("a Bear was accepted as a Cleric")
	}
	effectstest.P1g3CastModal(t, g, "Misery Charm", "Instant", d047Charm, []int{0}, effectstest.PbCard(cleric))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(cleric) {
		t.Error("the Cleric survived")
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.P1g3CastModal(t, g, "Misery Charm", "Instant", d047Charm, []int{2}, effectstest.PbPlayer(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("life %d, want %d", got, life-2)
	}
	_ = me
}

func TestS82OldD047MiseryCharmReturnsAClericCardFromYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Dead Cleric", TypeLine: "Creature — Human Cleric", Owner: me.ID, Controller: me.ID})
	effectstest.P1g3CastModal(t, g, "Misery Charm", "Instant", d047Charm, []int{1}, effectstest.PbCard(id))
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) || me.Graveyard.Contains(id) {
		t.Error("the Cleric card did not return to hand")
	}
}

func TestS82OldD047MenacingOgreHighestNumberLosesLifeAndYouGetCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	b, c, d := g.Seats[1], g.Seats[2], g.Seats[3]
	effectstest.AdvanceToMain(t, g)
	life := map[uuid.UUID]int{me.ID: me.Life, b.ID: b.Life, c.ID: c.Life, d.ID: d.Life}
	ogre := effectstest.EnterFromHand(t, g, me.ID, "Menacing Ogre", "Creature — Ogre", d047Ogre)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 3)
	effectstest.AnswerNumber(t, g, b.ID, 1)
	effectstest.AnswerNumber(t, g, c.ID, 3)
	effectstest.AnswerNumber(t, g, d.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for p, want := range map[*game.Player]int{me: 3, b: 0, c: 3, d: 0} {
		if got := life[p.ID] - p.Life; got != want {
			t.Errorf("%s lost %d life, want %d", p.Name, got, want)
		}
	}
	if got := effectstest.ApbCounters(g, ogre, game.CounterPlusOne); got != 2 {
		t.Errorf("the Ogre has %d +1/+1 counters, want 2", got)
	}
}

func TestS82OldD047MenacingOgreNoCountersWhenYouAreNotTheHighest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	b := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ogre := effectstest.EnterFromHand(t, g, me.ID, "Menacing Ogre", "Creature — Ogre", d047Ogre)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 1)
	effectstest.AnswerNumber(t, g, b.ID, 4)
	effectstest.AnswerNumber(t, g, g.Seats[2].ID, 0)
	effectstest.AnswerNumber(t, g, g.Seats[3].ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ApbCounters(g, ogre, game.CounterPlusOne); got != 0 {
		t.Errorf("the Ogre has %d counters, want none", got)
	}
	if b.Life != 36 {
		t.Errorf("the highest lost %d, want 4", 40-b.Life)
	}
}
