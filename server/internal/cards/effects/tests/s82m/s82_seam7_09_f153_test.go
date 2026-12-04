package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_09_f153_test.go — gap7 batch f153 (#6479): the Unstable hosts
// Mer Man, Mother Kangaroo, Ordinary Pony, Stinging Scorpion, Strutting
// Turkey, Wild Crocodile, Big Boa Constrictor, Bumbling Pangolin and
// Crafty Octopus, and the sorcery Clever Combo, driven through the engine
// on the S7-09 seam.

const (
	f153MerMan   = "47eefb06-de0a-45a1-b3d4-c8196aff8e10"
	f153Kangaroo = "f186865d-a7f2-4813-bb24-dec845532728"
	f153Pony     = "3f708242-7eed-4f66-bb4d-b2d2b3bcdd54"
	f153Scorpion = "90d936b9-6da8-4c99-9133-f7b27839ee24"
	f153Turkey   = "0aee11c8-9881-43c8-9c0e-544960c831e7"
	f153Croc     = "957ba875-b8d4-48e2-bbd7-993694a936f3"
	f153Boa      = "a0c78518-cc81-401b-87a1-b58af01a9aa6"
	f153Pangolin = "22600e35-cd8b-4e63-9de1-e96ad66cf719"
	f153Combo    = "f922fad8-1d98-48d1-a06c-d3d4c1408e69"
	f153Octopus  = "4c8a729a-d30a-43f5-bb60-1cb5588760b1"
)

func TestF153CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f153MerMan: "Mer Man", f153Kangaroo: "Mother Kangaroo", f153Pony: "Ordinary Pony", f153Scorpion: "Stinging Scorpion",
		f153Turkey: "Strutting Turkey", f153Croc: "Wild Crocodile", f153Boa: "Big Boa Constrictor",
		f153Pangolin: "Bumbling Pangolin", f153Combo: "Clever Combo", f153Octopus: "Crafty Octopus",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
		if name != "Clever Combo" && (len(spec.Triggered) != 1 || !spec.Triggered[0].HostEffect) {
			t.Errorf("%s: one host enters trigger, got %+v", name, spec.Triggered)
		}
	}
}

// f153Answers drives the open questions of a host's enters trigger.
type f153Answers struct {
	target  uuid.UUID // a target pick (a card or a player)
	player  bool
	accept  bool      // a confirm
	search  string    // a search prompt: the card name taken
	host    uuid.UUID // an own_permanents pick
	options int       // an option pick's index
}

func f153Run(t *testing.T, g *game.Game, a f153Answers) {
	t.Helper()
	for i := 0; i < 80; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open != nil {
			var err error
			switch open.Kind {
			case game.PendingChoicePickTarget:
				ref := game.TargetRef{Kind: game.TargetCard, ID: a.target}
				if a.player {
					ref.Kind = game.TargetPlayer
				}
				err = g.ResolvePickTarget(open.ID, open.Chooser, ref)
			case game.PendingChoiceConfirm:
				err = g.ResolveConfirm(open.ID, open.Chooser, a.accept)
			case game.PendingChoiceSearchLibrary:
				if a.search == "" {
					effectstest.AnswerSearchFailToFind(t, g, open.Chooser)
				} else {
					effectstest.AnswerSearchNamed(t, g, open.Chooser, a.search)
				}
			case game.PendingChoiceOwnPermanents:
				err = g.ResolveOwnPermanents(open.ID, open.Chooser, []uuid.UUID{a.host})
			case game.PendingChoiceOptionPick:
				err = g.ResolveOptionPick(open.ID, open.Chooser, a.options)
			case game.PendingChoiceTriggerOrder:
				err = g.ResolveTriggerOrder(open.ID, open.Chooser, append([]uuid.UUID(nil), open.TriggerOrderIDs...))
			default:
				t.Fatalf("unexpected %s", open.Kind)
			}
			if err != nil {
				t.Fatalf("answering %s: %v", open.Kind, err)
			}
			continue
		}
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the table never settled")
}

func f153Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string, colors []string, power, toughness int, mana ...string) uuid.UUID {
	t.Helper()
	s709Give(g, me, mana...)
	return effectstest.CastFromHand(t, g, s709Host(name, typeLine, cost, oracle, colors, power, toughness), game.CastSpellParams{Strict: true})
}

func f153Library(me *game.Player, n int) {
	for i := 0; i < n; i++ {
		effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	}
}

func TestF153MerManDrawsOnlyWhenYouSayYes(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g, me, _ := s709Table(t)
		f153Library(me, 5)
		before := len(me.Library.Cards)
		f153Cast(t, g, me, "Mer Man", "Host Creature — Human Fish", "{4}{U}", f153MerMan, []string{"U"}, 3, 3, "U", "U", "U", "U", "U")
		f153Run(t, g, f153Answers{accept: yes})
		drew := before - len(me.Library.Cards)
		if yes && drew != 1 || !yes && drew != 0 {
			t.Fatalf("yes %v: drew %d", yes, drew)
		}
	}
}

func TestF153MotherKangarooGrowsByTheRoll(t *testing.T) {
	g, me, _ := s709Table(t)
	id := f153Cast(t, g, me, "Mother Kangaroo", "Host Creature — Kangaroo", "{4}{G}", f153Kangaroo, []string{"G"}, 1, 1, "G", "G", "G", "G", "G")
	f153Run(t, g, f153Answers{})
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil || c.Counters[game.CounterPlusOne] < 1 || c.Counters[game.CounterPlusOne] > 6 {
		t.Fatalf("counters %+v, want one to six +1/+1", c)
	}
}

func TestF153StingingScorpionShrinksAnOpponentsCreature(t *testing.T) {
	g, me, opp := s709Table(t)
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	f153Cast(t, g, me, "Stinging Scorpion", "Host Creature — Scorpion", "{4}{B}", f153Scorpion, []string{"B"}, 3, 2, "B", "B", "B", "B", "B")
	f153Run(t, g, f153Answers{target: foe})
	if p, tough := effectstest.PtOf(t, g, foe); p != 1 || tough != 1 {
		t.Fatalf("the foe is %d/%d, want 1/1", p, tough)
	}
	if p, _ := effectstest.PtOf(t, g, mine); p != 2 {
		t.Fatalf("my creature changed: %d", p)
	}
}

func TestF153WildCrocodileFetchesABasicLand(t *testing.T) {
	g, me, _ := s709Table(t)
	g.WithWriteLock(func() {
		effectstest.SeedSearchLibrary(me,
			game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID},
			game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	})
	f153Cast(t, g, me, "Wild Crocodile", "Host Creature — Crocodile", "{1}{G}", f153Croc, []string{"G"}, 1, 1, "G", "G")
	f153Run(t, g, f153Answers{search: "Forest"})
	if n := 0; true {
		for _, c := range me.Hand.Cards {
			if c.Name == "Forest" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%d Forests in hand, want 1", n)
		}
	}
}

func TestF153BigBoaDrainsTheRoll(t *testing.T) {
	g, me, opp := s709Table(t)
	f153Cast(t, g, me, "Big Boa Constrictor", "Host Creature — Snake", "{3}{B}", f153Boa, []string{"B"}, 1, 2, "B", "B", "B", "B")
	f153Run(t, g, f153Answers{target: opp.ID, player: true})
	if lost := 40 - opp.Life; lost < 1 || lost > 6 {
		t.Fatalf("lost %d, want one to six", lost)
	}
	if me.Life != 40 {
		t.Fatalf("my life %d", me.Life)
	}
}

func TestF153BumblingPangolinDestroysAnArtifactOnlyWhenYouSayYes(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g, me, opp := s709Table(t)
		rock := effectstest.PushCatalogPermanent(g, opp.ID, "Rock", "Artifact", "", false)
		f153Cast(t, g, me, "Bumbling Pangolin", "Host Creature — Pangolin Beast", "{3}{R}", f153Pangolin, []string{"R"}, 2, 2, "R", "R", "R", "R")
		f153Run(t, g, f153Answers{target: rock, accept: yes})
		if gone := effectstest.FindBattlefieldCardForTest(g, rock) == nil; gone != yes {
			t.Fatalf("yes %v: artifact gone %v", yes, gone)
		}
	}
}

func TestF153CraftyOctopusAssembles(t *testing.T) {
	g, me, _ := s709Table(t)
	g.WithWriteLock(func() {
		me.ContraptionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
		me.ContraptionDeck.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler Contraption", TypeLine: "Artifact — Contraption", Owner: me.ID, Controller: me.ID, ContraptionBack: true})
	})
	before := len(g.Events)
	f153Cast(t, g, me, "Crafty Octopus", "Host Creature — Octopus Rigger", "{2}{U}", f153Octopus, []string{"U"}, 1, 3, "U", "U", "U")
	f153Run(t, g, f153Answers{})
	n := 0
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventContraptionAssembled && ev.Actor == me.ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("assembled %d, want 1", n)
	}
}

func TestF153CleverComboFindsAHostOrAnAugmentCard(t *testing.T) {
	g, me, _ := s709Table(t)
	g.WithWriteLock(func() {
		effectstest.SeedSearchLibrary(me,
			game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID},
			game.Card{InstanceID: uuid.New(), Name: "Shaggy Camel", TypeLine: "Host Creature — Camel", OracleID: f155Camel, Owner: me.ID, Controller: me.ID},
			game.Card{InstanceID: uuid.New(), Name: "Rhino-", TypeLine: "Creature — Rhino", OracleID: f155Rhino, Owner: me.ID, Controller: me.ID})
	})
	s709Give(g, me, "G", "G")
	effectstest.CastFromHand(t, g, s709Host("Clever Combo", "Sorcery", "{1}{G}", f153Combo, []string{"G"}, 0, 0), game.CastSpellParams{Strict: true})
	for i := 0; i < 6 && effectstest.SearchChoiceFor(g, me.ID) == nil; i++ {
		_ = g.PassPriority()
	}
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Bear") != uuid.Nil {
		t.Error("an ordinary creature was offered")
	}
	if effectstest.SearchOptionNamed(g, c, "Shaggy Camel") == uuid.Nil || effectstest.SearchOptionNamed(g, c, "Rhino-") == uuid.Nil {
		t.Error("the host or the augment card was not offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Rhino-")
	f153Run(t, g, f153Answers{})
	found := false
	for _, card := range me.Hand.Cards {
		found = found || card.Name == "Rhino-"
	}
	if !found {
		t.Fatal("the augment card is not in hand")
	}
}

// Ordinary Pony flickers a non-Horse creature you control once per turn
// each: the second Pony cannot pick the creature the first returned.
func TestF153OrdinaryPonyFlickersOnceAndNeverAHorse(t *testing.T) {
	g, me, _ := s709Table(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	horse := effectstest.B12Creature(g, me.ID, "Old Horse", "Creature — Horse", 2, 2)
	count := func(name string) int {
		n := 0
		for _, ev := range g.Events {
			if c, ok := g.LookupCardForEffect(ev.CardID); ev.Kind == game.EventETB && ok && c.Name == name {
				n++
			}
		}
		return n
	}
	_, _ = bear, horse
	before := count("Bear")
	f153Cast(t, g, me, "Ordinary Pony", "Host Creature — Horse", "{2}{W}", f153Pony, []string{"W"}, 2, 3, "W", "W", "W")
	f153Run(t, g, f153Answers{target: bear, accept: true})
	if count("Bear") != before+1 {
		t.Fatalf("the Bear entered %d more times, want 1", count("Bear")-before)
	}
	if count("Old Horse") != 0 {
		t.Error("a Horse was flickered")
	}
	// A second Pony this turn: the Bear is no longer a legal target, the
	// Horses are not either, so the trigger has nothing to target and goes.
	f153Cast(t, g, me, "Ordinary Pony", "Host Creature — Horse", "{2}{W}", f153Pony, []string{"W"}, 2, 3, "W", "W", "W")
	f153Run(t, g, f153Answers{target: bear, accept: true})
	if count("Bear") != before+1 {
		t.Fatalf("the Bear was returned twice this turn (%d)", count("Bear")-before)
	}
}

// Strutting Turkey puts a plain creature card onto the battlefield and
// combines an augment card with your host.
func TestF153StruttingTurkeyPutsOrCombines(t *testing.T) {
	g, me, _ := s709Table(t)
	bear := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Cub", TypeLine: "Creature — Bear", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	})
	f153Cast(t, g, me, "Strutting Turkey", "Host Creature — Bird", "{3}{W}", f153Turkey, []string{"W"}, 2, 2, "W", "W", "W", "W")
	f153Run(t, g, f153Answers{target: bear})
	if n := effectstest.CountOnBattlefield(g, "Cub", me.ID); n != 1 {
		t.Fatalf("%d Cubs on the battlefield, want 1", n)
	}

	g2, me2, _ := s709Table(t)
	camel := s709OnBattlefield(g2, me2.ID, f155CamelCard())
	aug := uuid.New()
	g2.WithWriteLock(func() {
		me2.Graveyard.PushTop(game.Card{InstanceID: aug, Name: "Rhino-", TypeLine: "Creature — Rhino", OracleID: f155Rhino, ManaCost: "{1}", Colors: []string{"W"}, Power: 1, Toughness: 4, Owner: me2.ID, Controller: me2.ID})
	})
	f153Cast(t, g2, me2, "Strutting Turkey", "Host Creature — Bird", "{3}{W}", f153Turkey, []string{"W"}, 2, 2, "W", "W", "W", "W")
	f153Run(t, g2, f153Answers{target: aug, host: camel})
	if c := effectstest.FindBattlefieldCardForTest(g2, camel); c == nil || c.Name != "Rhino-Shaggy Camel" {
		t.Fatalf("the augment card was not combined with the host: %+v", c)
	}
	if effectstest.CountOnBattlefield(g2, "Rhino-", me2.ID) != 0 {
		t.Error("the augment card also entered the battlefield")
	}
}
