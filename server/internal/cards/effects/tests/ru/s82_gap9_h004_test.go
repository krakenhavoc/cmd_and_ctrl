package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h004_test.go — S82 GAP9 batch h004 (#6479).

const gap9H004Bloodbile = "0c6df20b-c553-4910-8d3b-570278cc967a"

func TestGap9H004CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H004Bloodbile, "The Bloodbile Swarm")
}

func gap9H004Swarm(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	swarm := effectstest.B12Push(g, me.ID, "The Bloodbile Swarm", "Legendary Creature — Elemental Insect", gap9H004Bloodbile, 6, 6)
	return g, me, opp, swarm
}

// "Other creatures are Blood artifacts in addition to their other types":
// every other creature, either side's, and not the Swarm.
func TestGap9H004BloodbileSwarmMakesOtherCreaturesBloodArtifacts(t *testing.T) {
	g, me, opp, swarm := gap9H004Swarm(t)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for name, id := range map[string]uuid.UUID{"my Bear": mine, "their Bear": theirs} {
		if !effectstest.HasEffectiveType(t, g, id, "Artifact") || !slices.Contains(effectstest.EffectiveSubtypes(t, g, id), "Blood") {
			t.Errorf("%s is not a Blood artifact: %v %v", name, effectstest.EffectiveTypes(t, g, id), effectstest.EffectiveSubtypes(t, g, id))
		}
		if !slices.Contains(effectstest.EffectiveSubtypes(t, g, id), "Bear") {
			t.Errorf("%s lost its other types", name)
		}
	}
	if effectstest.HasEffectiveType(t, g, swarm, "Artifact") || slices.Contains(effectstest.EffectiveSubtypes(t, g, swarm), "Blood") {
		t.Error("the Swarm itself became a Blood artifact")
	}
}

// The granted Blood ability costs {1}, {T}, a discard and the creature
// itself, and draws a card. Sacrificing the nontoken creature that way
// triggers the Swarm: the card is exiled, perpetually gains prismatic, and
// the Swarm's controller may cast it, paying with mana of any type.
func TestGap9H004BloodbileSwarmGrantedLootAndSacrificeTrigger(t *testing.T) {
	g, me, _, _ := gap9H004Swarm(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	filler := effectstest.HandCardFull(me, "Filler", "Instant", "{U}", "", nil)
	effectstest.SeedLibrary(me, "Drawn")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{filler}}); err == nil {
		t.Fatal("activated the Blood ability with no mana")
	}
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated the Blood ability without discarding a card")
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{filler}}); err != nil {
		t.Fatalf("activate the granted Blood ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !slices.ContainsFunc(me.Hand.Cards, func(c game.Card) bool { return c.Name == "Drawn" }) {
		t.Error("the Blood ability did not draw a card")
	}
	if !effectstest.InExile(g, bear) {
		t.Fatalf("the sacrificed Bear is in %v, want exile", effectstest.ZoneOf(g, bear))
	}
	if !effectstest.InExile(g, filler) && effectstest.ZoneOf(g, filler) != game.ZoneGraveyard {
		t.Errorf("the discarded instant is in %v", effectstest.ZoneOf(g, filler))
	}
	if effectstest.InExile(g, filler) {
		t.Error("a discarded noncreature card was exiled")
	}
	c, _ := effectstest.ExileCard(g, bear)
	if !game.HasPrismatic(&c) {
		t.Error("the exiled card did not gain prismatic")
	}
	// Prismatic: {1}{G} paid with two blue mana.
	effectstest.FillPoolColored(me, "U", 2)
	if err := effectstest.CastFromExile(t, g, me.ID, bear); err != nil {
		t.Fatalf("cast the exiled card with mana of any type: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the cast Bear did not resolve onto the battlefield")
	}
}

// Any player's sacrifice or discard counts, and the card goes to the Swarm's
// controller to cast; a token, a discarded noncreature card and a sacrificed
// noncreature permanent do nothing.
func TestGap9H004BloodbileSwarmWatchesEveryPlayer(t *testing.T) {
	g, me, opp, _ := gap9H004Swarm(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.SacrificeNow(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, theirs) {
		t.Fatalf("their sacrificed creature is in %v, want exile", effectstest.ZoneOf(g, theirs))
	}
	if !effectstest.PermissionLive(g, effectstest.ExiledPermission(g, theirs), me.ID) {
		t.Error("the Swarm's controller may not cast the exiled card")
	}
	if effectstest.PermissionLive(g, effectstest.ExiledPermission(g, theirs), opp.ID) {
		t.Error("the card's owner was given the cast")
	}

	rock := effectstest.B12Push(g, opp.ID, "Rock", "Artifact", "", 0, 0)
	effectstest.SacrificeNow(t, g, opp.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, rock) {
		t.Error("a sacrificed noncreature permanent was exiled")
	}

	beast := uuid.New()
	opp.Hand.Cards = nil
	opp.Hand.PushTop(game.Card{InstanceID: beast, Name: "Beast", TypeLine: "Creature — Beast", ManaCost: "{2}{G}", Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, beast) {
		t.Errorf("a discarded creature card is in %v, want exile", effectstest.ZoneOf(g, beast))
	}
	bolt := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Bolt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, bolt) {
		t.Error("a discarded instant was exiled")
	}
}

// --- Dr. Julius Jumblemorph --------------------------------------------------

const (
	gap9H004Jumblemorph = "38f43685-7aab-4a0e-8a46-717632b50694"
	gap9H004Engine      = "50e6558d-5a70-4c12-9c3e-a9657ef26222" // Gnome-Made Engine, a host
	gap9H004Steam       = "7ddc0b0a-75f6-413c-8bcc-c7a1bccb1c2f" // Steam-Powered, an augment card
)

func TestGap9H004JumblemorphIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H004Jumblemorph, "Dr. Julius Jumblemorph")
}

// gap9H004JumblemorphTable puts Jumblemorph onto my battlefield, Steam-Powered
// and a non-augment creature into my library (and, with inYard, a second
// Steam-Powered into my graveyard), and the host into my hand.
func gap9H004JumblemorphTable(t *testing.T) (*game.Game, *game.Player, game.Card, game.Card, game.Card) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Dr. Julius Jumblemorph", "Legendary Creature", gap9H004Jumblemorph, 4, 4)
	steam := game.Card{InstanceID: uuid.New(), Name: "Steam-Powered", TypeLine: "Artifact Creature — Construct", OracleID: gap9H004Steam, Toughness: 4, Owner: me.ID, Controller: me.ID}
	bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	yard := game.Card{InstanceID: uuid.New(), Name: "Steam-Powered", TypeLine: "Artifact Creature — Construct", OracleID: gap9H004Steam, Toughness: 4, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(steam)
	me.Library.PushTop(bear)
	me.Graveyard.PushTop(yard)
	return g, me, steam, bear, yard
}

func gap9H004EnterHost(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	return effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Gnome-Made Engine", TypeLine: "Host Artifact Creature — Construct", OracleID: gap9H004Engine, ManaCost: "{4}", Power: 2, Toughness: 2})
}

// Jumblemorph is every creature type, on the battlefield and in a library.
func TestGap9H004JumblemorphIsEveryCreatureType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Dr. Julius Jumblemorph", "Legendary Creature", gap9H004Jumblemorph, 4, 4)
	c, _ := g.LookupCardForEffect(id)
	for _, sub := range []string{"Elf", "Sliver", "Gnome"} {
		if !c.HasSubtype(sub) {
			t.Errorf("Jumblemorph is not a %s", sub)
		}
	}
	lib := game.Card{InstanceID: uuid.New(), Name: "Dr. Julius Jumblemorph", TypeLine: "Legendary Creature", OracleID: gap9H004Jumblemorph, Keywords: []string{game.KeywordChangeling}, Owner: me.ID, Controller: me.ID}
	if !lib.HasSubtype("Wizard") {
		t.Error("the card in a library is not every creature type")
	}
}

// A host entering: yes, search the library, find Steam-Powered (the
// non-augment creature is not offered), and it is combined with that host.
func TestGap9H004JumblemorphCombinesAnAugmentFromTheLibrary(t *testing.T) {
	g, me, steam, bear, yard := gap9H004JumblemorphTable(t)
	host := gap9H004EnterHost(t, g, me)
	gap9H004AnswerMay(t, g, me, true)
	effectstest.AnswerSearchZones(t, g, me.ID, game.SearchZoneLibrary)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil || !effectstest.HasID(c.SearchCards, steam.InstanceID) || effectstest.HasID(c.SearchCards, bear.InstanceID) || effectstest.HasID(c.SearchCards, yard.InstanceID) {
		t.Fatalf("library search offered %+v, want Steam-Powered from the library only", c)
	}
	effectstest.AnswerSearchByID(t, g, me.ID, steam.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.FindBattlefieldCardForTest(g, host)
	if got == nil || got.Name != "Steam-PoweredGnome-Made Engine" {
		t.Fatalf("combined creature %+v", got)
	}
	if me.Library.Contains(steam.InstanceID) || g.Battlefield.Contains(steam.InstanceID) {
		t.Error("Steam-Powered is still a card of its own")
	}
	if effectstest.SearchEventCount(g) == 0 {
		t.Error("the library was searched but no search happened")
	}
}

// From the graveyard alone: the library is not searched, and a creature that
// is not a host entering does not trigger.
func TestGap9H004JumblemorphCombinesFromTheGraveyardAndIgnoresNonHosts(t *testing.T) {
	g, me, steam, _, yard := gap9H004JumblemorphTable(t)
	before := effectstest.LibraryOrder(me)
	effectstest.EnterCreature(t, g, me.ID, "Plain Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil || effectstest.OwedMays(g, me.ID) > 0 {
		t.Fatal("a creature that is not a host triggered Jumblemorph")
	}
	host := gap9H004EnterHost(t, g, me)
	gap9H004AnswerMay(t, g, me, true)
	effectstest.AnswerSearchZones(t, g, me.ID, game.SearchZoneGraveyard)
	effectstest.AnswerSearchByID(t, g, me.ID, yard.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.FindBattlefieldCardForTest(g, host); got == nil || got.Name != "Steam-PoweredGnome-Made Engine" {
		t.Fatalf("combined creature %+v", got)
	}
	if me.Graveyard.Contains(yard.InstanceID) {
		t.Error("the graveyard Steam-Powered is still in the graveyard")
	}
	if !me.Library.Contains(steam.InstanceID) || !slices.Equal(effectstest.LibraryOrder(me), before) || effectstest.SearchEventCount(g) != 0 {
		t.Error("the library was touched though only the graveyard was searched")
	}
}

// "You may": declining searches nothing and combines nothing.
func TestGap9H004JumblemorphMayDecline(t *testing.T) {
	g, me, _, _, _ := gap9H004JumblemorphTable(t)
	host := gap9H004EnterHost(t, g, me)
	gap9H004AnswerMay(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.FindBattlefieldCardForTest(g, host); got == nil || got.Name != "Gnome-Made Engine" {
		t.Fatalf("host %+v, want it uncombined", got)
	}
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Error("a search was offered after declining")
	}
}

// gap9H004AnswerMay passes priority until Jumblemorph's "you may" is asked and
// answers it.
func gap9H004AnswerMay(t *testing.T, g *game.Game, me *game.Player, yes bool) {
	t.Helper()
	for i := 0; i < 16; i++ {
		if effectstest.LatestTriggerPrompt(g, me.ID) != nil {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
			return
		}
		if effectstest.LatestConfirmFor(g, me.ID) != nil {
			effectstest.AnswerMayChoice(t, g, me.ID, yes)
			return
		}
		if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder) != nil {
			effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
			continue
		}
		_ = g.PassPriority()
	}
	t.Fatalf("Jumblemorph's may was never asked (stack %d, pending %d, choices %d)", len(g.StackMeta), len(g.PendingTriggers), len(g.PendingChoices))
}

// --- Ominous Traveler ---------------------------------------------------------

const gap9H004Traveler = "52c768a0-0ac6-48df-95f5-1b6e5308caa4"

func TestGap9H004OminousTravelerIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H004Traveler, "Ominous Traveler")
}

// gap9H004Draft enters an Ominous Traveler, drafts the first card offered
// and returns the Traveler and the drafted card.
func gap9H004Draft(t *testing.T, g *game.Game, me *game.Player) (uuid.UUID, uuid.UUID) {
	t.Helper()
	before := map[uuid.UUID]bool{}
	for _, c := range me.Hand.Cards {
		before[c.InstanceID] = true
	}
	traveler := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Ominous Traveler", TypeLine: "Creature — Human", OracleID: gap9H004Traveler, ManaCost: "{2}", Power: 1, Toughness: 1})
	var pick *game.PendingChoice
	for i := 0; i < 8 && pick == nil; i++ {
		if pick = effectstest.LatestOptionPickFor(g, me.ID); pick == nil {
			_ = g.PassPriority()
		}
	}
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("draft prompt %+v, want three cards", pick)
	}
	name := pick.PickOptions[0].Label
	if !slices.Contains(effects.Spellbook("Ominous Traveler"), name) {
		t.Fatalf("offered %q, not a card of the spellbook", name)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range me.Hand.Cards {
		if !before[c.InstanceID] && c.Name == name {
			return traveler, c.InstanceID
		}
	}
	t.Fatalf("the drafted %s is not in my hand", name)
	return uuid.Nil, uuid.Nil
}

// The drafted card is prismatic (paid here with colourless mana only) and,
// cast, returns the Ominous Traveler I control to my hand.
func TestGap9H004OminousTravelerDraftsAPrismaticCardThatBouncesTheTraveler(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	traveler, drafted := gap9H004Draft(t, g, me)
	c, _ := g.LookupCardForEffect(drafted)
	if !game.HasPrismatic(&c) {
		t.Fatal("the drafted card did not gain prismatic")
	}
	effectstest.FillPool(me, 8)
	if err := g.CastSpell(me.ID, drafted, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the drafted card with colourless mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(traveler) || !me.Hand.Contains(traveler) {
		t.Errorf("the Ominous Traveler is in %v, want my hand", effectstest.ZoneOf(g, traveler))
	}
	if !g.Battlefield.Contains(drafted) {
		t.Errorf("the drafted creature is in %v, want the battlefield", effectstest.ZoneOf(g, drafted))
	}
}

// With two Travelers the caster picks the one to return; with none, the cast
// returns nothing.
func TestGap9H004OminousTravelerReturnsTheChosenOneOrNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	first, drafted := gap9H004Draft(t, g, me)
	second, other := gap9H004Draft(t, g, me)
	effectstest.FillPool(me, 8)
	if err := g.CastSpell(me.ID, drafted, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	p := gap9H004SettleToReturn(t, g, me.ID)
	if p == nil {
		t.Fatal("no return prompt opened with two Travelers on the battlefield")
	}
	if len(p.ChooseCards) != 2 {
		t.Fatalf("offered %v, want both Travelers", p.ChooseCards)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{second}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if gap9H004SettleToReturn(t, g, me.ID) != nil {
		t.Fatal("a second return prompt opened for one cast")
	}
	if !g.Battlefield.Contains(first) || !me.Hand.Contains(second) {
		t.Fatal("the chosen Traveler did not return, or the other one did")
	}
	// The first Traveler is bounced by hand; the next cast finds none.
	g.WithWriteLock(func() { _ = g.BounceToHandForEffect(first) })
	effectstest.FillPool(me, 8)
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the second drafted card: %v", err)
	}
	if gap9H004SettleToReturn(t, g, me.ID) != nil {
		t.Error("a return was asked with no Traveler on the battlefield")
	}
	if !g.Battlefield.Contains(other) {
		t.Errorf("the second drafted creature is in %v, want the battlefield", effectstest.ZoneOf(g, other))
	}
}

// gap9H004ReturnQuestion is the Traveler return prompt's question.
const gap9H004ReturnQuestion = "Return a creature named Ominous Traveler you control to its owner's hand"

// gap9H004SettleToReturn passes priority until the stack is empty or the
// Traveler return prompt opens, and returns that prompt (nil when none
// opened). A drafted spellbook card can bring its own choose-cards prompt
// (Shipwreck Sifters' discard, for one): those are answered with the first
// cards offered, so which card the draft offered does not decide the test.
func gap9H004SettleToReturn(t *testing.T, g *game.Game, me uuid.UUID) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 16; i++ {
		var other *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c == nil || c.Kind != game.PendingChoiceChooseCards || c.Chooser != me {
				continue
			}
			if c.Reason == gap9H004ReturnQuestion {
				return c
			}
			other = c
		}
		if other != nil {
			n := min(max(other.Count, 1), len(other.ChooseCards))
			if err := g.ResolveChooseCards(other.ID, me, other.ChooseCards[:n]); err != nil {
				t.Fatalf("answer %q: %v", other.Reason, err)
			}
			continue
		}
		if len(g.Stack.Cards) == 0 {
			return nil
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack did not settle")
	return nil
}
