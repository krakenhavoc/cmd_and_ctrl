package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	afrB07Trelasarra  = "cd10ebc9-9f6c-4da2-9a86-263902002ebc"
	afrB07Unicorn     = "be030639-cbc9-416b-b0ca-1a76439791d8"
	afrB07Roper       = "61f3e964-6bea-4543-992e-3e36404bf628"
	afrB07Bulette     = "4e690b82-9877-41f2-9dcd-cffdb6e3cd64"
	afrB07Shessra     = "fb29737c-2dfa-4139-988b-29dc8b829c08"
	afrB07DeathPriest = "af231505-bd2e-4499-9fd5-f761dde2ecef"
	afrB07Swarming    = "93ab7462-ceef-4bc7-a9fe-8af8ceb78e1c"
	afrB07PurpleWorm  = "179cc807-5150-4513-88b2-73cb05009b7d"
	afrB07Wanderer    = "614feadd-b74f-4d9c-a0a3-3a63724956af"
	afrB07Ebondeath   = "1a6fce11-e77c-41f1-9ff7-9a93b18071db"
	afrB07Book        = "046add85-952f-46ac-974a-463d2a7d3fd4"
	afrB07Wight       = "0a07a676-890f-49a2-9a2d-17d7b1dc6868"
)

func TestAfrB07EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		afrB07Trelasarra:  "Trelasarra, Moon Dancer",
		afrB07Unicorn:     "Celestial Unicorn",
		afrB07Roper:       "Lurking Roper",
		afrB07Bulette:     "Bulette",
		afrB07Shessra:     "Shessra, Death's Whisper",
		afrB07DeathPriest: "Death-Priest of Myrkul",
		afrB07Swarming:    "Skeletal Swarming",
		afrB07PurpleWorm:  "Purple Worm",
		afrB07Wanderer:    "Grim Wanderer",
		afrB07Ebondeath:   "Ebondeath, Dracolich",
		afrB07Book:        "The Book of Exalted Deeds",
		afrB07Wight:       "Wight",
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

func TestAfrB07LifeGainGrowsUnicornOncePerGain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	unicorn := effectstest.B12Push(g, me.ID, "Celestial Unicorn", "Creature — Unicorn", afrB07Unicorn, 3, 2)
	effectstest.AfrB07Gain(g, opp, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PlusOnes(g, unicorn) != 0 {
		t.Fatal("an opponent's life gain is not yours")
	}
	effectstest.AfrB07Gain(g, me, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, unicorn); got != 1 {
		t.Errorf("Celestial Unicorn has %d counters after one 3-life gain, want 1", got)
	}
}

func TestAfrB07LifeGainGrowsTrelasarraAndScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	trel := effectstest.B12Push(g, me.ID, "Trelasarra, Moon Dancer", "Legendary Creature — Elf Cleric", afrB07Trelasarra, 2, 2)
	effectstest.AfrB07Gain(g, me, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, trel); got != 1 {
		t.Errorf("Trelasarra has %d counters after one 3-life gain, want 1", got)
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) == nil {
		t.Error("Trelasarra's trigger did not scry 1")
	}
}

func TestAfrB07LurkingRoperUntapsOnLifeGainOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	roper := effectstest.B12Push(g, me.ID, "Lurking Roper", "Creature — Horror", afrB07Roper, 4, 5)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(roper) })
	effectstest.AfrB07Gain(g, opp, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, roper) {
		t.Fatal("an opponent's life gain untapped the Roper")
	}
	effectstest.AfrB07Gain(g, me, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, roper) {
		t.Error("gaining life did not untap the Roper")
	}
}

func TestAfrB07BuletteGrowsOnlyAfterADeath(t *testing.T) {
	for _, died := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		bul := effectstest.B12Push(g, me.ID, "Bulette", "Creature — Beast", afrB07Bulette, 3, 3)
		bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		if died {
			effectstest.KillCreature(t, g, opp.ID, bear)
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		want := 0
		if died {
			want = 1
		}
		if got := effectstest.PlusOnes(g, bul); got != want {
			t.Errorf("a creature died %v: %d counters, want %d", died, got, want)
		}
	}
}

func TestAfrB07ShessraEndStepPaysTwoLifeForACard(t *testing.T) {
	for _, died := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Shessra, Death's Whisper", "Legendary Creature — Human Elf Warlock", afrB07Shessra, 1, 3)
		bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		if died {
			effectstest.KillCreature(t, g, opp.ID, bear)
		}
		life, hand := me.Life, me.Hand.Size()
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if !died {
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.LatestConfirmFor(g, me.ID) != nil || me.Life != life || me.Hand.Size() != hand {
				t.Error("no creature died, yet Shessra asked or paid")
			}
			continue
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != life-2 || me.Hand.Size() != hand+1 {
			t.Errorf("life %d→%d, hand %d→%d; want -2 life, +1 card", life, me.Life, hand, me.Hand.Size())
		}
	}
}

// TestAfrB07ShessraAtOneLifeDoesNotAsk is #9025: at 1 life its controller
// can't pay 2 (CR 119.4), so the end step asks nothing and draws nothing.
func TestAfrB07ShessraAtOneLifeDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Shessra, Death's Whisper", "Legendary Creature — Human Elf Warlock", afrB07Shessra, 1, 3)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.KillCreature(t, g, opp.ID, bear)
	me.Life = 1
	hand := me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestConfirmFor(g, me.ID); c != nil {
		t.Fatalf("Shessra asked a payment its controller can't make: %q", c.Reason)
	}
	if me.Life != 1 || me.Hand.Size() != hand {
		t.Errorf("life %d, hand %d→%d; want 1 life and no card", me.Life, hand, me.Hand.Size())
	}
}

func TestAfrB07ShessraEntersMakesATargetCreatureBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastHoldCreature(t, g, "Shessra, Death's Whisper", "Legendary Creature — Human Elf Warlock", afrB07Shessra, 1, 3)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.MkmB1MustBlock(t, g, bear) {
		t.Error("the target has no blocks-if-able requirement")
	}
}

func TestAfrB07DeathPriestAnthemAndEndStepSkeleton(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Death-Priest of Myrkul", "Creature — Tiefling Cleric", afrB07DeathPriest, 2, 2)
	zombie := effectstest.B12Creature(g, me.ID, "Zed", "Creature — Zombie", 2, 2)
	vamp := effectstest.B12Creature(g, me.ID, "Vlad", "Creature — Vampire", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Zed", "Creature — Zombie", 2, 2)
	for id, want := range map[uuid.UUID]int{zombie: 3, vamp: 3, bear: 2, theirs: 2} {
		if got := effectstest.EffectivePower(t, g, id); got != want {
			t.Errorf("power %d, want %d", got, want)
		}
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{B}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Skeleton" && c.Controller == me.ID {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Skeleton tokens after paying {1}, want 1", n)
	}
}

func TestAfrB07SkeletalSwarmingBuffsSkeletonsAndMakesTappedTokens(t *testing.T) {
	for _, died := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Skeletal Swarming", "Enchantment", afrB07Swarming, 0, 0)
		s1 := effectstest.B12Creature(g, me.ID, "Skel A", "Creature — Skeleton", 1, 1)
		s2 := effectstest.B12Creature(g, me.ID, "Skel B", "Creature — Skeleton", 1, 1)
		effectstest.B12Creature(g, opp.ID, "Their Skel", "Creature — Skeleton", 1, 1)
		bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		if got := effectstest.EffectivePower(t, g, s1); got != 2 {
			t.Fatalf("a Skeleton with one other Skeleton has power %d, want 2", got)
		}
		effectstest.AssertKeywords(t, g, s2, "trample")
		g.WithWriteLock(func() { _ = g.TapTargetForEffect(s1); _ = g.TapTargetForEffect(s2) })
		effectstest.AdvanceToMain(t, g)
		if died {
			effectstest.KillCreature(t, g, opp.ID, bear)
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		tokens := 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Skeleton" && c.Controller == me.ID {
				tokens++
				if !c.Tapped {
					t.Error("the Skeleton token did not enter tapped")
				}
			}
		}
		want := 1
		if died {
			want = 2
		}
		if tokens != want {
			t.Errorf("a creature died %v: %d tokens, want %d", died, tokens, want)
		}
	}
}

func TestAfrB07PurpleWormCostsTwoLessAfterADeath(t *testing.T) {
	for _, died := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		worm := effectstest.TrekB13Card(g, me.Hand, me, "Purple Worm", "Creature — Worm", "{5}{G}{G}", afrB07PurpleWorm, 8, 7)
		bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		if died {
			effectstest.B27Kill(g, bear)
			g.RunStateChecksForTest()
		}
		err := effectstest.TrekB13Cast(t, g, me, worm, "{G}{G}{G}{G}{G}", game.CastSpellParams{})
		if died && err != nil {
			t.Errorf("a creature died, but five mana could not cast the Worm: %v", err)
		}
		if !died && err == nil {
			t.Error("five mana cast the Worm with no creature having died")
		}
	}
}

func TestAfrB07GrimWandererOnlyAfterADeath(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	w := effectstest.TrekB13Card(g, me.Hand, me, "Grim Wanderer", "Creature — Goblin Warlock", "{1}{B}", afrB07Wanderer, 5, 3)
	if err := effectstest.TrekB13Cast(t, g, me, w, "{B}{B}", game.CastSpellParams{}); err == nil {
		t.Fatal("cast with no creature having died")
	}
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, bear)
	g.RunStateChecksForTest()
	if err := effectstest.TrekB13Cast(t, g, me, w, "", game.CastSpellParams{}); err != nil {
		t.Fatalf("cast after a death: %v", err)
	}
}

func TestAfrB07EbondeathGraveyardCastIgnoresItsOwnName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	eb := effectstest.TrekB13Card(g, me.Graveyard, me, "Ebondeath, Dracolich", "Legendary Creature — Zombie Dragon", "{2}{B}{B}", afrB07Ebondeath, 5, 2)
	effectstest.FloatMana(t, g, me, "{B}{B}{B}{B}")
	if err := g.CastSpell(me.ID, eb, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err == nil {
		t.Fatal("cast from the graveyard with no creature having died")
	}
	copyOf := effectstest.B12Creature(g, opp.ID, "Ebondeath, Dracolich", "Legendary Creature — Zombie Dragon", 5, 2)
	effectstest.B27Kill(g, copyOf)
	g.RunStateChecksForTest()
	if err := g.CastSpell(me.ID, eb, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err == nil {
		t.Fatal("a creature named Ebondeath, Dracolich dying opened the graveyard")
	}
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, bear)
	g.RunStateChecksForTest()
	if err := g.CastSpell(me.ID, eb, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("cast after a Bear died: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, eb) {
		t.Error("Ebondeath did not enter tapped")
	}
}

func TestAfrB07WightReplacesADamagedCreatureWithATappedZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wight := effectstest.B12Push(g, me.ID, "Wight", "Creature — Zombie Soldier", afrB07Wight, 3, 2)
	hit := effectstest.B12Creature(g, opp.ID, "Hit Bear", "Creature — Bear", 2, 3)
	effectstest.DealDamageTo(t, g, wight, hit, 1)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(hit) })
	effectstest.PassPriorityAroundTable(t, g)
	zombies := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Zombie" && c.Controller == me.ID {
			zombies++
			if !c.Tapped {
				t.Error("the Zombie token did not enter tapped")
			}
		}
	}
	if zombies != 1 {
		t.Errorf("%d Zombie tokens, want 1", zombies)
	}
	if opp.Graveyard.Contains(hit) {
		t.Error("the dead creature card was not exiled")
	}
}

func TestAfrB07BookMakesAnAngelThenGrantsItCantLose(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	book := effectstest.B12Push(g, me.ID, "The Book of Exalted Deeds", "Legendary Artifact — Book", afrB07Book, 0, 0)
	effectstest.AfrB07Gain(g, me, 2)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	angels := func() (out []uuid.UUID) {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Angel" && c.Controller == me.ID {
				out = append(out, c.InstanceID)
			}
		}
		return
	}
	if len(angels()) != 0 {
		t.Fatal("two life gained made an Angel")
	}
	_ = book
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.B12Push(g2, me2.ID, "The Book of Exalted Deeds", "Legendary Artifact — Book", afrB07Book, 0, 0)
	effectstest.AfrB07Gain(g2, me2, 3)
	effectstest.AdvanceTo(t, g2, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g2)
	n := 0
	for _, c := range g2.Battlefield.Cards {
		if c.Name == "Angel" && c.Controller == me2.ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d Angels after gaining 3, want 1", n)
	}
	_ = opp
}

func TestAfrB07BookActivationGivesTheAngelTheGate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	book := effectstest.B12Push(g, me.ID, "The Book of Exalted Deeds", "Legendary Artifact — Book", afrB07Book, 0, 0)
	angel := effectstest.PushCatalogPermanent(g, me.ID, "Angel", "Creature — Angel", "", false)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{W}{W}{W}")
	effectstest.B16Activate(t, g, me.ID, book, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(angel), Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, angel, "enlightened"); got != 1 {
		t.Fatalf("%d enlightened counters, want 1", got)
	}
	if g.Battlefield.Contains(book) {
		t.Error("the Book was not exiled")
	}
	g.WithWriteLock(func() { me.Life = 0 })
	g.RunStateChecksForTest()
	if g.PlayerByIDForEffect(me.ID).Eliminated {
		t.Error("the Angel's controller lost at 0 life with the gate on the table")
	}
}
