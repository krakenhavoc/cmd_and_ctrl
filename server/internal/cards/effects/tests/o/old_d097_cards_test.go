package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d097 (Time Spiral, #5596): Jedit's Dragoons, Jhoira's Timebug,
// Liege of the Pit, Lim-Dûl the Necromancer, Locket of Yesterdays, Magus of the
// Jar (its own test file), Magus of the Scroll, Mana Skimmer, Mishra, Artificer
// Prodigy and Moonlace.

const (
	d097Dragoons = "3f6df152-a0b9-441a-a8aa-8bb77f70d491"
	d097Timebug  = "afe11d79-1edd-4175-9cdd-11e475240e7a"
	d097Liege    = "fd775874-0182-46b1-8624-267bdc4e8075"
	d097LimDul   = "820052b3-d217-4b30-acc4-fa5af7465e9e"
	d097Locket   = "bfbfa8c1-5b03-40bb-8a4c-aedb768cb023"
	d097Scroll   = "992df446-75a1-4174-9fde-9a912d332172"
	d097Skimmer  = "713eba2e-d19d-4056-b224-f93857dbdafe"
	d097Mishra   = "b38adaac-3714-4348-9fec-cb2e2ad518b1"
	d097Moonlace = "52d4dc8a-2799-4b4e-9c20-f14bb75c2279"
)

func TestD097EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d097Dragoons: "Jedit's Dragoons", d097Timebug: "Jhoira's Timebug", d097Liege: "Liege of the Pit",
		d097LimDul: "Lim-Dûl the Necromancer", d097Locket: "Locket of Yesterdays", d097Scroll: "Magus of the Scroll",
		d097Skimmer: "Mana Skimmer", d097Mishra: "Mishra, Artificer Prodigy", d097Moonlace: "Moonlace",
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

func TestD097JeditsDragoonsGainsFourOnEnteringAndHasVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	effectstest.FillPool(me, 5)
	effectstest.FillPoolColored(me, "W", 1)
	id := effectstest.HandCardFull(me, "Jedit's Dragoons", "Creature — Cat Soldier", "{5}{W}", d097Dragoons, []string{"W"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d, want %d", me.Life, life+4)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "vigilance") {
		t.Error("no vigilance")
	}
}

func TestD097LiegeOfThePitEdictOrSevenDamage(t *testing.T) {
	t.Run("sacrifices another creature", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		liege := effectstest.BlbB1Push(g, me.ID, "Liege of the Pit", "Creature — Demon", d097Liege, 7, 7)
		snack := effectstest.PushVanillaCreature(g, me.ID, "Snack", 1, 1)
		me.Life = 40
		effectstest.BeginUpkeep(t, g, me.ID)
		effectstest.AnswerSacrifice(t, g, me.ID, snack)
		if g.Battlefield.Contains(snack) || !g.Battlefield.Contains(liege) || me.Life != 40 {
			t.Errorf("snack %v, liege %v, life %d", g.Battlefield.Contains(snack), g.Battlefield.Contains(liege), me.Life)
		}
	})
	t.Run("deals 7 to you with nothing to sacrifice", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		effectstest.BlbB1Push(g, me.ID, "Liege of the Pit", "Creature — Demon", d097Liege, 7, 7)
		me.Life = 40
		effectstest.BeginUpkeep(t, g, me.ID)
		if me.Life != 33 {
			t.Errorf("life = %d, want 33", me.Life)
		}
	})
}

func TestD097LiegeOfThePitHasMorph(t *testing.T) {
	spec, _ := effects.Lookup(d097Liege)
	found := false
	for _, ac := range spec.AlternativeCosts {
		if ac.FaceDown != nil && ac.FaceDown.FaceUpCost == "{B}{B}{B}{B}" {
			found = true
		}
	}
	if !found {
		t.Errorf("no morph {B}{B}{B}{B} alternative cost: %+v", spec.AlternativeCosts)
	}
}

func d097LimDulTable(t *testing.T) (g *game.Game, me *game.Player, victim uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.BlbB1Push(g, me.ID, "Lim-Dûl the Necromancer", "Legendary Creature — Human Wizard", d097LimDul, 4, 4)
	victim = effectstest.B12Creature(g, opp.ID, "Hill Giant", "Creature — Giant", 3, 3)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(victim) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, victim
}

func TestD097LimDulReturnsAnOpponentsCreatureAsAZombieWhenPaid(t *testing.T) {
	g, me, victim := d097LimDulTable(t)
	effectstest.FillPoolColored(me, "B", 2)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindTestCard(g, victim)
	if c == nil || !g.Battlefield.Contains(victim) {
		t.Fatal("the creature did not return to the battlefield")
	}
	if c.Controller != me.ID {
		t.Error("it returned under its old controller")
	}
	zombie := false
	for _, s := range effectstest.EffectiveSubtypes(t, g, victim) {
		if s == "Zombie" {
			zombie = true
		}
	}
	if !zombie {
		t.Error("the returned creature is not a Zombie")
	}
}

func TestD097LimDulDeclinedLeavesItInTheGraveyard(t *testing.T) {
	g, me, victim := d097LimDulTable(t)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the creature returned without payment")
	}
}

func TestD097LimDulIgnoresYourOwnCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.BlbB1Push(g, me.ID, "Lim-Dûl the Necromancer", "Legendary Creature — Human Wizard", d097LimDul, 4, 4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(mine) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("your own creature dying offered the payment")
	}
}

func TestD097LimDulRegeneratesOnlyZombies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	lim := effectstest.BlbB1Push(g, me.ID, "Lim-Dûl the Necromancer", "Legendary Creature — Human Wizard", d097LimDul, 4, 4)
	zombie := effectstest.B12Creature(g, me.ID, "Zed", "Creature — Zombie", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "B", 2)
	if err := effectstest.InvB1Activate(g, me.ID, lim, 0, game.TargetRef{Kind: game.TargetCard, ID: bear}); err == nil {
		t.Error("regenerated a non-Zombie")
	}
	if err := effectstest.InvB1Activate(g, me.ID, lim, 0, game.TargetRef{Kind: game.TargetCard, ID: zombie}); err != nil {
		t.Fatalf("regenerate a Zombie: %v", err)
	}
}

func TestD097LocketOfYesterdaysReducesBySameNamedGraveyardCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Locket of Yesterdays", "Artifact", d097Locket, false)
	effectstest.PushCatalogGraveyardCard(me, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.PushCatalogGraveyardCard(me, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.PushCatalogGraveyardCard(me, "Other", "Creature — Bear", "", 2, 2)
	// {1}{G}: two Grizzly Bears in the graveyard take away the generic {1} only.
	effectstest.FillPoolColored(me, "G", 1)
	id := effectstest.HandCardFull(me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "", []string{"G"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {G} alone with two same-named cards in the graveyard: %v", err)
	}
	// A differently named {1}{G} spell has one other card in the graveyard to match: not enough.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceToMain(t, g2)
	effectstest.PushCatalogPermanent(g2, me2.ID, "Locket of Yesterdays", "Artifact", d097Locket, false)
	effectstest.PushCatalogGraveyardCard(me2, "Other", "Creature — Bear", "", 2, 2)
	effectstest.FillPoolColored(me2, "G", 1)
	id2 := effectstest.HandCardFull(me2, "Grizzly Bears", "Creature — Bear", "{1}{G}", "", []string{"G"})
	if err := g2.CastSpell(me2.ID, id2, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a spell with no same-named card in the graveyard was discounted")
	}
}

func TestD097MagusOfTheScrollDamagesOnAMatchOnly(t *testing.T) {
	use := func(t *testing.T, name string, hand ...string) (before, after int) {
		t.Helper()
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		me.Hand.Cards = nil
		for _, n := range hand {
			effectstest.PushCatalogHandCard(me, n, "Sorcery", "")
		}
		scroll := effectstest.PushCatalogPermanent(g, me.ID, "Magus of the Scroll", "Creature — Human Wizard", d097Scroll, false)
		effectstest.FillPool(me, 3)
		before = opp.Life
		if err := effectstest.InvB1Activate(g, me.ID, scroll, 0, effectstest.PlayerTarget(opp.ID)); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		var prompt *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
				prompt = c
			}
		}
		if prompt == nil {
			t.Fatal("no card name prompt")
		}
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, name); err != nil {
			t.Fatalf("name: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		return before, opp.Life
	}
	if b, a := use(t, "Lone Card", "Lone Card"); a != b-2 {
		t.Errorf("a matching reveal: life %d → %d, want 2 damage", b, a)
	}
	if b, a := use(t, "Other Card", "Lone Card"); a != b {
		t.Errorf("a missing reveal: life %d → %d, want none", b, a)
	}
	if b, a := use(t, "Anything"); a != b {
		t.Errorf("an empty hand: life %d → %d, want none", b, a)
	}
}

func TestD097MagusOfTheScrollNeedsThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scroll := effectstest.PushCatalogPermanent(g, me.ID, "Magus of the Scroll", "Creature — Human Wizard", d097Scroll, false)
	effectstest.FillPool(me, 2)
	if err := effectstest.InvB1Activate(g, me.ID, scroll, 0, effectstest.PlayerTarget(opp.ID)); err == nil {
		t.Error("activated with only two mana")
	}
}

func TestD097ManaSkimmerTapsAndHoldsALandOfTheDamagedPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	skimmer := effectstest.BlbB1Push(g, me.ID, "Mana Skimmer", "Creature — Leech", d097Skimmer, 2, 2)
	land := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.EmitNoncombatDamage(g, skimmer, opp.ID, 2)
	effectstest.AnswerTriggerTargets(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindTestCard(g, land); c == nil || !c.Tapped {
		t.Error("the land was not tapped")
	}
	if c := effectstest.FindTestCard(g, mine); c == nil || c.Tapped {
		t.Error("your own land was tapped")
	}
}

func TestD097MishraFindsTheSameNamedArtifactWhereverItIs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.BlbB1Push(g, me.ID, "Mishra, Artificer Prodigy", "Legendary Creature — Human Artificer", d097Mishra, 4, 4)
	in := effectstest.PushCatalogGraveyardCard(me, "Sol Ring", "Artifact", "", 0, 0)
	effectstest.FillPool(me, 1)
	cast := effectstest.HandCardFull(me, "Sol Ring", "Artifact", "{1}", "", nil)
	if err := g.CastSpell(me.ID, cast, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchZones(t, g, me.ID, game.SearchZoneGraveyard)
	effectstest.AnswerSearchByID(t, g, me.ID, in)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(in) {
		t.Error("the graveyard copy did not enter the battlefield")
	}
}

func TestD097MoonlaceMakesAPermanentColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	target := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Hill Giant", TypeLine: "Creature — Giant", Colors: []string{"R"},
		Power: 3, Toughness: 3, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.FillPoolColored(me, "U", 1)
	id := effectstest.HandCardFull(me, "Moonlace", "Instant", "{U}", d097Moonlace, []string{"U"})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindTestCard(g, target)
	if c == nil || len(c.Effective().Colors) != 0 {
		t.Errorf("colors %v, want none", c.Effective().Colors)
	}
	// Indefinite: still colorless after the turn ends.
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindTestCard(g, target); c == nil || len(c.Effective().Colors) != 0 {
		t.Error("the effect ended with the turn")
	}
}

func TestD097JhoirasTimebugMovesATimeCounter(t *testing.T) {
	for _, tc := range []struct {
		pick, want int
	}{{1, 2}, {2, 4}, {0, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		bug := effectstest.PushCatalogPermanent(g, me.ID, "Jhoira's Timebug", "Artifact Creature — Insect", d097Timebug, false)
		thing := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Clock", TypeLine: "Artifact", Counters: map[string]int{game.CounterTime: 3},
			Owner: me.ID, Controller: me.ID,
		})
		if err := effectstest.InvB1Activate(g, me.ID, bug, 0, game.TargetRef{Kind: game.TargetCard, ID: thing}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		var prompt *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == me.ID {
				prompt = c
			}
		}
		if prompt == nil {
			t.Fatal("no prompt")
		}
		if err := g.ResolveOptionPick(prompt.ID, me.ID, tc.pick); err != nil {
			t.Fatalf("pick: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.FindTestCard(g, thing).Counters[game.CounterTime]; got != tc.want {
			t.Errorf("pick %d: %d time counters, want %d", tc.pick, got, tc.want)
		}
	}
}

func TestD097JhoirasTimebugCannotTargetAnOpponentsPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bug := effectstest.PushCatalogPermanent(g, me.ID, "Jhoira's Timebug", "Artifact Creature — Insect", d097Timebug, false)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if err := effectstest.InvB1Activate(g, me.ID, bug, 0, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err == nil {
		t.Error("targeted an opponent's permanent")
	}
}
