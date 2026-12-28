package teststo

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_dies_moves_8743_test.go — #8743, the rest of the
// trig105 audit's dies and leaves-the-battlefield rows. Each board is one
// Wrath of God over the named cards, all of one seat's, at a four-seat
// table: the batches whose order can't matter open no prompt and end in one
// state in both orders, and those whose order can matter still ask.

type d8743Card struct {
	typeLine, oracle string
	power, toughness int
	counters         map[string]int
}

var d8743Cards = map[string]d8743Card{
	"Murderous Rider":          {"Creature — Zombie Knight", "1080c5b5-6651-4c6a-93e6-099fbe389e26", 2, 3, nil},
	"Enduring Curiosity":       {"Enchantment Creature — Cat Glimmer", "9d2460c3-8eeb-4f35-b6f6-748c478664c7", 4, 3, nil},
	"Persistent Constrictor":   {"Creature — Zombie Snake", "bf0ee9da-6071-440c-9149-d441f730fcfb", 5, 3, nil},
	"Otherworldly Escort":      {"Creature — Human Detective", "c0ebc1df-51ea-413b-bb88-7666a53ad783", 4, 3, nil},
	"Ashcloud Phoenix":         {"Creature — Phoenix", "fb2d7c3d-b68f-410e-9a73-cfcbfe702ade", 4, 1, nil},
	"Boss's Chauffeur":         {"Creature — Elf Citizen", "5a6176cc-98bf-43ac-815a-1f19c4e9329c", 0, 0, map[string]int{game.CounterPlusOne: 3}},
	"Dinosaur Egg":             {"Creature — Dinosaur Egg", "ac4d5a97-6177-4eac-b0f2-cf10531ad879", 0, 3, nil},
	"Bloodtracker":             {"Creature — Vampire Wizard", "fcf9ced2-867d-4bc5-b7b6-6153ed2cac97", 2, 2, map[string]int{game.CounterPlusOne: 2}},
	"Grothama, All-Devouring":  {"Legendary Creature — Wurm", "34fd52c1-3d81-4005-b826-eeefbd7fd874", 10, 8, nil},
	"Atsushi, the Blazing Sky": {"Legendary Creature — Dragon Spirit", "535f405d-94df-4f45-aedc-b331103720b7", 4, 4, nil},
	"Mari, the Killing Quill":  {"Legendary Creature — Vampire Assassin", "5f1fdc23-9af0-41a1-aeba-7288f9642734", 3, 2, nil},
	"Reveillark":               {"Creature — Elemental", "1be13ede-98f8-497e-800c-03e5802932b3", 4, 3, nil},
	"World Shaper":             {"Creature — Merfolk Shaman", "3c075bb6-1831-4521-bd8d-4ed2825ae796", 3, 3, nil},
	"Moldgraf Monstrosity":     {"Creature — Insect", "3c4d5392-27cf-492e-9ae1-dee330b82223", 8, 8, nil},
	"Skyfisher Spider":         {"Creature — Spider", "67158085-4807-4f0e-8599-c55ec7ec252e", 3, 3, nil},
	"Luminous Broodmoth":       {"Creature — Insect", "28c7c816-07e7-42fb-923c-bf149ba28b38", 3, 4, nil},
	"Blood Artist":             {"Creature — Vampire", bloodArtistOracle, 0, 1, nil},
	"Enduring Tenacity":        {"Enchantment Creature — Snake Glimmer", "98e698ae-1a69-469c-9cfb-0e3fedeb71d4", 4, 3, nil},
}

// d8743Board is one sweep. mode is the bullet a modal trigger picks, aims
// the graveyard cards a "target creature card" clause picks, by name.
type d8743Board struct {
	cards []string
	mode  int
	aims  []string
	setup func(t *testing.T, g *game.Game, me *game.Player)
}

func d8743Push(t *testing.T, g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	t.Helper()
	c, ok := d8743Cards[name]
	if !ok {
		t.Fatalf("no board card %q", name)
	}
	id := effectstest.B21Push(g, owner, name, c.typeLine, c.oracle, c.power, c.toughness)
	if spec, ok := effects.Lookup(c.oracle); ok && len(spec.PrintedKeywords) > 0 {
		u9494Set(g, id, func(card *game.Card) { card.Keywords = slices.Clone(spec.PrintedKeywords) })
	}
	u9494Set(g, id, func(card *game.Card) {
		for k, n := range c.counters {
			if card.Counters == nil {
				card.Counters = map[string]int{}
			}
			card.Counters[k] = n
		}
	})
	return id
}

// d8743Graveyard puts a card into p's graveyard.
func d8743Graveyard(p *game.Player, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID})
	return id
}

func d8743Play(t *testing.T, b d8743Board, order string) (asked bool, final string) {
	t.Helper()
	asked, final, _ = d8743Run(t, b, order)
	return asked, final
}

// d8743Run plays the sweep. order "" plays at "when it matters", "offered"
// and "reversed" at "always" with that answer. stuck names a prompt the run
// can't answer.
func d8743Run(t *testing.T, b d8743Board, order string) (asked bool, final, why string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i, p := range g.Seats {
		p.Library.Cards = nil
		for n := range 12 {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: fmt.Sprintf("Library %d-%d", i, n), TypeLine: "Artifact", ManaCost: "{2}", Owner: p.ID, Controller: p.ID})
		}
	}
	for _, name := range b.cards {
		d8743Push(t, g, me.ID, name)
	}
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	if b.setup != nil {
		b.setup(t, g, me)
	}
	effectstest.ToMain(t, g)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	if order != "" {
		me.TriggerOrder = game.TriggerOrderAlways
	}
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	for range 256 {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked, why = true, ch.TriggerOrderWhy
				ids := slices.Clone(ch.TriggerOrderIDs)
				if order == "reversed" {
					slices.Reverse(ids)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, ids)
			case game.PendingChoicePickTarget:
				refs := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
				if card, ok := g.LookupCardForEffect(ch.Source); ok && card.Name == "Reveillark" {
					refs = nil
					for _, name := range b.aims {
						for _, c := range me.Graveyard.Cards {
							if c.Name == name {
								refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: c.InstanceID})
							}
						}
					}
				}
				err = g.ResolvePickTargets(ch.ID, ch.Chooser, refs)
			case game.PendingChoiceModePick:
				err = g.ResolveModePick(ch.ID, ch.Chooser, []int{b.mode})
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(ch.ID, ch.Chooser, true)
			case game.PendingChoiceResolutionCast:
				effectstest.DeclineResolutionCast(t, g, ch.Chooser)
			case game.PendingChoiceMayCast:
				err = g.ResolveMayCast(ch.ID, ch.Chooser, false)
			case game.PendingChoiceScry:
				err = g.ResolveScry(ch.ID, ch.Chooser, ch.ScryCards, nil)
			case game.PendingChoiceCommanderReturn:
				err = g.ResolveCommanderReturn(ch.ID, ch.Chooser, true)
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) || g.State != game.StateActive {
			return asked, d8743Final(g), why
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false, "", ""
}

// d8743Final is u9494Final with the names in each hand, the order of each
// library, and the counters on exiled cards.
func d8743Final(g *game.Game) string {
	var out []string
	g.ReadSnapshot(func() {
		names := func(z *game.Zone) []string {
			var ns []string
			for _, c := range z.Cards {
				ns = append(ns, c.Name)
			}
			return ns
		}
		for i, p := range g.Seats {
			hand := names(p.Hand)
			sort.Strings(hand)
			out = append(out, fmt.Sprintf("seat %d hand %v library %v", i, hand, names(p.Library)))
		}
		for _, c := range g.Exile.Cards {
			out = append(out, fmt.Sprintf("exiled %s counters %v", c.Name, c.Counters))
		}
		for _, c := range g.Battlefield.Cards {
			out = append(out, fmt.Sprintf("%s face down %v", c.Name, c.FaceDown))
		}
	})
	sort.Strings(out)
	return u9494Final(g) + "\n" + strings.Join(out, "\n")
}

// d8743Quiet checks that each batch opens no prompt and that every order the
// seat could pick ends where the engine's own order does.
func d8743Quiet(t *testing.T, boards map[string]d8743Board) {
	t.Helper()
	for name, b := range boards {
		t.Run(name, func(t *testing.T) {
			asked, final, why := d8743Run(t, b, "")
			if asked {
				t.Fatalf("asked for an order that can't matter: %s", why)
			}
			askedAlways, offered := d8743Play(t, b, "offered")
			_, reversed := d8743Play(t, b, "reversed")
			if !askedAlways {
				t.Fatal("the triggers were not one batch")
			}
			if final != offered || offered != reversed {
				t.Errorf("the orders end apart:\nquiet:\n%s\noffered:\n%s\nreversed:\n%s", final, offered, reversed)
			}
		})
	}
}

// d8743Asks checks that each batch still asks, and that the two orders do
// end apart: the prompt gives the player a real choice.
func d8743Asks(t *testing.T, boards map[string]d8743Board) {
	t.Helper()
	for name, b := range boards {
		t.Run(name, func(t *testing.T) {
			if asked, _ := d8743Play(t, b, ""); !asked {
				t.Error("no prompt, though the order can matter")
			}
			_, offered := d8743Play(t, b, "offered")
			_, reversed := d8743Play(t, b, "reversed")
			if offered == reversed {
				t.Errorf("both orders end alike, so this board shows no choice:\n%s", offered)
			}
		})
	}
}

// A card's own move out of the graveyard touches nothing Blood Artist or
// another card's own move does.
func TestOwnGraveyardMovesAskForNoOrder(t *testing.T) {
	d8743Quiet(t, map[string]d8743Board{
		"Murderous Rider":        {cards: []string{"Murderous Rider", "Blood Artist"}},
		"Enduring Curiosity":     {cards: []string{"Enduring Curiosity", "Blood Artist"}},
		"Persistent Constrictor": {cards: []string{"Persistent Constrictor", "Blood Artist"}},
		"Otherworldly Escort":    {cards: []string{"Otherworldly Escort", "Blood Artist"}},
		"Ashcloud Phoenix":       {cards: []string{"Ashcloud Phoenix", "Blood Artist"}},
		"all five":               {cards: []string{"Murderous Rider", "Enduring Curiosity", "Persistent Constrictor", "Otherworldly Escort", "Ashcloud Phoenix"}},
	})
}

// Skyfisher Spider counts the creature cards in the graveyard the card
// leaves; two Riders go to the bottom of one library in the order picked;
// Enduring Tenacity, once back, sees the life Blood Artist gains.
func TestOwnGraveyardMovesAskBesideAReader(t *testing.T) {
	d8743Asks(t, map[string]d8743Board{
		"Murderous Rider":        {cards: []string{"Murderous Rider", "Skyfisher Spider"}},
		"Enduring Curiosity":     {cards: []string{"Enduring Curiosity", "Skyfisher Spider"}},
		"Persistent Constrictor": {cards: []string{"Persistent Constrictor", "Skyfisher Spider"}},
		"Otherworldly Escort":    {cards: []string{"Otherworldly Escort", "Skyfisher Spider"}},
		"Ashcloud Phoenix":       {cards: []string{"Ashcloud Phoenix", "Skyfisher Spider"}},
		"Enduring Tenacity":      {cards: []string{"Enduring Tenacity", "Blood Artist"}},
	})
}

// Two cards put on the bottom of one library: the order picked is the order
// they lie in.
func TestTwoCardsPutOnTheBottomAskForAnOrder(t *testing.T) {
	rider := d8743Cards["Murderous Rider"]
	d8743Cards["Second Rider"] = rider
	defer delete(d8743Cards, "Second Rider")
	d8743Asks(t, map[string]d8743Board{"two Riders": {cards: []string{"Murderous Rider", "Second Rider"}}})
}
