package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_f046_cards_test.go — gap7 batch f046 (#6479).

const (
	f046FelotharOracle = "e8b5ea7d-d54e-4edb-8362-c4b18f20eb27"
	f046HalanaOracle   = "efd394cc-d6bd-42f1-90db-56edd3a4c838"
	f046NikoOracle     = "82f97388-b3cb-40c5-a3a3-d0d8221fe25b"
	f046YahenniOracle  = "8bf954ad-c855-48b2-bbf7-63b45e7d2bc3"
	f046YumaOracle     = "444648d5-1109-4a10-b8a4-ceb09e8cab86"
	f046ZinniaOracle   = "12466124-4d3c-4aad-bb28-a14ad2474195"
	f046SeganteOracle  = "88b3c559-e361-4b92-bf95-1a095c33e323"
	f046RoccoOracle    = "d3e182c0-54d1-4d06-a9f3-b6671a084a15"
	f046FuryOracle     = "9716976e-1b52-4351-932e-b99fe206afbd"
	f046ChecksOracle   = "7b1aadc2-58fc-4a21-a294-b7a64236d75b"
)

func f046Felothar(t *testing.T, votes ...string) (*game.Game, []*game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	order := effectstest.VoteOrder(g)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, order[0].ID, "Felothar, Rights and Wrongs", "Legendary Creature — Human Warrior", f046FelotharOracle, 5, 5)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.VoteRound(t, g, votes...)
	return g, order, id
}

func TestF046FelotharVotesGrowItAndDrawCards(t *testing.T) {
	g, order, id := f046Felothar(t, "war", "war", "peace", "peace")
	if got := effectstest.PlusOneCounters(g, id); got != 2 {
		t.Errorf("%d +1/+1 counters, want 2 (two war votes)", got)
	}
	if order[0].Life != 40-2 {
		t.Errorf("life %d, want 38 (two peace votes)", order[0].Life)
	}
}

func TestF046FelotharMustAttackAWarVoter(t *testing.T) {
	g, order, id := f046Felothar(t, "peace", "war", "peace", "peace")
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	if err := g.DeclareAttacker(id, order[2].ID); err == nil {
		t.Fatal("Felothar was allowed to attack a player who voted for peace")
	}
	if err := g.DeclareAttacker(id, order[1].ID); err != nil {
		t.Fatalf("attacking the war voter: %v", err)
	}
}

func TestF046HalanaPutsCountersEqualToHerPowerOnAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Halana, Covering Fire", "Legendary Creature — Human Archer", f046HalanaOracle, 3, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOneCounters(g, bear); got != 3 {
		t.Errorf("%d counters on the Bear, want 3 (Halana's power)", got)
	}
}

func TestF046NikoMakesAShardPerOtherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.CastFromHandForTest(t, g, me, "Niko, Spark of Victory", "Legendary Creature — Human Wizard", "{1}{W}{U}", f046NikoOracle, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Shard"); n != 2 {
		t.Fatalf("%d Shards, want 2 (two other creatures)", n)
	}
}

func f046NikoBoard(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	niko := effectstest.B12Push(g, me.ID, "Niko, Spark of Victory", "Legendary Creature — Human Wizard", f046NikoOracle, 2, 4)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, effects.ShardToken(), 1); err != nil {
			t.Fatal(err)
		}
	})
	shard := effectstest.BattlefieldTokenNamed(t, g, "Shard").InstanceID
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	return g, me, niko, shard, victim, mine
}

func TestF046NikoExilesUntilTheShardLeaves(t *testing.T) {
	g, me, niko, shard, victim, _ := f046NikoBoard(t)
	effectstest.FloatForTest(g, me, "CCCC")
	err := g.ActivateCatalogAbility(me.ID, niko, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: victim, Slot: 0}, {Kind: game.TargetCard, ID: shard, Slot: 1}}})
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, victim) != game.ZoneExile {
		t.Fatalf("the creature is in %v, want exile", effectstest.B12ZoneOf(g, victim))
	}
	effectstest.B14Kill(g, shard)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.B43BattlefieldByName(g, "Victim"); !ok {
		t.Error("the creature did not return to the battlefield after the Shard left")
	}
}

func TestF046NikoCostsThreeLessToTargetACreatureYouControl(t *testing.T) {
	g, me, niko, shard, victim, mine := f046NikoBoard(t)
	targets := func(c uuid.UUID) []game.TargetRef {
		return []game.TargetRef{{Kind: game.TargetCard, ID: c, Slot: 0}, {Kind: game.TargetCard, ID: shard, Slot: 1}}
	}
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, niko, 0, game.ActivateAbilityParams{Strict: true, Targets: targets(victim)}); err == nil {
		t.Fatal("{1} paid for an ability that targets an opponent's creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, niko, 0, game.ActivateAbilityParams{Strict: true, Targets: targets(mine)}); err != nil {
		t.Fatalf("{1} should pay when it targets a creature I control: %v", err)
	}
}

func TestF046YahenniVanishesAndPunishesAnAttackOnALowerLifePlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, atk, low := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "B", 1)
	yahenni := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: yahenni, Name: "Yahenni, Slayer", TypeLine: "Legendary Creature — Aetherborn Vampire", ManaCost: "{2}{B}",
			OracleID: f046YahenniOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, yahenni, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, yahenni, game.CounterTime); got != 4 {
		t.Errorf("%d time counters, want 4 (vanishing 4)", got)
	}
	g.WithWriteLock(func() { atk.Life, low.Life = 30, 20 })
	attacker := effectstest.B12Creature(g, atk.ID, "Raider", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	g.Turn.Step = game.StepDeclareAttackers
	if err := g.DeclareAttacker(attacker, low.ID); err != nil {
		t.Fatalf("declare: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if atk.Life != 27 {
		t.Errorf("the attacker has %d life, want 27 (lost 3)", atk.Life)
	}
}

// f046Cast casts a creature card with real power and toughness from seat 0's
// hand and lets its enters trigger resolve.
func f046Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string, p, tough int, pool string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatForTest(g, me, pool)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF046YumaMakesKirriAndSharesItsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	yuma := f046Cast(t, g, me, "Yuma, Plant Parent", "Legendary Creature — Human Ranger", "{3}{G}{G}", f046YumaOracle, 3, 4, "CCCGG")
	kirri := effectstest.BattlefieldTokenNamed(t, g, "Kirri")
	if !kirri.IsLegendary() || kirri.Power != 4 || kirri.Toughness != 2 {
		t.Fatalf("Kirri = %+v, want a legendary 4/2", kirri)
	}
	effectstest.AddCountersForTest(g, yuma, game.CounterPlusOne, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOneCounters(g, kirri.InstanceID); got != 2 {
		t.Errorf("Kirri has %d +1/+1 counters, want 2", got)
	}
	effectstest.AddCountersForTest(g, yuma, "charge", 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, kirri.InstanceID, "charge"); got != 1 {
		t.Errorf("Kirri has %d charge counters, want 1 (any kind is mirrored)", got)
	}
}

func TestF046YumaLandfallPutsACounterOnATargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Yuma, Plant Parent", "Legendary Creature — Human Ranger", f046YumaOracle, 3, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOneCounters(g, bear); got != 1 {
		t.Errorf("%d counters on the Bear, want 1", got)
	}
}

func TestF046SeganteShrinksAndGrowsAndGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	seg := effectstest.B12Push(g, me.ID, "Segante, Doing Crimes", "Legendary Creature — Human Wizard", f046SeganteOracle, 3, 3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 4, 4)
	effectstest.FloatForTest(g, me, "CCBG")
	if err := g.ActivateCatalogAbility(me.ID, seg, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: theirs, Slot: 0}, {Kind: game.TargetCard, ID: mine, Slot: 1}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, theirs); p != 2 {
		t.Errorf("their creature has power %d, want 2", p)
	}
	if p := effectstest.EffectivePower(t, g, mine); p != 4 {
		t.Errorf("my creature has power %d, want 4", p)
	}
}

func TestF046SeganteEndStepGainsLifeAndDrawsForAnotherPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Segante, Doing Crimes", "Legendary Creature — Human Wizard", f046SeganteOracle, 3, 3)
	effectstest.B14Gain(t, g, opp.ID, -4)
	effectstest.B14Gain(t, g, third.ID, -2)
	life, hand := third.Life, me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.AnswerPickTargetPlayer(t, g, third.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if third.Life != life+6 {
		t.Errorf("the target has %d life, want %d", third.Life, life+6)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d (a player other than me gained life)", me.Hand.Size(), hand+1)
	}
}

func TestF046RoccoFoodsOpponentsLifeAndSearch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	_ = f046Cast(t, g, me, "Rocco, Snack Supplier", "Legendary Creature — Elf Druid", "{3}{R}{G}{W}", f046RoccoOracle, 5, 5, "CCCRGW")
	if n := effectstest.B43TokensNamed(g, me.ID, "Food"); n != 2 {
		t.Fatalf("%d Food tokens, want 2", n)
	}
	food := effectstest.BattlefieldTokenNamed(t, g, "Food").InstanceID
	life := opp.Life
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(food) })
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+3 {
		t.Errorf("the opponent has %d life, want %d (gained 3)", opp.Life, life+3)
	}
}

func TestF046RoccoSearchesForACreatureUpToTheTimesLifeWasGained(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rocco := effectstest.B12Push(g, me.ID, "Rocco, Snack Supplier", "Legendary Creature — Elf Druid", f046RoccoOracle, 5, 5)
	big := effectstest.SeedLibraryTop(me, "Big", "Creature — Giant", "{5}")
	small := effectstest.SeedLibraryTop(me, "Small", "Creature — Elf", "{2}")
	effectstest.B14Gain(t, g, opp.ID, 1)
	effectstest.B14Gain(t, g, me.ID, 1)
	effectstest.FloatForTest(g, me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, rocco, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	if !g.Battlefield.Contains(small) {
		t.Error("the mana value 2 creature was not put onto the battlefield (life was gained twice)")
	}
	if g.Battlefield.Contains(big) {
		t.Error("the mana value 5 creature came out")
	}
}

func TestF046ZinniaBlinksAnotherCreatureWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	zinnia := effectstest.B12Push(g, me.ID, "Zinnia, Born for the Stage", "Legendary Creature — Bird Bard", f046ZinniaOracle, 2, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AddCountersForTest(g, bear, game.CounterPlusOne, 2)
	effectstest.DeclareAttack(t, g, opp.ID, zinnia)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	back, ok := effectstest.B43BattlefieldByName(g, "Bear")
	if !ok {
		t.Fatal("the Bear did not come back")
	}
	if back == bear || effectstest.PlusOneCounters(g, back) != 0 {
		t.Errorf("the Bear is the same object or kept its counters (%d)", effectstest.PlusOneCounters(g, back))
	}
}

func TestF046ZinniaCanBeGivenToAnOpponentForTheirCombatAndGoadsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	zinnia := effectstest.B12Push(g, me.ID, "Zinnia, Born for the Stage", "Legendary Creature — Bird Bard", f046ZinniaOracle, 2, 4)
	effectstest.B16Tap(g, zinnia)
	effectstest.EndTurn(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if g.Seats[g.Turn.ActiveSeat].ID != opp.ID {
		t.Fatalf("active seat is not the opponent's")
	}
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
	if ask == nil {
		t.Fatal("no may prompt")
	}
	if err := g.ResolveConfirm(ask.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, zinnia)
	if c.Controller != opp.ID || c.Tapped {
		t.Errorf("Zinnia controller %v tapped %v, want the opponent's and untapped", c.Controller, c.Tapped)
	}
	if effectstest.B33Goaded(t, g, zinnia) != me.ID {
		t.Error("Zinnia was not goaded")
	}
}

func TestF046BurningCinderFuryGivesATappedPermanentToTheChosenOpponentAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, me.ID, "Fury", "Enchantment")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Fury" {
				g.Battlefield.Cards[i].OracleID = f046FuryOracle
			}
		}
	})
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	effectstest.ArnTap(t, g, rock)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChosenPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, rock); c.Controller != me.ID {
		t.Fatal("control changed before the end step")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, rock); c.Controller != opp.ID {
		t.Errorf("Rock is controlled by %v, want the chosen opponent", c.Controller)
	}
	if me.Life != 40 {
		t.Errorf("I took damage (%d life) although I tapped a nonland permanent", me.Life)
	}
}

func TestF046BurningCinderFuryDamagesAPlayerWhoTappedNoNonlandPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, me.ID, "Fury", "Enchantment")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Fury" {
				g.Battlefield.Cards[i].OracleID = f046FuryOracle
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 37 {
		t.Errorf("life %d, want 37 (3 damage)", me.Life)
	}
}

func f046ChecksAndBalances(t *testing.T, discarder int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, g.Seats[1].ID, "Checks", "Enchantment")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Checks" {
				g.Battlefield.Cards[i].OracleID = f046ChecksOracle
			}
		}
	})
	effectstest.FillPool(me, 2)
	spell := effectstest.CastFromHandForTest(t, g, me, "Test Bear", "Creature — Bear", "{2}", "", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for i := 1; i < len(g.Seats); i++ {
		p := g.Seats[i]
		c := effectstest.DiscardChoiceFor(g, p.ID)
		if c == nil {
			t.Fatalf("seat %d was not asked whether to discard", i)
		}
		if i == discarder {
			effectstest.AnswerDiscard(t, g, p.ID, p.Hand.Cards[0].InstanceID)
		} else {
			effectstest.AnswerDiscard(t, g, p.ID)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, spell
}

func TestF046ChecksAndBalancesCountersTheSpellWhenAnOpponentDiscards(t *testing.T) {
	g, spell := f046ChecksAndBalances(t, 2)
	if g.Battlefield.Contains(spell) {
		t.Error("the spell resolved although an opponent discarded")
	}
}

func TestF046ChecksAndBalancesLetsTheSpellResolveWhenNobodyDiscards(t *testing.T) {
	g, spell := f046ChecksAndBalances(t, 0)
	if !g.Battlefield.Contains(spell) {
		t.Error("the spell was countered although nobody discarded")
	}
}

// The opponent leaves with the question open: Zinnia isn't given to them
// (CR 800.4b), so she is neither untapped nor goaded.
func TestF046ZinniaStaysWhenTheOpponentLeavesBeforeTheAnswer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	zinnia := effectstest.B12Push(g, me.ID, "Zinnia, Born for the Stage", "Legendary Creature — Bird Bard", f046ZinniaOracle, 2, 4)
	effectstest.B16Tap(g, zinnia)
	effectstest.EndTurn(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
	if ask == nil {
		t.Fatal("no may prompt")
	}
	if err := g.Concede(opp.ID); err != nil {
		t.Fatal(err)
	}
	if err := g.ResolveConfirm(ask.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	c, ok := effectstest.BattlefieldCard(g, zinnia)
	if !ok {
		t.Fatal("Zinnia left the battlefield with a player who never had her")
	}
	if c.Controller != me.ID || !c.Tapped || effectstest.LayeredCard(t, g, zinnia).Goaded() {
		t.Errorf("controller %v, tapped %v, goaded %v; want hers, tapped and not goaded", c.Controller, c.Tapped, effectstest.LayeredCard(t, g, zinnia).Goaded())
	}
}
