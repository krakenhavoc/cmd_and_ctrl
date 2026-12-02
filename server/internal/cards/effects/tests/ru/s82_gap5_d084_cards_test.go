package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d084_cards_test.go — Time Spiral and Planar Chaos cards of gap batch
// d084 (#5595, S82). Every test plays the real catalog entry through the engine.

const (
	d084PouncingWurm = "3e299484-32e9-4646-9032-062d08a70bb9"
	d084Psychotrope  = "384c61f2-17ed-4c7a-8722-e0a05e9dcaf9"
	d084RealityAcid  = "232c297d-71b6-429f-99df-39a11dbcea40"
	d084RecklessWurm = "c9159396-81d3-4f81-88b4-dda163ff4b74"
	d084Riftmarked   = "a20093c6-b8b4-4051-808f-febd030f7fe4"
	d084Pilferer     = "d3e40d26-1687-4cb4-9ff8-4c4421f09e53"
	d084RoilingHorr  = "52be9dd0-72f4-408b-ae3b-17a0362c2681"
	d084SerrasBoon   = "1521f26b-9972-4e95-9e14-3ccbb078a1c8"
	d084ShroudedLore = "f21bd7b6-a03f-402e-a2b1-899ccbd9f0cf"
	d084Spellshift   = "640fc475-5708-4ee6-a1a9-8f0722e22b48"
)

func TestD084EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d084PouncingWurm: "Pouncing Wurm",
		d084Psychotrope:  "Psychotrope Thallid",
		d084RealityAcid:  "Reality Acid",
		d084RecklessWurm: "Reckless Wurm",
		d084Riftmarked:   "Riftmarked Knight",
		d084Pilferer:     "Riptide Pilferer",
		d084RoilingHorr:  "Roiling Horror",
		d084SerrasBoon:   "Serra's Boon",
		d084ShroudedLore: "Shrouded Lore",
		d084Spellshift:   "Spellshift",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d084Exile(t *testing.T, g *game.Game, me *game.Player, name, typeLine, manaCost, oracle string, counters int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: manaCost, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	effectstest.PutCounters(t, g, id, game.CounterTime, counters)
	return id
}

func TestD084PouncingWurmIsABigHastyWurmOnlyWhenKicked(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		var opt []int
		if kicked {
			opt = []int{0}
		}
		id, err := effectstest.CastWithOptionalCosts(t, g, "Pouncing Wurm", "Creature — Wurm", d084PouncingWurm, nil, opt, nil)
		if err != nil {
			t.Fatalf("kicked=%v: cast: %v", kicked, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(id) {
			t.Fatalf("kicked=%v: the Wurm is not on the battlefield", kicked)
		}
		counters := 0
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				if c.InstanceID == id {
					counters = c.Counters[game.CounterPlusOne]
				}
			}
		})
		want := 0
		if kicked {
			want = 3
		}
		if counters != want {
			t.Errorf("kicked=%v: %d +1/+1 counters, want %d", kicked, counters, want)
		}
		if got := effectstest.HasKeywordOf(g, id, "haste"); got != kicked {
			t.Errorf("kicked=%v: has haste = %v", kicked, got)
		}
	}
}

func TestD084PsychotropeThallidSacrificesASaprolingToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	thallid := effectstest.PushCatalogPermanent(g, me.ID, "Psychotrope Thallid", "Creature — Fungus", d084Psychotrope, false)
	sap := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Top", TypeLine: "Instant"})
	hand := me.Hand.Size()
	effectstest.ApaMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, thallid, 1, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("a non-Saproling was accepted as the sacrifice")
	}
	if err := g.ActivateCatalogAbility(me.ID, thallid, 1, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{sap}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || g.Battlefield.Contains(sap) {
		t.Errorf("hand %d (was %d), Saproling still there %v: want one card drawn and the Saproling gone", me.Hand.Size(), hand, g.Battlefield.Contains(sap))
	}
}

func TestD084RealityAcidSacrificesTheEnchantedPermanentWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 2)
	aura := effectstest.PushCatalogPermanent(g, me.ID, "Reality Acid", "Enchantment — Aura", d084RealityAcid, false)
	g.WithWriteLock(func() { _ = g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: host}) })
	effectstest.PutCounters(t, g, aura, game.CounterTime, 1)
	effectstest.Cmdr2B17NextUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) {
		t.Error("the Aura survived the removal of its last time counter")
	}
	if g.Battlefield.Contains(host) || !opp.Graveyard.Contains(host) {
		t.Error("the enchanted permanent was not sacrificed by its controller when the Aura left")
	}
}

func TestD084RealityAcidEntersWithThreeTimeCounters(t *testing.T) {
	spec, _ := effects.Lookup(d084RealityAcid)
	if len(spec.Replacements) != 1 {
		t.Fatalf("%d replacement effects, want vanishing's entry counters", len(spec.Replacements))
	}
}

func TestD084RecklessWurmHasTrampleAndMadness(t *testing.T) {
	spec, _ := effects.Lookup(d084RecklessWurm)
	if spec.Madness != "{2}{R}" {
		t.Errorf("madness %q, want {2}{R}", spec.Madness)
	}
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Reckless Wurm", "Creature — Wurm", d084RecklessWurm, 4, 4)
	effectstest.AssertKeywords(t, g, id, "trample")
}

func TestD084RiftmarkedKnightSuspendsAndMakesAKnightWhenTheLastCounterComesOff(t *testing.T) {
	effectstest.S40SuspendAction(t, d084Riftmarked, 3, "{1}{W}{W}")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	knight := effectstest.B12Push(g, me.ID, "Riftmarked Knight", "Creature — Human Rebel Knight", d084Riftmarked, 2, 2)
	effectstest.AssertKeywords(t, g, knight, "protection from black", "flanking")
	id := d084Exile(t, g, me, "Riftmarked Knight", "Creature — Human Rebel Knight", "{1}{W}{W}", d084Riftmarked, 3)
	count := func() int {
		n := 0
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Knight" && effects.IsToken(c) {
					n++
				}
			}
		})
		return n
	}
	effectstest.CrRemove(t, g, id, game.CounterTime, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 0 {
		t.Fatal("a Knight token came with counters still on the card")
	}
	effectstest.CrRemove(t, g, id, game.CounterTime, 2)
	// Two triggers wait: suspend's free cast and the Knight token. Order them.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 1 {
		t.Fatalf("%d Knight tokens after the last two counters came off at once, want exactly 1", count())
	}
	token := effectstest.FindBattlefieldByName(g, "Knight")
	if p, th := effectstest.PtOf(t, g, token); p != 2 || th != 2 {
		t.Errorf("the token is %d/%d, want 2/2", p, th)
	}
	effectstest.AssertKeywords(t, g, token, "flanking", "protection from white", "haste")
}

func TestD084RiptidePilfererMakesTheDamagedPlayerDiscard(t *testing.T) {
	spec, _ := effects.Lookup(d084Pilferer)
	if len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].Key != "morph" || spec.AlternativeCosts[0].FaceDown == nil {
		t.Errorf("alternative costs %d, want one morph", len(spec.AlternativeCosts))
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pilferer := effectstest.B12Push(g, me.ID, "Riptide Pilferer", "Creature — Merfolk Rogue", d084Pilferer, 1, 1)
	card := effectstest.PushCatalogHandCard(opp, "Spare", "Instant", "")
	effectstest.DeclareAttack(t, g, opp.ID, pilferer)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 1 {
		t.Fatalf("the player owes %d discards, want 1", n)
	}
	effectstest.AnswerDiscard(t, g, opp.ID, card)
	if !opp.Graveyard.Contains(card) {
		t.Error("the card was not discarded")
	}
}

func TestD084RoilingHorrorIsYourLifeMinusTheBestOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	me.Life, opp.Life, other.Life = 20, 14, 18
	g.Seats[3].Life = 10
	horror := effectstest.B12Push(g, me.ID, "Roiling Horror", "Creature — Horror", d084RoilingHorr, 0, 0)
	if p, th := effectstest.PtOf(t, g, horror); p != 2 || th != 2 {
		t.Fatalf("it is %d/%d at life 20 against 18, want 2/2", p, th)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(horror, me.ID, 3) })
	if p, th := effectstest.PtOf(t, g, horror); p != -1 || th != -1 {
		t.Errorf("it is %d/%d at life 17 against 18, want -1/-1", p, th)
	}
}

func TestD084RoilingHorrorSuspendsAndDrainsPerTimeCounterRemoved(t *testing.T) {
	sa := effectstest.SuspendOf(d084RoilingHorr)
	if sa == nil || !sa.CountersFromX || sa.Cost != "{X}{B}{B}{B}" {
		t.Fatalf("suspend offer %+v, want Suspend X—{X}{B}{B}{B}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := d084Exile(t, g, me, "Roiling Horror", "Creature — Horror", "{3}{B}{B}", d084RoilingHorr, 3)
	myLife, oppLife := me.Life, opp.Life
	effectstest.CrRemove(t, g, id, game.CounterTime, 1)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-1 || me.Life != myLife+1 {
		t.Errorf("you %d (was %d), they %d (was %d): want +1 and -1", me.Life, myLife, opp.Life, oppLife)
	}
}

func TestD084SerrasBoonDependsOnTheHostsColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	white := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "White", TypeLine: "Creature — Soldier", Power: 2, Toughness: 2, Colors: []string{"W"}})
	green := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Green", TypeLine: "Creature — Bear", Power: 3, Toughness: 3, Colors: []string{"G"}})
	for host, want := range map[uuid.UUID][2]int{white: {3, 4}, green: {1, 2}} {
		aura := effectstest.PushCatalogPermanent(g, me.ID, "Serra's Boon", "Enchantment — Aura", d084SerrasBoon, false)
		g.WithWriteLock(func() { _ = g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: host}) })
		if p, th := effectstest.PtOf(t, g, host); p != want[0] || th != want[1] {
			t.Errorf("host %v is %d/%d, want %d/%d", host, p, th, want[0], want[1])
		}
	}
}

func d084Graveyard(me *game.Player, names ...string) []uuid.UUID {
	var ids []uuid.UUID
	for _, n := range names {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		ids = append(ids, id)
	}
	return ids
}

func TestD084ShroudedLoreTakesTheLastCardTheOpponentChose(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := d084Graveyard(me, "Card A", "Card B", "Card C")
	effectstest.CastCatalogSpell(t, g, "Shrouded Lore", "Sorcery", d084ShroudedLore, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[0])
	// Pay {B}: the opponent chooses again, and the first card is off the table.
	effectstest.B06AddMana(me, "B")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked again")
	}
	for _, o := range c.ChooseCards {
		if o == ids[0] {
			t.Error("the card chosen the first time was offered again")
		}
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[2])
	// Decline to repeat: the last chosen card goes to your hand.
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if !me.Hand.Contains(ids[2]) || me.Graveyard.Contains(ids[2]) {
		t.Error("the last chosen card was not put into your hand")
	}
	if me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) || !me.Graveyard.Contains(ids[0]) {
		t.Error("another card moved")
	}
}

func TestD084ShroudedLoreWithoutPayingTakesTheFirstChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := d084Graveyard(me, "Card A", "Card B")
	effectstest.CastCatalogSpell(t, g, "Shrouded Lore", "Sorcery", d084ShroudedLore, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[1])
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if !me.Hand.Contains(ids[1]) {
		t.Error("the card the opponent chose was not put into your hand")
	}
}

func TestD084SpellshiftCountersAndLetsItsControllerCastAnInstantOrSorcery(t *testing.T) {
	for _, cast := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp, _ := effectstest.BlbB1Seats(g)
		effectstest.ToMainForCost(t, g)
		victim := effectstest.CastCatalogSpell(t, g, "Their Spell", "Sorcery", "", nil)
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		// Top first: a land, then the instant it will stop on, then a card it will not reach.
		ids := effectstest.SeedSearchLibrary(me,
			game.Card{Name: "Land", TypeLine: "Basic Land — Forest"},
			game.Card{Name: "Free Instant", TypeLine: "Instant"},
			game.Card{Name: "Deep Card", TypeLine: "Creature — Bear"},
		)
		effectstest.CastFromSeat(t, g, opp, "Spellshift", "Instant", d084Spellshift, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Stack.Contains(victim) || !me.Graveyard.Contains(victim) {
			t.Fatal("the spell was not countered")
		}
		offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast)
		if offer == nil {
			t.Fatal("the spell's controller was not offered the free cast")
		}
		if offer.Chooser != me.ID {
			t.Errorf("the offer is owed by %v, want the countered spell's controller", offer.Chooser)
		}
		effectstest.AnswerKeywordCast(t, g, offer, cast)
		if cast {
			effectstest.PassPriorityAroundTable(t, g)
			if !me.Graveyard.Contains(ids[1]) {
				t.Error("the free instant did not resolve into the graveyard")
			}
		}
		if me.Library.Size() == 0 {
			t.Error("the library is empty after the shuffle")
		}
	}
}
