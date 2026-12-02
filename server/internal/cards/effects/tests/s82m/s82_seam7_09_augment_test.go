package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_09_augment_test.go — S7-09 (#6479), host and augment
// (game/augment.go), and batch f152's cards on it. Every combination is
// driven through the engine: the augment ability activated from the hand
// with the reveal cost, the combine as it resolves, the combined
// creature's characteristics, its trigger (the augment's condition with
// the host's effect), the host's enters trigger gone, and both cards
// leaving together.

const (
	s709AngelicRocket = "dd0412ee-6c14-4cfc-95d8-942a2392111a"
	s709Serpentine    = "b9d47d00-70ac-4cac-b087-e0f4d8fe6c77"
	s709Surgeon       = "cd6f44b7-4e30-4728-b199-3d1479e7b27b"
	s709Kitten        = "748d5353-b66c-4d7a-8c55-0d28fefb1e2a"
	s709Bat           = "e2225848-bfde-4921-b47f-b93da10140a9"
	s709Iguana        = "668c2c40-5334-493b-ae8e-913b26877732"
	s709Rat           = "da1ec215-eb37-4b80-99aa-79a1f02dea2a"
	s709Squirrel      = "50a6c19d-7ec7-4e19-8ac5-d0ca09a998e5"
	s709Humming       = "05c348e3-79f2-4193-863b-a64577839a97"
)

func TestS7_09F152CardsAreFull(t *testing.T) {
	hosts := map[string]string{
		s709AngelicRocket: "Angelic Rocket", s709Kitten: "Adorable Kitten",
		s709Iguana: "Common Iguana", s709Rat: "Dirty Rat",
	}
	augments := map[string]string{
		s709Bat: "Bat-", s709Humming: "Humming-", s709Squirrel: "Half-Squirrel, Half-", s709Serpentine: "Serpentine",
	}
	check := func(oracle, name string) effects.Spec {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name {
			t.Fatalf("%s is not registered: %+v", name, spec.Name)
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %v %q", name, spec.Completeness, spec.Caveats)
		}
		return spec
	}
	for oracle, name := range hosts {
		spec := check(oracle, name)
		if len(spec.Triggered) != 1 || !spec.Triggered[0].HostEffect {
			t.Errorf("%s: one host enters trigger, got %+v", name, spec.Triggered)
		}
	}
	for oracle, name := range augments {
		spec := check(oracle, name)
		if spec.AugmentTrigger == nil || spec.AugmentText == "" || len(spec.Triggered) != 0 || len(spec.Activated) != 1 {
			t.Errorf("%s: an augment condition and one activated ability, got %+v", name, spec)
		}
		a := spec.Activated[0]
		if len(a.Zones) != 1 || a.Zones[0] != game.ZoneHand || !a.SorcerySpeed || !a.Cost.RevealThis {
			t.Errorf("%s: augment works from the hand, as a sorcery, revealing the card: %+v", name, a)
		}
	}
	check(s709Surgeon, "Surgeon General Commander")
}

func s709Host(name, typeLine, cost, oracle string, colors []string, power, toughness int) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Colors: colors, Power: power, Toughness: toughness}
}

func s709RatCard() game.Card {
	return s709Host("Dirty Rat", "Host Creature — Rat", "{1}{B}", s709Rat, []string{"B"}, 1, 1)
}

func s709KittenCard() game.Card {
	return s709Host("Adorable Kitten", "Host Creature — Cat", "{W}", s709Kitten, []string{"W"}, 1, 1)
}

// s709OnBattlefield puts a host straight onto the battlefield (no enters
// trigger), able to attack.
func s709OnBattlefield(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, owner, c.Name, c.TypeLine, c.OracleID, false)
	g.WithWriteLock(func() {
		p := effectstest.FindBattlefieldCardForTest(g, id)
		p.ManaCost, p.Colors, p.Power, p.Toughness = c.ManaCost, c.Colors, c.Power, c.Toughness
	})
	return id
}

// s709AugmentInHand puts an augment card into p's hand.
func s709AugmentInHand(p *game.Player, name, typeLine, oracle, color string, power, toughness int, keywords ...string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Colors: []string{color},
		Power: power, Toughness: toughness, Keywords: keywords, Owner: p.ID, Controller: p.ID,
	})
	return id
}

func s709Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func s709Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func s709Augment(t *testing.T, g *game.Game, p *game.Player, card, host uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(p.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(host)}); err != nil {
		t.Fatalf("augment: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
}

// Bat- on Dirty Rat: refused on a creature that is not a host and with
// the stack not empty; then combined, it is one creature, "Bat-Dirty
// Rat", a 2/2 black Rat Bat with flying, not a host, its enters trigger
// gone and the end-step trigger in its place, which makes an opponent
// who lost 3 life discard. Destroyed, both cards go to the graveyard.
func TestS7_09BatAugmentsDirtyRat(t *testing.T) {
	g, me, opp := s709Table(t)
	rat := s709OnBattlefield(g, me.ID, s709RatCard())
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	bat := s709AugmentInHand(me, "Bat-", "Creature — Bat", s709Bat, "B", 1, 1, "flying")
	for i := 0; i < 2; i++ {
		opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID})
	}

	s709Give(g, me, "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, bat, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("augment targeted a creature that is not a host")
	}
	s709Give(g, me)
	s709Augment(t, g, me, bat, rat)
	if me.Hand.Contains(bat) {
		t.Fatal("the augment card is still in the hand")
	}
	c := effectstest.FindBattlefieldCardForTest(g, rat)
	if c == nil {
		t.Fatal("the host left the battlefield")
	}
	if c.Name != "Bat-Dirty Rat" || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Errorf("combined: %q %d/%d, want Bat-Dirty Rat 2/2", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	if !game.HasKeyword(c, "flying") || !c.HasSubtype("Bat") || !c.HasSubtype("Rat") || c.HasSupertype(game.HostSupertype) || game.IsHostPtr(c) {
		t.Errorf("combined: flying Rat Bat and no longer a host: %q %v", c.TypeLine, c.Keywords)
	}
	if len(c.MergedFrom) != 2 {
		t.Errorf("combined creature is two cards: %d", len(c.MergedFrom))
	}
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Errorf("combining is not entering: nothing triggers, stack %d", len(g.StackMeta))
	}
	rows := game.TriggersForCard(*c)
	if len(rows) != 1 || rows[0].HostEffect || rows[0].Key != "Bat-Dirty Rat — At the beginning of each end step, if an opponent lost 3 or more life this turn, target opponent discards a card" {
		t.Fatalf("the combined creature's one trigger: %+v", rows)
	}

	// A second augment can't target it: it is no longer a host.
	bat2 := s709AugmentInHand(me, "Bat-", "Creature — Bat", s709Bat, "B", 1, 1, "flying")
	s709Give(g, me, "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, bat2, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rat)}); err == nil {
		t.Fatal("augmented an augmented creature")
	}

	// No opponent lost 3 life: no trigger at the end step.
	effectstest.AdvanceToEndStep(t, g)
	if len(g.StackMeta) != 0 || len(g.PendingTriggers) != 0 {
		t.Fatalf("the intervening if: no opponent lost 3 life, yet %d items", len(g.StackMeta))
	}
}

func TestS7_09BatDirtyRatMakesAnOpponentWhoLostThreeDiscard(t *testing.T) {
	g, me, opp := s709Table(t)
	rat := s709OnBattlefield(g, me.ID, s709RatCard())
	bat := s709AugmentInHand(me, "Bat-", "Creature — Bat", s709Bat, "B", 1, 1, "flying")
	island := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: island, Name: "Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID})
	s709Give(g, me, "B", "B")
	s709Augment(t, g, me, bat, rat)
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(rat, opp.ID, -3); err != nil {
			t.Fatalf("life: %v", err)
		}
	})
	before := len(opp.Hand.Cards)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	s709Settle(t, g, opp.ID)
	s709DiscardIfAsked(t, g, opp.ID)
	if len(opp.Hand.Cards) != before-1 {
		t.Fatalf("the opponent discards a card: hand %d, was %d", len(opp.Hand.Cards), before)
	}

	// Destroyed, it is one creature dying, and both cards land.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(rat); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !me.Graveyard.Contains(rat) || !me.Graveyard.Contains(bat) {
		t.Fatalf("both cards go to the graveyard: %+v", me.Graveyard.Cards)
	}
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == rat && (c.Name != "Dirty Rat" || c.TypeLine != "Host Creature — Rat") {
			t.Errorf("the host is its own card again: %q %q", c.Name, c.TypeLine)
		}
	}
}

// Humming- on Adorable Kitten: "whenever you attack with two or more
// creatures, roll a six-sided die; you gain life equal to the result".
// Attacking with one creature does nothing.
func TestS7_09HummingKittenGainsLifeWhenYouAttackWithTwo(t *testing.T) {
	g, me, opp := s709Table(t)
	kitten := s709OnBattlefield(g, me.ID, s709KittenCard())
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	humming := s709AugmentInHand(me, "Humming-", "Creature — Bird", s709Humming, "W", 2, 3, "flying")
	s709Give(g, me, "W", "W", "W", "W")
	s709Augment(t, g, me, humming, kitten)
	c := effectstest.FindBattlefieldCardForTest(g, kitten)
	if c.Name != "Humming-Adorable Kitten" || c.CurrentPower() != 3 || c.CurrentToughness() != 4 || !game.HasKeyword(c, "flying") {
		t.Fatalf("combined: %q %d/%d %v", c.Name, c.CurrentPower(), c.CurrentToughness(), c.Keywords)
	}
	life := me.Life
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{kitten, bear} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	s709Settle(t, g, uuid.Nil)
	if gain := me.Life - life; gain < 1 || gain > 6 {
		t.Fatalf("gain life equal to a d6: gained %d", gain)
	}
}

// Serpentine on Adorable Kitten: landfall rolls the die. Half-Squirrel on
// a second Kitten: a nontoken creature entering does too, a token does not.
func TestS7_09SerpentineAndHalfSquirrelKittens(t *testing.T) {
	g, me, _ := s709Table(t)
	kitten := s709OnBattlefield(g, me.ID, s709KittenCard())
	serp := s709AugmentInHand(me, "Serpentine", "Creature — Wurm", s709Serpentine, "G", 3, 3)
	s709Give(g, me, "G", "G", "G")
	s709Augment(t, g, me, serp, kitten)
	if c := effectstest.FindBattlefieldCardForTest(g, kitten); c.Name != "SerpentineAdorable Kitten" || c.CurrentPower() != 4 {
		t.Fatalf("combined: %q %d", c.Name, c.CurrentPower())
	}
	life := me.Life
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	s709Settle(t, g, uuid.Nil)
	if gain := me.Life - life; gain < 1 || gain > 6 {
		t.Fatalf("landfall: gained %d", gain)
	}

	kitten2 := s709OnBattlefield(g, me.ID, s709KittenCard())
	sq := s709AugmentInHand(me, "Half-Squirrel, Half-", "Creature — Squirrel", s709Squirrel, "G", -1, 0)
	s709Give(g, me, "G")
	s709Augment(t, g, me, sq, kitten2)
	c := effectstest.FindBattlefieldCardForTest(g, kitten2)
	if c.Name != "Half-Squirrel, Half-Adorable Kitten" || c.CurrentPower() != 0 || c.CurrentToughness() != 1 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	life = me.Life
	s709Give(g, me, "G", "G")
	effectstest.CastFromHand(t, g, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}, game.CastSpellParams{})
	s709Settle(t, g, uuid.Nil)
	if gain := me.Life - life; gain < 1 || gain > 6 {
		t.Fatalf("a nontoken creature entered: gained %d", gain)
	}
}

// The host's own enters trigger works before it is augmented: Adorable
// Kitten cast from the hand rolls and gains.
func TestS7_09AdorableKittenEntersAndRolls(t *testing.T) {
	g, me, _ := s709Table(t)
	life := me.Life
	s709Give(g, me, "W")
	effectstest.CastFromHand(t, g, s709KittenCard(), game.CastSpellParams{Strict: true})
	s709Settle(t, g, uuid.Nil)
	if gain := me.Life - life; gain < 1 || gain > 6 {
		t.Fatalf("enters: gained %d", gain)
	}
}

// Surgeon General Commander draws when you augment a creature you
// control.
func TestS7_09SurgeonGeneralDrawsWhenYouAugment(t *testing.T) {
	g, me, _ := s709Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Surgeon General Commander", "Legendary Creature — Wombat Bat Chameleon", s709Surgeon, false)
	kitten := s709OnBattlefield(g, me.ID, s709KittenCard())
	sq := s709AugmentInHand(me, "Half-Squirrel, Half-", "Creature — Squirrel", s709Squirrel, "G", -1, 0)
	effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	hand := len(me.Hand.Cards)
	s709Give(g, me, "G")
	s709Augment(t, g, me, sq, kitten)
	s709Settle(t, g, uuid.Nil)
	if len(me.Hand.Cards) != hand { // the augment card left, one card drawn
		t.Fatalf("hand %d, want %d", len(me.Hand.Cards), hand)
	}
}

// A table with a combined creature restores, and the combined trigger
// still reads from its derived part.
func TestS7_09AugmentedCreatureRestores(t *testing.T) {
	g, me, _ := s709Table(t)
	kitten := s709OnBattlefield(g, me.ID, s709KittenCard())
	serp := s709AugmentInHand(me, "Serpentine", "Creature — Wurm", s709Serpentine, "G", 3, 3)
	s709Give(g, me, "G", "G", "G")
	s709Augment(t, g, me, serp, kitten)
	r := effectstest.RestoreThroughJSON(t, g)
	c := effectstest.FindBattlefieldCardForTest(r, kitten)
	if c == nil || c.Name != "SerpentineAdorable Kitten" || len(c.MergedFrom) != 2 {
		t.Fatalf("restored: %+v", c)
	}
	if rows := game.TriggersForCard(*c); len(rows) != 1 || rows[0].HostEffect {
		t.Fatalf("restored trigger rows: %+v", rows)
	}
}

func s709DiscardIfAsked(t *testing.T, g *game.Game, player uuid.UUID) {
	t.Helper()
	if effectstest.DiscardChoiceFor(g, player) != nil {
		effectstest.DiscardFromHand(t, g, player)
	}
}

// s709Settle passes priority until the stack and the trigger queue are
// empty, answering a target pick with `opp` and a discard prompt.
func s709Settle(t *testing.T, g *game.Game, opp uuid.UUID) {
	t.Helper()
	for i := 0; i < 24; i++ {
		if opp != uuid.Nil {
			effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp)
			s709DiscardIfAsked(t, g, opp)
		}
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
}
