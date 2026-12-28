package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap5_d075_cards_test.go — Dissension, S82 gap batch d075 (#5598). Every
// test plays the real catalog entry through the engine.

const (
	d075Basilisk   = "5e0f0fd8-fdeb-44d9-b5e7-e3948f2dd10b"
	d075Bouncer    = "82076865-7917-4d3b-8fe8-c21bfcd64d29"
	d075Shade      = "bd50ba7a-e360-4074-99dc-e3d4c6824d77"
	d075Jury       = "06424141-2c26-4ee8-83c2-dac62e3d3540"
	d075Phytohydra = "66847507-f8bb-4266-bd6e-a91c0baf0000"
	d075Devil      = "9a5b404c-b55f-47ad-8f5d-322a1ec6650f"
	d075Stance     = "c454d5af-5617-4ddf-a9be-dd7d154b55ad"
	d075Ephemera   = "eee83439-2dee-47d7-97f8-d75bef70c40e"
	d075Savvy      = "5d13386e-faac-4440-96c3-11c60872ceec"
	d075Supply     = "d7158101-f6ac-4d61-9570-a3adc3c8b583"
)

func d075Split(p *game.Player) game.Card {
	card := game.Card{
		InstanceID: uuid.New(), OracleID: d075Supply, Layout: game.LayoutSplit, Owner: p.ID, Controller: p.ID,
		Faces: []game.Face{{Name: "Supply", TypeLine: "Sorcery", ManaCost: "{X}{G}{W}"}, {Name: "Demand", TypeLine: "Sorcery", ManaCost: "{1}{W}{U}"}},
	}
	card.SetFace(0)
	p.Hand.PushTop(card)
	return card
}

func TestGap5D075EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		d075Basilisk, d075Bouncer, d075Shade, d075Jury, d075Phytohydra, d075Devil, d075Stance,
		d075Ephemera, d075Savvy, d075Supply, d075Supply + "#1",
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

func TestGap5D075SimicBasiliskGraftsAndGrantsTheDestroyTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	basilisk := effectstest.CastCatalogSpell(t, g, "Simic Basilisk", "Creature — Basilisk Mutant", d075Basilisk, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, basilisk, game.CounterPlusOne); got != 3 {
		t.Fatalf("%d +1/+1 counters, want 3", got)
	}
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	attacker := effectstest.B12Creature(g, me.ID, "Counter Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(attacker, game.CounterPlusOne, 1) })
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ox", 0, 9)
	effectstest.ApaMana(me, "G", "C")
	if err := g.ActivateCatalogAbility(me.ID, basilisk, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(plain)}); err == nil {
		t.Fatal("a creature without a +1/+1 counter was a legal target")
	}
	effectstest.ApaActivate(t, g, me, basilisk, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(attacker)})
	effectstest.Pr7bAttack(t, g, opp.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{foe: attacker})
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(foe) {
		t.Error("the creature the granted trigger's holder hurt survived the end of combat")
	}
}

func TestGap5D075SlaughterhouseBouncerNeedsAnEmptyHand(t *testing.T) {
	for _, handSize := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		bouncer := effectstest.B12Push(g, me.ID, "Slaughterhouse Bouncer", "Creature — Ogre Warrior", d075Bouncer, 3, 3)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 5)
		effectstest.AdvanceToMain(t, g)
		me.Hand.Cards = nil
		for i := 0; i < handSize; i++ {
			effectstest.PushCatalogHandCard(me, "Held", "Instant", "")
		}
		effectstest.B27Kill(g, bouncer)
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickTriggerTarget(t, g, me.ID, victim)
		}
		effectstest.PassPriorityAroundTable(t, g)
		p, toughness := effectstest.EffectivePower(t, g, victim), effectstest.EffectiveToughness(t, g, victim)
		if handSize == 0 && (p != -1 || toughness != 2) {
			t.Errorf("empty hand: the target is %d/%d, want -1/2", p, toughness)
		}
		if handSize == 1 && (p != 2 || toughness != 5) {
			t.Errorf("a card in hand: the target is %d/%d, want 2/5", p, toughness)
		}
	}
}

func TestGap5D075SlitheringShadeAttacksOnlyHellbentAndPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	shade := effectstest.B12Push(g, me.ID, "Slithering Shade", "Creature — Shade", d075Shade, 0, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "B")
	effectstest.ApaActivate(t, g, me, shade, 0, game.ActivateAbilityParams{})
	if p, to := effectstest.EffectivePower(t, g, shade), effectstest.EffectiveToughness(t, g, shade); p != 1 || to != 2 {
		t.Errorf("after {B}: %d/%d, want 1/2", p, to)
	}
	effectstest.PushCatalogHandCard(me, "Held", "Instant", "")
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	if err := g.DeclareAttacker(shade, opp.ID); err == nil {
		t.Fatal("the Shade attacked with a card in hand")
	}
	for len(me.Hand.Cards) > 0 {
		effectstest.B30DiscardOne(t, g, me.ID)
	}
	if err := g.DeclareAttacker(shade, opp.ID); err != nil {
		t.Errorf("the Shade could not attack with an empty hand: %v", err)
	}
}

func TestGap5D075SoulswornJuryCountersACreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jury := effectstest.B12Push(g, me.ID, "Soulsworn Jury", "Creature — Spirit", d075Jury, 1, 4)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B09OpponentCastsCard(t, g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Keywords: []string{"flash"}})
	spell := effectstest.B13OpponentCasts(t, g, opp, "Shock", "Instant", "", "{R}", effectstest.B16TargetPlayer(me.ID))
	effectstest.ApaMana(me, "U", "C")
	if err := g.ActivateCatalogAbility(me.ID, jury, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(spell)}); err == nil {
		t.Fatal("a noncreature spell was a legal target")
	}
	effectstest.ApaActivate(t, g, me, jury, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(jury) {
		t.Error("the Jury was not sacrificed")
	}
	if g.Battlefield.Contains(bear) {
		t.Error("the creature spell resolved")
	}
}

func TestGap5D075SproutingPhytohydraCopiesItselfWhenDamaged(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hydra := effectstest.B12Push(g, me.ID, "Sprouting Phytohydra", "Creature — Plant Hydra", d075Phytohydra, 0, 2)
	src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Bear", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.Damage(t, g, src, hydra, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Sprouting Phytohydra", me.ID); n != 2 {
		t.Fatalf("%d Phytohydras after it was dealt damage, want 2 (the original and a token copy)", n)
	}
}

func TestGap5D075SproutingPhytohydraMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hydra := effectstest.B12Push(g, me.ID, "Sprouting Phytohydra", "Creature — Plant Hydra", d075Phytohydra, 0, 2)
	src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Bear", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.Damage(t, g, src, hydra, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Sprouting Phytohydra", me.ID); n != 1 {
		t.Errorf("%d Phytohydras after declining, want 1", n)
	}
}

func TestGap5D075SquealingDevilIsSacrificedUnlessBlackWasSpent(t *testing.T) {
	for _, paid := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		mana := []string{"R", "C"}
		if paid {
			mana = []string{"R", "B"}
		}
		effectstest.ApaMana(me, mana...)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Squealing Devil", TypeLine: "Creature — Devil", ManaCost: "{1}{R}", OracleID: d075Devil,
			Power: 2, Toughness: 1, Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for i := 0; i < 3; i++ {
			if effectstest.LatestPickTarget(g, me.ID) != nil {
				effectstest.AnswerFirstPickTarget(t, g)
			}
			effectstest.B35SettleTriggerOrders(t, g, me.ID)
			if effectstest.PayAmountPrompt(g, me.ID) != nil {
				effectstest.AnswerNumber(t, g, me.ID, 0)
			}
			if effectstest.HasPayUnlessFor(g, me.ID) {
				effectstest.AnswerPayUnless(t, g, me.ID, false)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := g.Battlefield.Contains(id); got != paid {
			t.Errorf("black spent %v: on the battlefield %v, want %v", paid, got, paid)
		}
	}
}

func TestGap5D075SquealingDevilPumpsForXPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	target := effectstest.B12Creature(g, opp.ID, "Target", "Creature — Bear", 1, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "R", "B")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Squealing Devil", TypeLine: "Creature — Devil", ManaCost: "{1}{R}", OracleID: d075Devil,
		Power: 2, Toughness: 1, Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.PickTriggerTarget(t, g, me.ID, target)
	}
	effectstest.B35SettleTriggerOrders(t, g, me.ID)
	for i := 0; i < 4 && effectstest.PayAmountPrompt(g, me.ID) == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerNumber(t, g, me.ID, 2)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, target); p != 3 {
		t.Errorf("the target has power %d after X = 2, want 3", p)
	}
	if !g.Battlefield.Contains(id) {
		t.Error("the Devil was sacrificed though {B} was spent")
	}
}

func TestGap5D075SteelingStanceGivesTheCreaturesYouControlAPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Steeling Stance", "Instant", d075Stance, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, mine); p != 3 {
		t.Errorf("my creature has power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, theirs); p != 2 {
		t.Errorf("their creature has power %d, want 2", p)
	}

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	card := effectstest.HandCardFull(me2, "Steeling Stance", "Instant", "{1}{W}{W}", d075Stance, []string{"W"})
	target := effectstest.B12Creature(g2, g2.Seats[1].ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.AdvanceToNextSeatsTurn(t, g2)
	effectstest.AdvanceToUpkeepOf(t, g2, 0)
	effectstest.FillPoolColored(me2, "W", 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(target)}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if p := effectstest.EffectivePower(t, g2, target); p != 3 {
		t.Errorf("forecast: the target has power %d, want 3", p)
	}
	if !effectstest.HandHasID(me2, card) {
		t.Error("the forecast card left the hand")
	}
}

func TestGap5D075StoicEphemeraIsSacrificedAfterBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	ephemera := effectstest.B12Push(g, opp.ID, "Stoic Ephemera", "Creature — Spirit", d075Ephemera, 5, 5)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bAttack(t, g, opp.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{ephemera: attacker})
	if !g.Battlefield.Contains(ephemera) {
		t.Fatal("the Ephemera was gone before the end of combat")
	}
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ephemera) {
		t.Error("the Ephemera survived the end of combat")
	}
}

func TestGap5D075StreetSavvyLetsTheHostBlockLandwalkers(t *testing.T) {
	for _, enchanted := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		effectstest.PushLandFor(g, opp.ID, "Swamp", "Basic Land — Swamp")
		walker := effectstest.BrCreature(g, me.ID, "Swamp Walker", "Creature — Bear", 2, 2, "swampwalk")
		host := effectstest.BrCreature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
		other := effectstest.BrCreature(g, opp.ID, "Other Blocker", "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		if enchanted {
			aura := effectstest.AuraCast(t, g, "Street Savvy", d075Savvy, host)
			if !effectstest.AttachedTo(t, g, aura, host) {
				t.Fatal("the Aura did not attach")
			}
			if to := effectstest.EffectiveToughness(t, g, host); to != 4 {
				t.Errorf("the enchanted creature has toughness %d, want 4", to)
			}
		}
		effectstest.BrAttack(t, g, walker)
		err := effectstest.ReqBlock(t, g, walker, host)
		if enchanted {
			if err != nil {
				t.Errorf("the enchanted creature could not block the swampwalker: %v", err)
			}
			continue
		}
		effectstest.BrRefusal(t, err, game.BlockReasonLandwalk)
		_ = other
	}
	// The Aura gives nothing to any other creature.
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.PushLandFor(g, opp.ID, "Swamp", "Basic Land — Swamp")
	walker := effectstest.BrCreature(g, me.ID, "Swamp Walker", "Creature — Bear", 2, 2, "swampwalk")
	host := effectstest.BrCreature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	other := effectstest.BrCreature(g, opp.ID, "Other Blocker", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.AuraCast(t, g, "Street Savvy", d075Savvy, host)
	effectstest.BrAttack(t, g, walker)
	effectstest.BrRefusal(t, effectstest.ReqBlock(t, g, walker, other), game.BlockReasonLandwalk)
}

func TestGap5D075SupplyMakesXSaprolingsAndDemandFetchesAMulticoloredCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	card := d075Split(me)
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 3)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 0, XValue: 3}); err != nil {
		t.Fatalf("cast Supply: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B30TokensNamed(g, me.ID, "Saproling"); n != 3 {
		t.Errorf("%d Saprolings, want 3", n)
	}

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	gold := effectstest.PushLibraryCardForTest(me2, game.Card{Name: "Gold Card", TypeLine: "Creature — Bear", Colors: []string{"G", "W"}, Owner: me2.ID, Controller: me2.ID})
	effectstest.PushLibraryCardForTest(me2, game.Card{Name: "Mono Card", TypeLine: "Creature — Bear", Colors: []string{"G"}, Owner: me2.ID, Controller: me2.ID})
	effectstest.AdvanceToMain(t, g2)
	card2 := d075Split(me2)
	if err := g2.CastSpell(me2.ID, card2.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast Demand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	effectstest.AnswerSearchByID(t, g2, me2.ID, gold)
	effectstest.PassPriorityAroundTable(t, g2)
	if !me2.Hand.Contains(gold) {
		t.Error("the multicolored card was not put into the hand")
	}
}
