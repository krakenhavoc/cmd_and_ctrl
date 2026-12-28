package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d066_test.go — GAP5 batch d066 (Darksteel, #5605): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	oldD066Transmuter = "08a64b22-49da-415e-98ce-e1a61d3dfff3"
	oldD066Nim        = "b0713b1e-544d-4549-9371-61ac7f6c2a6a"
	oldD066Mirror     = "505cb78d-b292-4d16-b3f2-110164b4cc93"
	oldD066Overload   = "c50354fc-7dfe-4ea7-87dd-488ca6213344"
	oldD066Ghost      = "783c48b8-a760-4334-ac70-557af7802f33"
	oldD066Dross      = "95846070-7b35-4689-a56c-5b32b6264013"
	oldD066Fields     = "fc401c08-514d-43ea-9f57-6c3afe7c2652"
	oldD066Forge      = "f1c05ba3-7225-4d29-96aa-9d9c0b54de53"
	oldD066Grid       = "73ea32e4-72c5-42ee-8ed5-21dee83d7eec"
	oldD066Tangle     = "26f034b1-9a96-4371-a28e-be00b02d9d60"
)

func TestOldD066CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD066Transmuter: "Neurok Transmuter", oldD066Nim: "Nim Abomination", oldD066Mirror: "Panoptic Mirror",
		oldD066Overload: "Psychic Overload", oldD066Ghost: "Pteron Ghost", oldD066Dross: "Pulse of the Dross",
		oldD066Fields: "Pulse of the Fields", oldD066Forge: "Pulse of the Forge", oldD066Grid: "Pulse of the Grid",
		oldD066Tangle: "Pulse of the Tangle",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- the Pulses ---

func TestOldD066PulseOfTheFieldsReturnsOnlyWhenAnOpponentHasMoreLife(t *testing.T) {
	for _, tc := range []struct {
		name     string
		oppLife  int
		wantHand bool
	}{
		{"an opponent has more life", 50, true},
		{"an opponent has the same life after the gain", 44, false},
		{"every opponent has less", 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			opp.Life = tc.oppLife
			pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Fields", "Instant", oldD066Fields, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if me.Life != 44 {
				t.Fatalf("life %d, want 44", me.Life)
			}
			if got := me.Hand.Contains(pulse); got != tc.wantHand {
				t.Errorf("in hand %v, want %v", got, tc.wantHand)
			}
			if got := me.Graveyard.Contains(pulse); got == tc.wantHand {
				t.Errorf("in graveyard %v, want %v", got, !tc.wantHand)
			}
		})
	}
}

func TestOldD066PulseOfTheForgeComparesThePlayersLifeAfterTheDamage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		oppLife  int
		wantHand bool
	}{
		{"the player still has more life", 50, true},
		{"the player has less life", 30, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			opp.Life = tc.oppLife
			pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Forge", "Instant", oldD066Forge, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
			effectstest.PassPriorityAroundTable(t, g)
			if opp.Life != tc.oppLife-4 {
				t.Fatalf("the player is at %d, want %d", opp.Life, tc.oppLife-4)
			}
			if got := me.Hand.Contains(pulse); got != tc.wantHand {
				t.Errorf("in hand %v, want %v", got, tc.wantHand)
			}
		})
	}
}

func TestOldD066PulseOfTheForgeReadsAPlaneswalkersController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Life = 50
	walker := effectstest.P1g2Planeswalker(g, opp.ID, 5)
	pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Forge", "Instant", oldD066Forge, effectstest.CardRefs(walker))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 50 {
		t.Errorf("the controller lost life to a planeswalker target: %d", opp.Life)
	}
	if !me.Hand.Contains(pulse) {
		t.Error("the Pulse did not return though the planeswalker's controller has more life")
	}
}

func TestOldD066PulseOfTheTangleMakesABeastThenComparesCreatures(t *testing.T) {
	for _, tc := range []struct {
		name     string
		oppCount int
		wantHand bool
	}{
		{"an opponent controls more", 2, true},
		{"an opponent controls as many", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			for i := 0; i < tc.oppCount; i++ {
				effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
			}
			pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Tangle", "Sorcery", oldD066Tangle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			beasts := 0
			g.ReadSnapshot(func() {
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Beast") && c.Power == 3 {
						beasts++
					}
				}
			})
			if beasts != 1 {
				t.Errorf("%d 3/3 Beast tokens, want 1", beasts)
			}
			if got := me.Hand.Contains(pulse); got != tc.wantHand {
				t.Errorf("in hand %v, want %v", got, tc.wantHand)
			}
		})
	}
}

func TestOldD066PulseOfTheGridDrawsDiscardsThenComparesHands(t *testing.T) {
	for _, tc := range []struct {
		name     string
		oppHand  int
		wantHand bool
	}{
		{"an opponent holds more cards", 5, true},
		{"nobody holds more cards", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			for _, seat := range g.Seats {
				seat.Hand.Cards = nil
			}
			effectstest.AuraSeedLibrary(me, 5)
			for i := 0; i < tc.oppHand; i++ {
				effectstest.PushCatalogHandCard(opp, "Their Card", "Sorcery", "")
			}
			pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Grid", "Instant", oldD066Grid, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if len(me.Hand.Cards) != 2 {
				t.Fatalf("hand %d after the draw, want 2", len(me.Hand.Cards))
			}
			effectstest.AnswerDiscard(t, g, me.ID, me.Hand.Cards[0].InstanceID)
			effectstest.PassPriorityAroundTable(t, g)
			want := 1
			if tc.wantHand {
				want = 2
			}
			if len(me.Hand.Cards) != want {
				t.Errorf("hand %d at the end, want %d", len(me.Hand.Cards), want)
			}
			if got := me.Hand.Contains(pulse); got != tc.wantHand {
				t.Errorf("Pulse in hand %v, want %v", got, tc.wantHand)
			}
		})
	}
}

func TestOldD066PulseOfTheDrossDiscardsAChosenRevealedCardThenComparesHands(t *testing.T) {
	for _, tc := range []struct {
		name     string
		myHand   int
		wantHand bool
	}{
		{"the target is left with more cards", 0, true},
		{"you have at least as many", 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			for _, seat := range g.Seats {
				seat.Hand.Cards = nil
			}
			var theirs []uuid.UUID
			for i := 0; i < 4; i++ {
				theirs = append(theirs, effectstest.PushCatalogHandCard(opp, "Their Card", "Sorcery", ""))
			}
			for i := 0; i < tc.myHand; i++ {
				effectstest.PushCatalogHandCard(me, "My Card", "Sorcery", "")
			}
			pulse := effectstest.CastCatalogSpell(t, g, "Pulse of the Dross", "Sorcery", oldD066Dross, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerChooseCards(t, g, opp.ID, theirs[0], theirs[1], theirs[2])
			rp := effectstest.RevealPickFor(g, me.ID)
			if rp == nil || len(rp.ChooseCards) != 3 {
				t.Fatalf("want three revealed cards to choose from, got %+v", rp)
			}
			if err := g.ResolveRevealPick(rp.ID, me.ID, []uuid.UUID{theirs[1]}); err != nil {
				t.Fatalf("ResolveRevealPick: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !opp.Graveyard.Contains(theirs[1]) {
				t.Error("the chosen revealed card was not discarded")
			}
			if len(opp.Hand.Cards) != 3 {
				t.Errorf("the target holds %d cards, want 3", len(opp.Hand.Cards))
			}
			if got := me.Hand.Contains(pulse); got != tc.wantHand {
				t.Errorf("Pulse in hand %v, want %v", got, tc.wantHand)
			}
		})
	}
}

// --- Nim Abomination ---

func TestOldD066NimAbominationCostsLifeOnlyWhileUntapped(t *testing.T) {
	for _, tapped := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		nim := effectstest.B12Push(g, me.ID, "Nim Abomination", "Creature — Zombie", oldD066Nim, 3, 4)
		if tapped {
			g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, nim).Tapped = true })
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		want := 37
		if tapped {
			want = 40
		}
		if me.Life != want {
			t.Errorf("tapped=%v: life %d, want %d", tapped, me.Life, want)
		}
	}
}

// --- Pteron Ghost ---

func TestOldD066PteronGhostSacrificesToRegenerateAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ghost := effectstest.B12Push(g, me.ID, "Pteron Ghost", "Creature — Dinosaur Spirit", oldD066Ghost, 1, 1)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, ghost, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a nonartifact creature was a legal target")
	}
	effectstest.ApaActivate(t, g, me, ghost, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(golem)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ghost) {
		t.Fatal("the Ghost was not sacrificed")
	}
	effectstest.P1Destroy(t, g, golem)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(golem) {
		t.Error("the artifact was destroyed despite its regeneration shield")
	}
}

// --- Psychic Overload ---

func TestOldD066PsychicOverloadTapsLocksAndLetsTwoArtifactCardsUntap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Their Rock", TypeLine: "Artifact"})
	effectstest.CastCatalogSpell(t, g, "Psychic Overload", "Enchantment — Aura", oldD066Overload, effectstest.CardRefs(rock))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ApaLive(g, rock).Tapped {
		t.Fatal("the enchanted permanent was not tapped when the Aura entered")
	}
	// It has the granted ability, and its controller pays for it.
	a := effectstest.PushCatalogHandCard(opp, "Artifact A", "Artifact", "")
	b := effectstest.PushCatalogHandCard(opp, "Artifact B", "Artifact", "")
	land := effectstest.PushCatalogHandCard(opp, "Forest", "Basic Land — Forest", "")
	if err := g.ActivateCatalogAbility(opp.ID, rock, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{a, land}}); err == nil {
		t.Fatal("a land card paid for the discard")
	}
	if err := g.ActivateCatalogAbility(opp.ID, rock, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{a}}); err == nil {
		t.Fatal("one artifact card paid for a two-card discard")
	}
	effectstest.ApaActivate(t, g, opp, rock, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{a, b}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ApaLive(g, rock).Tapped {
		t.Error("the enchanted permanent is still tapped after the granted ability resolved")
	}
	if !opp.Graveyard.Contains(a) || !opp.Graveyard.Contains(b) {
		t.Error("the two artifact cards were not discarded")
	}
	_ = me
}

// --- Neurok Transmuter ---

func TestOldD066TransmuterMakesCreaturesArtifactsAndBlueNonartifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Neurok Transmuter", "Creature — Human Wizard", oldD066Transmuter, 2, 2)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear",
		Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	golem := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Golem", TypeLine: "Artifact Creature — Golem",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	effectstest.ApaMana(me, "U")
	if err := g.ActivateCatalogAbility(me.ID, mage, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("the second ability targeted a nonartifact creature")
	}
	effectstest.ApaActivate(t, g, me, mage, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	types := effectstest.EffectiveTypes(t, g, bear)
	if !effectstest.ContainsString(types, "Artifact") || !effectstest.ContainsString(types, "Creature") {
		t.Errorf("the Bear is %v, want an artifact creature", types)
	}
	effectstest.ApaMana(me, "U")
	effectstest.ApaActivate(t, g, me, mage, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(golem)})
	effectstest.PassPriorityAroundTable(t, g)
	types = effectstest.EffectiveTypes(t, g, golem)
	if effectstest.ContainsString(types, "Artifact") || !effectstest.ContainsString(types, "Creature") {
		t.Errorf("the Golem is %v, want a nonartifact creature", types)
	}
	if colors := effectstest.EffectiveColors(t, g, golem); len(colors) != 1 || colors[0] != "U" {
		t.Errorf("the Golem's colours are %v, want blue", colors)
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if types := effectstest.EffectiveTypes(t, g, golem); !effectstest.ContainsString(types, "Artifact") {
		t.Errorf("the Golem did not go back to an artifact at end of turn: %v", types)
	}
	if types := effectstest.EffectiveTypes(t, g, bear); effectstest.ContainsString(types, "Artifact") {
		t.Errorf("the Bear is still an artifact after the turn ended: %v", types)
	}
}

// --- Panoptic Mirror ---

func TestOldD066PanopticMirrorImprintsOnlyAnInstantOrSorceryOfMatchingValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mirror := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Panoptic Mirror", OracleID: oldD066Mirror, TypeLine: "Artifact"})
	fields := effectstest.HandSpell(me, "Pulse of the Fields", "Instant", "{1}{W}{W}")
	other := effectstest.HandSpell(me, "Other Instant", "Instant", "{1}{W}")
	creature := effectstest.HandSpell(me, "Three Drop", "Creature — Bear", "{1}{W}{W}")
	effectstest.ApaMana(me, "C", "C", "C")
	effectstest.ApaActivate(t, g, me, mirror, 0, game.ActivateAbilityParams{XValue: 3})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no imprint prompt")
	}
	if len(c.ChooseCards) != 1 || c.ChooseCards[0] != fields {
		t.Errorf("the imprint offers %v, want only the mana value 3 instant", c.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, fields)
	if !effectstest.InExile(g, fields) {
		t.Fatal("the imprinted card is not in exile")
	}
	if !effectstest.ApaLive(g, mirror).Tapped {
		t.Error("the Mirror did not tap as its cost")
	}
	_, _ = other, creature
}

func TestOldD066PanopticMirrorCopiesAndCastsTheImprintedCardAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mirror := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Panoptic Mirror", OracleID: oldD066Mirror, TypeLine: "Artifact"})
	fields := effectstest.PushCatalogHandCard(me, "Pulse of the Fields", "Instant", oldD066Fields)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == fields {
				me.Hand.Cards[i].ManaCost = "{1}{W}{W}"
			}
		}
	})
	effectstest.ApaMana(me, "C", "C", "C")
	effectstest.ApaActivate(t, g, me, mirror, 0, game.ActivateAbilityParams{XValue: 3})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, fields)
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	cp := effectstest.CopyOf(t, g, "Pulse of the Fields")
	if err := effectstest.CastCopy(g, me.ID, cp.InstanceID, true); err != nil {
		t.Fatalf("casting the copy free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d → %d, want the copy to gain 4", life, me.Life)
	}
	if !effectstest.InExile(g, fields) {
		t.Error("the imprinted card left exile")
	}
}
