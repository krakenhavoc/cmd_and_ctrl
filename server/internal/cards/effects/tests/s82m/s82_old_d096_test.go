package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d096_test.go — S82 OLD gap batch d096 (#5596, Time Spiral): each
// card played from its real catalog entry.

const (
	oldD096Ghostflame  = "cb7d65f7-003f-46db-af71-7b575c713c6b"
	oldD096GlassAsp    = "22abc3e8-49bb-475a-8248-0ce85274913c"
	oldD096Skycutter   = "34ee9883-ed7f-4c63-987f-96a5474c195d"
	oldD096Cavalier    = "2e818d7e-169c-4909-969e-42e9f5d5c08a"
	oldD096HerdGnarr   = "89cf4d99-64e9-4e5c-9edc-ea077a193332"
	oldD096Hivestone   = "72aeed80-653b-4c53-ba65-a339aad14b9a"
	oldD096Hypergenes  = "cf288b0a-a343-4ef7-ba02-4f83a6dabeaf"
	oldD096IgniteMem   = "5f186092-0f87-4a0f-ac45-fff5359c93ae"
	oldD096Buzzardiers = "9d546a53-5beb-40f5-b358-377810c8a75d"
	oldD096IvoryGiant  = "38132f50-9e2d-433b-9f2f-9bd0a7925b68"
)

func TestOldD096EveryCardIsRegisteredFull(t *testing.T) {
	for name, id := range map[string]string{
		"Ghostflame Sliver": oldD096Ghostflame, "Glass Asp": oldD096GlassAsp,
		"Goblin Skycutter": oldD096Skycutter, "Gustcloak Cavalier": oldD096Cavalier,
		"Herd Gnarr": oldD096HerdGnarr, "Hivestone": oldD096Hivestone,
		"Hypergenesis": oldD096Hypergenes, "Ignite Memories": oldD096IgniteMem,
		"Ironclaw Buzzardiers": oldD096Buzzardiers, "Ivory Giant": oldD096IvoryGiant,
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldD096Colors(g *game.Game, id uuid.UUID) []string {
	var colors []string
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				colors = g.Battlefield.Cards[i].Effective().Colors
			}
		}
	})
	return colors
}

func TestOldD096GhostflameSliverMakesEverySliverColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Red Sliver", TypeLine: "Creature — Sliver", Power: 1, Toughness: 1, Colors: []string{"R"}})
	theirs := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green Sliver", TypeLine: "Creature — Sliver", Power: 1, Toughness: 1, Colors: []string{"G"}})
	bear := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"G"}})
	if len(oldD096Colors(g, mine)) != 1 {
		t.Fatal("setup: the Sliver is not red")
	}
	ghost := effectstest.B12Push(g, me.ID, "Ghostflame Sliver", "Creature — Sliver", oldD096Ghostflame, 2, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, ghost).Colors = []string{"B", "R"} })
	for name, id := range map[string]uuid.UUID{"mine": mine, "theirs": theirs, "ghostflame": ghost} {
		if c := oldD096Colors(g, id); len(c) != 0 {
			t.Errorf("%s Sliver colours = %v, want none", name, c)
		}
	}
	if c := oldD096Colors(g, bear); len(c) != 1 || c[0] != "G" {
		t.Errorf("a non-Sliver's colours = %v, want green", c)
	}
}

func TestOldD096GlassAspLosesLifeAtTheNextDrawStepUnlessPaid(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		asp := effectstest.B12Push(g, me.ID, "Glass Asp", "Creature — Snake", oldD096GlassAsp, 2, 1)
		effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
		effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
		effectstest.DeclareAttack(t, g, opp.ID, asp)
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		effectstest.PassPriorityAroundTable(t, g)
		var id uuid.UUID
		for _, dt := range g.DelayedTriggers {
			if dt != nil && dt.PayToCancel != nil {
				id = dt.ID
			}
		}
		if id == uuid.Nil {
			t.Fatalf("pay=%v: no delayed trigger with a payment after combat damage", pay)
		}
		if pay {
			if err := g.PerformSpecialAction(opp.ID, id, game.SpecialActionPayToCancel, game.SpecialActionParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("pay {2}: %v", err)
			}
		}
		life := opp.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		if opp.Life != life {
			t.Fatalf("pay=%v: life changed in the upkeep: %d -> %d", pay, life, opp.Life)
		}
		effectstest.AdvanceTo(t, g, game.StepDraw)
		effectstest.PassPriorityAroundTable(t, g)
		want := life - 2
		if pay {
			want = life
		}
		if opp.Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, opp.Life, want)
		}
	}
}

func TestOldD096GoblinSkycutterSacrificesToHurtAndGroundAFlyer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	cutter := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Skycutter", "Creature — Goblin Warrior", oldD096Skycutter, false)
	ground := effectstest.B12Creature(g, opp.ID, "Ground Bear", "Creature — Bear", 2, 2)
	flyer := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Big Flyer", TypeLine: "Creature — Bird", Power: 2, Toughness: 4, Keywords: []string{"flying"}})
	if err := g.ActivateCatalogAbility(me.ID, cutter, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(ground)}); err == nil {
		t.Error("a creature without flying was targeted")
	}
	effectstest.B16Activate(t, g, me.ID, cutter, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(flyer)})
	if g.Battlefield.Contains(cutter) {
		t.Error("the Skycutter was not sacrificed")
	}
	if effectstest.Pr6Marked(g, flyer) != 2 {
		t.Errorf("the flyer has %d damage, want 2", effectstest.Pr6Marked(g, flyer))
	}
	if effectstest.HasEffectiveKeyword(t, g, flyer, "flying") {
		t.Error("the flyer kept flying")
	}
}

func TestOldD096GustcloakCavalierTapsOnAttackAndMayLeaveCombatWhenBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := effectstest.SeatsForCombat(g)
	cav := effectstest.B12Push(g, me.ID, "Gustcloak Cavalier", "Creature — Human Knight", oldD096Cavalier, 2, 2)
	bear := effectstest.B12Creature(g, them.ID, "Their Bear", "Creature — Bear", 2, 2)
	wall := effectstest.PushTestPermanent(g, them.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	if !effectstest.HasKeywordOnBattlefield(t, g, cav, "flanking") {
		t.Error("no flanking")
	}
	effectstest.DeclareAttack(t, g, them.ID, cav)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the attack trigger did not tap its target")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, cav); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	// Flanking and the may-trigger both trigger: order them, then answer the may.
	effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, attacking := c017Combat(g, cav); tapped || attacking {
		t.Errorf("accepted: tapped=%v attacking=%v, want untapped and out of combat", tapped, attacking)
	}
}

func TestOldD096HerdGnarrGrowsWhenAnotherCreatureEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	gnarr := effectstest.B12Push(g, me.ID, "Herd Gnarr", "Creature — Beast", oldD096HerdGnarr, 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, gnarr); p != 4 || tough != 4 {
		t.Errorf("the Gnarr is %d/%d after another creature entered, want 4/4", p, tough)
	}
}

func TestOldD096HivestoneMakesYourCreaturesSlivers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Hivestone", "Artifact", oldD096Hivestone, false)
	hasSliver := func(id uuid.UUID) (sliver, bear bool) {
		g.ReadSnapshot(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					for _, st := range g.Battlefield.Cards[i].Effective().Subtypes {
						sliver = sliver || st == "Sliver"
						bear = bear || st == "Bear"
					}
				}
			}
		})
		return
	}
	effectstest.EffectivePTOf(t, g, mine)
	if s, b := hasSliver(mine); !s || !b {
		t.Errorf("my creature: Sliver=%v Bear=%v, want both", s, b)
	}
	if s, _ := hasSliver(theirs); s {
		t.Error("an opponent's creature became a Sliver")
	}
}

func TestOldD096HypergenesisOffersOnlyArtifactCreatureEnchantmentOrLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hand := func(p *game.Player, name, typeLine string) uuid.UUID {
		id := uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		return id
	}
	m1 := hand(me, "My Relic", "Artifact")
	walker := hand(me, "My Walker", "Legendary Planeswalker — Test")
	o1 := hand(opp, "Their Forest", "Basic Land — Forest")
	hand(opp, "Their Bolt", "Instant")
	effectstest.FloatMana(t, g, me, "{G}{G}{G}{G}")
	effectstest.CastCatalogSpell(t, g, "Hypergenesis", "Sorcery", oldD096Hypergenes, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 1 || p.ChooseCards[0] != m1 {
		t.Fatalf("I was offered %v, want only my artifact (not the planeswalker %v)", p.ChooseCards, walker)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{m1}); err != nil {
		t.Fatal(err)
	}
	p = effectstest.Cmdr2WaitForChooseCards(t, g, opp.ID)
	if len(p.ChooseCards) != 1 || p.ChooseCards[0] != o1 {
		t.Fatalf("the opponent was offered %v, want only the land", p.ChooseCards)
	}
	if err := g.ResolveChooseCards(p.ID, opp.ID, []uuid.UUID{o1}); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(m1) || !g.Battlefield.Contains(o1) {
		t.Fatal("the round's picks are not on the battlefield")
	}
	// Round two: only the planeswalker and the instant remain, neither a legal
	// pick, so nobody is asked and the spell is over.
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID) != nil ||
		effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, opp.ID) != nil {
		t.Error("a second round was offered with no legal card in anyone's hand")
	}
}

func TestOldD096HypergenesisSuspendsForThreeTurns(t *testing.T) {
	effectstest.S40SuspendAction(t, oldD096Hypergenes, 3, "{1}{G}{G}")
}

func TestOldD096IgniteMemoriesDamagesByTheRevealedCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Only Card", TypeLine: "Sorcery", ManaCost: "{3}{R}", Owner: opp.ID, Controller: opp.ID})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{R}")
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Ignite Memories", "Sorcery", oldD096IgniteMem, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 4 {
		t.Errorf("the target lost %d, want the revealed card's mana value 4", got)
	}
	// An empty hand reveals nothing and deals no damage.
	opp.Hand.Cards = nil
	life = opp.Life
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{R}")
	effectstest.CastCatalogSpell(t, g, "Ignite Memories", "Sorcery", oldD096IgniteMem, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("an empty hand took %d damage", life-opp.Life)
	}
}

func TestOldD096IronclawBuzzardiersCantBlockPowerTwoAndGainsFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	buzz := effectstest.B12Push(g, opp.ID, "Ironclaw Buzzardiers", "Creature — Orc Scout", oldD096Buzzardiers, 2, 2)
	big := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 2, 2)
	small := effectstest.B12Creature(g, me.ID, "Small Bear", "Creature — Bear", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, big, small)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(buzz, big); err == nil {
		t.Error("blocked a creature with power 2")
	}
	if err := g.DeclareBlocker(buzz, small); err != nil {
		t.Errorf("could not block a creature with power 1: %v", err)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceToMain(t, g2)
	b2 := effectstest.PushCatalogPermanent(g2, me2.ID, "Ironclaw Buzzardiers", "Creature — Orc Scout", oldD096Buzzardiers, false)
	if effectstest.HasEffectiveKeyword(t, g2, b2, "flying") {
		t.Fatal("flying before the ability")
	}
	effectstest.ApaMana(me2, "R")
	effectstest.ApaActivate(t, g2, me2, b2, 0, game.ActivateAbilityParams{})
	if !effectstest.HasEffectiveKeyword(t, g2, b2, "flying") {
		t.Error("no flying after the ability")
	}
}

func TestOldD096IvoryGiantTapsNonwhiteCreaturesWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	red := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Red Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"R"}})
	white := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "White Knight", TypeLine: "Creature — Knight", Power: 2, Toughness: 2, Colors: []string{"W"}})
	golem := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Colorless Golem", TypeLine: "Artifact Creature — Golem", Power: 2, Toughness: 2})
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	giant := effectstest.CastHoldCreature(t, g, "Ivory Giant", "Creature — Giant", oldD096IvoryGiant, 3, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, red) || !effectstest.IsTapped(g, golem) {
		t.Error("a nonwhite creature stayed untapped")
	}
	if effectstest.IsTapped(g, white) || effectstest.IsTapped(g, rock) {
		t.Error("a white creature or a non-creature was tapped")
	}
	_ = giant
}

func TestOldD096IvoryGiantSuspendsForFive(t *testing.T) {
	effectstest.S40SuspendAction(t, oldD096IvoryGiant, 5, "{W}")
}
