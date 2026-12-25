package testsr

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_modification_test.go — #7549, ADR 0013 §5a. A replacement
// effect that declares ReplacementEffect.Modification is applied beside
// another card's of the same modification without asking the affected
// player (CR 616.1), so a wrong declaration silently decides a game. The
// first test holds every declaration in the catalog to its Replace; the
// rest play the audited pairs with the real cards.

// modificationEvents builds the events a declared Replace is tried on, for
// one kind it watches. Each call builds them afresh, so a Replace that
// writes through a shared map or slice shows up in the comparison. A nil
// result is a kind no modification is defined for.
func modificationEvents(watch game.EventKind) []*game.ReplacementEvent {
	id := func(b byte) uuid.UUID { return uuid.UUID{0: 0x75, 1: 0x49, 15: b} }
	base := func(kind game.ReplacementEventKind) game.ReplacementEvent {
		return game.ReplacementEvent{ID: 7, Kind: kind, Actor: id(1), Source: id(2)}
	}
	var out []*game.ReplacementEvent
	switch watch {
	case game.EventDealDamage:
		for _, n := range []int{1, 2, 3, 4, 5, 7, 10, 23} {
			for _, combat := range []bool{false, true} {
				ev := base(game.RepEventDamage)
				ev.DamageSource, ev.DamageTarget = id(3), id(4)
				ev.DamageAmount, ev.IsCombatDamage = n, combat
				ev.SourceLKI = &game.Characteristic{Types: []string{"Creature"}}
				out = append(out, &ev)
			}
		}
	case game.EventCounterPlaced:
		for _, n := range []int{1, 2, 3, 4, 5, 7, 10, 23} {
			for _, name := range []string{game.CounterPlusOne, game.CounterMinusOne, "loyalty", "charge", "energy", "poison"} {
				ev := base(game.RepEventCounter)
				ev.CounterTarget, ev.CounterPlacer = id(5), id(6)
				ev.CounterName, ev.CounterDelta = name, n
				onPlayer := ev
				onPlayer.CounterTarget, onPlayer.CounterPlayer = uuid.Nil, id(7)
				out = append(out, &ev, &onPlayer)
			}
		}
	case game.EventChangeLife:
		for _, n := range []int{1, 2, 3, 4, 5, 7, 10, 23} {
			for _, sign := range []int{1, -1} {
				ev := base(game.RepEventLife)
				ev.LifePlayer, ev.LifeDelta = id(11), sign*n
				out = append(out, &ev)
			}
		}
	case game.EventTokenCreated:
		for _, n := range []int{1, 2, 3, 7} {
			ev := base(game.RepEventCreateTokens)
			ev.TokenController = id(8)
			ev.TokenGroups = []game.TokenGroup{
				{Template: game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, Count: n},
				{Template: game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}, Count: n + 1,
					Entry: game.TokenEntryOptions{Tapped: true, Counters: map[string]int{game.CounterPlusOne: 1}}},
				{Template: game.Card{Name: "Clue", TypeLine: "Token Artifact — Clue"}},
			}
			out = append(out, &ev)
		}
	case game.EventZoneMove, game.EventDiscardCard:
		for _, leg := range [][2]game.ZoneKind{
			{game.ZoneBattlefield, game.ZoneGraveyard}, {game.ZoneHand, game.ZoneGraveyard},
			{game.ZoneLibrary, game.ZoneGraveyard}, {game.ZoneStack, game.ZoneGraveyard},
			{game.ZoneStack, game.ZoneBattlefield}, {game.ZoneGraveyard, game.ZoneBattlefield},
			{"", game.ZoneBattlefield},
		} {
			kind := game.RepEventMove
			if watch == game.EventDiscardCard {
				kind = game.RepEventDiscard
			}
			ev := base(kind)
			ev.CardID, ev.OldZone, ev.NewZone, ev.NewZoneOwner = id(9), leg[0], leg[1], id(10)
			ev.Destruction = leg[0] == game.ZoneBattlefield
			ev.EntersWithCounters = map[string]int{"charge": 2}
			if kind == game.RepEventDiscard {
				ev.DiscardPlayer = id(10)
			}
			out = append(out, &ev)
		}
	}
	return out
}

// noDamageLeft writes the two ways a Replace leaves no damage (a canceled
// event, an amount of 0) as one: both deal none.
func noDamageLeft(ev *game.ReplacementEvent) {
	if ev.Kind == game.RepEventDamage && (ev.Canceled || ev.DamageAmount <= 0) {
		ev.Canceled, ev.DamageAmount = true, 0
	}
}

// modificationProblems is what is wrong with r's declaration, or nothing.
func modificationProblems(r game.ReplacementEffect) (problems []string) {
	defer func() {
		if p := recover(); p != nil {
			problems = append(problems, fmt.Sprintf("Replace reads the game: %v", p))
		}
	}()
	// A redirection's recipient is found on the board, so it can't be tried
	// here; replacement_order_suggest_test.go plays Palisade Giant's.
	if r.Modification.Redirects() {
		if !r.RedirectsDamage {
			return []string{"it declares a redirection and not RedirectsDamage"}
		}
		return nil
	}
	if r.Replace == nil || r.Optional || r.SelfReplacement ||
		r.RedirectsDamage || r.ActsOnItsSource || r.ThenInstead || r.Then.Key() != "" {
		return []string{"it is declared beside a question, a rider or the card's own move"}
	}
	if ownEntryRow(r) {
		problems = append(problems, ownEntryProblems(r)...)
	}
	// Two sources that differ in everything a Replace has read off one: a
	// fixed modification reads nothing from either.
	sources := []*game.Card{
		{InstanceID: uuid.New(), Controller: uuid.New(), Owner: uuid.New()},
		{InstanceID: uuid.New(), ObjectEpoch: 9, Controller: uuid.New(), Owner: uuid.New(), Power: 97, Toughness: 89,
			Tapped: true, Counters: map[string]int{game.CounterPlusOne: 31, "charge": 29}},
	}
	for _, watch := range r.Watches {
		if len(modificationEvents(watch)) == 0 {
			return append(problems, fmt.Sprintf("it watches %q, which this test can't check", watch))
		}
		for _, src := range sources {
			before := *src
			got, want := modificationEvents(watch), modificationEvents(watch)
			for i := range got {
				if !r.Modification.Apply(want[i]) {
					return append(problems, fmt.Sprintf("the modification has no meaning for a %q event", watch))
				}
				// A nil game: a Replace that reads the board panics.
				if err := r.Replace(got[i], nil, src); err != nil {
					return append(problems, fmt.Sprintf("Replace: %v", err))
				}
				noDamageLeft(got[i])
				noDamageLeft(want[i])
				if !reflect.DeepEqual(got[i], want[i]) {
					return append(problems, fmt.Sprintf("Replace is not the modification\n got %+v\nwant %+v", *got[i], *want[i]))
				}
			}
			if !reflect.DeepEqual(before, *src) {
				return append(problems, "Replace changes its own source")
			}
		}
	}
	return problems
}

// ownEntryRow is a row a permanent has on its own entry: one marked so, or
// one that applies to its own object entering without asking the game.
func ownEntryRow(r game.ReplacementEffect) (own bool) {
	if r.EntryOnly || r.SelfEntersTapped || r.SelfEntryCounters != nil {
		return true
	}
	defer func() {
		if recover() != nil {
			own = false
		}
	}()
	me := &game.Card{InstanceID: uuid.New()}
	entry := game.ReplacementEvent{Kind: game.RepEventMove, CardID: me.InstanceID, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield}
	if r.AppliesTo == nil || !r.AppliesTo(&entry, nil, me) {
		return false
	}
	entry.CardID = uuid.New()
	return !r.AppliesTo(&entry, nil, me) // Orb of Dreams' reaches every permanent
}

// ownEntryProblems is what is wrong with an own entry row's declaration
// (#7931): it must be an entry change, and the row must apply to every
// entry of its permanent and to nothing else. A row with a condition (a
// check land, "if you played it from your hand") stays undeclared. The
// condition may read the game, so a nil one panics into the caller's
// recover; one that reads the event is met by the variants.
func ownEntryProblems(r game.ReplacementEffect) (problems []string) {
	me := &game.Card{InstanceID: uuid.New(), Controller: uuid.New(), Owner: uuid.New()}
	for _, from := range []game.ZoneKind{game.ZoneStack, game.ZoneHand, game.ZoneLibrary, game.ZoneGraveyard, game.ZoneExile, game.ZoneCommand, ""} {
		for _, tapped := range []bool{false, true} {
			ev := game.ReplacementEvent{ID: 7, Kind: game.RepEventMove, Actor: uuid.New(), CardID: me.InstanceID,
				OldZone: from, NewZone: game.ZoneBattlefield, NewZoneOwner: me.Owner, EntersTapped: tapped}
			if r.AppliesTo == nil || !r.AppliesTo(&ev, nil, me) {
				problems = append(problems, fmt.Sprintf("its own entry from %q (tapped %v) isn't changed", from, tapped))
			}
			ev.CardID = uuid.New()
			if r.AppliesTo != nil && r.AppliesTo(&ev, nil, me) {
				problems = append(problems, "it changes another permanent's entry")
			}
		}
	}
	entry := &game.ReplacementEvent{Kind: game.RepEventMove, NewZone: game.ZoneBattlefield}
	if !r.Modification.Apply(entry) || entry.NewZone != game.ZoneBattlefield || !entry.EntersTapped && len(entry.EntersWithCounters) == 0 {
		problems = append(problems, "it is no entry change")
	}
	return problems
}

func TestReplacementModificationsAreWhatReplaceDoes(t *testing.T) {
	declared, own := 0, 0
	check := func(name string, slot int, r game.ReplacementEffect) {
		if !r.Modification.Declared() {
			return
		}
		declared++
		if ownEntryRow(r) {
			own++
		}
		for _, p := range modificationProblems(r) {
			t.Errorf("%s replacement %d (%q) declares a modification, but %s", name, slot, r.Label, p)
		}
	}
	for _, spec := range effects.All() {
		for i, r := range spec.Replacements {
			check(spec.Name, i, r)
		}
		for _, grant := range spec.Grants {
			for i, r := range grant.Replacements {
				check(spec.Name+" (grant)", i, r)
			}
		}
	}
	if declared-own < 140 || own < 800 {
		t.Errorf("%d declared modifications and %d of a card's own entry found, want at least 140 and 800: the test has lost sight of the catalog", declared-own, own)
	}
}

// The guard above is only as good as what it catches.
func TestAWrongModificationIsCaught(t *testing.T) {
	type replace = func(*game.ReplacementEvent, *game.Game, *game.Card) error
	effect := func(watch game.EventKind, m game.ReplacementModification, r replace) game.ReplacementEffect {
		return game.ReplacementEffect{Watches: []game.EventKind{watch}, Modification: m, Replace: r}
	}
	exile := func(ev *game.ReplacementEvent) {
		ev.NewZone, ev.NewZoneOwner = game.ZoneExile, uuid.Nil
	}
	may := effect(game.EventDealDamage, game.ModifyMultiply(2), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
		ev.DamageAmount *= 2
		return nil
	})
	if p := modificationProblems(may); len(p) != 0 {
		t.Fatalf("a plain doubler is refused: %v", p)
	}
	may.Optional = true
	guildgate := effects.SelfEntersTapped()
	if p := modificationProblems(guildgate); len(p) != 0 {
		t.Fatalf("a plain tapland is refused: %v", p)
	}
	fromHand := guildgate
	fromHand.AppliesTo = func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
		return guildgate.AppliesTo(ev, nil, src) && ev.OldZone == game.ZoneHand
	}
	checkLand := guildgate
	checkLand.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		return guildgate.AppliesTo(ev, g, src) && len(g.Seats) > 0
	}
	twoKinds := effects.SelfEntersTappedWithCounters("charge", 1)
	twoKinds.Replace = func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
		ev.EntersTapped = true
		ev.AddCounterAtETB("charge", 1)
		ev.AddCounterAtETB("stun", 1)
		return nil
	}
	for name, r := range map[string]game.ReplacementEffect{
		"a may":                          may,
		"an own entry from hand only":    fromHand,
		"an own entry with a condition":  checkLand,
		"an own entry with two counters": twoKinds,
		"a wrong factor": effect(game.EventDealDamage, game.ModifyMultiply(3), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount *= 2
			return nil
		}),
		"only combat damage": effect(game.EventDealDamage, game.ModifyMultiply(2), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			if ev.IsCombatDamage {
				ev.DamageAmount *= 2
			}
			return nil
		}),
		"a counter on the exiled card": effect(game.EventZoneMove, game.ModifyExileInstead(), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			exile(ev)
			ev.ExileCounter = "void"
			return nil
		}),
		"a link to its source": effect(game.EventZoneMove, game.ModifyExileInstead(), func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) error {
			exile(ev)
			ev.ExiledWith = game.PermissionCardRef{ID: src.InstanceID}
			return nil
		}),
		"life after the move": effect(game.EventZoneMove, game.ModifyExileInstead(), func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) error {
			exile(ev)
			g.Seats[0].Life -= 2
			return nil
		}),
		"tapped with a counter": effect(game.EventZoneMove, game.ModifyEntersTapped(), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.EntersTapped = true
			ev.AddCounterAtETB("stun", 1)
			return nil
		}),
		"its own power": effect(game.EventDealDamage, game.ModifyAdd(97), func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) error {
			ev.DamageAmount += src.Power
			return nil
		}),
		"another token": effect(game.EventTokenCreated, game.ModifyAdd(1), func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.TokenGroups = append(ev.TokenGroups, game.TokenGroup{Count: 1})
			return nil
		}),
	} {
		if len(modificationProblems(r)) == 0 {
			t.Errorf("%s: the declaration was accepted", name)
		}
	}
}

// seedReplacementCard puts the catalog card of that name on the
// battlefield and returns it.
func seedReplacementCard(t *testing.T, g *game.Game, name string, controller uuid.UUID) uuid.UUID {
	t.Helper()
	for _, s := range effects.All() {
		if s.Name == name {
			return effectstest.SeedReplacementPermanent(g, s.OracleID, name, controller)
		}
	}
	t.Fatalf("no catalog card %q", name)
	return uuid.Nil
}

func replacementOrderPrompts(g *game.Game) int {
	n := 0
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceReplacementOrder {
			n++
		}
	}
	return n
}

func TestSameModificationOnDifferentCardsIsNotAPrompt(t *testing.T) {
	soldier := game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}

	entersTapped := [][]string{
		{"Kismet", "Thalia, Heretic Cathar"},
		{"Authority of the Consuls", "Blind Obedience", "Imposing Sovereign"},
		{"Blind Obedience", "Thalia, Heretic Cathar"},
		{"Thalia, Heretic Cathar", "Urabrask the Hidden"},
	}
	for _, names := range entersTapped {
		t.Run(names[0]+" and "+names[1], func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, n := range names {
				seedReplacementCard(t, g, n, g.Seats[0].ID)
			}
			ids, err := g.CreateTokensForEffect(g.Seats[1].ID, soldier, 1, game.TokenEntryOptions{})
			if err != nil || replacementOrderPrompts(g) != 0 || len(ids) != 1 {
				t.Fatalf("tokens %v, err %v, %d ordering prompts; want one token and none", ids, err, replacementOrderPrompts(g))
			}
			if c, ok := g.LookupCardForEffect(ids[0]); !ok || !c.Tapped {
				t.Errorf("the token entered untapped")
			}
		})
	}

	counters := []struct {
		names []string
		want  int
	}{
		{[]string{"Ozolith, the Shattered Spire", "Winding Constrictor"}, 4},
		{[]string{"Pir, Imaginative Rascal", "Winding Constrictor"}, 4},
		{[]string{"Kami of Whispered Hopes", "Pir, Imaginative Rascal"}, 4},
		{[]string{"Hardened Scales", "Benevolent Hydra"}, 4},
		{[]string{"Doubling Season", "Primal Vigor"}, 8},
		{[]string{"Doubling Season", "Branching Evolution"}, 8},
		{[]string{"Doubling Season", "Vorinclex, Monstrous Raider"}, 8},
	}
	for _, tc := range counters {
		t.Run(tc.names[0]+" and "+tc.names[1], func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0].ID
			for _, n := range tc.names {
				seedReplacementCard(t, g, n, me)
			}
			bear := effectstest.SeedCreature(g, "Bears", me)
			err := g.AddCounterForEffect(bear, game.CounterPlusOne, 2)
			if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); err != nil || got != tc.want || len(g.PendingChoices) != 0 {
				t.Errorf("%d counters, err %v, %d prompts; want %d and none", got, err, len(g.PendingChoices), tc.want)
			}
		})
	}

	t.Run("Rest in Peace and Leyline of the Void", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		seedReplacementCard(t, g, "Rest in Peace", g.Seats[0].ID)
		seedReplacementCard(t, g, "Leyline of the Void", g.Seats[0].ID)
		bear := effectstest.SeedCreature(g, "Bears", g.Seats[1].ID)
		err := g.DestroyPermanentForEffect(bear)
		if err != nil || len(g.PendingChoices) != 0 || !g.Exile.Contains(bear) {
			t.Errorf("err %v, %d prompts, exiled %v; want the creature exiled with no prompt", err, len(g.PendingChoices), g.Exile.Contains(bear))
		}
	})

	for _, names := range [][]string{
		{"Anointed Procession", "Exalted Sunborn"}, {"Mondrak, Glory Dominus", "Exalted Sunborn"}, {"Doubling Season", "Primal Vigor"},
	} {
		t.Run(names[0]+" and "+names[1]+" tokens", func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, n := range names {
				seedReplacementCard(t, g, n, g.Seats[0].ID)
			}
			ids, err := g.CreateTokensForEffect(g.Seats[0].ID, soldier, 1, game.TokenEntryOptions{})
			if err != nil || len(ids) != 4 || len(g.PendingChoices) != 0 {
				t.Errorf("%d tokens, err %v, %d prompts; want 4 and none", len(ids), err, len(g.PendingChoices))
			}
		})
	}

	for _, names := range [][]string{
		{"Furnace of Rath", "Gisela, Blade of Goldnight"}, {"Dictate of the Twin Gods", "Gisela, Blade of Goldnight"},
		{"Gisela, Blade of Goldnight", "Gratuitous Violence"},
	} {
		t.Run(names[0]+" and "+names[1]+" damage", func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, n := range names {
				seedReplacementCard(t, g, n, g.Seats[0].ID)
			}
			bear := effectstest.SeedCreature(g, "Bears", g.Seats[0].ID)
			before := g.Seats[1].Life
			err := g.DealDamageToPlayerForEffect(bear, g.Seats[1].ID, 3)
			if lost := before - g.Seats[1].Life; err != nil || lost != 12 || len(g.PendingChoices) != 0 {
				t.Errorf("%d damage, err %v, %d prompts; want 12 and none", lost, err, len(g.PendingChoices))
			}
		})
	}
}

func TestMixedModificationsStillPrompt(t *testing.T) {
	cases := []struct {
		name  string
		cards []string
		event func(t *testing.T, g *game.Game)
	}{
		{"an adder and a doubler", []string{"Hardened Scales", "Branching Evolution"}, func(t *testing.T, g *game.Game) {
			if err := g.AddCounterForEffect(effectstest.SeedCreature(g, "Bears", g.Seats[0].ID), game.CounterPlusOne, 1); err != nil {
				t.Fatal(err)
			}
		}},
		{"a triple and a plus 2", []string{"Fiery Emancipation", "Torbran, Thane of Red Fell"}, func(t *testing.T, g *game.Game) {
			if err := g.DealDamageToPlayerForEffect(redBear(g, g.Seats[0].ID), g.Seats[1].ID, 1); err != nil {
				t.Fatal(err)
			}
		}},
		{"a double and a flat 1", []string{"Gisela, Blade of Goldnight", "Tor Wauki the Younger"}, func(t *testing.T, g *game.Game) {
			bear := effectstest.SeedCreature(g, "Bears", g.Seats[0].ID)
			if err := g.DealDamageToPlayerForEffect(bear, g.Seats[1].ID, 1); err != nil {
				t.Fatal(err)
			}
		}},
		{"a double and prevent half", []string{"Gisela, Blade of Goldnight", "Furnace of Rath"}, func(t *testing.T, g *game.Game) {
			bear := effectstest.SeedCreature(g, "Bears", g.Seats[1].ID)
			if err := g.DealDamageToPlayerForEffect(bear, g.Seats[0].ID, 5); err != nil {
				t.Fatal(err)
			}
		}},
		{"exile with a void counter", []string{"Rest in Peace", "Dauthi Voidwalker"}, dieAcross},
		{"exile and gain life", []string{"Rest in Peace", "The Darkness Crystal"}, dieAcross},
		{"exile and a Zombie", []string{"Rest in Peace", "Kalitas, Traitor of Ghet"}, dieAcross},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, n := range tc.cards {
				seedReplacementCard(t, g, n, g.Seats[0].ID)
			}
			tc.event(t, g)
			if replacementOrderPrompts(g) != 1 {
				t.Errorf("%d ordering prompts, want 1", replacementOrderPrompts(g))
			}
		})
	}
}

// dieAcross destroys a creature the replacements' controller doesn't have.
func dieAcross(t *testing.T, g *game.Game) {
	if err := g.DestroyPermanentForEffect(effectstest.SeedCreature(g, "Bears", g.Seats[1].ID)); err != nil {
		t.Fatal(err)
	}
}

// Mijo, the Bull adds 1 only to exactly 2 damage, so beside another +1 the
// order decides whether it applies: 2 is 4 with Mijo first and 3 after.
func TestAnAdderThatReadsTheAmountStillPrompts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seedReplacementCard(t, g, "Mijo, the Bull", g.Seats[0].ID)
	seedReplacementCard(t, g, "Tor Wauki the Younger", g.Seats[0].ID)
	bear := effectstest.SeedCreature(g, "Bears", g.Seats[0].ID)
	if err := g.DealDamageToPlayerForEffect(bear, g.Seats[1].ID, 2); err != nil {
		t.Fatal(err)
	}
	if replacementOrderPrompts(g) != 1 {
		t.Errorf("%d ordering prompts, want 1", replacementOrderPrompts(g))
	}
}

// #7929: multiplying commutes, and so does adding, so two different
// multipliers (or two different flat adders) on one event give the same
// amount in every order and apply without a prompt (CR 616.1).
func TestCommutingAmountsAreNotAPrompt(t *testing.T) {
	cases := []struct {
		name   string
		cards  []string // under seat 0, whose red source deals the damage
		amount int
		want   int
	}{
		{"Twinflame Tyrant and Fiery Emancipation", []string{"Twinflame Tyrant", "Fiery Emancipation"}, 2, 12},
		{"Furnace of Rath and City on Fire", []string{"Furnace of Rath", "City on Fire"}, 1, 6},
		{"three multipliers", []string{"Dictate of the Twin Gods", "Fiery Emancipation", "Gratuitous Violence"}, 1, 12},
		{"Torbran and Tor Wauki", []string{"Torbran, Thane of Red Fell", "Tor Wauki the Younger"}, 3, 6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, n := range tc.cards {
				seedReplacementCard(t, g, n, g.Seats[0].ID)
			}
			before := g.Seats[1].Life
			err := g.DealDamageToPlayerForEffect(redBear(g, g.Seats[0].ID), g.Seats[1].ID, tc.amount)
			if lost := before - g.Seats[1].Life; err != nil || lost != tc.want || replacementOrderPrompts(g) != 0 {
				t.Errorf("%d damage, err %v, %d ordering prompts; want %d and none", lost, err, replacementOrderPrompts(g), tc.want)
			}
		})
	}
}
