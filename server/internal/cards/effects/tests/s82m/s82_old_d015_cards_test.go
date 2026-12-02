package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 older sets, gap batch d015 (Odyssey, #5613).

const (
	oldD015HowlingGale   = "06118cec-ae63-4720-988d-df9cc15ccfab"
	oldD015Ink           = "154e865f-1aab-4d72-9e84-44e5316bbf3c"
	oldD015Vermin        = "448396b8-b691-457a-8569-1282c3fca65a"
	oldD015JunkGolem     = "044be66d-9334-4d4b-b420-b97a18698e95"
	oldD015KamahlsDesire = "6cbe54e0-5d62-4aad-ad9c-98b70defbf96"
	oldD015KirtarsDesire = "4f21a664-96e3-49be-ba9f-4af4b6bd7475"
	oldD015Archer        = "be886ff5-e004-420f-b7d5-01f1ab5021cb"
	oldD015Avenger       = "8991b367-6fc1-4de7-a1ee-4edb57c44fc2"
	oldD015Creativity    = "d4a73cee-659b-4e1a-8821-a8d0a31c749f"
	oldD015LavaBlister   = "3260bede-d78d-41a6-8fe1-95ce14a2ba8c"
)

func TestOldD015CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD015HowlingGale: "Howling Gale", oldD015Ink: "Immobilizing Ink", oldD015Vermin: "Infected Vermin",
		oldD015JunkGolem: "Junk Golem", oldD015KamahlsDesire: "Kamahl's Desire", oldD015KirtarsDesire: "Kirtar's Desire",
		oldD015Archer: "Krosan Archer", oldD015Avenger: "Krosan Avenger", oldD015Creativity: "Laquatus's Creativity",
		oldD015LavaBlister: "Lava Blister",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func oldD015Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	return g, me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// oldD015Mill puts n cards into the player's graveyard through real moves, so the layers are told.
func oldD015Mill(t *testing.T, g *game.Game, p *game.Player, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		id := effectstest.PushLibraryCardForTest(p, game.Card{Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: p.ID}, id); err != nil {
			t.Fatalf("MoveCardByID: %v", err)
		}
	}
}

func oldD015Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func oldD015SetPT(g *game.Game, id uuid.UUID, power, toughness int) {
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		c.Power, c.Toughness = power, toughness
	})
}

// oldD015Attach seats an Aura on the host without casting it.
func oldD015Attach(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	aura := effectstest.PushCatalogPermanent(g, owner, name, "Enchantment — Aura", oracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	return aura
}

// --- Howling Gale -----------------------------------------------------------

func TestOldD015HowlingGaleHitsFliersAndPlayersThenFlashesBack(t *testing.T) {
	g, me, opp := oldD015Table(t)
	flier := effectstest.B12Creature(g, opp.ID, "Flier", "Creature — Bird", 1, 3)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, flier).Keywords = []string{"flying"} })
	walker := effectstest.B12Creature(g, opp.ID, "Walker", "Creature — Bear", 2, 3)
	spell := effectstest.HandCardOf(g, me, "Howling Gale", "Instant", "{1}{G}", oldD015HowlingGale)
	effectstest.B06AddMana(me, "G", "G")
	life, oppLife := me.Life, opp.Life
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 || opp.Life != oppLife-1 {
		t.Errorf("life %d / %d, want %d / %d", me.Life, opp.Life, life-1, oppLife-1)
	}
	if got := effectstest.E2Card(t, g, flier).DamageMarked; got != 1 {
		t.Errorf("the flier has %d damage, want 1", got)
	}
	if got := effectstest.E2Card(t, g, walker).DamageMarked; got != 0 {
		t.Errorf("the walker has %d damage, want 0", got)
	}
	if got := effectstest.ZoneOfCard(g, spell); got != game.ZoneGraveyard {
		t.Fatalf("Howling Gale is in %q, want the graveyard", got)
	}
	effectstest.B06AddMana(me, "G", "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Strict: true}); err != nil {
		t.Fatalf("flashback: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, spell); got != game.ZoneExile {
		t.Errorf("after flashback Howling Gale is in %q, want exile", got)
	}
}

// --- Immobilizing Ink -------------------------------------------------------

func TestOldD015InkKeepsTheCreatureTappedUntilItDiscardsToUntap(t *testing.T) {
	g, me, _ := oldD015Table(t)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 3, 3)
	oldD015Attach(g, me.ID, "Immobilizing Ink", oldD015Ink, host)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, host).Tapped = true })
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, host) {
		t.Fatal("the enchanted creature untapped in its controller's untap step")
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, host)
	if idx < 0 {
		t.Fatal("the enchanted creature has no granted ability")
	}
	oldD015Give(g, me, "U")
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	effectstest.B16Activate(t, g, me.ID, host, idx, game.ActivateAbilityParams{Ref: ref, DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, host) {
		t.Error("the granted ability did not untap the creature")
	}
}

// --- Infected Vermin --------------------------------------------------------

func TestOldD015VerminDealsOneOrAtThresholdThreeToEverythingIncludingItself(t *testing.T) {
	g, me, opp := oldD015Table(t)
	vermin := effectstest.PushCatalogPermanent(g, me.ID, "Infected Vermin", "Creature — Rat", oldD015Vermin, false)
	oldD015SetPT(g, vermin, 1, 9)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 9)
	oldD015Give(g, me, "B", "B", "B", "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, vermin, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the threshold ability activated below seven cards")
	}
	life, oppLife := me.Life, opp.Life
	if err := g.ActivateCatalogAbility(me.ID, vermin, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 || opp.Life != oppLife-1 || effectstest.E2Card(t, g, bear).DamageMarked != 1 || effectstest.E2Card(t, g, vermin).DamageMarked != 1 {
		t.Errorf("1 damage everywhere: life %d/%d, bear %d, vermin %d", me.Life, opp.Life, effectstest.E2Card(t, g, bear).DamageMarked, effectstest.E2Card(t, g, vermin).DamageMarked)
	}
	oldD015Mill(t, g, me, 7)
	if err := g.ActivateCatalogAbility(me.ID, vermin, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("threshold activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-4 || opp.Life != oppLife-4 || effectstest.E2Card(t, g, bear).DamageMarked != 4 {
		t.Errorf("3 more damage: life %d/%d, bear %d", me.Life, opp.Life, effectstest.E2Card(t, g, bear).DamageMarked)
	}
}

// --- Junk Golem -------------------------------------------------------------

func TestOldD015JunkGolemEntersWithThreeCountersSpendsThemAndGrowsForDiscards(t *testing.T) {
	g, me, _ := oldD015Table(t)
	golem := effectstest.CastCatalogSpell(t, g, "Junk Golem", "Artifact Creature — Golem", oldD015JunkGolem, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, golem, game.CounterPlusOne); got != 3 {
		t.Fatalf("counters on entering: %d, want 3", got)
	}
	oldD015Give(g, me, "C")
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	if err := g.ActivateCatalogAbility(me.ID, golem, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, golem, game.CounterPlusOne); got != 4 {
		t.Fatalf("counters after the discard ability: %d, want 4", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, golem, game.CounterPlusOne); got != 3 {
		t.Fatalf("counters after paying at upkeep: %d, want 3", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, golem); got != game.ZoneGraveyard {
		t.Errorf("the Golem is in %q after declining, want the graveyard", got)
	}
}

// --- Kamahl's Desire and Kirtar's Desire ------------------------------------

func TestOldD015KamahlsDesireGivesFirstStrikeAndThresholdPower(t *testing.T) {
	g, me, _ := oldD015Table(t)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Ogre", 2, 2)
	effectstest.AuraCast(t, g, "Kamahl's Desire", oldD015KamahlsDesire, host)
	if !effectstest.HasEffectiveKeyword(t, g, host, "first strike") {
		t.Error("the host lacks first strike")
	}
	if p, tough := effectstest.PtOf(t, g, host); p != 2 || tough != 2 {
		t.Errorf("below threshold the host is %d/%d, want 2/2", p, tough)
	}
	oldD015Mill(t, g, me, 7)
	if p, tough := effectstest.PtOf(t, g, host); p != 5 || tough != 2 {
		t.Errorf("at threshold the host is %d/%d, want 5/2", p, tough)
	}
}

func TestOldD015KirtarsDesireStopsAttackingAndAtThresholdBlocking(t *testing.T) {
	g, me, opp := oldD015Table(t)
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Ogre", 2, 2)
	effectstest.AuraCast(t, g, "Kirtar's Desire", oldD015KirtarsDesire, host)
	if r := effectstest.AuraRestrictions(t, g, host); r&game.CantAttack == 0 || r&game.CantBlock != 0 {
		t.Errorf("below threshold the restrictions are %v, want can't attack only", r)
	}
	oldD015Mill(t, g, me, 7)
	if r := effectstest.AuraRestrictions(t, g, host); r&game.CantAttack == 0 || r&game.CantBlock == 0 {
		t.Errorf("at threshold the restrictions are %v, want can't attack and can't block", r)
	}
}

// --- Krosan Archer and Krosan Avenger ---------------------------------------

func TestOldD015ArcherDiscardsForTwoToughness(t *testing.T) {
	g, me, _ := oldD015Table(t)
	archer := effectstest.PushCatalogPermanent(g, me.ID, "Krosan Archer", "Creature — Centaur Archer", oldD015Archer, false)
	oldD015SetPT(g, archer, 2, 3)
	oldD015Give(g, me, "G")
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	if err := g.ActivateCatalogAbility(me.ID, archer, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, archer); p != 2 || tough != 5 {
		t.Errorf("the Archer is %d/%d, want 2/5", p, tough)
	}
}

func TestOldD015AvengerRegeneratesOnlyAtThreshold(t *testing.T) {
	g, me, _ := oldD015Table(t)
	avenger := effectstest.PushCatalogPermanent(g, me.ID, "Krosan Avenger", "Creature — Human Druid", oldD015Avenger, false)
	oldD015SetPT(g, avenger, 3, 1)
	oldD015Give(g, me, "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, avenger, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the threshold ability activated below seven cards")
	}
	oldD015Mill(t, g, me, 7)
	if err := g.ActivateCatalogAbility(me.ID, avenger, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P1Destroy(t, g, avenger)
	effectstest.P1WantZone(t, g, avenger, game.ZoneBattlefield, "the regenerated Avenger")
}

// --- Laquatus's Creativity --------------------------------------------------

func TestOldD015CreativityDrawsAndDiscardsAsManyAsTheHand(t *testing.T) {
	g, me, _ := oldD015Table(t)
	effectstest.AuraSeedLibrary(me, 10)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	var hand []uuid.UUID
	for i := 0; i < 3; i++ {
		hand = append(hand, effectstest.HandSpell(me, "Card", "Sorcery", ""))
	}
	effectstest.CastCatalogSpell(t, g, "Laquatus's Creativity", "Sorcery", oldD015Creativity, effectstest.PlayerRefs(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 3+3 {
		t.Fatalf("hand %d after drawing, want 6", got)
	}
	effectstest.AnswerDiscard(t, g, me.ID, hand...)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 3 {
		t.Errorf("hand %d after discarding, want 3", got)
	}
	for _, id := range hand {
		if got := effectstest.ZoneOfCard(g, id); got != game.ZoneGraveyard {
			t.Errorf("a chosen card is in %q, want the graveyard", got)
		}
	}
}

// --- Lava Blister -----------------------------------------------------------

func TestOldD015LavaBlisterDestroysTheLandUnlessItsControllerTakesSix(t *testing.T) {
	for _, take := range []bool{false, true} {
		g, _, opp := oldD015Table(t)
		land := effectstest.PushCatalogPermanent(g, opp.ID, "Strange Land", "Land", "", false)
		basic := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
		if err := effectstest.CastCatalogSpellErr(t, g, "Lava Blister", "Sorcery", oldD015LavaBlister, effectstest.CardRefs(basic)); err == nil {
			t.Fatal("Lava Blister targeted a basic land")
		}
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Lava Blister", "Sorcery", oldD015LavaBlister, effectstest.CardRefs(land))
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerConfirmFor(t, g, opp, take)
		effectstest.PassPriorityAroundTable(t, g)
		if take {
			if opp.Life != life-6 || !g.Battlefield.Contains(land) {
				t.Errorf("took the damage: life %d (want %d), land on the battlefield %v", opp.Life, life-6, g.Battlefield.Contains(land))
			}
		} else if opp.Life != life || g.Battlefield.Contains(land) {
			t.Errorf("declined: life %d (want %d), land on the battlefield %v", opp.Life, life, g.Battlefield.Contains(land))
		}
	}
}
