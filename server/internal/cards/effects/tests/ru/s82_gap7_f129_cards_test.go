package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f129_cards_test.go — S82 GAP7 batch f129 (#6479): perpetual
// changes (seam S7-04) of Alchemy: Outlaws of Thunder Junction and Streets of
// New Capenna.

const (
	f129RankleOracle    = "0546d1fb-2427-4b00-9a56-258a979dccd8"
	f129RejectOracle    = "3c1083c2-180a-4e26-96ba-24b3da2770ea"
	f129GrazerOracle    = "c18cbb31-5976-4f9b-818b-deb052593f75"
	f129GalaOracle      = "78d42196-999c-449b-9b9c-b10f03f51273"
	f129SafeguardOracle = "23eea077-90fc-4b91-93d6-736bb5ae8f13"
	f129DevourerOracle  = "2a097ff7-6ae3-4773-8bbc-7c827075d92e"
	f129RegrowthOracle  = "ceb575be-c63c-4e2b-8d00-8a7d7c0014e2"
	f129BouncerOracle   = "652634e0-69d1-4e2f-88c7-d1a3dd2c4a2e"
	f129TorchOracle     = "378fa12a-f3cd-4d28-9c27-8f2bf826a4f1"
	f129BossOracle      = "9001630f-e6ed-4a27-9736-615dd98f849b"
)

func TestF129EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f129RankleOracle: "Rankle, Pitiless Trickster", f129RejectOracle: "Resolute Rejection",
		f129GrazerOracle: "Switchgrass Grazer", f129GalaOracle: "Arming Gala",
		f129SafeguardOracle: "Brokers' Safeguard", f129DevourerOracle: "Effluence Devourer",
		f129RegrowthOracle: "Giant Regrowth", f129BouncerOracle: "Nightclub Bouncer",
		f129TorchOracle: "Pass the Torch", f129BossOracle: "Racketeer Boss",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f129Card(me *game.Player, name, typeLine, cost string, p, tough int) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(c)
	return c.InstanceID
}

func f129Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// --- Rankle, Pitiless Trickster ------------------------------------------------

func TestF129RankleHasLifelinkAndHasteOnlyWhileNoOpponentControlsACreature(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	rankle := effectstest.PushCatalogPermanent(g, me.ID, "Rankle, Pitiless Trickster", "Legendary Creature — Faerie Rogue", f129RankleOracle, false)
	has := func(kw string) bool { return effectstest.EffectiveAbilitiesContain(t, g, rankle, kw) }
	if !has("lifelink") || !has("haste") {
		t.Fatalf("with no opposing creature Rankle has %v, want lifelink and haste", effectstest.EffectiveAbilities(t, g, rankle))
	}
	effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	g.BumpLayerVersionForTest()
	if has("lifelink") || has("haste") {
		t.Errorf("with an opposing creature Rankle has %v", effectstest.EffectiveAbilities(t, g, rankle))
	}
	if !has("flying") {
		t.Error("Rankle lost flying")
	}
}

func TestF129RankleGrowsWheneverAPlayerDiscards(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	rankle := effectstest.PushCatalogPermanent(g, me.ID, "Rankle, Pitiless Trickster", "Legendary Creature — Faerie Rogue", f129RankleOracle, false)
	card := f129Card(opp, "Spare", "Sorcery", "{1}", 0, 0)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDiscardCard, Actor: opp.ID, CardID: card})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f129Find(g, rankle).Perpetual); n != 1 {
		t.Errorf("Rankle has %d perpetual changes after an opponent's discard, want 1", n)
	}
}

func TestF129RankleEntersAndPaysLifeToMakeEveryoneDiscardAndSacrifice(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	mine := f129Card(me, "Mine", "Sorcery", "{1}", 0, 0)
	theirs := f129Card(opp, "Theirs", "Sorcery", "{1}", 0, 0)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 2)
	life := me.Life
	effectstest.CastAndResolveCreature(t, g, "Rankle, Pitiless Trickster", "Legendary Creature — Faerie Rogue", f129RankleOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d, want %d (paid 1)", me.Life, life-1)
	}
	// Every seat is asked to discard, then to sacrifice: answer each prompt
	// with its first candidate, preferring the cards this test made.
	for i := 0; i < 40; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceChooseCards {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		pick := open.ChooseCards
		if len(pick) > open.ChooseMax && open.ChooseMax > 0 {
			pick = pick[:open.ChooseMax]
		}
		for _, want := range []uuid.UUID{mine, theirs, bear, foe} {
			for _, id := range open.ChooseCards {
				if id == want {
					pick = []uuid.UUID{want}
				}
			}
		}
		if err := g.ResolveChooseCards(open.ID, open.Chooser, pick); err != nil {
			t.Fatalf("ResolveChooseCards: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if me.Hand.Contains(mine) || opp.Hand.Contains(theirs) {
		t.Error("a player kept the card they were to discard")
	}
	if g.Battlefield.Contains(foe) {
		t.Error("the opponent kept their creature")
	}
}

func TestF129RankleDecliningThePaymentDoesNothing(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	theirs := f129Card(opp, "Theirs", "Sorcery", "{1}", 0, 0)
	life := me.Life
	effectstest.CastAndResolveCreature(t, g, "Rankle, Pitiless Trickster", "Legendary Creature — Faerie Rogue", f129RankleOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life || !opp.Hand.Contains(theirs) {
		t.Errorf("life %d (want %d) or the opponent's hand changed", me.Life, life)
	}
}

// --- Resolute Rejection --------------------------------------------------------

func TestF129RejectionStripsAbilitiesPerpetuallyThenDamages(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	_ = me
	foe := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Flyer", TypeLine: "Creature — Bird", Power: 2, Toughness: 6, Keywords: []string{"flying"}})
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == foe {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	untapped := effectstest.PushVanillaCreature(g, opp.ID, "Untapped", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Resolute Rejection", "Instant", f129RejectOracle, []game.TargetRef{{Kind: game.TargetCard, ID: untapped}}); err == nil {
		t.Fatal("an untapped creature was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Resolute Rejection", "Instant", f129RejectOracle, []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, foe)
	if c.DamageMarked != 4 {
		t.Errorf("the creature has %d damage, want 4", c.DamageMarked)
	}
	if effectstest.EffectiveAbilitiesContain(t, g, foe, "flying") {
		t.Error("the creature kept flying")
	}
	if n := len(f129Find(g, foe).Perpetual); n != 1 {
		t.Errorf("%d perpetual changes, want 1 (loses all abilities)", n)
	}
}

// --- Switchgrass Grazer --------------------------------------------------------

func TestF129GrazerSaddledMakesTheDamagedCreatureHarmlessAndKeepsItsDamage(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	grazer := effectstest.PushCatalogPermanent(g, me.ID, "Switchgrass Grazer", "Creature — Horse Mount", f129GrazerOracle, false)
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 9)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == grazer {
				g.Battlefield.Cards[i].Saddled = true
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 4, 4
			}
		}
	})
	effectstest.AttackWithTrigger(t, g, grazer, opp.ID, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f129Find(g, foe).Perpetual); n != 2 {
		t.Fatalf("the damaged creature has %d perpetual changes, want 2", n)
	}
	c, _ := effectstest.BattlefieldCard(g, foe)
	if c.DamageMarked != 1 {
		t.Errorf("the creature has %d damage, want 1", c.DamageMarked)
	}
	// Through a cleanup step its damage is not removed.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if c, _ := effectstest.BattlefieldCard(g, foe); c.DamageMarked != 1 {
		t.Errorf("after cleanup the creature has %d damage, want 1 (not removed)", c.DamageMarked)
	}
}

// --- Arming Gala ---------------------------------------------------------------

func TestF129GalaGrowsCreaturesAndCreatureCardsInEveryZone(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Arming Gala", "Enchantment", f129GalaOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	inHand := f129Card(me, "Hand Bear", "Creature — Bear", "{1}", 2, 2)
	spell := f129Card(me, "Hand Spell", "Instant", "{1}", 0, 0)
	lib := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Library Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	gy := effectstest.PushGraveyardCardForTest(me, "Grave Bear")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for name, want := range map[string]struct {
		id   uuid.UUID
		size int
	}{"battlefield": {bear, 3}, "hand": {inHand, 3}, "library": {lib, 3}, "graveyard": {gy, 2}} {
		if ch := f129Find(g, want.id).Effective(); ch.Power != want.size || ch.Toughness != want.size {
			t.Errorf("the creature in the %s is %d/%d, want %d/%d (+1/+1)", name, ch.Power, ch.Toughness, want.size, want.size)
		}
	}
	if n := len(f129Find(g, spell).Perpetual); n != 0 {
		t.Errorf("an instant gained %d perpetual changes", n)
	}
}

// --- Giant Regrowth ------------------------------------------------------------

func TestF129RegrowthReturnsACardAndGrowsOnlyACreature(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushGraveyardCardForTest(me, "Grave Bear")
	spell := effectstest.PushGraveyardCardForTest(me, "Grave Spell")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == spell {
				me.Graveyard.Cards[i].TypeLine = "Sorcery"
			}
		}
	})
	effectstest.B06AddMana(me, "G", "G", "G", "G", "G", "G")
	effectstest.CastCatalogSpell(t, g, "Giant Regrowth", "Instant", f129RegrowthOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Fatal("the creature card did not return")
	}
	if ch := f129Find(g, bear).Effective(); ch.Power != 4 || ch.Toughness != 4 {
		t.Errorf("the returned creature is %d/%d, want 4/4 (it was 1/1)", ch.Power, ch.Toughness)
	}
	effectstest.CastCatalogSpell(t, g, "Giant Regrowth", "Instant", f129RegrowthOracle, []game.TargetRef{{Kind: game.TargetCard, ID: spell}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spell) || len(f129Find(g, spell).Perpetual) != 0 {
		t.Error("a noncreature card must return without a change")
	}
}

// --- Nightclub Bouncer ---------------------------------------------------------

func TestF129BouncerTaxesTheBouncedCardPerpetually(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	foe := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Foe Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: opp.ID})
	tok := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	_ = tok
	effectstest.CastAndResolveCreature(t, g, "Nightclub Bouncer", "Creature — Human Rogue", f129BouncerOracle)
	effectstest.AnswerPickTarget(t, g, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(foe) {
		t.Fatal("the permanent did not return to its owner's hand")
	}
	if n := len(f129Find(g, foe).Perpetual); n != 1 {
		t.Fatalf("%d perpetual changes, want 1", n)
	}
	// {2} now costs {4}: two mana are not enough, four are.
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, opp.ID))
	effectstest.B06AddMana(opp, "C", "C")
	if err := g.CastSpell(opp.ID, foe, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the taxed card was cast for its printed cost")
	}
	effectstest.B06AddMana(opp, "C", "C")
	if err := g.CastSpell(opp.ID, foe, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the taxed card should cost {4}: %v", err)
	}
	_ = me
}

// --- Brokers' Safeguard --------------------------------------------------------

func TestF129SafeguardReturnsTheCreatureWithAShieldCounterEachTime(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact Creature — Golem", Power: 1, Toughness: 1})
	effectstest.B06AddMana(me, "W", "U", "W", "U")
	if err := effectstest.CastCatalogSpellErr(t, g, "Brokers' Safeguard", "Instant", f129SafeguardOracle, []game.TargetRef{{Kind: game.TargetCard, ID: rock}}); err == nil {
		t.Fatal("an artifact creature was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Brokers' Safeguard", "Instant", f129SafeguardOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	var back game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Bear" && c.Controller == me.ID {
			back = c
		}
	}
	if back.InstanceID == uuid.Nil {
		t.Fatal("the creature did not return")
	}
	if back.Counters[game.CounterShield] != 1 {
		t.Errorf("the returned creature has %d shield counters, want 1", back.Counters[game.CounterShield])
	}
	// The grant is the card's own: bounced and recast, it enters with one again.
	f115Bounce(t, g, me, back.InstanceID)
	if err := g.CastSpell(me.ID, back.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("recast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, back.InstanceID); c.Counters[game.CounterShield] != 1 {
		t.Errorf("recast it has %d shield counters, want 1", c.Counters[game.CounterShield])
	}
}

// --- Racketeer Boss ------------------------------------------------------------

func TestF129BossMakesCardsThatPayWithATreasureOnceWhenCast(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := f129Card(me, "Hand Bear", "Creature — Bear", "{0}", 2, 2)
	spell := f129Card(me, "Hand Spell", "Instant", "{0}", 0, 0)
	effectstest.CastAndResolveCreature(t, g, "Racketeer Boss", "Creature — Cat Warrior", f129BossOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f129Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the creature card has %d perpetual changes, want 1", n)
	}
	if len(f129Find(g, spell).Perpetual) != 0 {
		t.Error("an instant gained the ability")
	}
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); got != 1 {
		t.Errorf("%d Treasure tokens, want 1", got)
	}
	if n := len(f129Find(g, bear).Perpetual); n != 0 {
		t.Errorf("the card still has %d perpetual changes: it perpetually loses the ability", n)
	}
	// Bounced and recast: no second Treasure.
	f115Bounce(t, g, me, bear)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("recast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); got != 1 {
		t.Errorf("%d Treasure tokens after the recast, want still 1", got)
	}
}

// --- Pass the Torch ------------------------------------------------------------

func TestF129TorchDamagesAndGivesACreatureCardTheFreeRecast(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	bear := f129Card(me, "Hand Bear", "Creature — Bear", "{0}", 2, 2)
	f129Card(me, "Hand Spell", "Instant", "{0}", 0, 0)
	effectstest.B06AddMana(me, "R", "R")
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Pass the Torch", "Instant", f129TorchOracle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f129Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the creature card has %d perpetual changes, want 1", n)
	}
	// On the battlefield it deals combat damage: recast the Torch for free.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear); err != nil {
		t.Fatalf("enter: %v", err)
	}
	torch := effectstest.PushGraveyardCardForTest(me, "Pass the Torch")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == torch {
				me.Graveyard.Cards[i].TypeLine, me.Graveyard.Cards[i].OracleID, me.Graveyard.Cards[i].ManaCost = "Instant", f129TorchOracle, "{1}{R}"
			}
		}
	})
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.AnswerPickTarget(t, g, torch)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, torch)
	life = opp.Life
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, torch, game.CastSpellParams{FromZone: "graveyard", Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("free cast of Pass the Torch: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("the free Torch dealt %d damage, want 2", life-opp.Life)
	}
	if n := len(f129Find(g, bear).Perpetual); n != 0 {
		t.Errorf("the creature still has %d perpetual changes: it perpetually loses the ability once the Torch is cast", n)
	}
}

// --- Effluence Devourer --------------------------------------------------------

func TestF129DevourerGivesTheSacrificedCardAGraveyardOozeAbility(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Effluence Devourer", "Creature — Crocodile", f129DevourerOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 3, 3)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(bear) {
		t.Fatal("the Bear is not in the graveyard")
	}
	if n := len(f129Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the sacrificed card has %d perpetual changes, want 1", n)
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("{2}, exile this card from your graveyard: %v", err)
	}
	if !g.Exile.Contains(bear) {
		t.Error("the cost did not exile the card")
	}
	effectstest.PassPriorityAroundTable(t, g)
	var ooze game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Ooze" && c.Controller == me.ID {
			ooze = c
		}
	}
	if ooze.InstanceID == uuid.Nil || ooze.Power != 3 || ooze.Toughness != 3 {
		t.Errorf("Ooze %+v, want a 3/3 (the card's power)", ooze)
	}
}
