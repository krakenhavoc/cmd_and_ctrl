package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_cards_test.go pins the S82 GAP7 f144 Contraption cards
// (#6479, seam S7-08): each test drives the printed event through the
// engine's assemble, crank and scrapheap (game/contraptions.go).

const (
	c2InciteInsight    = "3eb5dabf-1c38-4c79-b5df-aa52c97d2c3b"
	c2Jackknight       = "81025603-f62b-4635-bbf1-5814cc60d615"
	c2SteamfloggerOTM  = "657de352-940f-4201-9c65-5d127de95055"
	c2SteamfloggerBoss = "4d614c79-7934-4662-9ce1-22b57d5137f7"
	c2Accessories      = "fe6726a1-2aa9-492d-82f8-9e9b3125a991"
	c2Toastmaster      = "0812efc4-ae7b-474c-b385-55b5b73a811e"
	c2Aeronautics      = "e2266f74-56cc-469f-893b-6aedd63873bd"
	c2ArmsDepot        = "c084930c-ce06-4c6c-93bd-59e92372e3ae"
	c2AutoKey          = "7f7e3701-6d65-4dde-8fcd-ce43ccef19e5"
	c2BeeBeeGun        = "bf512ea8-c6e5-452f-a52b-e981a1bb2076"
)

// c2Contraption is a Contraption card owned by `owner`.
func c2Contraption(owner uuid.UUID, name, oracle string) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Artifact — Contraption",
		Owner: owner, Controller: owner, ContraptionBack: true,
	}
}

// c2GiveDeck gives `p` a Contraption deck of n filler Contraptions (the
// last one on top) and returns them.
func c2GiveDeck(g *game.Game, p *game.Player, n int) []game.Card {
	cards := make([]game.Card, n)
	for i := range cards {
		cards[i] = c2Contraption(p.ID, "Filler Contraption", "")
	}
	g.WithWriteLock(func() {
		p.ContraptionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: p.ID}
		for _, c := range cards {
			p.ContraptionDeck.PushTop(c)
		}
	})
	return cards
}

// c2PushContraption puts a Contraption onto the battlefield under its
// owner's control on sprocket s.
func c2PushContraption(g *game.Game, owner uuid.UUID, name, oracle string, s int) uuid.UUID {
	c := c2Contraption(owner, name, oracle)
	c.Sprocket = s
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// c2Answers are the scripted answers c2Settle gives, in order.
type c2Answers struct {
	sprockets []int
	cranks    [][]uuid.UUID
	targets   []game.TargetRef
}

// c2Settle answers the open questions from `a` and passes priority until
// the stack is empty. A question it has no answer for fails the test.
func c2Settle(t *testing.T, g *game.Game, a *c2Answers) {
	t.Helper()
	for i := 0; i < 256; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open != nil {
			var err error
			switch open.Kind {
			case game.PendingChoiceTriggerOrder:
				err = g.ResolveTriggerOrder(open.ID, open.Chooser, append([]uuid.UUID(nil), open.TriggerOrderIDs...))
			case game.PendingChoiceOptionPick:
				if len(a.sprockets) == 0 {
					t.Fatalf("unexpected option pick %v", open.PickOptions)
				}
				err = g.ResolveOptionPick(open.ID, open.Chooser, a.sprockets[0]-1)
				a.sprockets = a.sprockets[1:]
			case game.PendingChoiceChooseCards:
				if len(a.cranks) == 0 {
					t.Fatalf("unexpected choose_cards %v", open.ChooseCards)
				}
				err = g.ResolveChooseCards(open.ID, open.Chooser, a.cranks[0])
				a.cranks = a.cranks[1:]
			case game.PendingChoicePickTarget:
				if len(a.targets) == 0 {
					t.Fatalf("unexpected target pick %s", open.Kind)
				}
				err = g.ResolvePickTargets(open.ID, open.Chooser, []game.TargetRef{a.targets[0]})
				a.targets = a.targets[1:]
			default:
				t.Fatalf("unexpected %s", open.Kind)
			}
			if err != nil {
				t.Fatalf("answering %s: %v", open.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack did not settle")
}

// c2Assembled is the Contraptions `player` assembled since event `from`,
// with their sprockets.
func c2Assembled(g *game.Game, player uuid.UUID, from int) (ids []uuid.UUID, sprockets []int) {
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventContraptionAssembled && ev.Actor == player {
			ids = append(ids, ev.CardID)
			sprockets = append(sprockets, ev.Amount)
		}
	}
	return ids, sprockets
}

// --- assemble ------------------------------------------------------------

// Incite Insight assembles X, each onto the sprocket chosen for it, the
// top card first; X = 0 assembles nothing and asks nothing.
func TestInciteInsightAssemblesXContraptions(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	deck := c2GiveDeck(g, me, 4)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Incite Insight", TypeLine: "Sorcery", OracleID: c2InciteInsight, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	c2Settle(t, g, &c2Answers{sprockets: []int{1, 3}})
	ids, sprockets := c2Assembled(g, me.ID, before)
	if len(ids) != 2 || ids[0] != deck[3].InstanceID || ids[1] != deck[2].InstanceID || sprockets[0] != 1 || sprockets[1] != 3 {
		t.Fatalf("assembled %v on %v, want the top two on sprockets 1 and 3", ids, sprockets)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, ids[1]); c == nil || c.Sprocket != 3 || c.Controller != me.ID {
		t.Fatalf("the second Contraption is not on sprocket 3: %+v", c)
	}
	if n := len(me.ContraptionDeckCards()); n != 2 {
		t.Errorf("deck holds %d, want 2", n)
	}

	before = len(g.Events)
	id = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Incite Insight", TypeLine: "Sorcery", OracleID: c2InciteInsight, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 0}); err != nil {
		t.Fatalf("cast X=0: %v", err)
	}
	c2Settle(t, g, &c2Answers{})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 0 {
		t.Errorf("X = 0 assembled %v", ids)
	}
}

// Steamflogger of the Month assembles one per Contraption you control as
// its trigger resolves; with Steamflogger Boss, a Rigger's assemble is
// doubled.
func TestSteamfloggerOfTheMonthAssemblesPerContraption(t *testing.T) {
	for _, boss := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c2GiveDeck(g, me, 6)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		c2PushContraption(g, me.ID, "Old One", "", 1)
		c2PushContraption(g, me.ID, "Old Two", "", 2)
		if boss {
			effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Boss", "Creature — Goblin Rigger", c2SteamfloggerBoss, false)
		}
		before := len(g.Events)
		effectstest.CastAndResolveCreature(t, g, "Steamflogger of the Month", "Creature — Goblin Rigger", c2SteamfloggerOTM)
		want := 2
		if boss {
			want = 4
		}
		sprockets := make([]int, want)
		for i := range sprockets {
			sprockets[i] = i%3 + 1
		}
		c2Settle(t, g, &c2Answers{sprockets: sprockets})
		if ids, _ := c2Assembled(g, me.ID, before); len(ids) != want {
			t.Fatalf("boss %v: assembled %d, want %d", boss, len(ids), want)
		}
	}
}

// Aerial Toastmaster: {3}{W} and another artifact sacrificed assembles
// one, two with Steamflogger Boss; it can't sacrifice itself and can't be
// activated without the mana.
func TestAerialToastmasterAssemblesForASacrificedArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 4)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	tm := effectstest.PushCatalogPermanent(g, me.ID, "Aerial Toastmaster", "Artifact Creature — Cyborg Rigger", c2Toastmaster, false)
	fodder := c2PushContraption(g, me.ID, "Fodder", "", 1)
	effectstest.B06AddMana(me, "W", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{tm}}); err == nil {
		t.Fatal("sacrificed itself to its own ability")
	}
	before := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	c2Settle(t, g, &c2Answers{sprockets: []int{2}})
	if ids, s := c2Assembled(g, me.ID, before); len(ids) != 1 || s[0] != 2 {
		t.Fatalf("assembled %v on %v, want one on sprocket 2", ids, s)
	}
	if len(me.ScrapheapCards()) != 1 {
		t.Errorf("the sacrificed Contraption is not in the scrapheap: %v", me.ScrapheapCards())
	}
	other := effectstest.PushCatalogPermanent(g, me.ID, "Ornament", "Artifact", "", false)
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{other}}); err == nil {
		t.Fatal("activated with an empty pool")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Boss", "Creature — Goblin Rigger", c2SteamfloggerBoss, false)
	effectstest.B06AddMana(me, "W", "C", "C", "C")
	before = len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, tm, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{other}}); err != nil {
		t.Fatalf("activate with the Boss: %v", err)
	}
	c2Settle(t, g, &c2Answers{sprockets: []int{1, 3}})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 2 {
		t.Fatalf("with Steamflogger Boss assembled %d, want 2", len(ids))
	}
}

// Jackknight: another artifact entering puts a counter on it; an
// assembled Contraption also gives it lifelink until end of turn.
func TestJackknightGrowsAndGainsLifelinkFromAContraption(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	jk := effectstest.CastAndResolveCreature(t, g, "Jackknight", "Artifact Creature — Cyborg Knight", c2Jackknight)
	c2Settle(t, g, &c2Answers{})
	if c := effectstest.FindBattlefieldCardForTest(g, jk); c == nil || c.Counters[game.CounterPlusOne] != 0 {
		t.Fatalf("Jackknight counted its own entry: %+v", c)
	}
	effectstest.CastAndResolveCreature(t, g, "Aerial Toastmaster", "Artifact Creature — Cyborg Rigger", c2Toastmaster)
	c2Settle(t, g, &c2Answers{})
	c := effectstest.FindBattlefieldCardForTest(g, jk)
	if c == nil || c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("no counter for another artifact: %+v", c)
	}
	if effectstest.HasKeywordOnBattlefield(t, g, jk, "lifelink") {
		t.Fatal("lifelink from an artifact that is not a Contraption")
	}
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(me.ID, uuid.Nil, 1); err != nil {
			t.Fatal(err)
		}
	})
	c2Settle(t, g, &c2Answers{sprockets: []int{1}})
	c = effectstest.FindBattlefieldCardForTest(g, jk)
	if c == nil || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("no counter for the Contraption: %+v", c)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, jk, "lifelink") {
		t.Fatal("no lifelink for an assembled Contraption")
	}
}

// --- crank ---------------------------------------------------------------

// c2Cranked walks to the active player's precombat main phase with
// `contraption` on sprocket 1 and cranks it, answering its target with
// `target`.
func c2Cranked(t *testing.T, g *game.Game, me *game.Player, name, oracle string, target uuid.UUID) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	c2Settle(t, g, &c2Answers{cranks: [][]uuid.UUID{{id}}, targets: []game.TargetRef{effectstest.FrCard(target)}})
	return id
}

func c2PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	return effectstest.EffectivePTOf(t, g, id)
}

func c2IsArtifact(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	return slices.Contains(effectstest.EffectiveTypes(t, g, id), "Artifact")
}

func TestAccessoriesToMurderPumpsByYourCreatureCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "Bear Two", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "Bear Three", 2, 2)
	c2Cranked(t, g, me, "Accessories to Murder", c2Accessories, bear)
	if p, tough := c2PT(t, g, bear); p != 5 || tough != 2 {
		t.Fatalf("Bear is %d/%d, want 5/2", p, tough)
	}
}

func TestAppliedAeronauticsPumpsGivesFlyingAndMakesAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	c2Cranked(t, g, me, "Applied Aeronautics", c2Aeronautics, bear)
	if p, _ := c2PT(t, g, bear); p != 3 {
		t.Fatalf("power %d, want 3", p)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("no flying")
	}
	if !c2IsArtifact(t, g, bear) {
		t.Error("not an artifact")
	}
}

func TestArmsDepotPutsTwoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	c2Cranked(t, g, me, "Arms Depot", c2ArmsDepot, bear)
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("counters %+v, want two +1/+1", c)
	}
}

func TestAutoKeyMakesAnArtifactThatGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	c2Cranked(t, g, me, "Auto-Key", c2AutoKey, bear)
	if !c2IsArtifact(t, g, bear) {
		t.Fatal("not an artifact")
	}
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the granted ability: %v", err)
	}
	c2Settle(t, g, &c2Answers{})
	if me.Life != life+3 {
		t.Fatalf("life %d, want %d", me.Life, life+3)
	}
}

func TestBeeBeeGunGrantsAFight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 3, 3)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 2, 2)
	c2Cranked(t, g, me, "Bee-Bee Gun", c2BeeBeeGun, bear)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(foe)}); err == nil {
		t.Fatal("activated the granted fight without paying {2}")
	}
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(bear)}); err == nil {
		t.Fatal("the granted fight targeted the creature itself")
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTargets(foe)}); err != nil {
		t.Fatalf("activate the granted fight: %v", err)
	}
	c2Settle(t, g, &c2Answers{})
	if effectstest.FindBattlefieldCardForTest(g, foe) != nil {
		t.Fatal("the foe survived the fight")
	}
}

// A Contraption that is not cranked, or is on another sprocket, does not
// trigger.
func TestAnUncrankedContraptionDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	c2PushContraption(g, me.ID, "Arms Depot", c2ArmsDepot, 1)
	c2PushContraption(g, me.ID, "Arms Depot", c2ArmsDepot, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	c2Settle(t, g, &c2Answers{cranks: [][]uuid.UUID{nil}})
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || c.Counters[game.CounterPlusOne] != 0 {
		t.Fatalf("an uncranked Contraption put counters: %+v", c)
	}
}
