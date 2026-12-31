package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_sword_animist_9891_test.go — #9891 (data147, seeds
// 14710200 and 14712101): Sword of the Animist's "you may search your
// library for a basic land card, put it onto the battlefield tapped, then
// shuffle" was a closure, so it asked beside Tesak, Judith's Hellhound's
// attack mana 15 times. The search is now a declared step: a library
// search and a tapped land entering under its controller. Beside Tesak's
// mana it doesn't ask; beside a permanent that sees a land enter, it does.

func TestSwordOfTheAnimistDeclaresItsSearch(t *testing.T) {
	for _, name := range []string{"Sword of the Animist", "Bitterthorn, Nissa's Animus"} {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		found := false
		for _, r := range rows {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintMaySearchBasicLandTapped {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintMaySearchBasicLandTapped", name)
		}
	}
}

// t9891Attack puts Tesak and a Bear wearing Sword of the Animist under me,
// a Forest and a Mountain in my library, and the named permanents beside
// them, then attacks with Tesak and the Bear. It settles the stack, taking
// the Forest if asked to search (or stops at the first order prompt, with
// stopAtAsk), and returns the first order prompt and
// the Forest.
// t9891Pick, when set, is the card a target prompt takes if offered.
var t9891Pick uuid.UUID

// t9891Opp gives the opponent a Bear for a target prompt to take.
var t9891Opp bool

func t9891Attack(t *testing.T, stopAtAsk bool, beside ...[2]string) (*game.Game, *game.Player, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	tesak := effectstest.PushCatalogPermanent(g, me.ID, "Tesak, Judith's Hellhound", "Legendary Creature — Elemental Dog", effectstest.OracleByName("Tesak, Judith's Hellhound"), false)
	bear := effectstest.SeedBear(g, me.ID)
	sword := effectstest.SeedEquipment(g, me.ID, "Sword of the Animist", effectstest.SwordOfTheAnimistOracle)
	effectstest.EquipTo(t, g, me.ID, sword, bear)
	attackers := []uuid.UUID{tesak, bear}
	for _, b := range beside {
		id := effectstest.PushCatalogPermanent(g, me.ID, b[0], b[1], effectstest.OracleByName(b[0]), false)
		if strings.HasPrefix(b[1], "Legendary Creature") {
			// Omo, Queen of Vesuva attacks beside them.
			attackers = append(attackers, id)
		}
	}
	effectstest.PushLand(g, me.ID, "Plains")
	if t9891Opp {
		t9891Pick = effectstest.SeedBear(g, opp.ID)
	}
	forest := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range attackers {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if stopAtAsk {
				return g, me, forest, first
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceSearchLibrary:
				effectstest.AnswerSearchByID(t, g, c.Chooser, forest)
				answered = true
			case game.PendingChoicePickTarget:
				ref := game.TargetRef{Kind: game.TargetCard}
				if len(c.PickTargetCards) > 0 {
					ref.ID = c.PickTargetCards[0]
				}
				for _, id := range c.PickTargetCards {
					if id == t9891Pick {
						ref.ID = id
					}
				}
				if err := g.ResolvePickTarget(c.ID, c.Chooser, ref); err != nil {
					t.Fatalf("pick: %v", err)
				}
				answered = true
			case game.PendingChoiceTriggerPrompt:
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("prompt: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
			return g, me, forest, first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v (choices %+v)", i, err, g.PendingChoices)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, nil, uuid.Nil, nil
}

// The seed 14710200 round 7 batch: Tesak's {R} for each attacker beside
// the Sword's search. The mana and the tapped Forest don't see each other.
func TestSwordOfTheAnimistBesideTesaksManaDoesNotAsk(t *testing.T) {
	g, me, forest, first := t9891Attack(t, false)
	if first != nil {
		t.Fatalf("Sword of the Animist beside Tesak asked: %q", first.TriggerOrderWhy)
	}
	c, ok := g.LookupCardForEffect(forest)
	if !ok || c.Controller != me.ID || !c.Tapped {
		t.Errorf("the Forest: on the battlefield %v, tapped %v, want it there under me, tapped", ok, ok && c.Tapped)
	}
}

// A permanent that sees the land enter still asks: Lotus Cobra's landfall
// mana, Tireless Tracker's landfall Clue. So does Omo, Queen of Vesuva's
// attack trigger, whose everything counter makes a land every land type
// (#8838 left it out on purpose).
func TestSwordOfTheAnimistStillAsksBesideALandfallWatcher(t *testing.T) {
	parallelUnlessRace(t)
	for _, b := range [][2]string{
		{"Lotus Cobra", "Creature — Snake"},
		{"Tireless Tracker", "Creature — Human Scout"},
		{"Omo, Queen of Vesuva", "Legendary Creature — Shapeshifter Noble"},
	} {
		t.Run(b[0], func(t *testing.T) {
			_, _, _, first := t9891Attack(t, true, b)
			if first == nil {
				t.Fatalf("Sword of the Animist beside %s did not ask", b[0])
			}
		})
	}
}
