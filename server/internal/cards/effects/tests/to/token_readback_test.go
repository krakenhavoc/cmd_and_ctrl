package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Create a token. Do something with it." when the creation asks first, so
// the tokens don't exist yet on the line after it (CR 608.2c). Two ways in,
// each run for every card below: Esix, Fractal Bloom's question before the
// first tokens of your turn, and the order of two token replacements
// (Chatterfang beside Parallel Lives, CR 616.1). The order is run twice, the
// second time on a table saved and restored while the question is open: what
// the rest of the text needs is then only what its tail or step carries.

const (
	trbEsix        = "9d22960b-babc-4cf3-b228-d32e13bc6014"
	trbChatterfang = "f15b3b76-d38a-48db-bb44-3296183c8641"
)

type trbTable struct {
	t       *testing.T
	g       *game.Game
	me, opp *game.Player
	golem   uuid.UUID
	door    string // "esix" or "order"
	saved   bool   // save and restore the table before the answer
	before  map[uuid.UUID]bool
}

// use makes g the table, after a restore too.
func (b *trbTable) use(g *game.Game) {
	b.g, b.me, b.opp = g, g.Seats[0], g.Seats[1]
}

// trbDoors runs `body` once for each way in, on a table in my main phase.
func trbDoors(t *testing.T, body func(b *trbTable)) {
	trbDoorsOn(t, func(t *testing.T) *game.Game { return effectstest.NewCatalogGame(t) }, body)
}

func trbDoorsOn(t *testing.T, table func(t *testing.T) *game.Game, body func(b *trbTable)) {
	for _, d := range []struct {
		name, door string
		saved      bool
	}{{"esix", "esix", false}, {"order", "order", false}, {"order, saved", "order", true}} {
		t.Run(d.name, func(t *testing.T) {
			b := &trbTable{t: t, door: d.door, saved: d.saved}
			b.use(table(t))
			effectstest.AdvanceToMain(t, b.g)
			b.golem = effectstest.PlainGolem(b.g, b.me.ID)
			body(b)
		})
	}
}

// open puts the door's permanents down, and remembers the tokens there now.
func (b *trbTable) open() {
	b.t.Helper()
	if b.door == "esix" {
		effectstest.PushCatalogPermanent(b.g, b.me.ID, "Esix, Fractal Bloom", "Legendary Creature — Fractal", trbEsix, false)
	} else {
		effectstest.PushCatalogPermanent(b.g, b.me.ID, "Chatterfang, Squirrel General", "Legendary Creature — Squirrel Warrior", trbChatterfang, false)
		effectstest.PushTokenReplacementCard(b.g, effectstest.ParallelLivesOracle, "Parallel Lives", "Enchantment", b.me.ID)
	}
	b.before = map[uuid.UUID]bool{}
	b.g.ReadSnapshot(func() {
		for _, c := range b.g.Battlefield.Cards {
			b.before[c.InstanceID] = true
		}
	})
}

// answer passes priority until the door's question opens, and answers it.
func (b *trbTable) answer() {
	b.t.Helper()
	effectstest.PassPriorityUntilChoice(b.t, b.g)
	b.answerOpen()
}

// answerOpen answers the door's question, which is open.
func (b *trbTable) answerOpen() {
	b.t.Helper()
	if b.saved {
		b.use(effectstest.RestoreThroughJSON(b.t, b.g))
	}
	if b.door == "esix" {
		p := effectstest.CopyPrompt(b.g)
		if p == nil {
			b.t.Fatal("Esix did not ask")
		}
		if err := b.g.ResolveCopyTarget(p.ID, b.me.ID, b.golem); err != nil {
			b.t.Fatalf("ResolveCopyTarget: %v", err)
		}
		return
	}
	effectstest.AnswerTheOrderingPrompt(b.t, b.g)
}

// made is the tokens created since open, Chatterfang's Squirrels left out:
// what the door makes of one token is one Golem copy or two of the printed.
func (b *trbTable) made(want int) []uuid.UUID {
	b.t.Helper()
	var out []uuid.UUID
	b.g.ReadSnapshot(func() {
		for _, c := range b.g.Battlefield.Cards {
			if c.IsToken() && !b.before[c.InstanceID] && c.Name != "Squirrel" && c.Controller == b.me.ID {
				out = append(out, c.InstanceID)
			}
		}
	})
	if b.door == "order" {
		want *= 2
	}
	if len(out) != want {
		b.t.Fatalf("%d tokens, want %d", len(out), want)
	}
	return out
}

// settle resolves the stack. Nothing may be left to ask: a second creation
// still waiting for its order is a clause that ran too early.
func (b *trbTable) settle() {
	b.t.Helper()
	effectstest.B21SettleStack(b.t, b.g)
	for _, c := range b.g.PendingChoices {
		b.t.Fatalf("still asking after the stack is empty: %s (%s)", c.Reason, c.Kind)
	}
}

func (b *trbTable) cast(name, typeLine, oracle string) {
	b.t.Helper()
	effectstest.CastCatalogSpell(b.t, b.g, name, typeLine, oracle, nil)
	b.answer()
	b.settle()
}

func (b *trbTable) goneAfterEndStep(ids []uuid.UUID) {
	b.t.Helper()
	effectstest.AdvanceToEndStep(b.t, b.g)
	b.settle()
	for _, id := range ids {
		if b.g.Battlefield.Contains(id) {
			b.t.Error("a token stayed after the next end step")
		}
	}
}

func TestReadbackGiantbaitingExilesItsToken(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("Giantbaiting", "Sorcery", "894a220b-1372-4a76-b38f-bf0d7001af41")
		b.goneAfterEndStep(b.made(1))
	})
}

func TestReadbackMatchTheOddsPutsItsCounters(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.B12Creature(b.g, b.opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		effectstest.B12Creature(b.g, b.opp.ID, "Their Other Bear", "Creature — Bear", 2, 2)
		b.open()
		b.cast("Match the Odds", "Sorcery — Lesson", "797d8776-9dcf-45b1-8c5e-1d025f916773")
		for _, id := range b.made(1) {
			if n := effectstest.PlusOnes(b.g, id); n != 2 {
				b.t.Errorf("%d counters, want 2", n)
			}
		}
	})
}

func TestReadbackHarriedDashGivesHaste(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("Harried Dash", "Sorcery — Adventure", "5ff9d055-c7e4-4015-8403-9801516a2605#1")
		for _, id := range b.made(1) {
			if !effectstest.EffectiveAbilitiesContain(b.t, b.g, id, "haste") {
				b.t.Error("a token has no haste")
			}
		}
	})
}

func TestReadbackEzurisPredationFights(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		bear := effectstest.B12Creature(b.g, b.opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		other := effectstest.B12Creature(b.g, b.opp.ID, "Their Other Bear", "Creature — Bear", 2, 2)
		b.open()
		b.cast("Ezuri's Predation", "Sorcery", effectstest.B10EzurisPredationOracle)
		if b.g.Battlefield.Contains(bear) || b.g.Battlefield.Contains(other) {
			b.t.Error("a token did not fight its creature")
		}
		if b.door == "order" && len(b.made(2)) != 4 {
			b.t.Error("want four Beasts")
		}
	})
}

func TestReadbackSwarmyardMassacreCountsItsSquirrels(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		bear := effectstest.B12Creature(b.g, b.opp.ID, "Their Bear", "Creature — Bear", 1, 1)
		rat := effectstest.B12Creature(b.g, b.opp.ID, "Their Giant", "Creature — Giant", 5, 5)
		if b.door == "esix" { // the copies are of a Rat, so they count
			b.golem = effectstest.B12Creature(b.g, b.me.ID, "My Rat", "Creature — Rat", 2, 2)
		}
		b.open()
		b.cast("Swarmyard Massacre", "Sorcery", "50e7ae38-2a66-4e32-bfb3-fefbae0caa61")
		if b.g.Battlefield.Contains(bear) {
			b.t.Error("the 1/1 lived")
		}
		if b.door == "esix" { // the Rat and its two copies
			if p, _ := effectstest.EffectivePTOf(t, b.g, rat); p != 2 {
				b.t.Errorf("the Giant's power is %d, want 2", p)
			}
		} else if b.g.Battlefield.Contains(rat) { // Chatterfang and eight Squirrels
			b.t.Error("the 5/5 lived through -9/-9")
		}
	})
}

func TestReadbackThrowShadeIsSacrificedAtYourEndStep(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("Throw Shade", "Sorcery", "6e529a01-adbe-49b7-a429-9b3e2894128a")
		b.goneAfterEndStep(b.made(1))
	})
}

func TestReadbackTheWarGamesGoadsYourWarriors(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("The War Games", "Enchantment — Saga", "d7cfe3a3-e8e6-446d-a855-46c845f657fa")
		for _, id := range b.made(3) {
			c, _ := effectstest.BattlefieldCard(b.g, id)
			if !c.Goaded() || !c.Tapped {
				b.t.Errorf("a token is goaded %v, tapped %v, want both", c.Goaded(), c.Tapped)
			}
		}
	})
}

func TestReadbackHeroicReinforcementsPumpsItsTokens(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("Heroic Reinforcements", "Sorcery", "c442e8b0-a0a4-4839-8049-125b91b15c99")
		want := 2
		if b.door == "esix" {
			want = 4
		}
		for _, id := range b.made(2) {
			if p, _ := effectstest.EffectivePTOf(b.t, b.g, id); p != want || !effectstest.HasKeywordOnBattlefield(b.t, b.g, id, "haste") {
				b.t.Errorf("a token has power %d, want %d and haste", p, want)
			}
		}
	})
}

func TestReadbackOcelotPrideCopiesTheNewCat(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		if b.door == "order" {
			b.t.Skip("the copies ask for the order again: a row of TestReadbackStepsWaitForTheOrder")
		}
		effectstest.PushPermanentForTest(b.g, b.me.ID, "Ocelot Pride", "b4ce2c8f-a19c-461e-8a2e-0ec2bd3ebca3", "Creature — Cat")
		effectstest.GrantBlessing(b.g, b.me)
		b.open()
		b.g.WithWriteLock(func() {
			if err := b.g.ChangePlayerLifeForEffect(uuid.Nil, b.me.ID, 1); err != nil {
				b.t.Fatal(err)
			}
		})
		effectstest.AdvanceToEndStepOf(b.t, b.g, 0)
		b.answer()
		b.settle()
		b.made(2) // the Cat (a Golem copy) and its copy
	})
}

func TestReadbackRashmiCountsTheNewTreasure(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		// Each door leaves two artifacts: the Golem and its copy, or the Golem
		// and two Treasures; so mana value 1 is always free and 2 only after.
		effectstest.B12Push(b.g, b.me.ID, "Rashmi and Ragavan", "Legendary Creature — Elf Monkey", "bdef246c-cf66-40a1-aae4-a591846e73ca", 2, 4)
		top := effectstest.SeedTopOfLibrary(b.opp, game.Card{Name: "Stolen Sorcery", TypeLine: "Sorcery", ManaCost: "{R}"})
		b.open()
		effectstest.CastCatalogSpell(b.t, b.g, "First Spell", "Sorcery", "", nil)
		effectstest.PickPlayerTarget(b.t, b.g, b.me.ID, b.opp.ID)
		b.answer()
		b.made(1)
		if !b.g.Exile.Contains(top) || effectstest.ResolutionCastOfferFor(b.g, b.me.ID) == nil {
			b.t.Error("the stolen card was not offered free")
		}
	})
}

func TestReadbackPhabinePumpsTheNewCitizens(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.B27Push(b.g, b.me.ID, "Phabine, Boss's Confidant", "Legendary Creature — Cat Advisor", "70697ad7-d4bb-4b63-b895-bbb69e9d04e1", "{3}{R}{G}{W}", 3, 6, "R", "G", "W")
		for i, p := range b.g.Seats {
			top := game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}
			if i%2 == 1 {
				top = game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, ManaCost: "{1}{G}"}
			}
			effectstest.SeedTopOfLibrary(p, top)
		}
		hand := b.me.Hand.Size()
		b.open()
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepBeginCombat)
		b.answer()
		b.settle()
		want := 3
		if b.door == "esix" {
			want = 5
		}
		for _, id := range b.made(2) {
			if p, _ := effectstest.EffectivePTOf(b.t, b.g, id); p != want {
				b.t.Errorf("a token has power %d, want %d", p, want)
			}
		}
		if b.me.Hand.Size() != hand+1 {
			b.t.Error("the draw is missing")
		}
	})
}

func TestReadbackLiberatedLivestockOffersAnAura(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		cow := effectstest.DskB1Creature(b.g, b.me.ID, "Liberated Livestock", "Creature — Cat Bird Ox", "d080cb03-b3e5-42e8-b289-2ce2151b4cb8", 4, 6)
		aura := effectstest.AhPacifism(b.me)
		b.open()
		effectstest.KillCreature(b.t, b.g, b.me.ID, cow)
		b.answer()
		ids := b.made(3)
		p := effectstest.LatestChooseCards(b.g, b.me.ID)
		if p == nil {
			b.t.Fatal("no Aura was offered")
		}
		if err := b.g.ResolveChooseCards(p.ID, b.me.ID, []uuid.UUID{aura}); err != nil {
			b.t.Fatal(err)
		}
		host := effectstest.AttachmentHostOf(b.t, b.g, aura)
		for _, id := range ids {
			if host == effectstest.CardRef(id) {
				return
			}
		}
		b.t.Errorf("the Aura enchants %v, want one of the new tokens", host)
	})
}

func TestReadbackElementalSpectacleCountsItsElementals(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.B27Push(b.g, b.me.ID, "Red Bear", "Creature — Bear", "", "{R}", 2, 2, "R")
		b.open()
		life := b.me.Life
		n := 0
		b.cast("Elemental Spectacle", "Sorcery", "dd963396-3f81-49ad-a68e-87b9764d7ac5")
		for _, c := range b.g.Battlefield.Cards {
			if c.Controller == b.me.ID && c.IsCreature() {
				n++
			}
		}
		if b.me.Life != life+n {
			b.t.Errorf("gained %d, want %d", b.me.Life-life, n)
		}
	})
}

// The wipe waits for the order: Parallel Lives is still there to double the
// Inklings when it is answered, and is destroyed after.
func TestReadbackBlotOutTheSkyMakesItsInklingsBeforeTheWipe(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		effectstest.CastXSpell(b.t, b.g, "Blot Out the Sky", "Sorcery", "ded78090-c6a1-4c9d-b7b9-b433b1d963b6", "{X}{W}{B}", 6, nil)
		b.answer()
		b.made(6)
		if effectstest.CountBattlefieldByName(b.g, "Parallel Lives") != 0 {
			b.t.Error("the wipe left Parallel Lives")
		}
	})
}

func TestReadbackChainersTormentsHorrorDealsXToYou(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.CastCatalogSpell(b.t, b.g, "Chainer's Torment", "Enchantment — Saga", "3c18113f-8d1e-4c63-a759-8cfc94e90876", nil)
		b.settle()
		b.nextMain()
		b.settle()
		b.g.WithWriteLock(func() { b.me.Life = 11 })
		b.nextMain()
		b.open()
		events := len(b.g.Events)
		b.answer()
		b.settle()
		// Half of 11, rounded up. With the order there are two Horrors, and
		// 12 damage is the game: count the sources, not the life.
		from := map[uuid.UUID]bool{}
		b.g.ReadSnapshot(func() {
			for _, ev := range b.g.Events[events:] {
				if ev.Kind == game.EventDealDamage && ev.Target == b.me.ID {
					from[ev.Source] = true
					if ev.Amount != 6 {
						b.t.Errorf("%d damage, want 6", ev.Amount)
					}
				}
			}
		})
		if b.door == "esix" && (len(from) != 1 || b.me.Life != 5) || b.door == "order" && len(from) < 2 {
			b.t.Errorf("%d tokens dealt damage, life %d", len(from), b.me.Life)
		}
	})
}

// nextMain is my next precombat main phase, a Saga's next chapter.
func (b *trbTable) nextMain() {
	b.t.Helper()
	effectstest.AdvanceToPrecombatMainOf(b.t, b.g, 0)
}

func TestReadbackForbiddenPeachOrchardGrowsTheWormByTheFoods(t *testing.T) {
	table := func(t *testing.T) *game.Game {
		g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: "2c8f3a32-6dc7-42e4-9a14-2ff376e157d0", Name: "Forbidden Peach Orchard", TypeLine: "Plane — Atlanta"})
		return g
	}
	trbDoorsOn(t, table, func(b *trbTable) {
		for i := 0; i < 3; i++ {
			effectstest.B12Permanent(b.g, b.opp.ID, "Food", "Token Artifact — Food")
		}
		b.open()
		b.g.WithWriteLock(func() {
			b.g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: b.me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
		})
		b.g.RunStateChecksForTest()
		b.answer()
		b.settle()
		for _, id := range b.made(1) {
			if n := effectstest.PlusOnes(b.g, id); n != 3 {
				b.t.Errorf("%d counters, want 3 (three Foods)", n)
			}
		}
	})
}

func TestReadbackFormOfTheSquirrelWatchesItsToken(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		b.open()
		b.cast("Form of the Squirrel", "Enchantment", "4cdea12f-f221-4afa-9a41-21007bbbacc8")
		var linked uuid.UUID
		b.g.ReadSnapshot(func() {
			for _, c := range b.g.Battlefield.Cards {
				if c.Name == "Form of the Squirrel" {
					linked = c.LinkedPermanent.ID
				}
			}
		})
		c, ok := effectstest.BattlefieldCard(b.g, linked)
		if !ok || !c.IsToken() || b.before[linked] {
			b.t.Fatal("the enchantment is not linked to a token it made")
		}
		b.g.WithWriteLock(func() {
			if err := b.g.DestroyPermanentForEffect(linked); err != nil {
				b.t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(b.t, b.g)
		if !b.me.Eliminated {
			b.t.Error("the controller did not lose when the token left")
		}
	})
}

func TestReadbackFrontlineHeroismCopiesTheSpellForTheSoldier(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.PushCatalogPermanent(b.g, b.me.ID, "Frontline Heroism", "Enchantment", "4c340b82-22e1-445a-b236-82471b442031", false)
		bear := effectstest.B12Creature(b.g, b.me.ID, "Bear", "Creature — Bear", 2, 2)
		b.open()
		effectstest.CastCatalogSpell(b.t, b.g, "Brute Force", "Instant", "9880ba09-d5b8-4675-bfb4-2161d86d2d41", effectstest.B16TargetCard(bear))
		b.answer()
		b.settle()
		if p, _ := effectstest.EffectivePTOf(b.t, b.g, bear); p != 5 {
			b.t.Errorf("the Bear's power is %d, want 5", p)
		}
		boosted := 0
		for _, id := range b.made(1) {
			if p, _ := effectstest.EffectivePTOf(b.t, b.g, id); p == 4 || p == 6 { // a Soldier, or a Golem copy
				boosted++
			}
		}
		if boosted != 1 {
			b.t.Errorf("%d new tokens got the copy's +3/+3, want 1", boosted)
		}
	})
}

func TestReadbackIrohTeaMasterGrowsTheAlly(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		effectstest.B12Push(b.g, b.me.ID, "Iroh, Tea Master", "Legendary Creature — Human Citizen Ally", "87adda41-113b-4126-8978-25a258b31bdd", 2, 2)
		effectstest.PushBattlefieldCardWithTimestamp(b.g, game.Card{InstanceID: uuid.New(), Name: "Lent Relic", TypeLine: "Artifact", Owner: b.me.ID, Controller: b.opp.ID})
		gift := effectstest.B12Permanent(b.g, b.me.ID, "Old Relic", "Artifact")
		b.open()
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepBeginCombat)
		for i, ref := range []game.TargetRef{{Kind: game.TargetPlayer, ID: b.opp.ID}, {Kind: game.TargetCard, ID: gift, Slot: 1}} {
			effectstest.PassPriorityUntilChoice(b.t, b.g)
			pick := effectstest.LatestPickTarget(b.g, b.me.ID)
			if pick == nil {
				b.t.Fatalf("no target prompt %d", i)
			}
			if err := b.g.ResolvePickTargets(pick.ID, b.me.ID, []game.TargetRef{ref}); err != nil {
				b.t.Fatal(err)
			}
		}
		effectstest.PassPriorityUntilChoice(b.t, b.g)
		effectstest.AnswerMayChoice(b.t, b.g, b.me.ID, true)
		b.answer()
		b.settle()
		for _, id := range b.made(1) {
			if n := effectstest.PlusOnes(b.g, id); n != 2 {
				b.t.Errorf("%d counters, want 2 (two permanents of mine an opponent controls)", n)
			}
		}
	})
}

func TestReadbackPirkNamesTheSpacecraft(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		pirk := effectstest.PushCatalogHandCard(b.me, "Pirk, Heroic Captain", "Legendary Creature — Human Pilot", "e8e2cd4d-c0b0-4a4f-bbc9-2d51c99ed5b7")
		b.open()
		if err := b.g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: b.me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, pirk); err != nil {
			b.t.Fatal(err)
		}
		b.before[pirk] = true
		b.answer()
		for i := 0; effectstest.LatestOptionPickFor(b.g, b.me.ID) != nil; i++ {
			if i > 8 {
				b.t.Fatal("the naming never ended")
			}
			effectstest.AnswerOptionPick(b.t, b.g, b.me.ID, 0)
		}
		b.settle()
		names := map[string]bool{}
		for _, id := range b.made(1) {
			c := effectstest.LayeredCard(b.t, b.g, id)
			if name := c.Effective().Name; !strings.HasPrefix(name, "Spacecraft ") || names[name] {
				b.t.Errorf("a token is named %q, want a new Spacecraft name of its own", name)
			} else {
				names[name] = true
			}
		}
	})
}

// trbPool is the catalog Stonehewer Giant Avatar draws from.
type trbPool struct{ card game.Card }

func (p trbPool) CatalogCardFacts() []game.CatalogCardFacts {
	return []game.CatalogCardFacts{game.FactsOfCatalogCard(p.card)}
}

func (p trbPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	return p.card, oracleID == p.card.OracleID
}

func TestReadbackStonehewerAttachesTheEquipment(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		blade := game.Card{Name: "Cheap Blade", TypeLine: "Artifact — Equipment", ManaCost: "{1}", OracleID: "trb-cheap-blade"}
		prev := game.CatalogCardPool
		game.CatalogCardPool = trbPool{blade}
		b.t.Cleanup(func() { game.CatalogCardPool = prev })
		effectstest.GiveVanguard(b.t, b.g, b.me, "c11d27dc-ce50-450d-8632-6c3665be2577", 1, -5)
		b.open()
		body := uuid.New()
		if err := effectstest.SocB19CastWithPool(b.g, b.me, game.Card{InstanceID: body, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}, "G", 3, game.CastSpellParams{}); err != nil {
			b.t.Fatal(err)
		}
		b.before[body] = true
		b.answer()
		b.settle()
		for _, id := range b.made(1) {
			// Esix made a Golem instead, which is no Equipment.
			if got, want := effectstest.AttachedToNow(b.t, b.g, id, body), b.door == "order"; got != want {
				b.t.Errorf("a token attached %v, want %v", got, want)
			}
		}
	})
}

func TestReadbackPushYourLuckGivesThePrizeToTheNewBear(t *testing.T) {
	trbDoors(t, func(b *trbTable) {
		deck := effectstest.AttractionCard(b.me.ID, "Filler Attraction", "", 1)
		luck := effectstest.AttractionCard(b.me.ID, "Push Your Luck", "04b0d194-4263-44e5-979d-40f793cc1ba0", effectstest.EveryNumber...)
		b.g.WithWriteLock(func() {
			b.me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: b.me.ID}
			b.me.AttractionDeck.PushTop(deck)
			b.g.Battlefield.PushTop(luck)
		})
		effectstest.SeedTopOfLibrary(b.me, game.Card{Name: "Seven", TypeLine: "Sorcery", ManaCost: "{7}"})
		b.open()
		effectstest.RollToVisit(b.t, b.g, b.me.ID) // the library is one card, so the reveal stops at 7
		b.answer()
		if b.door == "order" {
			pick := effectstest.LatestChooseCards(b.g, b.me.ID)
			if pick == nil || len(pick.ChooseCards) != 2 {
				b.t.Fatalf("the prize offers %+v, want the two new Teddy Bears", pick)
			}
			if err := b.g.ResolveChooseCards(pick.ID, b.me.ID, pick.ChooseCards[:1]); err != nil {
				b.t.Fatal(err)
			}
		}
		b.settle()
		grown := 0
		b.g.ReadSnapshot(func() {
			for _, c := range b.g.Battlefield.Cards {
				if c.Name == "Teddy Bear" && c.Counters[game.CounterPlusOne] == 5 {
					grown++
				}
			}
		})
		if want := map[string]int{"esix": 0, "order": 1}[b.door]; grown != want {
			b.t.Errorf("%d Teddy Bears got the prize, want %d", grown, want)
		}
		if b.g.Battlefield.Contains(luck.InstanceID) || !b.g.Battlefield.Contains(deck.InstanceID) {
			b.t.Error("the prize did not sacrifice Push Your Luck and open an Attraction")
		}
	})
}
