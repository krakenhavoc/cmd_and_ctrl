package teststo

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_library_rows_8742_test.go — #8742: combat-damage
// rows that search, look into, exile from or draw from a library. Each asked
// beside every other trigger. Now each asks only beside one that touches the
// same cards, shows a hidden one, or watches what it does. Bismuth
// Mindrender, Silent-Blade Oni and Rampant Frogantua ask on purpose.

const (
	t8742Higure  = "Higure, the Still Wind"
	t8742Hacker  = "Moon-Circuit Hacker"
	t8742Ojutai  = "Dragonlord Ojutai"
	t8742Shinobi = "Fallen Shinobi"
	t8742Nashi   = "Nashi, Moon Sage's Scion"
)

// t8742Table is one combat damage step: attackers of the active player, each
// having dealt 2 combat damage to the next opponent, or damage if it is set.
type t8742Table struct {
	attackers []string
	damage    int
	// theirs and mine are permanents put onto the battlefield first.
	theirs, mine []string
	// fresh leaves the attackers' entry in this turn's tally.
	fresh bool
	// library and hand are extra cards for the active player: a catalog
	// name each.
	library, hand []string
	setup         func(g *game.Game, me, opp *game.Player)
}

func (tb t8742Table) start(t *testing.T, mode game.TriggerOrderMode) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i, p := range g.Seats {
		p.TriggerOrder = mode
		p.Library.Cards, p.Hand.Cards = nil, nil
		for n := 0; n < 12; n++ {
			name, line := fmt.Sprintf("Library %d-%d", i, n), "Creature — Bear"
			if n == 4 {
				line = "Creature — Human Ninja"
			}
			effectstest.PushLibraryCardForTest(p, game.Card{Name: name, TypeLine: line})
		}
		effectstest.PushHandCardOfType(p, fmt.Sprintf("Hand %d", i), "Creature — Bear")
	}
	catalogCard := func(n string) game.Card {
		id := effectstest.OracleByName(n)
		if id == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		return game.Card{InstanceID: uuid.New(), Name: n, TypeLine: "Creature — Bear", OracleID: id, Owner: me.ID, Controller: me.ID}
	}
	for _, n := range tb.library {
		effectstest.PushLibraryCardForTest(me, catalogCard(n))
	}
	for _, n := range tb.hand {
		me.Hand.PushTop(catalogCard(n))
	}
	push := func(p *game.Player, names []string) (out []uuid.UUID) {
		for _, n := range names {
			line := "Creature — Human Ninja"
			switch n {
			case "Psychogenic Probe":
				line = "Artifact"
			case "Night of Souls' Betrayal":
				line = "Enchantment"
			}
			out = append(out, effectstest.PushCatalogPermanent(g, p.ID, n, line, catalogCard(n).OracleID, false))
		}
		return out
	}
	push(opp, tb.theirs)
	push(me, tb.mine)
	ids := push(me, tb.attackers)
	if tb.setup != nil {
		tb.setup(g, me, opp)
	}
	damage := max(tb.damage, 2)
	g.WithWriteLock(func() {
		for _, id := range ids {
			delete(g.TurnTally.Entered, id)
			if tb.fresh {
				if g.TurnTally.Entered == nil {
					g.TurnTally.Entered = map[uuid.UUID]int{}
				}
				g.TurnTally.Entered[id] = 1
			}
		}
		for _, id := range ids {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: id, Target: opp.ID, Amount: damage, Combat: true})
		}
	})
	return g, me
}

// t8742Settle resolves the stack, taking every option, and returns the
// first order prompt. reverse answers an order prompt back to front. A pick
// takes the first card offered by name, so it doesn't follow the order the
// engine lists them in.
func t8742Settle(t *testing.T, g *game.Game, reverse bool) *game.PendingChoice {
	t.Helper()
	first := func(ids []uuid.UUID) []uuid.UUID {
		if len(ids) == 0 {
			return nil
		}
		ids = append([]uuid.UUID(nil), ids...)
		sort.Slice(ids, func(i, j int) bool {
			return effectstest.CardByID(g, ids[i]).Name < effectstest.CardByID(g, ids[j]).Name
		})
		return ids[:1]
	}
	var asked *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) == 0 {
			if effectstest.StackFullyEmpty(g) {
				return asked
			}
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass %d: %v", i, err)
			}
			continue
		}
		c := g.PendingChoices[0]
		var err error
		switch c.Kind {
		case game.PendingChoiceTriggerOrder:
			if asked == nil {
				cp := *c
				asked = &cp
			}
			order := append([]uuid.UUID(nil), c.TriggerOrderIDs...)
			if reverse {
				for a, b := 0, len(order)-1; a < b; a, b = a+1, b-1 {
					order[a], order[b] = order[b], order[a]
				}
			}
			err = g.ResolveTriggerOrder(c.ID, c.Chooser, order)
		case game.PendingChoiceTriggerPrompt:
			err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
		case game.PendingChoicePayUnless:
			err = g.ResolvePayUnless(c.ID, c.Chooser, false)
		case game.PendingChoiceCommanderReturn:
			err = g.ResolveCommanderReturn(c.ID, c.Chooser, true)
		case game.PendingChoiceConfirm:
			err = g.ResolveConfirm(c.ID, c.Chooser, true)
		case game.PendingChoicePickTarget:
			if ids := first(c.PickTargetCards); len(ids) > 0 {
				err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: ids[0]})
			} else {
				err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: c.PickTargetPlayers[0]})
			}
		case game.PendingChoiceChooseCards:
			err = g.ResolveChooseCards(c.ID, c.Chooser, first(c.ChooseCards))
		case game.PendingChoicePutInLibrary:
			err = g.ResolvePutInLibrary(c.ID, c.Chooser, c.ScryCards, nil)
		case game.PendingChoiceSearchLibrary:
			if err = g.BeginSearchLibrary(c.ID, c.Chooser); err == nil {
				err = g.ResolveSearchLibrary(c.ID, c.Chooser, first(g.PendingChoices[0].SearchCards))
			}
		default:
			t.Fatalf("a %q prompt this test cannot answer", c.Kind)
		}
		if err != nil {
			t.Fatalf("answering %q: %v", c.Kind, err)
		}
	}
	t.Fatal("the stack never settled")
	return nil
}

// t8742State is everything the order could change: life, each zone's cards,
// the counters and tapped state of the battlefield, and who may play what is
// in exile. A library is listed top to bottom, or by name after a shuffle.
func t8742State(g *game.Game, shuffled bool) string {
	var b strings.Builder
	list := func(label string, cards []game.Card, inOrder bool) {
		out := make([]string, 0, len(cards))
		for _, c := range cards {
			out = append(out, fmt.Sprintf("%s%v%v", c.Name, c.Counters, c.Tapped))
		}
		if !inOrder {
			sort.Strings(out)
		}
		fmt.Fprintf(&b, "%s: %s\n", label, strings.Join(out, ", "))
	}
	for i, p := range g.Seats {
		fmt.Fprintf(&b, "seat %d life %d\n", i, p.Life)
		list("library", p.Library.Cards, !shuffled)
		list("hand", p.Hand.Cards, false)
		list("graveyard", p.Graveyard.Cards, false)
		var may []string
		for _, perm := range p.CastPermissions {
			for _, ref := range perm.Cards {
				may = append(may, effectstest.CardByID(g, ref.ID).Name+perm.Cost)
			}
		}
		sort.Strings(may)
		fmt.Fprintf(&b, "may play: %v\n", may)
	}
	list("battlefield", g.Battlefield.Cards, false)
	list("exile", g.Exile.Cards, false)
	return b.String()
}

// The rows beside partners that touch no library or hand of theirs: a
// counter on the partner, a token, and each other where they work on
// different cards. No prompt, and the state both orders give.
func TestLibraryRowsBesideWhatTheyCantTouchDoNotAsk8742(t *testing.T) {
	parallelUnlessRace(t)
	type pair struct {
		name     string
		tb       t8742Table
		shuffled bool
		did      string
	}
	var pairs []pair
	for _, partner := range []string{"Slith Strider", "Precinct Captain"} {
		for _, r := range []pair{
			{name: t8742Higure, shuffled: true, did: "hand: Hand 0map[]false, Library 0-4map[]false\n"},
			{name: t8742Ojutai, did: "hand: Hand 0map[]false, Library 0-0map[]false\n"},
			{name: t8742Shinobi, did: "exile: Library 1-0map[]false, Library 1-1map[]false\n"},
			{name: t8742Nashi, did: "exile: Library 0-0map[]false, Library 1-0map[]false, Library 2-0map[]false, Library 3-0map[]false\n"},
			{name: t8742Hacker, did: "graveyard: Hand 0map[]false\n"},
		} {
			r.tb.attackers = []string{r.name, partner}
			r.name += " beside " + partner
			pairs = append(pairs, r)
		}
	}
	pairs = append(pairs,
		// A Hacker that entered this turn is a "you may draw a card", as
		// Ninja of the Deep Hours is: the same two decisions either way.
		pair{name: "fresh Hacker beside Ninja of the Deep Hours", did: "hand: Hand 0map[]false, Library 0-0map[]false, Library 0-1map[]false\n",
			tb: t8742Table{attackers: []string{t8742Hacker, "Ninja of the Deep Hours"}, fresh: true}},
		// Exiling the opponent's cards beside a draw that isn't optional.
		pair{name: "Fallen Shinobi beside Soulknife Spy", did: "exile: Library 1-0map[]false, Library 1-1map[]false\n",
			tb: t8742Table{attackers: []string{t8742Shinobi, "Soulknife Spy"}}},
	)
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			g, _ := p.tb.start(t, game.TriggerOrderWhenItMatters)
			if ch := t8742Settle(t, g, false); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			got := t8742State(g, p.shuffled)
			if !strings.Contains(got, p.did) {
				t.Errorf("the row did not do its part, want %q in\n%s", p.did, got)
			}
			for _, reverse := range []bool{false, true} {
				h, _ := p.tb.start(t, game.TriggerOrderAlways)
				if t8742Settle(t, h, reverse) == nil {
					t.Fatal("a player who always orders wasn't asked: the comparison proves nothing")
				}
				if other := t8742State(h, p.shuffled); other != got {
					t.Errorf("reversed %v gives another state:\n%s\nwant\n%s", reverse, other, got)
				}
			}
		})
	}
}

// Whatever touches the same cards, shows a hidden one before a choice, or
// watches what the row does keeps the prompt.
func TestLibraryRowsStillAskWhereTheOrderShows8742(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		tb   t8742Table
	}{
		{"Higure beside a draw", t8742Table{attackers: []string{t8742Higure, "Soulknife Spy"}}},
		{"Higure beside a scry", t8742Table{attackers: []string{t8742Higure, "Windrider Patrol"}}},
		{"Higure beside a mill", t8742Table{attackers: []string{t8742Higure, "Festerleech"}}},
		{"Higure beside Ojutai", t8742Table{attackers: []string{t8742Higure, t8742Ojutai}}},
		{"Higure beside cards exiled face up", t8742Table{attackers: []string{t8742Higure, t8742Shinobi}}},
		{"Higure with a shuffle watcher", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, theirs: []string{"Psychogenic Probe"}}},
		{"Higure with a search watcher", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, theirs: []string{"Archivist of Oghma"}}},
		{"Higure with a search taken over", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, theirs: []string{"Opposition Agent"}}},
		{"Higure with a search narrowed", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, theirs: []string{"Aven Mindcensor"}}},
		{"Higure with a card castable while searching", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, library: []string{"Panglacial Wurm"}}},
		{"the same card in hand", t8742Table{attackers: []string{t8742Higure, "Slith Strider"}, hand: []string{"Panglacial Wurm"}}},
		{"Ojutai beside a draw", t8742Table{attackers: []string{t8742Ojutai, "Soulknife Spy"}}},
		{"Ojutai beside a scry", t8742Table{attackers: []string{t8742Ojutai, "Windrider Patrol"}}},
		{"Ojutai beside a mill", t8742Table{attackers: []string{t8742Ojutai, "Festerleech"}}},
		{"Ojutai beside cards exiled face up", t8742Table{attackers: []string{t8742Ojutai, t8742Shinobi}}},
		{"Shinobi beside the opponent's exiled top card", t8742Table{attackers: []string{t8742Shinobi, t8742Nashi}}},
		{"Shinobi beside a may draw", t8742Table{attackers: []string{t8742Shinobi, "Ninja of the Deep Hours"}}},
		{"Nashi beside your draw", t8742Table{attackers: []string{t8742Nashi, "Soulknife Spy"}}},
		{"Nashi beside your scry", t8742Table{attackers: []string{t8742Nashi, "Windrider Patrol"}}},
		{"Hacker beside a draw", t8742Table{attackers: []string{t8742Hacker, "Soulknife Spy"}}},
		{"Hacker beside Ninja of the Deep Hours", t8742Table{attackers: []string{t8742Hacker, "Ninja of the Deep Hours"}}},
		{"fresh Hacker beside a scry", t8742Table{attackers: []string{t8742Hacker, "Windrider Patrol"}, fresh: true}},
		{"fresh Hacker beside cards exiled face up", t8742Table{attackers: []string{t8742Hacker, t8742Shinobi}, fresh: true}},
		{"Hacker with madness in the library", t8742Table{attackers: []string{t8742Hacker, "Slith Strider"}, library: []string{"Basking Rootwalla"}}},
		{"Hacker with madness in hand", t8742Table{attackers: []string{t8742Hacker, "Slith Strider"}, hand: []string{"Basking Rootwalla"}}},
		{"Hacker with a discard watcher", t8742Table{attackers: []string{t8742Hacker, "Slith Strider"}, mine: []string{"Archfiend of Ifnir"}}},
		{"Ojutai beside a proliferate", t8742Table{attackers: []string{t8742Ojutai, "Bloated Contaminator"}}},
		{"Shinobi with an exile watcher", t8742Table{attackers: []string{t8742Shinobi, "Slith Strider"}, theirs: []string{"Laelia, the Blade Reforged"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _ := c.tb.start(t, game.TriggerOrderWhenItMatters)
			if effectstest.SettleUntilOrderPrompt(t, g) == nil {
				t.Fatal("the order can show, and nothing was asked")
			}
		})
	}
}

// A fresh Hacker discards nothing, so a madness card is no reason to ask.
func TestAFreshHackerReadsNoDiscard8742(t *testing.T) {
	g, me := t8742Table{attackers: []string{t8742Hacker, "Slith Strider"}, fresh: true, hand: []string{"Basking Rootwalla"}}.start(t, game.TriggerOrderWhenItMatters)
	if ch := t8742Settle(t, g, false); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := me.Graveyard.Size(); n != 0 {
		t.Errorf("%d cards discarded, want none", n)
	}
}

// A draw from an empty library can take the Hacker's controller out of the
// game, with the rest of the batch.
func TestTheHackersDrawFromAnEmptyLibraryAsks8742(t *testing.T) {
	g, _ := t8742Table{attackers: []string{t8742Hacker, "Slith Strider"}, fresh: true,
		setup: func(_ *game.Game, me, _ *game.Player) { me.Library.Cards = nil }}.start(t, game.TriggerOrderWhenItMatters)
	if effectstest.SettleUntilOrderPrompt(t, g) == nil {
		t.Fatal("the draw can lose the game, and nothing was asked")
	}
}

// Ojutai has no "you may": the sentence speaks of its pick.
func TestTheOjutaiPromptNamesThePick8742(t *testing.T) {
	g, _ := t8742Table{attackers: []string{t8742Ojutai, "Soulknife Spy"}}.start(t, game.TriggerOrderWhenItMatters)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("nothing was asked")
	}
	want := "Dragonlord Ojutai's pick is made as it resolves, and another of these triggers could change what you know by then."
	if ch.TriggerOrderWhy != want {
		t.Errorf("the prompt says %q, want %q", ch.TriggerOrderWhy, want)
	}
}

// Left asking on purpose. Bismuth Mindrender and Silent-Blade Oni offer a
// cast while they resolve (CR 608.2g): the spell goes on the stack above the
// triggers still waiting and can do anything to them. Rampant Frogantua puts
// any number of milled lands onto the battlefield together, which the
// one-land step can't describe.
func TestRowsLeftAskingOnPurpose8742(t *testing.T) {
	parallelUnlessRace(t)
	for _, n := range []string{"Bismuth Mindrender", "Silent-Blade Oni", "Rampant Frogantua"} {
		t.Run(n, func(t *testing.T) {
			for _, r := range game.CatalogTriggers(effectstest.OracleByName(n)) {
				if len(r.Footprint) > 0 {
					t.Errorf("%q declares %v, which can't describe it", r.Key, r.Footprint)
				}
			}
			g, _ := t8742Table{attackers: []string{n, "Slith Strider"}}.start(t, game.TriggerOrderWhenItMatters)
			if effectstest.SettleUntilOrderPrompt(t, g) == nil {
				t.Fatal("nothing was asked")
			}
		})
	}
}
