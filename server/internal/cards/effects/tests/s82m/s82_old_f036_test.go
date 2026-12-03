package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f036_test.go — gap7 batch f036 (#6479): conjure cards.

const (
	f036Galathul = "903bb1dc-09cc-4dc2-8400-5a36ce9c8d6e"
	f036Verse    = "87330f08-07a2-4703-9535-f9c1cd546106"
	f036Studies  = "b934806e-a3fa-47cb-9885-441c1b544eac"
	f036Crash    = "a20b7e63-4699-49d4-9589-777c28b94e67"
	f036Lam      = "82772f84-95f3-4084-abb8-935242d42a95"
	f036Armor    = "d026f5f1-8b75-4818-a30a-0ecccdc3f55a"
	f036Jouster  = "35f74818-86b5-417d-97ae-f5d508ba4c52"
)

func f036Named(g *game.Game, controller uuid.UUID, name string) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func TestF036CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f036Galathul: "Galathul Galecaller", f036Galathul + "#1": "Corvid Squall", f036Verse: "Glorifying Verse",
		f036Studies: "Grave Studies", f036Crash: "Call the Crash", f036Lam: "Lam, Storm Crane Elder",
		f036Armor: "Stormforged Armor", f036Jouster: "Outfitted Jouster",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec)
		}
	}
	if spec, _ := effects.Lookup(f036Crash); len(spec.SpecialActions) != 1 {
		t.Error("Call the Crash has no suspend")
	}
}

func TestF036LamConjuresAMentorOnlyForNoncreatureSpells(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Lam, Storm Crane Elder", "Legendary Creature — Human Monk", f036Lam, false)
	effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f036Named(g, me.ID, "Monastery Mentor")); n != 0 {
		t.Fatalf("a creature spell conjured %d Mentors", n)
	}
	effectstest.CastCatalogSpell(t, g, "Shock", "Instant", "", nil)
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	m := f036Named(g, me.ID, "Monastery Mentor")
	if len(m) != 1 || !m[0].Conjured {
		t.Errorf("%d Monastery Mentors after a noncreature spell, want 1 conjured", len(m))
	}
}

func TestF036GlorifyingVerseRepartee(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Glorifying Verse", "Enchantment", f036Verse, false)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Plain Spell", "Instant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	conjured := func() int {
		n := 0
		for _, c := range me.Hand.Cards {
			if c.Conjured && c.Name == "Glorifying Verse" {
				n++
			}
		}
		return n
	}
	if conjured() != 0 {
		t.Fatal("an untargeted spell conjured a Verse")
	}
	effectstest.CastCatalogSpell(t, g, "Bolt", "Instant", "", []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if conjured() != 1 {
		t.Errorf("%d conjured Verses after a spell targeting a creature, want 1", conjured())
	}
}

func TestF036GraveStudiesConjuresThenEveryoneSacrifices(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Grave Studies", "Instant", f036Studies, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent kept their only creature")
	}
	// The conjured Pest was my only creature, so it was the one sacrificed.
	if n := len(f036Named(g, me.ID, "Teacher's Pest")); n != 0 {
		t.Errorf("%d Teacher's Pests remain, want 0 (sacrificed)", n)
	}
	if !me.Graveyard.Contains(uuid.Nil) && len(me.Graveyard.Cards) == 0 {
		t.Error("nothing of mine reached the graveyard")
	}
}

func TestF036CallTheCrashConjuresTwoRhinos(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.CastCatalogSpell(t, g, "Call the Crash", "Sorcery", f036Crash, nil)
	effectstest.PassPriorityAroundTable(t, g)
	rhinos := f036Named(g, me.ID, "Siege Rhino")
	if len(rhinos) != 2 || !rhinos[0].Conjured || !rhinos[1].Conjured {
		t.Errorf("%d Siege Rhinos, want 2 conjured", len(rhinos))
	}
}

func TestF036GalathulPreparesOnAttackAndCorvidSquallConjuresACrow(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	card := effectstest.PreparationCard(me.ID, f036Galathul, []string{"flash", "flying"},
		game.Face{Name: "Galathul Galecaller", TypeLine: "Creature — Bird Wizard", ManaCost: "{1}{U}", Colors: []string{"U"}, Power: 2, Toughness: 1},
		game.Face{Name: "Corvid Squall", TypeLine: "Sorcery", ManaCost: "{1}{U}", Colors: []string{"U"}})
	id := effectstest.PushBattlefieldCardWithTimestamp(g, card)
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, id); !c.Prepared {
		t.Error("it did not become prepared on attacking")
	}
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepPostcombatMain)
	effectstest.CastCatalogSpell(t, g, "Corvid Squall", "Sorcery", f036Galathul+"#1", nil)
	effectstest.PassPriorityAroundTable(t, g)
	crows := f036Named(g, me.ID, "Storm Crow")
	if len(crows) < 1 || !crows[0].Conjured {
		t.Errorf("%d Storm Crows conjured, want at least 1", len(crows))
	}
}

func TestF036OutfittedJousterIsEquippedAndPreventsDamageByLosingAnEquipment(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.EnterFromHand(t, g, me.ID, "Outfitted Jouster", "Creature — Human Knight", f036Jouster)
	effectstest.PassPriorityAroundTable(t, g)
	attached := func() []uuid.UUID {
		var out []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Conjured && c.HasSubtype("Equipment") && c.IsAttachedTo(id) {
				out = append(out, c.InstanceID)
			}
		}
		return out
	}
	if n := len(attached()); n != 2 {
		t.Fatalf("%d conjured Equipment attached to the Jouster, want 2 (Lance and Plate)", n)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.Nil, id, 5); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if ch := effectstest.ChooseCardsChoiceFor(g, me.ID); ch != nil {
		effectstest.AnswerChooseCards(t, g, me.ID, ch.ChooseCards[0])
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.Battlefield.Contains(id) {
		t.Fatal("the Jouster died: the damage was not prevented")
	}
	if n := len(attached()); n != 1 {
		t.Errorf("%d Equipment attached after the prevention, want 1", n)
	}
}

func TestF036StormforgedArmorConjuresATappedAttackingBallLightning(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	armor := effectstest.PushCatalogPermanent(g, me.ID, "Stormforged Armor", "Legendary Artifact — Equipment", f036Armor, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AttachForTest(t, g, armor, bear)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, me.ID); c != nil {
		if err := g.ResolveOptionPick(c.ID, me.ID, 0); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	balls := f036Named(g, me.ID, "Ball Lightning")
	if len(balls) != 1 || !balls[0].Conjured {
		t.Fatalf("%d Ball Lightnings, want 1 conjured", len(balls))
	}
	if !balls[0].Tapped {
		t.Error("Ball Lightning entered untapped")
	}
	if balls[0].AttackingTarget != opp.ID {
		t.Errorf("Ball Lightning attacks %v, want the attacked player %v", balls[0].AttackingTarget, opp.ID)
	}
}

func TestF036StormforgedArmorEquipCostsThreeLife(t *testing.T) {
	spec, ok := effects.Lookup(f036Armor)
	if !ok || len(spec.Activated) != 1 || spec.Activated[0].Cost.Life != 3 {
		t.Errorf("equip row %+v, want Pay 3 life", spec.Activated)
	}
}
