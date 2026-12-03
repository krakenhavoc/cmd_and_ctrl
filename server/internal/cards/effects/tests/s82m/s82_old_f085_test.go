package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP7 batch f085 (#6479): Alchemy Horizons: Baldur's Gate, the Ambergris
// and Gale cards, Arcane Archery, Favored Enemy and Mind Spike.

const (
	f085AmbDestruction = "e8700eb2-881c-45f7-8ff4-760cfa5edea5"
	f085AmbLaw         = "52f1db63-3954-4f57-b9ea-edb9fc8b207d"
	f085AmbProgress    = "f1bcc02f-c57e-4472-b3fa-9869a0a3e9f1"
	f085AmbTyranny     = "4b242289-b219-4eb1-b5d3-b92453091986"
	f085Archery        = "a9ff9370-ad4e-4363-ab46-7ec48eac9887"
	f085Favored        = "523fbd6b-4d35-40d0-837b-e2b09aa62023"
	f085GaleAbyssal    = "1c3105d2-21cf-47f1-a615-bb7a0d5e3d8d"
	f085GaleHoly       = "8f788db4-21a0-4bb2-a162-bb4efe8e4a13"
	f085GalePrimeval   = "01a83bd6-8c4f-4025-8f78-f5c4837c1a22"
	f085GaleTemporal   = "2807f9a9-34c2-4036-b726-312d2254ee7b"
	f085MindSpike      = "e4399600-cfa9-40ec-bb68-6ed207631a1d"
)

func TestF085EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f085AmbDestruction: "Ambergris, Agent of Destruction",
		f085AmbLaw:         "Ambergris, Agent of Law",
		f085AmbProgress:    "Ambergris, Agent of Progress",
		f085AmbTyranny:     "Ambergris, Agent of Tyranny",
		f085Archery:        "Arcane Archery",
		f085Favored:        "Favored Enemy",
		f085GaleAbyssal:    "Gale, Abyssal Conduit",
		f085GaleHoly:       "Gale, Holy Conduit",
		f085GalePrimeval:   "Gale, Primeval Conduit",
		f085GaleTemporal:   "Gale, Temporal Conduit",
		f085MindSpike:      "Mind Spike",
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

func f085Bolt(t *testing.T, g *game.Game, at uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: at}})
}

func f085Gale(g *game.Game, owner uuid.UUID, oracle, name string) uuid.UUID {
	return effectstest.B12Push(g, owner, name, "Legendary Creature — Human Wizard", oracle, 4, 5)
}

func TestF085GaleAbyssalDrainsEachOpponentForEachSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f085Gale(g, me.ID, f085GaleAbyssal, "Gale, Abyssal Conduit")
	effectstest.ToMain(t, g)
	before := effectstest.LifeOfOpponents(g)
	f085Bolt(t, g, g.Seats[1].ID)
	effectstest.PassPriorityAroundTable(t, g)
	after := effectstest.LifeOfOpponents(g)
	for i := range before {
		want := before[i] - 2
		if i == 0 {
			want -= 3
		}
		if after[i] != want {
			t.Errorf("opponent %d: life %d, want %d", i, after[i], want)
		}
	}
}

func TestF085GaleHolyMakesAFlyingPegasus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f085Gale(g, me.ID, f085GaleHoly, "Gale, Holy Conduit")
	effectstest.ToMain(t, g)
	f085Bolt(t, g, g.Seats[1].ID)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == "Pegasus" && c.Controller == me.ID && c.IsToken() {
				n++
			}
		}
	})
	if n != 1 {
		t.Errorf("%d Pegasus tokens, want 1", n)
	}
}

func TestF085GaleTemporalLoots(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f085Gale(g, me.ID, f085GaleTemporal, "Gale, Temporal Conduit")
	effectstest.ToMain(t, g)
	hand := me.Hand.Size()
	f085Bolt(t, g, g.Seats[1].ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d, want %d (the card is drawn before the discard is chosen)", got, hand+1)
	}
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("no discard prompt")
	}
}

func TestF085GalePrimevalPutsTwoCountersOnTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	gale := f085Gale(g, me.ID, f085GalePrimeval, "Gale, Primeval Conduit")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToMain(t, g)
	f085Bolt(t, g, g.Seats[1].ID)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.PickTriggerTarget(t, g, me.ID, bear)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 2 {
		t.Errorf("Bear has %d +1/+1 counters, want 2", n)
	}
	if n := effectstest.CountersOn(g, gale, game.CounterPlusOne); n != 0 {
		t.Errorf("Gale has %d counters, want 0", n)
	}
}

func f085Attack(t *testing.T, g *game.Game, me *game.Player, attacker uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

func f085Ambergris(g *game.Game, owner uuid.UUID, oracle, name string) uuid.UUID {
	return effectstest.B12Push(g, owner, name, "Legendary Creature — Dwarf Cleric", oracle, 4, 3)
}

func TestF085AmbergrisProgressDiscardsTheHandAndDrawsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	amb := f085Ambergris(g, me.ID, f085AmbProgress, "Ambergris, Agent of Progress")
	effectstest.AdvanceToMain(t, g)
	hand, yard := me.Hand.Size(), me.Graveyard.Size()
	if hand == 0 {
		t.Fatal("the test needs cards in hand")
	}
	f085Attack(t, g, me, amb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 3 {
		t.Errorf("hand %d, want 3", got)
	}
	if got := me.Graveyard.Size() - yard; got != hand {
		t.Errorf("discarded %d cards, want %d", got, hand)
	}
}

func TestF085AmbergrisProgressDeclineKeepsTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	amb := f085Ambergris(g, me.ID, f085AmbProgress, "Ambergris, Agent of Progress")
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	f085Attack(t, g, me, amb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d, want %d", got, hand)
	}
}

func TestF085AmbergrisDestructionDealsDamageForEachCardDiscardedThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := f085Ambergris(g, me.ID, f085AmbDestruction, "Ambergris, Agent of Destruction")
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	lives := effectstest.LifeOfOpponents(g)
	f085Attack(t, g, me, amb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	for i, l := range effectstest.LifeOfOpponents(g) {
		if l != lives[i]-hand {
			t.Errorf("opponent %d: life %d, want %d (the hand of %d was discarded)", i, l, lives[i]-hand, hand)
		}
	}
	_ = opp
}

func TestF085AmbergrisLawPumpsTheOtherCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	amb := f085Ambergris(g, me.ID, f085AmbLaw, "Ambergris, Agent of Law")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	f085Attack(t, g, me, amb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 2+hand || tough != 2+hand {
		t.Errorf("Bear is %d/%d, want %d/%d", p, tough, 2+hand, 2+hand)
	}
	if p := effectstest.EffectivePower(t, g, amb); p != 4 {
		t.Errorf("Ambergris itself got pumped: power %d", p)
	}
}

func TestF085AmbergrisTyrannyShrinksAnOpposingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	amb := f085Ambergris(g, me.ID, f085AmbTyranny, "Ambergris, Agent of Tyranny")
	theirs := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 9, 9)
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	f085Attack(t, g, me, amb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.PickTriggerTarget(t, g, me.ID, theirs)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p := effectstest.EffectivePower(t, g, theirs); p != 9-hand {
		t.Errorf("Their Ogre has power %d, want %d", p, 9-hand)
	}
}

func TestF085ArcaneArcheryPumpsAndLeavesABoonForTheNextCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Arcane Archery", "Instant", f085Archery,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("Bear is %d/%d, want 5/5", p, tough)
	}
	for _, kw := range []string{"reach", "trample"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, kw) {
			t.Errorf("Bear did not gain %s", kw)
		}
	}
	first := effectstest.AvB1Cast(t, g, me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, kind := range []string{game.CounterPlusOne, game.CounterReach, game.CounterTrample} {
		if n := effectstest.CountersOn(g, first, kind); n != 1 {
			t.Errorf("first creature has %d %s counters, want 1", n, kind)
		}
	}
	second := effectstest.AvB1Cast(t, g, me, game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}", Power: 3, Toughness: 3}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, second, game.CounterPlusOne); n != 0 {
		t.Errorf("the boon was not one-time: second creature has %d counters", n)
	}
}

func f085SeedHand(p *game.Player, cards ...game.Card) []uuid.UUID {
	p.Hand.Cards = nil
	var ids []uuid.UUID
	for _, c := range cards {
		ids = append(ids, effectstest.PutInHand(p, c))
	}
	return ids
}

func TestF085MindSpikeTakesANoncreatureNonlandCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := f085SeedHand(opp,
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Shock", TypeLine: "Instant"})
	effectstest.AdvanceToMain(t, g)
	life, hand := me.Life, me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Mind Spike", "Sorcery", f085MindSpike, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.OpenVariant(t, g)
	if len(prompt.DiscardOptions) != 1 || prompt.DiscardOptions[0] != ids[2] {
		t.Fatalf("offered %v, want only the Shock", prompt.DiscardOptions)
	}
	if err := g.ResolvePendingChoice(prompt.ID, me.ID, []uuid.UUID{ids[2]}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(ids[2]) {
		t.Error("Shock is still in their hand")
	}
	if !opp.Hand.Contains(ids[0]) || !opp.Hand.Contains(ids[1]) {
		t.Error("a creature or land card was discarded")
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d, want %d (no card drawn when one was revealed)", got, hand)
	}
}

func TestF085MindSpikeDrawsWhenNothingWasRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f085SeedHand(opp,
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.AdvanceToMain(t, g)
	life, hand := me.Life, me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Mind Spike", "Sorcery", f085MindSpike, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 2 {
		t.Errorf("their hand is %d cards, want 2", opp.Hand.Size())
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d, want %d (a card was drawn)", got, hand+1)
	}
}

func f085OpponentLibrary(p *game.Player, types ...string) {
	for i, tl := range types {
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library " + string(rune('A'+i)), TypeLine: tl, Owner: p.ID, Controller: p.ID})
	}
}

func TestF085FavoredEnemyNotesTheTypeAndCountsItsDeaths(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f085OpponentLibrary(opp, "Creature — Elf", "Creature — Goblin", "Creature — Goblin", "Creature — Goblin Shaman")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	goblin := effectstest.B12Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1)
	elf := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.AdvanceToMain(t, g)
	enemy := effectstest.AvB1Cast(t, g, me, game.Card{Name: "Favored Enemy", TypeLine: "Enchantment", ManaCost: "{G}", OracleID: f085Favored}, game.CastSpellParams{})
	for i := 0; i < 8; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestOptionPickFor(g, me.ID) != nil {
			effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
		} else if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
			if strings.Contains(pick.Reason, "don't control") {
				effectstest.PickTriggerTarget(t, g, me.ID, goblin)
			} else {
				effectstest.PickTriggerTarget(t, g, me.ID, bear)
			}
		}
	}
	g.ReadSnapshot(func() {
		if v, ok := g.PrefixedNoteForEffect(enemy, "most prevalent creature type: "); !ok || v != "Goblin" {
			t.Errorf("noted %q (%v), want Goblin", v, ok)
		}
	})
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("Bear has %d +1/+1 counters, want 1 (the Goblin it fought died)", n)
	}
	_ = elf
}
