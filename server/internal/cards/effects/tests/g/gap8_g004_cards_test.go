package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	g4Assemble = "13c97cb2-fc77-4d4b-8cfb-747f4d448151"
	g4Antique  = "f002dd34-a58d-4bd2-a914-39042f7f264a"
	g4Gitrog   = "04ea8ccf-e565-4f4e-b842-56e7fac5679f"
	g4Thorna   = "302be741-0bf0-4fe7-817f-6a3f3511c28e"
	g4Pep      = "355ed68c-1b8f-4f30-acab-1d214ccd86d8"
	g4Kiln     = "324e1f46-8c1b-41a8-9b7b-7914487d1825"
	g4HotDog   = "7eb14f19-0e53-4c1b-9edd-4fbe15198432"
)

func g4SeatIndex(g *game.Game, id uuid.UUID) int {
	for i, s := range g.Seats {
		if s.ID == id {
			return i
		}
	}
	return 0
}

func g4Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func TestG004CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		g4Assemble: "Assemble from Parts",
		g4Antique:  "Antique Collector",
		g4Gitrog:   "Gitrog, Horror of Zhava",
		g4Thorna:   "Thorna and Twigtooth",
		g4Pep:      "Pep, Raucous Raider",
		g4Kiln:     "Tend to the Kiln",
		g4HotDog:   "Urza's Hot Dog Stand",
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

func TestG004AssembleFromPartsGrantsAGraveyardZombieCopy(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushGraveyardCardForTest(me, "Grizzly")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == bear {
				me.Graveyard.Cards[i].TypeLine = "Creature — Bear"
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 2, 2
				me.Graveyard.Cards[i].Colors = []string{"G"}
			}
		}
	})
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	effectstest.CastCatalogSpell(t, g, "Assemble from Parts", "Instant", g4Assemble, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g4Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the card has %d perpetual changes, want 1", n)
	}
	effectstest.B06AddMana(me, "C", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("the granted ability: %v", err)
	}
	if !g.Exile.Contains(bear) {
		t.Error("the cost did not exile the card")
	}
	effectstest.PassPriorityAroundTable(t, g)
	var token game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Grizzly" {
			token = c
		}
	}
	if token.InstanceID == uuid.Nil || !token.IsToken() {
		t.Fatalf("no Grizzly token on the battlefield")
	}
	eff := g4Find(g, token.InstanceID).Effective()
	if eff.Power != 4 || eff.Toughness != 4 {
		t.Errorf("token is %d/%d, want 4/4", eff.Power, eff.Toughness)
	}
	if len(eff.Colors) != 1 || eff.Colors[0] != "B" {
		t.Errorf("token colors %v, want black", eff.Colors)
	}
	hasSub := func(want string) bool {
		for _, s := range eff.Subtypes {
			if s == want {
				return true
			}
		}
		return false
	}
	if !hasSub("Zombie") || !hasSub("Bear") {
		t.Errorf("token subtypes %v, want Zombie in addition to Bear", eff.Subtypes)
	}
	if g.Exile.Contains(bear) {
		t.Error("the exiled card was not shuffled into its owner's library")
	}
	inLibrary := false
	for _, c := range me.Library.Cards {
		if c.InstanceID == bear {
			inLibrary = true
		}
	}
	if !inLibrary {
		t.Error("the card is not in its owner's library")
	}
}

func TestG004AssembleFromPartsRefusesACardInAnotherGraveyard(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	_ = me
	theirs := effectstest.PushGraveyardCardForTest(opp, "Theirs")
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	if err := effectstest.CastCatalogSpellErr(t, g, "Assemble from Parts", "Instant", g4Assemble, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}); err == nil {
		t.Error("a card in an opponent's graveyard was a legal target")
	}
}

// g4Enter puts a catalog card into a player's hand and onto the battlefield
// through the real entry.
func g4Enter(t *testing.T, g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Hand.PushTop(c)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, c.InstanceID); err != nil {
		t.Fatalf("enter %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestG004AntiqueCollectorGivesEveryCreatureAShuffleAndInvestigateGrant(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	collector := g4Enter(t, g, me, game.Card{Name: "Antique Collector", TypeLine: "Creature — Human Rogue", OracleID: g4Antique,
		ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	late := effectstest.PushVanillaCreature(g, me.ID, "Late Bear", 2, 2)
	for id, want := range map[uuid.UUID]int{bear: 1, collector: 1, late: 0} {
		if n := len(g4Find(g, id).Perpetual); n != want {
			t.Errorf("%s has %d perpetual changes, want %d", g4Find(g, id).Name, n, want)
		}
	}
	library := len(me.Library.Cards)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Contains(bear) {
		t.Error("the Bear is still in the graveyard")
	}
	inLibrary := false
	for _, c := range me.Library.Cards {
		inLibrary = inLibrary || c.InstanceID == bear
	}
	if !inLibrary || len(me.Library.Cards) != library+1 {
		t.Errorf("the Bear is not shuffled into the library (%d cards, was %d)", len(me.Library.Cards), library)
	}
	clues := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Clue" {
			clues++
		}
	}
	if clues != 1 {
		t.Errorf("%d Clues, want 1", clues)
	}
}

func TestG004AntiqueCollectorDecliningLeavesTheCreatureInTheGraveyard(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g4Enter(t, g, me, game.Card{Name: "Antique Collector", TypeLine: "Creature — Human Rogue", OracleID: g4Antique,
		ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(bear) {
		t.Error("the Bear left the graveyard after declining")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Clue" {
			t.Error("a Clue was made after declining")
		}
	}
}

// g4ToCombat advances to the beginning of combat of the current turn.
func g4ToBeginCombat(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; g.Turn.Step != game.StepBeginCombat; i++ {
		if i > 40 {
			t.Fatalf("never reached the beginning of combat (at %v)", g.Turn.Step)
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
}

func g4Gitrog4(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gitrog := effectstest.PushCatalogPermanent(g, me.ID, "Gitrog, Horror of Zhava", "Legendary Creature — Frog Horror", g4Gitrog, false)
	effectstest.TrekB48Library(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	return g, me, opp, gitrog
}

func TestG004GitrogTapsAndSeeksALandWhenAnOpponentSacrificesANontokenCreature(t *testing.T) {
	g, me, opp, gitrog := g4Gitrog4(t)
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Villager", TypeLine: "Creature — Human", Power: 1, Toughness: 1})
	g4ToBeginCombat(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	asked := effectstest.AppAnswerWith(t, g, effectstest.AppOnly(opp.ID, victim))
	if len(asked) == 0 || asked[0] != opp.ID {
		t.Fatalf("asked %v, want the opponent first", asked)
	}
	if !effectstest.AppInZone(g, victim, game.ZoneGraveyard) {
		t.Error("the Villager was not sacrificed")
	}
	if !effectstest.RvBattlefieldCard(g, gitrog).Tapped {
		t.Error("Gitrog is untapped")
	}
	lands := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Forest" {
			lands++
			if !c.Tapped {
				t.Error("the sought land is untapped")
			}
		}
	}
	if lands != 1 {
		t.Errorf("%d Forests on the battlefield, want 1", lands)
	}
}

func TestG004GitrogDoesNothingWhenNoOpponentSacrifices(t *testing.T) {
	g, me, opp, gitrog := g4Gitrog4(t)
	effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Villager", TypeLine: "Creature — Human", Power: 1, Toughness: 1})
	g4ToBeginCombat(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AppAnswerWith(t, g, effectstest.AppOnly(uuid.Nil))
	if effectstest.RvBattlefieldCard(g, gitrog).Tapped {
		t.Error("Gitrog was tapped")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Forest" {
			t.Error("a land was sought")
		}
	}
}

func TestG004GitrogWhileTappedDoesNotTrigger(t *testing.T) {
	g, _, opp, gitrog := g4Gitrog4(t)
	effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Villager", TypeLine: "Creature — Human", Power: 1, Toughness: 1})
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, gitrog).Tapped = true })
	g4ToBeginCombat(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if link := effectstest.AppOpenLink(g); link != nil {
		t.Errorf("an offer was made with Gitrog tapped: %+v", link)
	}
}

func TestG004GitrogRefusesATokenAsTheSacrifice(t *testing.T) {
	g, _, opp, gitrog := g4Gitrog4(t)
	token := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	g4ToBeginCombat(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	link := effectstest.AppOpenLink(g)
	if link == nil {
		return // no offer is made when nothing can be sacrificed
	}
	if err := g.ResolvePayUnlessWithCards(link.ID, link.Chooser, true, []uuid.UUID{token}); err == nil && effectstest.AppInZone(g, token, game.ZoneGraveyard) {
		t.Error("a token was sacrificed to Gitrog's offer")
	}
	if effectstest.RvBattlefieldCard(g, gitrog).Tapped {
		t.Error("Gitrog was tapped by a token sacrifice")
	}
}

func TestG004GitrogGivesEveryLandYouPlayADrawAbility(t *testing.T) {
	g, me, _, _ := g4Gitrog4(t)
	land := g4Enter(t, g, me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g4Find(g, land).Perpetual); n != 1 {
		t.Fatalf("the land has %d perpetual changes, want 1", n)
	}
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	effectstest.TrekB48Library(me, game.Card{Name: "Top", TypeLine: "Instant"})
	effectstest.B06AddMana(me, "B", "G")
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("{B}{G}, {T}, Sacrifice this land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d, want %d", len(me.Hand.Cards), hand+1)
	}
}

func TestG004ThornaEntersWithTwoMinusCounters(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	thorna := g4Enter(t, g, me, game.Card{Name: "Thorna and Twigtooth", TypeLine: "Legendary Creature — Giant Treefolk", OracleID: g4Thorna,
		ManaCost: "{1}{R}{W}{B}", Power: 6, Toughness: 7})
	if n := effectstest.CounterCountOf(t, g, thorna, game.CounterMinusOne); n != 2 {
		t.Errorf("%d -1/-1 counters, want 2", n)
	}
	if p, tt := effectstest.PtOf(t, g, thorna); p != 4 || tt != 5 {
		t.Errorf("Thorna is %d/%d, want 4/5", p, tt)
	}
}

func TestG004ThornaRemovesCountersDrainsAndGrowsTheTopCreature(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	thorna := effectstest.PushCatalogPermanent(g, me.ID, "Thorna and Twigtooth", "Legendary Creature — Giant Treefolk", g4Thorna, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, thorna)
		c.Power, c.Toughness = 6, 7
		c.Counters = map[string]int{game.CounterMinusOne: 2}
	})
	ally := effectstest.PushVanillaCreature(g, me.ID, "Ally", 1, 1)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, ally).Counters = map[string]int{game.CounterPlusOne: 3}
	})
	ids := effectstest.TrekB48Library(me,
		game.Card{Name: "Spell", TypeLine: "Instant"},
		game.Card{Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
	)
	_ = ids
	life, oppLife := me.Life, opp.Life
	effectstest.AttackWithTrigger(t, g, thorna, opp.ID, ally)
	if n := effectstest.CounterCountOf(t, g, ally, game.CounterPlusOne); n != 0 {
		t.Errorf("%d counters left on the ally, want 0", n)
	}
	if me.Life != life+3 || opp.Life != oppLife-3 {
		t.Errorf("life me %d (was %d), opponent %d (was %d), want +3 and -3", me.Life, life, opp.Life, oppLife)
	}
	var bear game.Card
	for _, c := range me.Library.Cards {
		if c.Name == "Top Bear" {
			bear = c
		}
	}
	if len(bear.Perpetual) != 1 {
		t.Fatalf("the top creature card has %d perpetual changes, want 1", len(bear.Perpetual))
	}
	if eff := g4Find(g, bear.InstanceID).Effective(); eff.Power != 5 || eff.Toughness != 5 {
		t.Errorf("the top creature card is %d/%d, want 5/5", eff.Power, eff.Toughness)
	}
}

func TestG004PepExilesTheTopCardMakesItAnArtifactAndMayPlayIt(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		wantArtifact   bool
	}{{"Bear", "Creature — Bear", true}, {"Forest", "Basic Land — Forest", false}, {"Bolt", "Instant", false}} {
		g, me, opp := effectstest.EoTable(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Pep, Raucous Raider", "Legendary Creature — Noggle Rogue", g4Pep, false)
		bear := effectstest.PushVanillaCreature(g, me.ID, "Ally", 2, 2)
		top := effectstest.TrekB48Library(opp, game.Card{Name: tc.name, TypeLine: tc.typeLine, Power: 2, Toughness: 2})[0]
		effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Exile.Contains(top) {
			t.Fatalf("%s: the top card was not exiled", tc.name)
		}
		c := g4Find(g, top)
		isArtifact := false
		for _, ty := range c.Effective().Types {
			isArtifact = isArtifact || ty == "Artifact"
		}
		if isArtifact != tc.wantArtifact {
			t.Errorf("%s: artifact = %v, want %v (types %v)", tc.name, isArtifact, tc.wantArtifact, c.Effective().Types)
		}
		for _, ty := range c.Effective().Types {
			if tc.wantArtifact && ty == "Creature" {
				t.Errorf("%s: still a creature after becoming an artifact", tc.name)
			}
		}
	}
}

func TestG004PepSacrificesAnArtifactForThreeManaOfOneColor(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	pep := effectstest.PushCatalogPermanent(g, me.ID, "Pep, Raucous Raider", "Legendary Creature — Noggle Rogue", g4Pep, false)
	rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	if err := g.ActivateManaAbility(me.ID, pep, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{rock}}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	effectstest.B10ResolveAllManaPicks(t, g, me.ID, "R")
	if got := len(effectstest.PoolColors(me)); got != 3 {
		t.Errorf("%d mana, want 3", got)
	}
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not sacrificed")
	}
}

func g4HasType(c game.Card, want string) bool {
	for _, ty := range c.Effective().Types {
		if ty == want {
			return true
		}
	}
	return false
}

func g4HasSubtype(c game.Card, want string) bool {
	for _, st := range c.Effective().Subtypes {
		if st == want {
			return true
		}
	}
	return false
}

func TestG004TendToTheKilnMakesYourNonElementalInstantsAndSorceriesElementalKindreds(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	mk := func(p *game.Player, z *game.Zone, name, typeLine string) uuid.UUID {
		id := uuid.New()
		z.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		return id
	}
	hand := mk(me, me.Hand, "Hand Bolt", "Instant")
	lib := mk(me, me.Library, "Library Wish", "Sorcery")
	grave := mk(me, me.Graveyard, "Grave Sorcery", "Sorcery")
	exiled := mk(me, g.Exile, "Exiled Bolt", "Instant")
	already := mk(me, me.Hand, "Already", "Kindred Instant — Elemental")
	creature := mk(me, me.Hand, "Bear", "Creature — Bear")
	theirs := mk(opp, opp.Hand, "Their Bolt", "Instant")
	g4Enter(t, g, me, game.Card{Name: "Tend to the Kiln", TypeLine: "Enchantment", OracleID: g4Kiln, ManaCost: "{1}{R}"})
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"hand": hand, "library": lib, "graveyard": grave, "exile": exiled} {
		c := g4Find(g, id)
		if !g4HasType(c, "Kindred") || !g4HasSubtype(c, "Elemental") {
			t.Errorf("%s: %s is %v — %v, want an Elemental kindred", name, c.Name, c.Effective().Types, c.Effective().Subtypes)
		}
		if !c.IsInstant() && !c.IsSorcery() {
			t.Errorf("%s: %s stopped being an instant or sorcery", name, c.Name)
		}
	}
	if n := len(g4Find(g, already).Perpetual); n != 0 {
		t.Errorf("an Elemental card got %d perpetual changes", n)
	}
	for name, id := range map[string]uuid.UUID{"creature": creature, "theirs": theirs} {
		if c := g4Find(g, id); g4HasType(c, "Kindred") || len(c.Perpetual) != 0 {
			t.Errorf("%s was changed: %+v", name, c.Perpetual)
		}
	}
}

func TestG004TendToTheKilnConjuresAHastyShortLivedFlamebraiderOnTheThirdElementalSpell(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	kiln := effectstest.PushCatalogPermanent(g, me.ID, "Tend to the Kiln", "Enchantment", g4Kiln, false)
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	cast := func(name, typeLine string) {
		effectstest.CastCatalogSpell(t, g, name, typeLine, "", nil)
		effectstest.PassPriorityAroundTable(t, g)
	}
	cast("Plain", "Instant")
	cast("Spark One", "Instant — Elemental")
	cast("Spark Two", "Kindred Sorcery — Elemental")
	if n := effectstest.CounterCountOf(t, g, kiln, "flame"); n != 2 {
		t.Fatalf("%d flame counters after two Elemental spells, want 2", n)
	}
	cast("Spark Three", "Instant — Elemental")
	if n := effectstest.CounterCountOf(t, g, kiln, "flame"); n != 0 {
		t.Errorf("%d flame counters after the third, want them removed", n)
	}
	var braider game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Flamebraider" && c.Controller == me.ID {
			braider = c
		}
	}
	if braider.InstanceID == uuid.Nil {
		t.Fatal("no Flamebraider was conjured onto the battlefield")
	}
	if !braider.Conjured {
		t.Error("the Flamebraider is not marked as conjured")
	}
	if !effectstest.HasKeywordOf(g, braider.InstanceID, "haste") {
		t.Error("the Flamebraider has no haste")
	}
	for i := 0; i < 40 && g.Battlefield.Contains(braider.InstanceID); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if g.Battlefield.Contains(braider.InstanceID) {
		t.Error("the Flamebraider was not sacrificed at the beginning of the end step")
	}
}

func g4HotDogStand(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.EoTable(t)
	stand := effectstest.PushCatalogPermanent(g, me.ID, "Urza's Hot Dog Stand", "Artifact Land — Urza's Vehicle", g4HotDog, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, stand)
		c.Power, c.Toughness = 3, 3
	})
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	return g, me, stand
}

func g4HotDogs(g *game.Game, who uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == who && c.Name == "Hot Dog" && c.IsToken() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func TestG004HotDogStandMakesTwoNamedFoodsAndRewardsSacrificingOne(t *testing.T) {
	g, me, stand := g4HotDogStand(t)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, stand, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("{7}, {T}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	dogs := g4HotDogs(g, me.ID)
	if len(dogs) != 2 {
		t.Fatalf("%d Hot Dogs, want 2", len(dogs))
	}
	if c := g4Find(g, dogs[0]); !c.IsArtifact() || !g4HasSubtype(c, "Food") {
		t.Errorf("a Hot Dog is %v — %v, want an artifact Food", c.Effective().Types, c.Effective().Subtypes)
	}
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(dogs[0]); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Treasure" {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasures after sacrificing a Hot Dog, want 1", treasures)
	}
	// A plain Food is not a Hot Dog.
	food := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Food", TypeLine: "Token Artifact — Food"})
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(food) })
	effectstest.PassPriorityAroundTable(t, g)
	treasures = 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Treasure" {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasures after sacrificing a plain Food, want still 1", treasures)
	}
}

func TestG004HotDogStandFoodCrewTapsTwoFoodsAndBecomesAnArtifactCreature(t *testing.T) {
	g, me, stand := g4HotDogStand(t)
	f1 := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Food", TypeLine: "Token Artifact — Food"})
	f2 := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Food", TypeLine: "Token Artifact — Food"})
	if c := g4Find(g, stand); c.IsCreature() {
		t.Fatal("the Stand starts as a creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, stand, 1, game.ActivateAbilityParams{TapIDs: []uuid.UUID{f1}}); err == nil {
		t.Error("one Food paid for Food Crew 2")
	}
	if err := g.ActivateCatalogAbility(me.ID, stand, 1, game.ActivateAbilityParams{TapIDs: []uuid.UUID{f1, f2}}); err != nil {
		t.Fatalf("Food Crew 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := g4Find(g, stand)
	if !c.IsCreature() || !c.IsArtifact() || !c.IsLand() {
		t.Errorf("the Stand is %v after crewing, want an artifact land creature", c.Effective().Types)
	}
	if p, tt := effectstest.PtOf(t, g, stand); p != 3 || tt != 3 {
		t.Errorf("the Stand is %d/%d, want 3/3", p, tt)
	}
	if !effectstest.RvBattlefieldCard(g, f1).Tapped || !effectstest.RvBattlefieldCard(g, f2).Tapped {
		t.Error("the Foods were not tapped")
	}
}
