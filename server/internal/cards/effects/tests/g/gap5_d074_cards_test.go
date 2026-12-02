package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap5_d074_cards_test.go — Dissension, S82 gap batch d074 (#5598). Every
// test plays the real catalog entry through the engine.

const (
	d074SoothingBalm = "1f493e26-a556-4ca0-bb44-5408800ccf82"
	d074Proclamation = "e1e5592c-3605-4069-89d0-b462dec83516"
	d074Possession   = "d2458d63-c627-4e75-8bda-23bca38cae93"
	d074Pure         = "e119ba58-85e4-49ec-a2f8-3d094187c99d"
	d074Ragamuffyn   = "20d09deb-6b78-4aa9-93c2-81385e0091a9"
	d074RainOfGore   = "d12b4b66-9453-4494-9547-c737f48277ed"
	d074Augermage    = "1e267dbd-b009-4e98-bfef-19f8558cde29"
	d074Riteknife    = "43a2bd01-3fce-4191-a08a-1e379c7770b0"
	d074Defiler      = "789bf406-38f0-4888-b2ff-c4a95ac79283"
	d074Ratcatcher   = "acba24c1-168c-473b-96bb-1ba836c69f22"
	d074Rise         = "814f06aa-b48e-4c7f-b4cd-595d89176d0e"
)

func d074Split(me *game.Player, oracle, left, right, leftType, rightType string) game.Card {
	card := game.Card{
		InstanceID: uuid.New(), OracleID: oracle, Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID,
		Faces: []game.Face{{Name: left, TypeLine: leftType, ManaCost: "{0}"}, {Name: right, TypeLine: rightType, ManaCost: "{0}"}},
	}
	card.SetFace(0)
	me.Hand.PushTop(card)
	return card
}

// d074SacrificeAll answers every sacrifice prompt a player is owed, whether the
// engine asks for the cards one at a time or all together, from `pool`.
func d074SacrificeAll(t *testing.T, g *game.Game, player uuid.UUID, pool []uuid.UUID) {
	t.Helper()
	for i := 0; i < len(pool); i++ {
		c := effectstest.SacrificeChoiceFor(g, player)
		if c == nil {
			return
		}
		n := c.ChooseMax
		if c.Kind != game.PendingChoiceChooseCards || n < 1 {
			n = 1
		}
		var alive []uuid.UUID
		for _, id := range pool {
			if g.Battlefield.Contains(id) {
				alive = append(alive, id)
			}
		}
		if len(alive) < n {
			n = len(alive)
		}
		effectstest.AnswerSacrifice(t, g, player, alive[:n]...)
		effectstest.PassPriorityAroundTable(t, g)
	}
}

func TestGap5D074EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		d074Proclamation, d074Possession, d074Pure, d074Pure + "#1", d074Ragamuffyn, d074RainOfGore,
		d074Augermage, d074Riteknife, d074Defiler, d074Ratcatcher, d074Rise, d074Rise + "#1",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestGap5D074ProclamationReturnsUpToThreeSmallCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.B17GraveyardCard(me, "One A", "Creature — Bear", "{1}")
	b := effectstest.B17GraveyardCard(me, "One B", "Creature — Bear", "{G}")
	c := effectstest.B17GraveyardCard(me, "Zero", "Creature — Bear", "")
	big := effectstest.B17GraveyardCard(me, "Two", "Creature — Bear", "{1}{1}")
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CastCatalogSpellErr(t, g, "Proclamation of Rebirth", "Sorcery", d074Proclamation, effectstest.CardTargets(big)); err == nil {
		t.Error("a creature card with mana value 2 was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Proclamation of Rebirth", "Sorcery", d074Proclamation, effectstest.CardTargets(a, b, c))
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"One A": a, "One B": b, "Zero": c} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s did not return to the battlefield", name)
		}
	}
	if g.Battlefield.Contains(big) {
		t.Error("the mana value 2 creature returned")
	}
}

func TestGap5D074ProclamationForecastReturnsOneInTheUpkeepOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	card := effectstest.HandCardFull(me, "Proclamation of Rebirth", "Sorcery", "{2}{W}", d074Proclamation, []string{"W"})
	a := effectstest.B17GraveyardCard(me, "One A", "Creature — Bear", "{1}")
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 5)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(a)}); err == nil {
		t.Error("forecast was activated outside the upkeep")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 5)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(a)}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(a) {
		t.Error("the forecast did not return the creature")
	}
	if !effectstest.HandHasID(me, card) {
		t.Error("the forecast card left the hand")
	}
}

func TestGap5D074PsychicPossessionSkipsYourDrawAndMirrorsTheirs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	aura := effectstest.CastCatalogSpell(t, g, "Psychic Possession", "Enchantment — Aura", d074Possession, effectstest.B16TargetPlayer(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter")
	}
	if err := effectstest.CastCatalogSpellErr(t, g, "Psychic Possession", "Enchantment — Aura", d074Possession, effectstest.B16TargetPlayer(me.ID)); err == nil {
		t.Error("the Aura enchanted its own controller")
	}
	hand := len(me.Hand.Cards)
	effectstest.B25Draw(g, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d → %d after the enchanted opponent drew, want +1", hand, len(me.Hand.Cards))
	}
	hand = len(me.Hand.Cards)
	effectstest.B25Draw(g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("my own draw triggered the Aura: hand %d → %d", hand, len(me.Hand.Cards))
	}
}

func TestGap5D074PureDestroysOnlyAMulticoloredPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mono := effectstest.B12Creature(g, opp.ID, "Mono", "Creature — Bear", 2, 2)
	multi := effectstest.B12Push(g, opp.ID, "Multi", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, mono).Colors = []string{"G"}
		effectstest.FindBattlefieldCardForTest(g, multi).Colors = []string{"G", "W"}
	})
	effectstest.AdvanceToMain(t, g)
	card := d074Split(me, d074Pure, "Pure", "Simple", "Sorcery", "Sorcery")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 0, Strict: true, Targets: effectstest.CardTarget(mono)}); err == nil {
		t.Fatal("Pure targeted a monocolored permanent")
	}
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 0, Targets: effectstest.CardTarget(multi)}); err != nil {
		t.Fatalf("cast Pure: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(multi) || !g.Battlefield.Contains(mono) {
		t.Errorf("multicolored on battlefield %v, mono %v; want false, true", g.Battlefield.Contains(multi), g.Battlefield.Contains(mono))
	}
}

func TestGap5D074SimpleDestroysEveryAuraAndEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.AuraBear(g, opp.ID)
	aura := effectstest.B15Aura(g, opp.ID, host)
	equip := effectstest.SeedEquipment(g, me.ID, "Sword", "")
	other := effectstest.B12Permanent(g, me.ID, "Plain Rock", "Artifact")
	ench := effectstest.B12Permanent(g, me.ID, "Plain Enchantment", "Enchantment")
	effectstest.AdvanceToMain(t, g)
	card := d074Split(me, d074Pure, "Pure", "Simple", "Sorcery", "Sorcery")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast Simple: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"the Aura": aura, "the Equipment": equip} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s survived", name)
		}
	}
	for name, id := range map[string]uuid.UUID{"the host": host, "the other artifact": other, "the other enchantment": ench} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s was destroyed", name)
		}
	}
}

func TestGap5D074RagamuffynNeedsAnEmptyHandAndSacrificesALandOrCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	rag := effectstest.B12Push(g, me.ID, "Ragamuffyn", "Creature — Zombie Cleric", d074Ragamuffyn, 2, 2)
	land := effectstest.PushLandFor(g, me.ID, "Swamp", "Basic Land — Swamp")
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	effectstest.PushCatalogHandCard(me, "Held", "Instant", "")
	if err := g.ActivateCatalogAbility(me.ID, rag, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("hellbent activated with a card in hand")
	}
	me.Hand.Cards = nil
	hand := len(me.Hand.Cards)
	effectstest.B16Activate(t, g, me.ID, rag, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{land},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d → %d, want +1", hand, len(me.Hand.Cards))
	}
}

func TestGap5D074RainOfGoreTurnsYourOwnLifeGainIntoLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Rain of Gore", "Enchantment", d074RainOfGore, false)
	effectstest.AdvanceToMain(t, g)
	life, theirs := me.Life, opp.Life
	// Lightning Helix at the opponent: 3 damage to them and 3 life to its controller.
	effectstest.B11Helix(t, g, opp.ID)
	if me.Life != life-3 {
		t.Errorf("my life %d → %d, want -3 (the gain became a loss)", life, me.Life)
	}
	if opp.Life != theirs-3 {
		t.Errorf("their life %d → %d, want -3 (the damage)", theirs, opp.Life)
	}
}

func TestGap5D074RainOfGoreLeavesAGainSomeoneElseCausedAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Rain of Gore", "Enchantment", d074RainOfGore, false)
	effectstest.AdvanceToMain(t, g)
	// My Soothing Balm at the opponent: their gain is caused by my spell, not
	// by a spell they control, so it stands.
	theirs := opp.Life
	effectstest.CastCatalogSpell(t, g, "Soothing Balm", "Instant", d074SoothingBalm, effectstest.B16TargetPlayer(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != theirs+5 {
		t.Errorf("the opponent's life %d → %d, want +5", theirs, opp.Life)
	}
	// At myself, the gain is caused by my own spell: it is a loss.
	mine := me.Life
	effectstest.CastCatalogSpell(t, g, "Soothing Balm", "Instant", d074SoothingBalm, effectstest.B16TargetPlayer(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != mine-5 {
		t.Errorf("my life %d → %d, want -5", mine, me.Life)
	}
	// A gain with no source is nobody's spell or ability.
	life := opp.Life
	effectstest.B14Gain(t, g, opp.ID, 4)
	if opp.Life != life+4 {
		t.Errorf("a gain with no source: life %d → %d, want +4", life, opp.Life)
	}
}

func TestGap5D074AugermageHasEachPlayerDiscardAnotherPlayersChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	aug := effectstest.B12Push(g, me.ID, "Rakdos Augermage", "Creature — Human Wizard", d074Augermage, 3, 2)
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.RevealHand(me, effectstest.RhForest(), effectstest.RhBolt())
	theirs := effectstest.RevealHand(opp, effectstest.RhForest(), effectstest.RhBolt())
	effectstest.B16Activate(t, g, me.ID, aug, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.B16TargetPlayer(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	// First the opponent chooses which of MY cards I discard.
	pick := effectstest.OpenVariant(t, g)
	if pick.Chooser != opp.ID || pick.FromPlayer != me.ID {
		t.Fatalf("first pick: chooser %v from %v, want the opponent choosing from me", pick.Chooser, pick.FromPlayer)
	}
	if err := g.ResolvePendingChoice(pick.ID, opp.ID, []uuid.UUID{mine[1]}); err != nil {
		t.Fatalf("the opponent's pick: %v", err)
	}
	g.SettleResolution()
	// Then I choose which of THEIR cards they discard.
	pick = effectstest.OpenPick(t, g)
	if pick.Chooser != me.ID || pick.FromPlayer != opp.ID {
		t.Fatalf("second pick: chooser %v from %v, want me choosing from the opponent", pick.Chooser, pick.FromPlayer)
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{theirs[0]}); err != nil {
		t.Fatalf("my pick: %v", err)
	}
	g.SettleResolution()
	if !me.Graveyard.Contains(mine[1]) || !me.Hand.Contains(mine[0]) {
		t.Error("the card the opponent chose was not the one I discarded")
	}
	if !opp.Graveyard.Contains(theirs[0]) || !opp.Hand.Contains(theirs[1]) {
		t.Error("the card I chose was not the one they discarded")
	}
}

func TestGap5D074RiteknifeCountsBloodAndMakesThemSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	knife := effectstest.SeedEquipment(g, me.ID, "Rakdos Riteknife", d074Riteknife)
	r1 := effectstest.B12Permanent(g, opp.ID, "Rock One", "Artifact")
	r2 := effectstest.B12Permanent(g, opp.ID, "Rock Two", "Artifact")
	effectstest.AdvanceToMain(t, g)
	effectstest.EquipTo(t, g, me.ID, knife, host)
	if p := effectstest.EffectivePower(t, g, host); p != 2 {
		t.Fatalf("with no blood the host has power %d, want 2", p)
	}
	effectstest.B16Activate(t, g, me.ID, host, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, knife, "blood"); got != 1 {
		t.Fatalf("%d blood counters, want 1", got)
	}
	if p := effectstest.EffectivePower(t, g, host); p != 3 {
		t.Errorf("with one blood counter the host has power %d, want 3", p)
	}
	effectstest.ApaMana(me, "B", "R")
	effectstest.ApaActivate(t, g, me, knife, 0, game.ActivateAbilityParams{Targets: effectstest.B16TargetPlayer(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, r1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(knife) {
		t.Error("the Equipment was not sacrificed")
	}
	if g.Battlefield.Contains(r1) || !g.Battlefield.Contains(r2) {
		t.Errorf("their permanents: Rock One %v, Rock Two %v; want one sacrificed", g.Battlefield.Contains(r1), g.Battlefield.Contains(r2))
	}
}

func TestGap5D074RakdosTheDefilerSacrificesHalfTheNonDemons(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rakdos := effectstest.B12Push(g, me.ID, "Rakdos the Defiler", "Legendary Creature — Demon", d074Defiler, 7, 6)
	var mine, theirs []uuid.UUID
	for i := 0; i < 3; i++ {
		mine = append(mine, effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact"))
	}
	for i := 0; i < 5; i++ {
		theirs = append(theirs, effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact"))
	}
	effectstest.DeclareAttack(t, g, opp.ID, rakdos)
	effectstest.PassPriorityAroundTable(t, g)
	// Three non-Demon permanents: half rounded up is two.
	d074SacrificeAll(t, g, me.ID, mine)
	left := 0
	for _, id := range mine {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if left != 1 || !g.Battlefield.Contains(rakdos) {
		t.Fatalf("after attacking: %d of my 3 rocks left and Rakdos on the battlefield %v, want 1 and true", left, g.Battlefield.Contains(rakdos))
	}
	effectstest.DealCombatDamage(g, me.ID, rakdos, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	d074SacrificeAll(t, g, opp.ID, theirs)
	left = 0
	for _, id := range theirs {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if left != 2 {
		t.Errorf("%d of their 5 permanents left, want 2 (half of five, rounded up, sacrificed)", left)
	}
}

func TestGap5D074RatcatcherFetchesARatAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Ratcatcher", "Creature — Ogre Rogue", d074Ratcatcher, 4, 4)
	rat := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Pack Rat", TypeLine: "Creature — Rat", Owner: me.ID, Controller: me.ID})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.TfSettle(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.TfSettle(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, rat)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(rat) {
		t.Error("the Rat card was not put into the hand")
	}
}

func TestGap5D074RiseReturnsACreatureCardAndBouncesACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dead := effectstest.B17GraveyardCard(opp, "Dead Ogre", "Creature — Ogre", "{3}")
	live := effectstest.B12Creature(g, opp.ID, "Live Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	card := d074Split(me, d074Rise, "Rise", "Fall", "Sorcery", "Sorcery")
	targets := []game.TargetRef{{Kind: game.TargetCard, ID: dead, Slot: 0}, {Kind: game.TargetCard, ID: live, Slot: 1}}
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 0, Targets: targets}); err != nil {
		t.Fatalf("cast Rise: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(dead) || !opp.Hand.Contains(live) {
		t.Errorf("their hand holds the dead creature %v and the bounced one %v, want both", opp.Hand.Contains(dead), opp.Hand.Contains(live))
	}
}

func TestGap5D074FallDiscardsOnlyTheNonlandCardsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	// A hand of two lands and nothing else: two are revealed, none discarded.
	lands := effectstest.RevealHand(opp, effectstest.RhForest(), effectstest.RhForest(), effectstest.RhForest())
	effectstest.AdvanceToMain(t, g)
	card := d074Split(me, d074Rise, "Rise", "Fall", "Sorcery", "Sorcery")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 1, Targets: effectstest.B16TargetPlayer(opp.ID)}); err != nil {
		t.Fatalf("cast Fall: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range lands {
		if !opp.Hand.Contains(id) {
			t.Error("a land was discarded")
		}
	}
	// A hand of only nonland cards: exactly two of the three are discarded.
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	spells := effectstest.RevealHand(opp2, effectstest.RhBolt(), effectstest.RhBolt(), effectstest.RhBolt())
	effectstest.AdvanceToMain(t, g2)
	card2 := d074Split(me2, d074Rise, "Rise", "Fall", "Sorcery", "Sorcery")
	if err := g2.CastSpell(me2.ID, card2.InstanceID, game.CastSpellParams{Face: 1, Targets: effectstest.B16TargetPlayer(opp2.ID)}); err != nil {
		t.Fatalf("cast Fall: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	gone := 0
	for _, id := range spells {
		if !opp2.Hand.Contains(id) {
			gone++
		}
	}
	if gone != 2 {
		t.Errorf("%d of the 3 nonland cards were discarded, want exactly 2", gone)
	}
}
