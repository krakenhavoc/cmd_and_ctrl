package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// largepox_s9_19_test.go — Largepox (GAP9 seam S9-19, batch h031, #6479).

const s919Largepox = "5eee53e8-dd44-4b75-a8eb-18f8721bd6ac"

func TestS919LargepoxIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(s919Largepox)
	if !ok || spec.Name != "Largepox" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Largepox: %v %+v", ok, spec.Completeness)
	}
}

func s919Perm(g *game.Game, owner uuid.UUID, name, typeLine string, counters map[string]int) uuid.UUID {
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: owner, Controller: owner,
		Power: 1, Toughness: 1, Counters: counters,
	})
	return id
}

// s919Answer answers every open question until none is left: the first
// candidate of a pick or an edict, and, for an option pick, the option
// labelled `kind` when there is one.
func s919Answer(t *testing.T, g *game.Game, kind string) (kindAsked bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil {
				c = pc
				break
			}
		}
		if c == nil {
			if len(g.StackMeta) > 0 {
				effectstest.PassPriorityAroundTable(t, g)
				continue
			}
			return kindAsked
		}
		switch {
		case effectstest.IsSacrificePrompt(c):
			effectstest.AnswerSacrifice(t, g, c.Chooser, c.ChooseCards[0])
		case c.Kind == game.PendingChoiceChooseCards:
			if err := g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:max(c.ChooseMin, 1)]); err != nil {
				t.Fatalf("answer %q: %v", c.Reason, err)
			}
		case c.Kind == game.PendingChoiceOptionPick:
			kindAsked = true
			idx := 0
			for j, o := range c.PickOptions {
				if o.Label == kind {
					idx = j
				}
			}
			if err := g.ResolveOptionPick(c.ID, c.Chooser, idx); err != nil {
				t.Fatalf("answer %q: %v", c.Reason, err)
			}
		default:
			t.Fatalf("unexpected question %s %q", c.Kind, c.Reason)
		}
	}
	t.Fatal("Largepox never finished")
	return false
}

func TestS919LargepoxDoesEveryStepToEveryPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	golem := s919Perm(g, me.ID, "Golem", "Artifact Creature — Golem", nil)
	bear := s919Perm(g, me.ID, "Bear", "Creature — Bear", nil)
	aura := s919Perm(g, me.ID, "Ward", "Enchantment", nil)
	land := s919Perm(g, me.ID, "Swamp", "Basic Land — Swamp", nil)
	walker := s919Perm(g, me.ID, "Walker", "Legendary Planeswalker — Test", map[string]int{game.CounterLoyalty: 3})
	kin := s919Perm(g, me.ID, "Kin", "Tribal Enchantment — Elf", nil)
	kindred := s919Perm(g, me.ID, "Kindred Kin", "Kindred Artifact — Elf", nil)
	keep := s919Perm(g, me.ID, "Keeper", "Artifact", map[string]int{"charge": 1, game.CounterPlusOne: 2})
	// Keeper is an artifact too: the artifact edict must not take it.
	effectstest.PushVanillaCreature(g, me.ID, "Other Golem", 1, 1)
	gy := game.NewCard("Old Card", me.ID)
	me.Graveyard.PushTop(gy)

	lives, hands, libs, exiles := map[uuid.UUID]int{}, map[uuid.UUID]int{}, map[uuid.UUID]int{}, 0
	for _, p := range g.Seats {
		lives[p.ID], hands[p.ID], libs[p.ID] = p.Life, p.Hand.Size(), p.Library.Size()
	}
	if g.Exile != nil {
		exiles = g.Exile.Size()
	}
	effectstest.CastCatalogSpell(t, g, "Largepox", "Sorcery", s919Largepox, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Answer, keeping the artifact Keeper out of the artifact edict.
	for i := 0; i < 200; i++ {
		c := effectstest.SacrificeChoiceFor(g, me.ID)
		if c == nil || !effectstest.EdictOffers(c.ChooseCards, golem) || !effectstest.EdictOffers(c.ChooseCards, keep) {
			break
		}
		effectstest.AnswerSacrifice(t, g, me.ID, golem)
	}
	if !s919Answer(t, g, "charge") {
		t.Error("the player whose permanent has two kinds of counter was not asked which to remove")
	}

	for _, p := range g.Seats {
		if p.Life != lives[p.ID]-1 {
			t.Errorf("%s life %d, want %d", p.Name, p.Life, lives[p.ID]-1)
		}
		if p.Hand.Size() != max(hands[p.ID]-1, 0) {
			t.Errorf("%s hand %d, want %d", p.Name, p.Hand.Size(), hands[p.ID]-1)
		}
		if p.Library.Size() != libs[p.ID]-1 {
			t.Errorf("%s library %d, want %d (one milled)", p.Name, p.Library.Size(), libs[p.ID]-1)
		}
		if n := p.Counters[game.CounterPoison]; n != 1 {
			t.Errorf("%s has %d poison counters, want 1", p.Name, n)
		}
	}
	// One permanent for each type: the artifact creature went as the
	// artifact, so the creature edict took another creature.
	for name, id := range map[string]uuid.UUID{"Golem": golem, "Swamp": land, "Walker": walker} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s was not sacrificed", name)
		}
	}
	// The enchantment edict took Ward or Kin, and the tribal one the other
	// tribal permanent: two of Ward, Kin and Kindred Kin are gone.
	gone := 0
	for _, id := range []uuid.UUID{aura, kin, kindred} {
		if !g.Battlefield.Contains(id) {
			gone++
		}
	}
	if gone != 2 {
		t.Errorf("%d of the enchantment and the two tribal permanents were sacrificed, want 2", gone)
	}
	creatures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsCreature() {
			creatures++
		}
	}
	if creatures != 1 {
		t.Errorf("%d creatures left (Bear %v), want one of the two non-artifact creatures sacrificed", creatures, g.Battlefield.Contains(bear))
	}
	c, ok := g.LookupCardForEffect(keep)
	if !ok || !g.Battlefield.Contains(keep) {
		t.Fatal("Keeper left the battlefield")
	}
	if c.Counters["charge"] != 0 || c.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("Keeper's counters are %v, want the charge counter removed", c.Counters)
	}
	if g.Exile == nil || g.Exile.Size() <= exiles {
		t.Error("no graveyard card was exiled")
	}
}

// TestS919LargepoxOnAnEmptyBoardStillTakesLifeAndGivesPoison — with no
// permanents, no counters and nothing in any graveyard, every step a
// player can't do is skipped (CR 608.2c) and the chain still reaches the
// life loss, the mill and the poison counter.
func TestS919LargepoxOnAnEmptyBoardStillTakesLifeAndGivesPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	lives, libs := map[uuid.UUID]int{}, map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID], libs[p.ID] = p.Life, p.Library.Size()
	}
	effectstest.CastCatalogSpell(t, g, "Largepox", "Sorcery", s919Largepox, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if s919Answer(t, g, "") {
		t.Error("a counter kind was asked with no counters on the board")
	}
	for _, p := range g.Seats {
		if p.Life != lives[p.ID]-1 || p.Counters[game.CounterPoison] != 1 || p.Library.Size() != libs[p.ID]-1 {
			t.Errorf("%s: life %d (was %d), poison %d, library %d (was %d)", p.Name, p.Life, lives[p.ID], p.Counters[game.CounterPoison], p.Library.Size(), libs[p.ID])
		}
	}
}
