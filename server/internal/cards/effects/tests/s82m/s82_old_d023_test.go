package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d023_test.go — Odyssey, gap batch d023 (#5613).

const (
	oldD023Tribe      = "5dfbcdb4-d2ad-477d-b37d-db4725410b27"
	oldD023Tombfire   = "37feb05b-1f69-4d0d-837c-592461a431e0"
	oldD023Touch      = "791fbaf1-43eb-4555-9275-c4b344f65942"
	oldD023Plague     = "371e8e29-f569-4b23-bae4-cf89e5b09fd3"
	oldD023Tremble    = "0fa0f562-e66f-4630-890a-9a4ae24fd6c0"
	oldD023Twigwalk   = "ee90b4c5-f646-47a9-8aa8-393c86e35536"
	oldD023Unifying   = "77c923ac-98f1-437c-a711-8c265756e53b"
	oldD023Verdant    = "1440ec54-067e-479b-9196-edf84534a04e"
	oldD023Vivify     = "7b58e277-a969-4c7f-8143-ee4f6bd1e3ed"
	oldD023Volcanic   = "dcf3cd72-3c3d-4847-83be-105966b0cd6a"
	oldD023BoltOracle = "4457ed35-7c10-48c8-9776-456485fdf070"
)

func TestOldD023CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD023Tribe: "Tireless Tribe", oldD023Tombfire: "Tombfire", oldD023Touch: "Touch of Invisibility",
		oldD023Plague: "Traveling Plague", oldD023Tremble: "Tremble", oldD023Twigwalk: "Twigwalker",
		oldD023Unifying: "Unifying Theory", oldD023Verdant: "Verdant Succession", oldD023Vivify: "Vivify",
		oldD023Volcanic: "Volcanic Spray",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestOldD023TirelessTribeDiscardsToGetPlusFourToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	tribe := effectstest.PushCatalogPermanent(g, me.ID, "Tireless Tribe", "Creature — Human Nomad", oldD023Tribe, false)
	card := effectstest.RfdHandCard(me, "Spare", "Sorcery", "", "", 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, tribe, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(card) {
		t.Error("the card was not discarded")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, tribe); p != 1 || tough != 5 {
		t.Errorf("got %d/%d, want 1/5", p, tough)
	}
}

func TestOldD023TombfireExilesOnlyFlashbackCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fb := uuid.New()
	plain := uuid.New()
	g.WithWriteLock(func() {
		opp.Graveyard.PushTop(game.Card{InstanceID: fb, Name: "Volcanic Spray", TypeLine: "Sorcery", OracleID: oldD023Volcanic, Owner: opp.ID, Controller: opp.ID})
		opp.Graveyard.PushTop(game.Card{InstanceID: plain, Name: "Plain", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	})
	_ = me
	effectstest.CastCatalogSpell(t, g, "Tombfire", "Sorcery", oldD023Tombfire, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(fb) {
		t.Error("the flashback card stayed")
	}
	if !opp.Graveyard.Contains(plain) {
		t.Error("a card without flashback was exiled")
	}
}

func TestOldD023TouchOfInvisibilityMakesItUnblockableAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Touch of Invisibility", "Sorcery", oldD023Touch, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, bear); err == nil {
		t.Error("the creature was blocked")
	}
}

func TestOldD023TravelingPlaguePutsCountersShrinksAndComesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ox", 4, 4)
	next := effectstest.B12Creature(g, opp.ID, "Next", "Creature — Ox", 4, 4)
	aura := effectstest.AuraCast(t, g, "Traveling Plague", oldD023Plague, victim)
	effectstest.SettleStateBasedActions(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, victim); p != 3 || tough != 3 {
		t.Errorf("after one upkeep got %d/%d, want 3/3", p, tough)
	}
	effectstest.KillCreature(t, g, opp.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, next)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(aura) || !effectstest.AttachedToNow(t, g, aura, next) {
		t.Error("the Aura did not return attached to the chosen creature")
	}
}

func TestOldD023TrembleMakesEachPlayerSacrificeALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := b895Land(g, me.ID)
	theirs := b895Land(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Tremble", "Sorcery", oldD023Tremble, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("a land survived")
	}
}

func TestOldD023TwigwalkerSacrificesToPumpTwoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	tw := effectstest.PushCatalogPermanent(g, me.ID, "Twigwalker", "Creature — Insect", oldD023Twigwalk, false)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Ox", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Ox", 1, 1)
	effectstest.FloatForTest(g, me, "GG")
	if err := g.ActivateCatalogAbility(me.ID, tw, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(tw) {
		t.Error("the Twigwalker was not sacrificed")
	}
	for _, id := range []uuid.UUID{a, b} {
		if p, tough := effectstest.EffectivePTOf(t, g, id); p != 3 || tough != 3 {
			t.Errorf("got %d/%d, want 3/3", p, tough)
		}
	}
}

func TestOldD023UnifyingTheoryLetsTheCasterPayTwoToDraw(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.AdvanceToMain(t, g)
		effectstest.PushCatalogPermanent(g, other.ID, "Unifying Theory", "Enchantment", oldD023Unifying, false)
		hand := me.Hand.Size()
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", oldD023BoltOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: other.ID}})
		effectstest.FloatForTest(g, me, "CC")
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := hand
		if pay {
			want = hand + 1
		}
		if me.Hand.Size() != want {
			t.Errorf("pay=%v: hand %d, want %d (the Bolt left it)", pay, me.Hand.Size(), want)
		}
	}
}

func TestOldD023VerdantSuccessionFetchesTheSameNameForTheCreaturesController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Verdant Succession", "Enchantment", oldD023Verdant, false)
	dying := effectstest.SeedColoredCreature(g, opp.ID, "Elf", []string{"G"}, 0)
	effectstest.SeedSearchLibrary(opp,
		game.Card{Name: "Elf", TypeLine: effectstest.TestCreatureTypeLine},
		game.Card{Name: "Other", TypeLine: effectstest.TestCreatureTypeLine},
	)
	effectstest.KillCreature(t, g, opp.ID, dying)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, opp.ID)
	if c == nil {
		t.Fatal("the dead creature's controller was not offered a search")
	}
	if len(c.SearchCards) != 1 || effectstest.SearchOptionNamed(g, c, "Elf") == uuid.Nil {
		t.Fatalf("%d cards offered, want the one Elf only", len(c.SearchCards))
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	if err := g.ResolveSearchLibrary(c.ID, opp.ID, c.SearchCards[:1]); err != nil {
		t.Fatalf("taking the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, b := range g.Battlefield.Cards {
		if b.Name == "Elf" && b.Controller == opp.ID {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Elves on the opponent's side, want the fetched one", n)
	}
}

func TestOldD023VivifyAnimatesALandAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	land := b895Land(g, me.ID)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Vivify", "Instant", oldD023Vivify, []game.TargetRef{{Kind: game.TargetCard, ID: land}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, land); p != 3 || tough != 3 {
		t.Errorf("got %d/%d, want 3/3", p, tough)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
}

func TestOldD023VolcanicSprayHitsNonflyersAndEveryPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ground := effectstest.B12Creature(g, opp.ID, "Ground", "Creature — Ox", 1, 3)
	flyer := effectstest.B12Push(g, opp.ID, "Flyer", "Creature — Bird", "", 1, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == flyer {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
			}
		}
	})
	l1, l2 := me.Life, opp.Life
	effectstest.CastCatalogSpell(t, g, "Volcanic Spray", "Sorcery", oldD023Volcanic, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != l1-1 || opp.Life != l2-1 {
		t.Errorf("lives %d/%d, want %d/%d", me.Life, opp.Life, l1-1, l2-1)
	}
	if effectstest.DamageOn(t, g, ground) != 1 || effectstest.DamageOn(t, g, flyer) != 0 {
		t.Error("damage went to the wrong creatures")
	}
}
