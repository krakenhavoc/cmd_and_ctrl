package testss82m

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_03_cards_test.go — S82 GAP8 seam S8-03 (#6479), batches g009 and
// g010: copies of cards that are not in the game, read from the catalog card
// pool. Each test plays the real catalog entry with a small pool installed as
// the server installs the real one.

const (
	s803Momir      = "2057571e-3ee0-4100-8fd9-00dedb8a0b2f"
	s803Jhoira     = "5dba9290-d617-4b93-b5b5-f45d801a5b7b"
	s803Yargle     = "c62f3f46-530d-4002-be8c-d78008dce98a"
	s803Pandora    = "943b0fee-21af-4ef3-9cb5-c061a45e0256"
	s803Stax       = "91f17e03-e68e-4376-ba1c-cfc04785416f"
	s803Confluence = "0f16846f-bcae-401a-a275-adb183180bdf"
	s803Prince     = "bb3a8e94-b9f8-41dd-96a1-80c826d325ea"
	s803AshLizard  = "70565641-15db-49e8-91e7-d2772052a155"
	s803CrabQueen  = "232df79b-b848-4148-a0a6-2c7a91d7bf84"

	s803YargleCard = "ed66cd31-958f-4b28-82a3-e04acc819afc"
)

func TestS803CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s803Momir: "Momir Vig, Simic Visionary Avatar", s803Jhoira: "Jhoira of the Ghitu Avatar",
		s803Yargle: "Happy Yargle Day!", s803Pandora: "Pandora's Box", s803Stax: "Form of the Stax Player",
		s803Confluence: "Mysterious Confluence", s803Prince: "Really Charming Prince",
		s803AshLizard: "The Ash Lizard", s803CrabQueen: "The Crab Queen",
		s803KillerCosplay: "Killer Cosplay", s803Gallery: "Gallery of Legends",
		s803DiscipleOfNissa: "The Disciple of Nissa", s803InvestiGate: "Investi-Gate",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- the pool -------------------------------------------------------------

type s803Pool struct{ cards []game.Card }

func (p s803Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s803Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func s803Install(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s803Pool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func s803Card(oracle, name, typeLine, cost string, p, tough int) game.Card {
	return game.Card{OracleID: oracle, Name: name, TypeLine: typeLine, ManaCost: cost, Power: p, Toughness: tough}
}

// s803Listed is a pool holding every id of the map, as vanilla creatures.
func s803Listed(list map[string]string) []game.Card {
	var out []game.Card
	for id, name := range list {
		out = append(out, s803Card(id, name, "Creature — Test", "{2}", 1, 1))
	}
	return out
}

func s803Tokens(g *game.Game, who uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == who {
			out = append(out, c)
		}
	}
	return out
}

func s803OutsideCopies(p *game.Player) []game.Card {
	var out []game.Card
	for _, c := range p.SideboardCards() {
		if c.CardCopy {
			out = append(out, c)
		}
	}
	return out
}

// --- Momir Vig, Simic Visionary Avatar ------------------------------------

func TestS803MomirAvatarMakesATokenCopyOfACreatureWithManaValueX(t *testing.T) {
	s803Install(t,
		s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2),
		s803Card("pool-ogre", "Pool Ogre", "Creature — Ogre", "{2}{R}", 3, 3),
		s803Card("pool-rock", "Pool Rock", "Artifact", "{2}", 0, 0))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, s803Momir, 0, 4)
	discard := effectstest.B13HandCard(me, "Discard Fodder", "Instant", "")
	second := effectstest.B13HandCard(me, "Second Fodder", "Instant", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, DiscardIDs: []uuid.UUID{discard}})
	effectstest.PassPriorityAroundTable(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Bear" {
		t.Fatalf("tokens %v; want one Pool Bear (the only creature with mana value 2)", toks)
	}
	if !slices.ContainsFunc(me.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == discard }) {
		t.Error("the discarded card is not in the graveyard")
	}
	// Only once each turn.
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 3, DiscardIDs: []uuid.UUID{second}}); err == nil {
		t.Error("activated a second time in one turn")
	}
}

func TestS803MomirAvatarIsSorcerySpeed(t *testing.T) {
	s803Install(t, s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, s803Momir, 0, 4)
	discard := effectstest.B13HandCard(me, "Discard Fodder", "Instant", "")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, DiscardIDs: []uuid.UUID{discard}}); err == nil {
		t.Error("activated on another player's turn")
	}
}

// --- Jhoira of the Ghitu Avatar --------------------------------------------

func TestS803JhoiraAvatarCopiesThreeInstantsAndCastsOneFree(t *testing.T) {
	s803Install(t,
		s803Card("pool-i1", "Pool Instant One", "Instant", "{4}{U}", 0, 0),
		s803Card("pool-i2", "Pool Instant Two", "Instant", "{4}{U}", 0, 0),
		s803Card("pool-i3", "Pool Instant Three", "Instant", "{4}{U}", 0, 0),
		s803Card("pool-i4", "Pool Instant Four", "Instant", "{4}{U}", 0, 0),
		s803Card("pool-s1", "Pool Sorcery", "Sorcery", "{4}{U}", 0, 0))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, s803Jhoira, 1, 0)
	discard := effectstest.B13HandCard(me, "Discard Fodder", "Instant", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}})
	effectstest.PassPriorityAroundTable(t, g)
	copies := s803OutsideCopies(me)
	if len(copies) != 3 {
		t.Fatalf("%d copies outside the game, want 3", len(copies))
	}
	seen := map[string]bool{}
	for _, c := range copies {
		if !c.IsInstant() || seen[c.Name] {
			t.Errorf("copy %s: instant %v, seen before %v", c.Name, c.IsInstant(), seen[c.Name])
		}
		seen[c.Name] = true
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatal("no offer to cast one of the copies")
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, copies[0].InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("casting a copy for free: %v", err)
	}
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		effectstest.DeclineResolutionCast(t, g, me.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if n := len(s803OutsideCopies(me)); n != 0 {
		t.Errorf("%d copies left outside the game after one was cast, want 0", n)
	}
	if !slices.ContainsFunc(g.Events, func(ev game.Event) bool { return ev.Kind == game.EventCast && ev.CardID == copies[0].InstanceID }) {
		t.Error("the copy was never cast")
	}
}

func TestS803JhoiraAvatarSorceryAbilityIsSorcerySpeed(t *testing.T) {
	s803Install(t, s803Card("pool-s1", "Pool Sorcery", "Sorcery", "{1}", 0, 0))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, s803Jhoira, 1, 0)
	discard := effectstest.B13HandCard(me, "Discard Fodder", "Instant", "")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, v, 1, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err == nil {
		t.Error("the sorcery ability was activated on another player's turn")
	}
}

// --- Mysterious Confluence and Really Charming Prince -----------------------

var s803Confluences = map[string]string{
	"ee28937b-7ead-45ad-8448-35c51a09fb32": "Righteous Confluence",
	"cd11c27b-9368-4622-bc5a-2e0b993cc42b": "Mystic Confluence",
	"fb430640-81b6-4720-84d6-b8ec3af6a2c3": "Wretched Confluence",
	"3c22e031-4804-4c31-bd3c-c3f29d456b34": "Fiery Confluence",
	"0f786c99-d245-4b11-bcce-6e13fb1255cc": "Verdant Confluence",
	"d9c6c9cc-2dbf-48ac-ad3a-c500e7074c62": "Brokers Confluence",
	"99c32f20-da98-477d-9eb2-9c0b189d8d88": "Cabaretti Confluence",
	"ef67a41b-a2a6-4f1b-a0d5-15560e99e387": "Maestros Confluence",
	"1f2fb1dd-82e4-45fa-b2a9-7df7b8a4d533": "Obscura Confluence",
	"9f0bd777-f79d-47cd-83e3-85b80d5e7942": "Riveteers Confluence",
}

var s803Charms = map[string]string{
	"dffde884-15bc-4985-90e2-a0888ef4cb48": "Piracy Charm",
	"2ea2bf6c-a427-4d0c-b447-159959327697": "Sapphire Charm",
	"bb97f7c6-6a75-4f4e-b74e-c57ce98a08fc": "Trickery Charm",
	"c56d2c5b-c3e3-4236-bc38-286e250aa4f7": "Vision Charm",
}

// s803FreeOfferOfOne fails unless `who` holds one free offer over one copy
// named from `list`, and answers it.
func s803FreeOfferOfOne(t *testing.T, g *game.Game, who *game.Player, list map[string]string) game.Card {
	t.Helper()
	copies := s803OutsideCopies(who)
	if len(copies) != 1 {
		t.Fatalf("%d copies outside the game, want 1", len(copies))
	}
	found := false
	for _, n := range list {
		found = found || n == copies[0].Name
	}
	if !found {
		t.Fatalf("the copy %q is not on the list", copies[0].Name)
	}
	offer := effectstest.ResolutionCastOfferFor(g, who.ID)
	if offer == nil || !slices.Contains(offer.DiscardOptions, copies[0].InstanceID) {
		t.Fatal("the copy is not offered while the effect resolves")
	}
	free := false
	for _, p := range who.CastPermissions {
		if p.Zone == game.ZoneOutside && p.Cost == "{0}" && len(p.Cards) == 1 && p.Cards[0].ID == copies[0].InstanceID {
			free = true
		}
	}
	if !free {
		t.Error("the copy is not offered without paying its mana cost")
	}
	return copies[0]
}

func TestS803MysteriousConfluenceOffersAFreeCopyOfOneConfluence(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 10; i++ {
		var pool []game.Card
		for id, n := range s803Confluences {
			pool = append(pool, s803Card(id, n, "Instant", "{5}", 0, 0))
		}
		s803Install(t, pool...)
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
		effectstest.CastCatalogSpell(t, g, "Mysterious Confluence", "Instant", s803Confluence, nil)
		effectstest.PassPriorityAroundTable(t, g)
		cp := s803FreeOfferOfOne(t, g, me, s803Confluences)
		seen[cp.Name] = true
		effectstest.DeclineResolutionCast(t, g, me.ID)
		g.RunStateChecksForTest()
		if n := len(s803OutsideCopies(me)); n != 0 {
			t.Fatalf("a declined copy is still outside the game (%d)", n)
		}
	}
	if len(seen) < 2 {
		t.Errorf("the same Confluence every time: %v", seen)
	}
}

func TestS803ReallyCharmingPrinceOffersAFreeCopyOfOneCharm(t *testing.T) {
	var pool []game.Card
	for id, n := range s803Charms {
		pool = append(pool, s803Card(id, n, "Instant", "{U}", 0, 0))
	}
	s803Install(t, pool...)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Really Charming Prince", "Creature — Faerie Noble", s803Prince, nil)
	effectstest.PassPriorityAroundTable(t, g) // the creature spell
	effectstest.PassPriorityAroundTable(t, g) // the enters trigger
	s803FreeOfferOfOne(t, g, me, s803Charms)
	effectstest.DeclineResolutionCast(t, g, me.ID)
}

func TestS803NoPoolCopiesNothing(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Mysterious Confluence", "Instant", s803Confluence, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s803OutsideCopies(me)); n != 0 || effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Errorf("%d copies with no pool", n)
	}
}

// --- The Ash Lizard and The Crab Queen --------------------------------------

var s803AshList = map[string]string{
	"ab9f03b4-eb67-4709-904d-abf4d491f0ee": "Ash Zealot",
	"e3d4dd61-d646-449c-84f4-0ff927ca6b0a": "Bog-Strider Ash",
	"fcfe4750-5311-45d2-8d8e-7b71e69368a2": "Grotag Thrasher",
	"7ff007cb-c994-4643-a6d4-c58e030514e1": "Seedguide Ash",
	"4c0fa2f9-721e-45ac-ad74-68ad2523c658": "Unstoppable Ash",
	"f46e06e2-1658-4bec-b94e-91935cc667fb": "Viashino Warrior",
}

var s803CrabList = map[string]string{
	"75132177-0881-4158-9d65-73f5ba9d4402": "Skitter Eel",
	"9a6d8d37-fcf9-4974-89f5-3500e9da3518": "Skittering Crustacean",
	"8afc00d4-a1c6-4329-af2c-a7f58a0c33e7": "Ruin Crab",
	"c38cc5fe-936a-4d61-a816-9be773ae1d02": "Charix, the Raging Isle",
	"2be9c1e6-0226-497a-b548-21bf1cfbc286": "Scuttletide",
	"8f8ebf49-37c5-4da0-9cee-84ad22ab5d37": "Heartstone",
}

func TestS803AttackMakesATokenCopyOfOneListedCard(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine string
		p, tough               int
		list                   map[string]string
	}{
		{"The Ash Lizard", s803AshLizard, "Legendary Creature — Lizard Warrior", 5, 5, s803AshList},
		{"The Crab Queen", s803CrabQueen, "Legendary Creature — Crab Human", 1, 6, s803CrabList},
	} {
		seen := map[string]bool{}
		for i := 0; i < 10; i++ {
			s803Install(t, s803Listed(tc.list)...)
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, tc.p, tc.tough)
			effectstest.DeclareAttack(t, g, g.Seats[1].ID, id)
			effectstest.LockInAttacks(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			toks := s803Tokens(g, me.ID)
			if len(toks) != 1 {
				t.Fatalf("%s: %d tokens, want 1", tc.name, len(toks))
			}
			if _, ok := tc.list[toks[0].OracleID]; !ok {
				t.Fatalf("%s: token %q is not on the list", tc.name, toks[0].Name)
			}
			seen[toks[0].Name] = true
		}
		if len(seen) < 2 {
			t.Errorf("%s: the same card every time: %v", tc.name, seen)
		}
	}
}

func TestS803AshLizardPumpsOtherLizardsTreefolkAndWarriors(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lizard := effectstest.B12Creature(g, me.ID, "A Lizard", "Creature — Lizard", 1, 1)
	tree := effectstest.B12Creature(g, me.ID, "A Treefolk", "Creature — Treefolk", 1, 1)
	warrior := effectstest.B12Creature(g, me.ID, "A Warrior", "Creature — Human Warrior", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "A Bear", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Lizard", "Creature — Lizard", 1, 1)
	ash := effectstest.B12Push(g, me.ID, "The Ash Lizard", "Legendary Creature — Lizard Warrior", s803AshLizard, 5, 5)
	for id, want := range map[uuid.UUID]int{lizard: 3, tree: 3, warrior: 3, bear: 1, theirs: 1, ash: 5} {
		if p, _ := effectstest.EffectivePTOf(t, g, id); p != want {
			t.Errorf("%s has power %d, want %d", effectstest.FindBattlefieldCardForTest(g, id).Name, p, want)
		}
	}
}

// --- Form of the Stax Player -----------------------------------------------

var s803StaxList = map[string]string{
	"d9517c5d-66d0-4178-96fb-a8c04f311ad8": "Aven Mindcensor",
	"aadd10d0-6dd0-4bdc-8d93-ff08e29a5863": "Drannith Magistrate",
	"e828b189-0e8f-43b8-b909-4c23e742e028": "Ghostly Prison",
	"3d21f710-6bbc-41ae-a8e5-02debe3e02bd": "Hushbringer",
	"fda61506-ed79-47fd-badd-639185297913": "Smokestack",
	"9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee": "Thalia, Guardian of Thraben",
}

// s803SettleDecliningOptional resolves the stack, ordering simultaneous
// triggers as offered and declining every optional one: the tokens copy real
// catalog cards (Smokestack's "you may put a soot counter"), whose own
// triggers must not stall or steer the test.
func s803SettleDecliningOptional(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 32; i++ {
		effectstest.FrSettle(t, g)
		var open *game.PendingChoice
		g.ReadSnapshot(func() {
			for _, c := range g.PendingChoices {
				if c != nil {
					open = c
					break
				}
			}
		})
		if open == nil {
			return
		}
		switch open.Kind {
		case game.PendingChoiceTriggerPrompt:
			effectstest.AnswerLatestTriggerPrompt(t, g, open.Chooser, false)
		case game.PendingChoiceConfirm:
			if err := g.ResolveConfirm(open.ID, open.Chooser, false); err != nil {
				t.Fatalf("decline %q: %v", open.Reason, err)
			}
		default:
			t.Fatalf("unexpected prompt %s", open.Kind)
		}
	}
}

func TestS803FormOfTheStaxPlayerMakesTokensAndSacrificesThemAsItLeaves(t *testing.T) {
	var pool []game.Card
	for id, n := range s803StaxList {
		pool = append(pool, s803Card(id, n, "Artifact — Test", "{2}", 0, 0))
	}
	s803Install(t, pool...)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	form := effectstest.B12Push(g, me.ID, "Form of the Stax Player", "Enchantment", s803Stax, 0, 0)
	other := effectstest.B12Creature(g, me.ID, "Unrelated", "Creature — Bear", 2, 2)
	_ = other
	for turn := 0; turn < 2; turn++ {
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		s803SettleDecliningOptional(t, g)
	}
	toks := s803Tokens(g, me.ID)
	if len(toks) != 2 {
		t.Fatalf("%d tokens after two upkeeps, want 2", len(toks))
	}
	for _, tok := range toks {
		if _, ok := s803StaxList[tok.OracleID]; !ok {
			t.Errorf("token %q is not one of the six", tok.Name)
		}
	}
	// A token made by another source stays.
	unlinked := effectstest.B12Creature(g, me.ID, "Unlinked Token", "Token Creature — Test", 1, 1)
	effectstest.AdvanceToMain(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, form); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, tok := range s803Tokens(g, me.ID) {
		if _, ok := s803StaxList[tok.OracleID]; ok {
			t.Errorf("token %q created with the Form survived its leaving", tok.Name)
		}
	}
	if effectstest.FindBattlefieldCardForTest(g, unlinked) == nil {
		t.Error("a token not created with the Form was sacrificed")
	}
	_ = opp
}

// --- Pandora's Box ---------------------------------------------------------

func TestS803PandorasBoxCopiesARandomCreatureCardFromALibraryOncePerHeads(t *testing.T) {
	sawSome, sawFewer := false, false
	for i := 0; i < 8; i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		box := effectstest.B12Push(g, me.ID, "Pandora's Box", "Artifact", s803Pandora, 0, 0)
		g.WithWriteLock(func() {
			opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Owner: opp.ID, Controller: opp.ID, Name: "Library Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3})
		})
		effectstest.AdvanceToMain(t, g)
		effectstest.B06AddMana(me, "C", "C", "C")
		effectstest.B16Activate(t, g, me.ID, box, 0, game.ActivateAbilityParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		toks := s803Tokens(g, me.ID)
		if len(toks) > 4 {
			t.Fatalf("%d tokens from four flips", len(toks))
		}
		for _, tok := range toks {
			if tok.Name != "Library Ogre" {
				t.Fatalf("token %q; want a copy of the only creature card in any library", tok.Name)
			}
		}
		if len(s803Tokens(g, opp.ID)) != 0 {
			t.Error("another player got a token; the ability's controller creates them")
		}
		sawSome = sawSome || len(toks) > 0
		sawFewer = sawFewer || len(toks) < 4
	}
	if !sawSome || !sawFewer {
		t.Errorf("the coin flips never varied: some %v, fewer than four %v", sawSome, sawFewer)
	}
}

func TestS803PandorasBoxWithNoCreatureInAnyLibraryMakesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	box := effectstest.B12Push(g, me.ID, "Pandora's Box", "Artifact", s803Pandora, 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, box, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s803Tokens(g, me.ID)); n != 0 {
		t.Errorf("%d tokens with no creature card in any library", n)
	}
}

// --- Happy Yargle Day! -----------------------------------------------------

var s803YargleFixture = effectstest.PlaneFixture{Oracle: s803Yargle, Name: "Happy Yargle Day!", TypeLine: "Plane — Secret Lair"}

func s803InstallYargle(t *testing.T) {
	s803Install(t, s803Card(s803YargleCard, "Yargle, Glutton of Urborg", "Legendary Creature — Frog Spirit", "{4}{B}", 9, 3))
}

func TestS803HappyYargleDayMakesACreatureANonlegendaryYargle(t *testing.T) {
	s803InstallYargle(t)
	g, _ := effectstest.NewPlaneGame(t, s803YargleFixture)
	active := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, active.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, active.ID)
	if p == nil {
		t.Fatal("no choice of the creature for the bargle counter")
	}
	if err := g.ResolveOwnPermanents(p.ID, active.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	c := effectstest.FindBattlefieldCardForTest(g, bear)
	if c.Counters["bargle"] != 1 {
		t.Errorf("bargle counters %d, want 1", c.Counters["bargle"])
	}
	if c.Effective().Name != "Yargle, Glutton of Urborg" {
		t.Errorf("the creature is named %q, want Yargle", c.Effective().Name)
	}
	if c.IsLegendary() {
		t.Error("the copy is legendary")
	}
	if pw, tough := effectstest.EffectivePTOf(t, g, bear); pw != 9 || tough != 3 {
		t.Errorf("the copy is %d/%d, want 9/3", pw, tough)
	}
	// The copy has no end: it is still Yargle on the next turn, and that
	// player, now controlling a Yargle, is not asked again.
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%4)
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c.Effective().Name != "Yargle, Glutton of Urborg" {
		t.Error("the copy ended")
	}
}

func TestS803HappyYargleDaySkipsAPlayerWhoControlsAYargle(t *testing.T) {
	s803InstallYargle(t)
	g, _ := effectstest.NewPlaneGame(t, s803YargleFixture)
	active := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Creature(g, active.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, active.ID, "Yargle, Glutton of Urborg", "Legendary Creature — Frog Spirit", 9, 3)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, active.ID); p != nil {
		t.Error("a player who controls a Yargle was asked for a bargle counter")
	}
}

func TestS803HappyYargleDayChaosOffersAFreeCopyOfOneOfFive(t *testing.T) {
	five := map[string]string{
		"b1544f21-7e98-461b-aed5-e748b0168c52": "Swords to Plowshares",
		"713332c1-5bd8-400f-bfff-c1ca0697a043": "Opt",
		"16437a83-be52-44cd-a768-a767c9347eb2": "Fatal Push",
		"3a7fe095-8278-4b1d-bec4-19b35bdcdd1b": "Anger of the Gods",
		"b8f566ea-8283-4afa-9ac8-737e26419283": "Explore",
	}
	var pool []game.Card
	for id, n := range five {
		pool = append(pool, s803Card(id, n, "Instant", "{U}", 0, 0))
	}
	s803Install(t, pool...)
	g, plane := effectstest.NewPlaneGame(t, s803YargleFixture)
	active := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(active.ID, plane.InstanceID) })
	effectstest.PassPriorityAroundTable(t, g)
	s803FreeOfferOfOne(t, g, active, five)
	effectstest.DeclineResolutionCast(t, g, active.ID)
}

// --- the closed card-name prompt -------------------------------------------

const s803KillerCosplay = "b6117038-b491-448a-ac06-f9fa618eb7ac"

// s803NamePrompt is the open card-name prompt addressed to `who`, or nil.
func s803NamePrompt(g *game.Game, who uuid.UUID) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == who {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

// --- Killer Cosplay --------------------------------------------------------

func TestS803KillerCosplayMakesTheCreatureACopyOfANamedCardWithItsManaCost(t *testing.T) {
	s803Install(t,
		s803Card("pool-elf", "Pool Elf", "Creature — Elf", "{G}{1}", 1, 4),
		s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2),
		s803Card("pool-growth", "Pool Growth", "Instant", "{1}{G}", 0, 0),
		s803Card("pool-ogre", "Pool Ogre", "Creature — Ogre", "{2}", 3, 3))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B27Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	other := effectstest.B27Push(g, me.ID, "Hill Giant", "Creature — Giant", "", "{3}{R}", 3, 3, "R")
	cosplay := effectstest.PushCatalogPermanent(g, me.ID, "Killer Cosplay", "Artifact — Equipment", s803KillerCosplay, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.EquipTo(t, g, me.ID, cosplay, bear)
	effectstest.PassPriorityAroundTable(t, g)

	prompt := s803NamePrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no card-name prompt after Killer Cosplay became attached")
	}
	if !slices.Equal(prompt.NameVocabulary, []string{"Pool Bear", "Pool Elf"}) {
		t.Errorf("offered %v, want the creature cards costing {1}{G}: [Pool Bear Pool Elf]", prompt.NameVocabulary)
	}
	for _, bad := range []string{"Pool Ogre", "Pool Growth", "Grizzly Bears"} {
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, bad); err == nil {
			t.Errorf("the prompt took %q", bad)
		}
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Pool Elf"); err != nil {
		t.Fatalf("name Pool Elf: %v", err)
	}
	now := effectstest.AegisCardNow(g, bear)
	if now.Name != "Pool Elf" || now.Power != 1 || now.Toughness != 4 {
		t.Fatalf("the creature is %q %d/%d, want a 1/4 Pool Elf", now.Name, now.Power, now.Toughness)
	}
	// Moving the Equipment ends the copy (the creature is unattached).
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.EquipTo(t, g, me.ID, cosplay, other)
	if got := effectstest.AegisCardNow(g, bear).Name; got != "Grizzly Bears" {
		t.Errorf("the old host is still %q after Killer Cosplay moved", got)
	}
}

func TestS803KillerCosplayWithNoCreatureCardOfThatCostAsksNothing(t *testing.T) {
	s803Install(t, s803Card("pool-ogre", "Pool Ogre", "Creature — Ogre", "{2}", 3, 3))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B27Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	cosplay := effectstest.PushCatalogPermanent(g, me.ID, "Killer Cosplay", "Artifact — Equipment", s803KillerCosplay, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.EquipTo(t, g, me.ID, cosplay, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p := s803NamePrompt(g, me.ID); p != nil {
		t.Errorf("asked for a name with nothing to name: %v", p.NameVocabulary)
	}
	if got := effectstest.AegisCardNow(g, bear).Name; got != "Grizzly Bears" {
		t.Errorf("the creature is %q", got)
	}
}

// --- Gallery of Legends ----------------------------------------------------

const s803Gallery = "11c5785f-9c14-4d82-9810-3ed827796771"

func TestS803GalleryOfLegendsCopiesANamedLegendWithTheExiledCardsManaValue(t *testing.T) {
	s803Install(t,
		s803Card("pool-legend3", "Pool Legend", "Legendary Creature — Human", "{1}{W}{W}", 3, 2),
		s803Card("pool-other3", "Pool Other Legend", "Legendary Creature — Elf", "{2}{G}", 2, 4),
		s803Card("pool-plain3", "Pool Plain", "Creature — Human", "{2}{W}", 2, 2),
		s803Card("pool-legend2", "Pool Small Legend", "Legendary Creature — Elf", "{1}{G}", 1, 1))
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Gallery of Legends", s803Gallery, effectstest.EveryNumber...)
	me.Library.Cards = nil
	effectstest.SeedLibraryTop(me, "Deep Card", "Sorcery", "{5}")
	nonland := effectstest.SeedLibraryTop(me, "Three Drop", "Sorcery", "{1}{U}{U}")
	land := effectstest.SeedLibraryTop(me, "Top Land", "Land", "")
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)

	for _, id := range []uuid.UUID{land, nonland} {
		if z := effectstest.ZoneOf(g, id); z != game.ZoneExile {
			t.Errorf("card %v is in %v, want exile", id, z)
		}
	}
	prompt := s803NamePrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no card-name prompt after the visit")
	}
	if !slices.Equal(prompt.NameVocabulary, []string{"Pool Legend", "Pool Other Legend"}) {
		t.Errorf("offered %v, want the legendary creatures with mana value 3", prompt.NameVocabulary)
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Pool Small Legend"); err == nil {
		t.Error("the prompt took a legend with another mana value")
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Pool Legend"); err != nil {
		t.Fatalf("name Pool Legend: %v", err)
	}
	effectstest.FrSettle(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Legend" {
		t.Fatalf("tokens = %v, want one Pool Legend", toks)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, toks[0].InstanceID, "haste") {
		t.Error("the token has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.FrSettle(t, g)
	if len(s803Tokens(g, me.ID)) != 0 {
		t.Error("the token is still on the battlefield after the end step began")
	}
}

func TestS803GalleryOfLegendsWithNoNonlandCardMakesNothing(t *testing.T) {
	s803Install(t, s803Card("pool-legend0", "Pool Zero", "Legendary Creature — Construct", "", 0, 1))
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Gallery of Legends", s803Gallery, effectstest.EveryNumber...)
	me.Library.Cards = nil
	effectstest.SeedLibraryTop(me, "Only Land", "Land", "")
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if p := s803NamePrompt(g, me.ID); p != nil {
		t.Errorf("asked for a name with no nonland card exiled: %v", p.NameVocabulary)
	}
	if len(s803Tokens(g, me.ID)) != 0 {
		t.Error("a token was made")
	}
}

// --- The Disciple of Nissa -------------------------------------------------

const s803DiscipleOfNissa = "848f9062-298d-4faf-84aa-702474e0c549"

// s803Nissas are three catalog Nissa planeswalkers (their starting loyalty
// is the catalog's) and a planeswalker that is not a Nissa.
func s803Nissas() []game.Card {
	walker := func(oracle, name, sub string) game.Card {
		return game.Card{OracleID: oracle, Name: name, TypeLine: "Legendary Planeswalker — " + sub, ManaCost: "{3}{G}"}
	}
	return []game.Card{
		walker("ac905661-37c4-495a-ac76-96032c23a144", "Nissa A", "Nissa"),
		walker("113fc13a-6df9-4eed-b9d4-002a85a036a1", "Nissa B", "Nissa"),
		walker("5e2aff26-c9f0-4e4b-bc5e-b2cb46e04293", "Nissa C", "Nissa"),
		walker("pool-jace", "Pool Jace", "Jace"),
	}
}

func s803DiscipleAttack(t *testing.T, x int, pool string) (*game.Game, *game.Player) {
	t.Helper()
	s803Install(t, s803Nissas()...)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	disciple := effectstest.B27Push(g, me.ID, "The Disciple of Nissa", "Legendary Creature — Elf Wizard", s803DiscipleOfNissa, "{2}{G}", 3, 2, "G")
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(disciple, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AddPool(t, g, me.ID, pool)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, x)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func TestS803DiscipleOfNissaMakesXDifferentNissasWithAnExtraLoyalty(t *testing.T) {
	g, me := s803DiscipleAttack(t, 2, "{C}{C}{C}{C}{C}{C}{G}{G}")
	toks := s803Tokens(g, me.ID)
	if len(toks) != 2 {
		t.Fatalf("made %d tokens, want 2", len(toks))
	}
	if toks[0].Name == toks[1].Name {
		t.Errorf("both tokens are %s; the Nissas must be different", toks[0].Name)
	}
	for _, tok := range toks {
		if !strings.HasPrefix(tok.Name, "Nissa") {
			t.Errorf("made a copy of %s, not a Nissa", tok.Name)
		}
		want := game.CatalogStartingLoyalty(tok.OracleID) + 1
		if got := effectstest.LoyaltyOf(g, tok.InstanceID); got != want {
			t.Errorf("%s has loyalty %d, want its printed loyalty plus one, %d", tok.Name, got, want)
		}
	}
	if left := effectstest.PoolSize(g, me.ID); left != 0 {
		t.Errorf("%d mana left; X = 2 costs {6}{G}{G}", left)
	}
}

func TestS803DiscipleOfNissaWithMoreXThanNissasMakesOneOfEach(t *testing.T) {
	g, me := s803DiscipleAttack(t, 4, strings.Repeat("{C}", 12)+"{G}{G}")
	if toks := s803Tokens(g, me.ID); len(toks) != 3 {
		t.Errorf("made %d tokens, want the three different Nissas", len(toks))
	}
}

// --- Investi-Gate ----------------------------------------------------------

const s803InvestiGate = "e381b0af-6888-40e2-a86a-d352f7643edf"

// s803PickOptionLabelled answers `who`'s open option pick with the option
// labelled `label`, and fails when it is not offered.
func s803PickOptionLabelled(t *testing.T, g *game.Game, who uuid.UUID, label string) []string {
	t.Helper()
	var open *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == who {
				open = c
			}
		}
	})
	if open == nil {
		t.Fatalf("no option pick for %v", who)
	}
	var labels []string
	idx := -1
	for i, o := range open.PickOptions {
		labels = append(labels, o.Label)
		if o.Label == label {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("%q not offered: %v", label, labels)
	}
	if err := g.ResolveOptionPick(open.ID, who, idx); err != nil {
		t.Fatalf("pick %q: %v", label, err)
	}
	return labels
}

func TestS803InvestiGateMakesTwoNamedGuildgatesAndAClue(t *testing.T) {
	s803Install(t,
		s803Card("ad1712d8-809f-410c-8b91-ffe6fb8a69a1", "Azorius Guildgate", "Land — Gate", "", 0, 0),
		s803Card("bf75a3d1-f184-4b48-a913-21caee1db084", "Izzet Guildgate", "Land — Gate", "", 0, 0),
		s803Card("e8705df9-6439-4930-91b6-229f818559af", "Simic Guildgate", "Land — Gate", "", 0, 0))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Investi-Gate", "Sorcery", s803InvestiGate, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if first := s803PickOptionLabelled(t, g, me.ID, "Izzet"); len(first) != 10 {
		t.Errorf("first prompt offered %d guilds, want ten", len(first))
	}
	second := s803PickOptionLabelled(t, g, me.ID, "Azorius")
	if len(second) != 9 || slices.Contains(second, "Izzet") {
		t.Errorf("second prompt offered %v; want the nine guilds but Izzet", second)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var gates, clues []game.Card
	for _, tok := range s803Tokens(g, me.ID) {
		switch {
		case strings.HasSuffix(tok.Name, "Guildgate"):
			gates = append(gates, tok)
		case tok.Name == "Clue":
			clues = append(clues, tok)
		}
	}
	if len(gates) != 2 || len(clues) != 1 {
		t.Fatalf("made %d gates and %d Clues, want 2 and 1", len(gates), len(clues))
	}
	names := []string{gates[0].Name, gates[1].Name}
	slices.Sort(names)
	if !slices.Equal(names, []string{"Azorius Guildgate", "Izzet Guildgate"}) {
		t.Errorf("gates = %v", names)
	}
	for _, gate := range gates {
		if !gate.Tapped {
			t.Errorf("%s entered untapped; a guildgate enters tapped", gate.Name)
		}
	}
}
