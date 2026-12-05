package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f099_test.go — GAP7 batch f099 (#6479): Alchemy cards.

const (
	f099Metamorph = "4f328996-f9dd-4c7a-9548-bc4b9d0d943f"
	f099Honor     = "43dc0473-4b80-4844-9ce5-dc29754756a3"
	f099Reckoning = "4f0f32c0-6869-4319-a871-d1f5894d8cc9"
	f099BankJob   = "c38d4731-8c7c-4356-93c6-a63c2c3be975"
	f099Servitor  = "db12788a-3bfa-402a-8e53-4c32578547bf"
	f099Realm     = "4dd704bc-861a-420f-8016-c73e9bbcbb04"
	f099Ferocity  = "e373097a-4456-44a5-bcb9-1d2235c73bb6"
	f099Inquisit  = "d51f0f1f-4468-4ad3-8412-d38c6222b203"
	f099Curator   = "74791c9c-1232-490a-b62a-3e6071ff206c"
)

func TestF099CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f099Metamorph: "Surgical Metamorph", f099Honor: "Honor the Past", f099Reckoning: "Tezzeret's Reckoning",
		f099BankJob: "Bank Job", f099Servitor: "Quicksilver Servitor", f099Realm: "Stalwart Realmwarden",
		f099Ferocity: "Algorithmic Ferocity", f099Inquisit: "Intruder's Inquisition", f099Curator: "Menagerie Curator",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestF099MetamorphCostsOneLessWhenNotTheStartingPlayerAndCopiesAsAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedCopyableCreature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.StartingSeat = g.Turn.ActiveSeat
	effectstest.B06AddMana(me, "U", "U", "U")
	if _, err := effectstest.CastFromHandErr(g, me, "Surgical Metamorph", "Artifact Creature — Phyrexian Shapeshifter", "{3}{U}", f099Metamorph,
		game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the starting player cast it for three mana")
	}
	g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats)
	id, err := effectstest.CastFromHandErr(g, me, "Surgical Metamorph", "Artifact Creature — Phyrexian Shapeshifter", "{3}{U}", f099Metamorph,
		game.CastSpellParams{Strict: true})
	if err != nil {
		t.Fatalf("three mana should pay {2}{U} for a player who wasn't the starting player: %v", err)
	}
	effectstest.ResolveWithCopyChoice(t, g, bear)
	c := effectstest.CopyBattlefieldCard(t, g, id)
	if c.Name != "Bear" || !c.IsArtifact() || !c.IsCreature() {
		t.Errorf("got %q artifact=%v creature=%v, want an artifact Bear", c.Name, c.IsArtifact(), c.IsCreature())
	}
}

func TestF099HonorThePastReturnsAnArtifactThatIsNoLongerACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	big := effectstest.GraveyardCardOf(g, me, "Giant", "Creature — Giant", "{6}", "")
	huge := effectstest.GraveyardCardOf(g, me, "Colossus", "Creature — Giant", "{7}", "")
	if err := effectstest.CastCatalogSpellErr(t, g, "Honor the Past", "Sorcery", f099Honor, []game.TargetRef{{Kind: game.TargetCard, ID: huge}}); err == nil {
		t.Error("a card of mana value 7 was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Honor the Past", "Sorcery", f099Honor, []game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	c, on := effectstest.BattlefieldCard(g, big)
	if !on {
		t.Fatal("the creature card did not return")
	}
	view := c.Effective()
	if !c.IsArtifact() || c.IsCreature() {
		t.Errorf("types %v: want an artifact and not a creature", view.Types)
	}
}

func TestF099ReckoningExilesThreeRandomCardsFaceDownAndAllowsOnePlay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var cards []game.Card
	for i := 0; i < 6; i++ {
		cards = append(cards, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	ids := effectstest.GsSetLibrary(me, cards...)
	effectstest.CastCatalogSpell(t, g, "Tezzeret's Reckoning", "Instant", f099Reckoning, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var exiled []uuid.UUID
	for _, id := range ids {
		if g.Exile.Contains(id) {
			exiled = append(exiled, id)
		}
	}
	if len(exiled) != 3 {
		t.Fatalf("%d cards exiled, want 3", len(exiled))
	}
	for _, id := range exiled {
		c, _ := effectstest.CardInZone(g.Exile, id)
		if !c.FaceDown {
			t.Error("an exiled card is face up")
		}
		if p := effectstest.ExiledPermission(g, id); p == nil || p.Player != me.ID || p.CastsLeft != 1 {
			t.Errorf("%+v: want a one-use play permission for the caster", p)
		}
	}
}

func TestF099BankJobExilesTheBottomCreatureAndPaysATreasureForAnUncastCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Bank Job", "Enchantment", f099BankJob, 0, 0)
	// Listed from the top: the Land is the very bottom, so the bottom creature
	// card is the Bear above it.
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Other Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		game.Card{Name: "Bottom Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		game.Card{Name: "Bottom Land", TypeLine: "Basic Land — Forest"})
	effectstest.AdvanceToMainOf(t, g, 1)
	for i := 0; i < 80 && !g.Exile.Contains(ids[1]); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if !g.Exile.Contains(ids[1]) || g.Exile.Contains(ids[0]) || g.Exile.Contains(ids[2]) {
		t.Fatal("exactly the bottom creature card should be exiled")
	}
	if p := effectstest.ExiledPermission(g, ids[1]); p == nil || p.Player != me.ID || !p.CastOnly {
		t.Errorf("%+v: the controller may cast it this turn", p)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Exile.Contains(ids[1]) {
		t.Error("the uncast card is still exiled at the end step")
	}
	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtypeWord("Treasure") {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasure tokens, want 1", treasures)
	}
}

func TestF099ServitorProliferatesOnlyForACardPutIntoHandThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Quicksilver Servitor", "Creature — Phyrexian Cleric", f099Servitor, 3, 3)
	pw := effectstest.B12Creature(g, me.ID, "Counter Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, pw).Counters = map[string]int{game.CounterPlusOne: 1}
	})
	// A card already in hand when the turn began: no proliferate.
	heldBefore := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: heldBefore, Name: "Old Sorcery", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, heldBefore, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOnBattlefieldCard(g, pw, game.CounterPlusOne); got != 1 {
		t.Fatalf("a spell not put into hand this turn proliferated (counters %d)", got)
	}
	// A card put into hand this turn.
	fresh := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: fresh, Name: "New Sorcery", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventZoneMove, CardID: fresh, OldZone: game.ZoneLibrary, NewZone: game.ZoneHand, Actor: me.ID})
	})
	if err := g.CastSpell(me.ID, fresh, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) == nil {
		t.Fatal("a spell cast from among cards put into your hand this turn did not proliferate")
	}
	effectstest.AnswerProliferate(t, g, pw)
	if got := effectstest.CounterOnBattlefieldCard(g, pw, game.CounterPlusOne); got != 2 {
		t.Errorf("counters %d after proliferate, want 2", got)
	}
}

func TestF099RealmwardenTaxesTheNextNoncreatureSpellOfTheTargetOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastCatalogSpell(t, g, "Stalwart Realmwarden", "Creature — Human Soldier", f099Realm, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// The opponent's next creature spell is untaxed; their next noncreature spell costs {2} more.
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.B06AddMana(opp, "R")
	if _, err := effectstest.CastFromHandErr(g, opp, "Taxed Bolt", "Instant", "{R}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("one mana paid for a noncreature spell that costs {2} more")
	}
	effectstest.B06AddMana(opp, "C", "C")
	if _, err := effectstest.CastFromHandErr(g, opp, "Taxed Bolt", "Instant", "{R}", "", game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Fatalf("three mana should pay {R} plus {2}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(opp, "R")
	if _, err := effectstest.CastFromHandErr(g, opp, "Cheap Bolt", "Instant", "{R}", "", game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Errorf("the tax should have been spent by the first noncreature spell: %v", err)
	}
}

func TestF099FerocityPumpsByBigCardsInHandThenFights(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Ogre", 5, 4)
	me.Hand.Cards = nil
	for _, cost := range []string{"{4}", "{5}", "{3}"} {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card " + cost, TypeLine: "Sorcery", ManaCost: cost, Owner: me.ID, Controller: me.ID})
	}
	effectstest.CastCatalogSpell(t, g, "Algorithmic Ferocity", "Sorcery", f099Ferocity,
		[]game.TargetRef{{Kind: game.TargetCard, ID: mine}, {Kind: game.TargetCard, ID: theirs}})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.CurrentPower(t, g, mine); p != 4 {
		t.Errorf("power %d, want 2 + two cards of mana value 4 or more", p)
	}
	effectstest.AssertKeywords(t, g, mine, "indestructible")
	if _, on := effectstest.BattlefieldCard(g, mine); !on {
		t.Error("the indestructible creature died in the fight")
	}
	if _, on := effectstest.BattlefieldCard(g, theirs); on {
		t.Error("their 5/4 survived 4 damage from the fight")
	}
}

func TestF099InquisitionDiscardsOnlyWithExcessDamage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		toughness int
		discard   bool
	}{{"excess", 1, true}, {"no excess", 3, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			effectstest.AdvanceToMain(t, g)
			mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 3, 3)
			theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Elf", 1, tc.toughness)
			opp.Hand.Cards = nil
			small := uuid.New()
			big := uuid.New()
			opp.Hand.PushTop(game.Card{InstanceID: small, Name: "Small", TypeLine: "Sorcery", ManaCost: "{1}", Owner: opp.ID, Controller: opp.ID})
			opp.Hand.PushTop(game.Card{InstanceID: big, Name: "Big", TypeLine: "Sorcery", ManaCost: "{5}", Owner: opp.ID, Controller: opp.ID})
			effectstest.CastCatalogSpell(t, g, "Intruder's Inquisition", "Sorcery", f099Inquisit,
				[]game.TargetRef{{Kind: game.TargetCard, ID: mine}, {Kind: game.TargetCard, ID: theirs}})
			effectstest.PassPriorityAroundTable(t, g)
			if tc.discard {
				if opp.Hand.Contains(big) || !opp.Hand.Contains(small) {
					t.Error("the card with the greatest mana value should have been discarded (the only candidate)")
				}
			} else if opp.Hand.Size() != 2 {
				t.Errorf("hand %d, want 2: no excess damage, no discard", opp.Hand.Size())
			}
		})
	}
}

func TestF099CuratorDrawsOnlyForACreatureSpellSharingNoTypeWithTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Menagerie Curator", "Creature — Human Citizen", f099Curator, 1, 3)
	effectstest.GsSetLibrary(me, game.Card{Name: "Library Elf", TypeLine: "Creature — Elf Druid"}, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	cast := func(name, typeLine string) int {
		before := me.Hand.Size()
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}", Owner: me.ID, Controller: me.ID, Power: 1, Toughness: 1})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		return me.Hand.Size() - before
	}
	if got := cast("Another Elf", "Creature — Elf Warrior"); got != 0 {
		t.Errorf("hand changed by %d for a creature sharing Elf with a library creature card", got)
	}
	if got := cast("Lone Goat", "Creature — Goat"); got != 1 {
		t.Errorf("hand changed by %d for a Goat sharing no type with the library, want a card drawn", got)
	}
}
