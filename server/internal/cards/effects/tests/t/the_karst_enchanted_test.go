package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsth "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/th"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const karstOracle = "ea06229f-a3c4-473d-a707-2d7b3446a37a"

func TestTheKarstEnchantedIsRegisteredFull(t *testing.T) {
	s, ok := effects.Lookup(karstOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || len(s.Activated) != 1 {
		t.Fatalf("registered %v, spec %+v", ok, s)
	}
}

// The set rule: mana value, power, toughness and card type pairwise
// distinct; cards without power and toughness share neither.
func TestTheKarstEnchantedPairwiseRule(t *testing.T) {
	bear := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"}
	ponder := game.Card{Name: "Ponder", TypeLine: "Sorcery", ManaCost: "{U}"}
	land := game.Card{Name: "Island", TypeLine: "Basic Land — Island"}
	stone := game.Card{Name: "Mind Stone", TypeLine: "Artifact", ManaCost: "{2}"}
	ogre := game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Power: 3, Toughness: 3}
	golem := game.Card{Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}", Power: 4, Toughness: 4}
	cart := game.Card{Name: "Cart", TypeLine: "Artifact — Vehicle", ManaCost: "{5}", Power: 2, Toughness: 5}
	wall := game.Card{Name: "Wall", TypeLine: "Enchantment Creature — Wall", ManaCost: "{6}", Power: 0, Toughness: 2}
	for _, tc := range []struct {
		name  string
		cards []game.Card
		want  bool
	}{
		{"four distinct", []game.Card{bear, opt, land, ogre}, false},
		{"bear opt land stone", []game.Card{bear, opt, land, stone}, false},
		{"mana value shared", []game.Card{opt, ponder}, false},
		{"type shared", []game.Card{bear, golem}, false},
		{"power shared by a vehicle", []game.Card{bear, cart}, false},
		{"toughness shared", []game.Card{bear, wall}, false},
		{"distinct", []game.Card{bear, opt, land}, true},
		{"no P/T shares nothing", []game.Card{opt, land}, true},
	} {
		if got := cardsth.KarstPairwiseDistinct(tc.cards); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The ability searches for up to four distinct cards, shows them to the
// target opponent alone, who chooses two for the graveyard; the rest go
// to the hand and the library is shuffled.
func TestTheKarstEnchantedSplitsTheFoundCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	karst := effectstest.PushCatalogPermanent(g, me.ID, "The Karst, Enchanted", "Legendary Enchantment Creature — Elemental", karstOracle, false)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
	var bear, opt, land, golem uuid.UUID
	g.WithWriteLock(func() {
		bear = effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		opt = effectstest.PushLibraryCardForTest(me, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
		land = effectstest.PushLibraryCardForTest(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		golem = effectstest.PushLibraryCardForTest(me, game.Card{Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}", Power: 4, Toughness: 4})
		effectstest.FillPoolColored(me, "U", 4)
	})
	searches := effectstest.SearchEventCount(g)
	if err := g.ActivateCatalogAbility(me.ID, karst, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, SacrificeIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{bear, golem}); err == nil {
		t.Fatal("two creatures were accepted")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, bear, opt, land)
	pick := effectstest.LatestRevealPickFor(g, opp.ID)
	if pick == nil {
		t.Fatal("the target opponent was not asked")
	}
	g.ReadSnapshot(func() {
		for _, lc := range me.Library.Cards {
			if lc.InstanceID == bear || lc.InstanceID == opt || lc.InstanceID == land {
				if !lc.IsKnownTo(opp.ID) {
					t.Errorf("%s not shown to the opponent", lc.Name)
				}
				if lc.IsKnownTo(third.ID) {
					t.Errorf("%s shown to another opponent", lc.Name)
				}
			}
		}
	})
	if err := g.ResolveRevealPick(pick.ID, opp.ID, []uuid.UUID{bear, opt}); err != nil {
		t.Fatalf("opponent's pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(bear) || !me.Graveyard.Contains(opt) || !me.Hand.Contains(land) {
		t.Fatal("the split did not land: chosen to the graveyard, the rest to the hand")
	}
	if !me.Library.Contains(golem) || effectstest.SearchEventCount(g) <= searches {
		t.Fatal("the unpicked card left the library, or no search was announced")
	}
}
