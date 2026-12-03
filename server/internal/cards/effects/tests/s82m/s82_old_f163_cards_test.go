package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f163RareBGone   = "9856a5f8-88bf-43cd-9527-8fd1d9b0101f"
	f163Remodel     = "458288d2-c3b5-48de-9845-dfc1894ee82e"
	f163SymbolSt    = "ec6390e5-a684-4d44-b155-dd37c7f1968b"
	f163HotTub      = "c940ca6e-bb9a-46d7-a7dd-1de15debb916"
	f163Bunnies     = "aa1a8ce6-3668-4d58-a791-1c9aa82d7a6d"
	f163Wordmail    = "c0c252a5-bab9-4988-9eb3-e2f1fb7e328f"
	f163BottlingKit = "73b60b8c-3110-4e44-a972-f4f6776b095e"
)

func f163Put(g *game.Game, owner uuid.UUID, name, typeLine, set, rarity, artist, colour string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: owner, Controller: owner, Power: 2, Toughness: 2}
	if colour != "" {
		c.Colors = []string{colour}
	}
	if set != "" || rarity != "" || artist != "" {
		c.Printed = &game.PrintedFacts{SetCode: set, SetName: "Set " + set, Rarity: rarity, Artist: artist}
	}
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

func TestF163CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f163RareBGone: "Rare-B-Gone", f163Remodel: "Remodel", f163SymbolSt: "Symbol Status", f163HotTub: "Urza's Hot Tub",
		f163Bunnies: "When Fluffy Bunnies Attack", f163Wordmail: "Wordmail", f163BottlingKit: "World-Bottling Kit",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF163NameHelpers(t *testing.T) {
	if got := effects.WordsInName("Urza's Hot Tub"); got != 3 {
		t.Errorf("words in Urza's Hot Tub = %d", got)
	}
	if got := effects.LettersInName("Banana Ban-Ban", 'a'); got != 5 {
		t.Errorf("a's = %d", got)
	}
	if !effects.SharesAWordInName("Hot Dog", "Sun, Hot Springs") || effects.SharesAWordInName("Hotdog", "Hot Dog") {
		t.Error("a complete word is matched, a part of a word is not")
	}
}

func TestF163RareBGoneSacrificesAndDiscardsRaresAndMythics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	rare := f163Put(g, me.ID, "Rare One", "Creature — Bear", "abc", "rare", "A", "")
	mythic := f163Put(g, them.ID, "Mythic One", "Creature — Bear", "abc", "mythic", "A", "")
	common := f163Put(g, me.ID, "Common One", "Creature — Bear", "abc", "common", "A", "")
	bare := f163Put(g, them.ID, "Token-ish", "Creature — Bear", "", "", "", "")
	handRare := effectstest.PutInHand(them, game.Card{Name: "Hand Rare", TypeLine: "Sorcery", Printed: &game.PrintedFacts{Rarity: "mythic"}})
	handCommon := effectstest.PutInHand(them, game.Card{Name: "Hand Common", TypeLine: "Sorcery", Printed: &game.PrintedFacts{Rarity: "common"}})
	myRare := effectstest.PutInHand(me, game.Card{Name: "My Rare", TypeLine: "Sorcery", Printed: &game.PrintedFacts{Rarity: "rare"}})
	effectstest.CastCatalogSpell(t, g, "Rare-B-Gone", "Sorcery", f163RareBGone, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rare) || g.Battlefield.Contains(mythic) {
		t.Error("a rare or mythic permanent survived")
	}
	if !g.Battlefield.Contains(common) || !g.Battlefield.Contains(bare) {
		t.Error("a common permanent or one with no printing was sacrificed")
	}
	if them.Hand.Contains(handRare) || !them.Hand.Contains(handCommon) || me.Hand.Contains(myRare) {
		t.Error("the hands were not discarded by rarity")
	}
	if !them.Graveyard.Contains(handRare) {
		t.Error("the discarded card is not in the graveyard")
	}
}

func TestF163WordmailGivesPlusOnePerWord(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.B12Creature(g, me.ID, "Sir Bears of the Wood", "Creature — Bear", 2, 2)
	effectstest.AuraCast(t, g, "Wordmail", f163Wordmail, host)
	if p, tt := effectstest.PtOf(t, g, host); p != 7 || tt != 7 {
		t.Fatalf("a five-word creature is %d/%d, want 7/7", p, tt)
	}
}

func TestF163FluffyBunniesCountsTheChosenLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	victim := effectstest.B12Creature(g, me.ID, "Banana Ban", "Creature — Bear", 5, 5)
	effectstest.CastCatalogSpell(t, g, "When Fluffy Bunnies Attack", "Instant", f163Bunnies, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0) // A
	if p, tt := effectstest.PtOf(t, g, victim); p != 1 || tt != 1 {
		t.Fatalf("after choosing A the creature is %d/%d, want 1/1 (four a's)", p, tt)
	}
}

func TestF163UrzasHotTubFindsASharedWord(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	tub := effectstest.PushCatalogPermanent(g, me.ID, "Urza's Hot Tub", "Artifact", f163HotTub, false)
	discard := effectstest.PutInHand(me, game.Card{Name: "Hot Soup", TypeLine: "Instant"})
	good := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Soup of the Day", TypeLine: "Instant"})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Hotsoup", TypeLine: "Instant"})
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, tub, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	search := effectstest.SearchPromptFor(g, me.ID)
	if search == nil {
		t.Fatal("no search prompt")
	}
	if len(search.SearchCards) != 1 || search.SearchCards[0] != good {
		t.Fatalf("the search offers %v, want only the card sharing the word Soup; choice %+v", search.SearchCards, search)
	}
	if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{good}); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(good) {
		t.Error("the found card is not in hand")
	}
}

func TestF163RemodelFreeCastNeedsTwoGreenPermanentsSharingAnArtist(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	alt := game.AlternativeCostByKey(f163Remodel, "free")
	if alt == nil {
		t.Fatal("Remodel offers no free cast")
	}
	avail := func() (ok bool) {
		g.WithWriteLock(func() { ok = alt.Available(g, me.ID) })
		return
	}
	f163Put(g, me.ID, "G1", "Creature — Elf", "abc", "common", "Same Artist", "G")
	if avail() {
		t.Error("one green permanent is enough")
	}
	f163Put(g, me.ID, "R1", "Creature — Elf", "abc", "common", "Same Artist", "R")
	if avail() {
		t.Error("a red permanent with the same artist counts")
	}
	f163Put(g, me.ID, "G2", "Creature — Elf", "abc", "common", "Other", "G")
	if avail() {
		t.Error("two green permanents with different artists count")
	}
	f163Put(g, me.ID, "G3", "Creature — Elf", "abc", "common", "same artist", "G")
	if !avail() {
		t.Error("two green permanents sharing an artist do not turn it on")
	}
}

func TestF163RemodelExilesTheArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	art := effectstest.B12Permanent(g, me.ID, "Doodad", "Artifact")
	effectstest.CastCatalogSpell(t, g, "Remodel", "Instant", f163Remodel, []game.TargetRef{{Kind: game.TargetCard, ID: art}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(art) {
		t.Error("the artifact is still on the battlefield")
	}
}

func TestF163SymbolStatusMakesATokenPerDifferentSymbol(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	f163Put(g, me.ID, "A1", "Creature — Elf", "abc", "common", "", "")
	f163Put(g, me.ID, "A2", "Creature — Elf", "ABC", "common", "", "")
	f163Put(g, me.ID, "B1", "Creature — Elf", "xyz", "common", "", "")
	f163Put(g, me.ID, "Bare", "Creature — Elf", "", "", "", "")
	f163Put(g, them.ID, "Theirs", "Creature — Elf", "qrs", "common", "", "")
	before := len(g.Battlefield.Cards)
	effectstest.CastCatalogSpell(t, g, "Symbol Status", "Sorcery", f163SymbolSt, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var tokens int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Expansion-Symbol" && c.Controller == me.ID {
			tokens++
			if !c.IsToken() || c.Power != 1 || c.Toughness != 1 || len(c.Colors) != 0 || !c.HasSubtype("Expansion-Symbol") {
				t.Errorf("token is wrong: %+v", c)
			}
		}
	}
	if tokens != 2 || len(g.Battlefield.Cards) != before+2 {
		t.Errorf("created %d tokens, want 2 (abc and xyz)", tokens)
	}
}

func TestF163WorldBottlingKitExilesTheChosenSetsNonbasics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	kit := effectstest.PushCatalogPermanent(g, me.ID, "World-Bottling Kit", "Artifact", f163BottlingKit, false)
	a := f163Put(g, me.ID, "In Set Thing", "Creature — Elf", "abc", "common", "", "")
	b := f163Put(g, them.ID, "Their In Set Thing", "Artifact", "abc", "common", "", "")
	forest := f163Put(g, them.ID, "Forest", "Basic Land — Forest", "abc", "common", "", "")
	other := f163Put(g, me.ID, "Other Set Thing", "Creature — Elf", "xyz", "common", "", "")
	bare := f163Put(g, me.ID, "No Printing", "Creature — Elf", "", "", "", "")
	effectstest.FloatForTest(g, me, "CCCCC")
	if err := g.ActivateCatalogAbility(me.ID, kit, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no set prompt")
	}
	idx := -1
	for i, o := range pick.PickOptions {
		if o.Label == "Set abc (ABC)" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("set abc is not offered: %+v", pick.PickOptions)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("a permanent with the chosen symbol stayed")
	}
	if !g.Battlefield.Contains(forest) || !g.Battlefield.Contains(other) || !g.Battlefield.Contains(bare) {
		t.Error("a basic land, another set's permanent or one with no printing was exiled")
	}
	if g.Battlefield.Contains(kit) {
		t.Error("the kit was not sacrificed")
	}
}
