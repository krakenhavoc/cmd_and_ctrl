package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_multi_player_slot_choices_test.go — the S82 seam
// multi-player-slot-choices (#5458, ADR 0230): Grenzo's Rebuttal, Catch //
// Release, Noxious Vapors and Raiding Party, from their catalog entries
// through the engine. One object fills one slot: the official rulings could
// not be read, so the owner's fallback applies (an artifact creature is the
// artifact or the creature, not both; a multicoloured card fills one colour).

const (
	seamGrenzo  = "afcfcb74-ee64-4528-8498-2e8109ad5142"
	seamCatch   = "a7df5dc0-2564-4288-bc53-59affd896f79"
	seamVapors  = "cd16634e-b894-4cff-9d5b-408932863c1f"
	seamRaiding = "1d9b8859-14e3-4bbe-ad92-916b25a37b31"
)

func TestSeamSlotChoicesEveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		seamGrenzo: "Grenzo's Rebuttal", seamCatch: "Catch", seamCatch + "#1": "Release",
		seamVapors: "Noxious Vapors", seamRaiding: "Raiding Party",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v %v", name, spec, ok)
		}
	}
}

// slotPick answers the open choose_cards prompt of `chooser` with `picks`.
func slotPick(t *testing.T, g *game.Game, chooser uuid.UUID, picks ...uuid.UUID) error {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == chooser {
			return g.ResolveChooseCards(c.ID, chooser, picks)
		}
	}
	t.Fatalf("no choose_cards prompt is open for %v", chooser)
	return nil
}

func slotOpenFor(g *game.Game, chooser uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

// --- Grenzo's Rebuttal ---------------------------------------------------------

func TestSeamGrenzosRebuttalEachPlayerChoosesFromTheBoardToTheirLeft(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	left := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	golem := effectstest.GaPut(g, left.ID, "Golem", "Artifact Creature — Golem", "")
	bear := effectstest.GaPut(g, left.ID, "Bear", "Creature — Bear", "")
	wolf := effectstest.GaPut(g, left.ID, "Wolf", "Creature — Wolf", "")
	land := effectstest.GaPut(g, left.ID, "Their Land", "Land", "")
	effectstest.CastCatalogSpell(t, g, "Grenzo's Rebuttal", "Sorcery", seamGrenzo, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.NamedOnBattlefield(g, "Ogre", me.ID) != 1 {
		t.Fatal("no 4/4 Ogre token")
	}
	c := slotOpenFor(g, me.ID)
	if c == nil {
		t.Fatal("the caster was not asked first")
	}
	if c.ChooseMin != 3 || c.ChooseMax != 3 {
		t.Fatalf("bounds %d..%d, want exactly 3", c.ChooseMin, c.ChooseMax)
	}
	// Two creatures and a land: no artifact among them.
	if err := slotPick(t, g, me.ID, bear, wolf, land); err == nil {
		t.Fatal("two creatures were chosen for the creature slot")
	}
	// The artifact creature as the artifact, a creature, the land.
	if err := slotPick(t, g, me.ID, golem, bear, land); err != nil {
		t.Fatalf("choose: %v", err)
	}
	// The player to the left of the last seat is me: my Ogre is the
	// creature they must choose.
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		if c := slotOpenFor(g, p.ID); c != nil {
			var ogre uuid.UUID
			for _, id := range c.ChooseCards {
				ogre = id
			}
			if err := slotPick(t, g, p.ID, ogre); err != nil {
				t.Fatalf("choose the Ogre: %v", err)
			}
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"artifact creature": golem, "creature": bear, "land": land} {
		if g.Battlefield.Contains(id) {
			t.Errorf("the chosen %s survived", name)
		}
	}
	if !g.Battlefield.Contains(wolf) {
		t.Error("an unchosen creature was destroyed")
	}
	if effectstest.NamedOnBattlefield(g, "Ogre", me.ID) != 0 {
		t.Error("the Ogre chosen by the player to my right survived")
	}
}

// One artifact creature and a land: two slots, not three. With exactly as
// many candidates as slots the choice is forced, so nobody is asked and both
// are destroyed.
func TestSeamGrenzosRebuttalAnArtifactCreatureFillsOneSlot(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	left := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	golem := effectstest.GaPut(g, left.ID, "Golem", "Artifact Creature — Golem", "")
	land := effectstest.GaPut(g, left.ID, "Their Land", "Land", "")
	effectstest.CastCatalogSpell(t, g, "Grenzo's Rebuttal", "Sorcery", seamGrenzo, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(golem) || g.Battlefield.Contains(land) {
		t.Error("the artifact creature and the land were not both destroyed")
	}
}

// --- Catch // Release ----------------------------------------------------------

func catchReleaseCard(owner uuid.UUID) game.Card {
	c := game.Card{
		InstanceID: uuid.New(),
		OracleID:   seamCatch,
		Layout:     game.LayoutSplit,
		Owner:      owner,
		Controller: owner,
		Faces: []game.Face{
			{Name: "Catch", TypeLine: "Sorcery", ManaCost: "{1}{U}{R}",
				OracleText: "Gain control of target permanent until end of turn. Untap it. It gains haste until end of turn.\nFuse (You may cast one or both halves of this card from your hand.)"},
			{Name: "Release", TypeLine: "Sorcery", ManaCost: "{4}{R}{W}",
				OracleText: "Each player sacrifices an artifact, a creature, an enchantment, a land, and a planeswalker of their choice.\nFuse (You may cast one or both halves of this card from your hand.)"},
		},
	}
	c.SettleImported()
	return c
}

func TestSeamCatchStealsUntapsAndHastes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rock := effectstest.GaPut(g, opp.ID, "Their Rock", "Artifact", "")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == rock {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	c := catchReleaseCard(me.ID)
	me.Hand.PushTop(c)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: rock}}}); err != nil {
		t.Fatalf("cast Catch: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.GaLayered(t, g, rock)
	if got.Controller != me.ID || got.Tapped {
		t.Errorf("controller %v tapped %v, want mine and untapped", got.Controller, got.Tapped)
	}
}

func TestSeamReleaseEachPlayerSacrificesADifferentPermanentPerType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	golem := effectstest.GaPut(g, me.ID, "My Golem", "Artifact Creature — Golem", "")
	aura := effectstest.GaPut(g, me.ID, "My Enchantment", "Enchantment", "")
	bear := effectstest.GaPut(g, opp.ID, "Bear", "Creature — Bear", "")
	wolf := effectstest.GaPut(g, opp.ID, "Wolf", "Creature — Wolf", "")
	land := effectstest.GaPut(g, opp.ID, "Their Land", "Land", "")
	c := catchReleaseCard(me.ID)
	me.Hand.PushTop(c)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast Release: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// My artifact creature and enchantment fill two slots and are all I
	// have: forced, so I am not asked.
	if slotOpenFor(g, me.ID) != nil {
		t.Fatal("a forced choice was asked")
	}
	theirs := slotOpenFor(g, opp.ID)
	if theirs == nil || theirs.ChooseMin != 2 || theirs.ChooseMax != 2 {
		t.Fatalf("their prompt %+v, want exactly 2 (a creature and the land)", theirs)
	}
	if err := slotPick(t, g, opp.ID, bear, wolf); err == nil {
		t.Fatal("two creatures were sacrificed for one creature slot")
	}
	if err := slotPick(t, g, opp.ID, bear, land); err != nil {
		t.Fatalf("their choice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"golem": golem, "enchantment": aura, "bear": bear, "land": land} {
		if g.Battlefield.Contains(id) {
			t.Errorf("the chosen %s was not sacrificed", name)
		}
	}
	if !g.Battlefield.Contains(wolf) {
		t.Error("the second creature was sacrificed")
	}
}

// --- Noxious Vapors ------------------------------------------------------------

func vaporsHand(p *game.Player, name, typeLine string, colors ...string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Colors: colors, Owner: p.ID, Controller: p.ID})
	return id
}

func TestSeamNoxiousVaporsKeepsOneCardOfEachColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards = nil
		}
	})
	w := vaporsHand(me, "White One", "Instant", "W")
	w2 := vaporsHand(me, "White Two", "Instant", "W")
	wu := vaporsHand(me, "Azorius", "Instant", "W", "U")
	art := vaporsHand(me, "Colorless Rock", "Artifact")
	land := vaporsHand(me, "A Land", "Land")
	r1 := vaporsHand(opp, "Red One", "Sorcery", "R")
	r2 := vaporsHand(opp, "Red Two", "Sorcery", "R")
	effectstest.CastCatalogSpell(t, g, "Noxious Vapors", "Sorcery", seamVapors, nil)
	effectstest.PassPriorityAroundTable(t, g)
	mine := slotOpenFor(g, me.ID)
	if mine == nil || mine.ChooseMin != 2 || mine.ChooseMax != 2 {
		t.Fatalf("my prompt %+v, want exactly 2 (white and blue)", mine)
	}
	if err := slotPick(t, g, me.ID, w, w2); err == nil {
		t.Fatal("two white cards were kept for one colour")
	}
	if err := slotPick(t, g, me.ID, w, wu); err != nil {
		t.Fatalf("keep white and white-blue: %v", err)
	}
	if err := slotPick(t, g, opp.ID, r1); err != nil {
		t.Fatalf("their choice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{w, wu, land} {
		if !me.Hand.Contains(id) {
			t.Error("a kept card or the land left my hand")
		}
	}
	for _, id := range []uuid.UUID{w2, art} {
		if me.Hand.Contains(id) || !me.Graveyard.Contains(id) {
			t.Error("an unchosen nonland card was not discarded")
		}
	}
	if !opp.Hand.Contains(r1) || opp.Hand.Contains(r2) {
		t.Error("the opponent kept the wrong red card")
	}
}

// --- Raiding Party -------------------------------------------------------------

func TestSeamRaidingPartyDestroysThePlainsNobodyChose(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	party := effectstest.GaPut(g, me.ID, "Raiding Party", "Enchantment", seamRaiding)
	orc := effectstest.GaPut(g, me.ID, "Orc", "Creature — Orc", "")
	myPlains := effectstest.GaPut(g, me.ID, "Plains", "Basic Land — Plains", "")
	knight := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "White Knight", TypeLine: "Creature — Knight", Colors: []string{"W"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	p1 := effectstest.GaPut(g, opp.ID, "Plains", "Basic Land — Plains", "")
	p2 := effectstest.GaPut(g, opp.ID, "Plains", "Basic Land — Plains", "")
	p3 := effectstest.GaPut(g, opp.ID, "Plains", "Basic Land — Plains", "")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, party, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{orc}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := slotPick(t, g, opp.ID, knight); err != nil {
		t.Fatalf("tap the white knight: %v", err)
	}
	if c := effectstest.GaLayered(t, g, knight); !c.Tapped {
		t.Fatal("the chosen white creature is untapped")
	}
	c := slotOpenFor(g, opp.ID)
	if c == nil || c.ChooseMax != 2 {
		t.Fatalf("Plains prompt %+v, want up to two", c)
	}
	if err := slotPick(t, g, opp.ID, p1, p2, p3); err == nil {
		t.Fatal("three Plains were chosen for one tapped creature")
	}
	if err := slotPick(t, g, opp.ID, p1, p2); err != nil {
		t.Fatalf("choose two Plains: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(p1) || !g.Battlefield.Contains(p2) {
		t.Error("a chosen Plains was destroyed")
	}
	if g.Battlefield.Contains(p3) || g.Battlefield.Contains(myPlains) {
		t.Error("an unchosen Plains survived")
	}
}
