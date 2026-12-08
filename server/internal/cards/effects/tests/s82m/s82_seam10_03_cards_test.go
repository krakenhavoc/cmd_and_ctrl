package testss82m

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-03 (#6479): commanders III.

const (
	seam1003Jimothy   = "80811b65-6476-49d0-8aea-37c4af3de537"
	seam1003Companion = "83e89b97-c83f-4db8-8940-d8b533fe2391"
	seam1003Agent     = "56ea497a-8b8e-49b3-af3e-ac4c99a9e7c1"
	seam1003Barce     = "2991efc4-1ee5-4b9d-a006-e8ebb3d6768a"
	seam1003Shadows   = "2874b19b-8b22-48a2-a410-f7a29f8f738b"
)

func TestSeam1003CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		seam1003Jimothy:   "The Tale of Jimothy",
		seam1003Companion: "The Companion of the Wilds",
		seam1003Agent:     "Disguise Agent",
		seam1003Shadows:   "Command From the Shadows",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- The Tale of Jimothy ------------------------------------------------------

// seam1003Jimothys is every Jimothy token on the battlefield.
func seam1003Jimothys(g *game.Game) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Jimothy" && c.IsToken() {
				out = append(out, c)
			}
		}
	})
	return out
}

func seam1003TaleCard(owner uuid.UUID, commander bool) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "The Tale of Jimothy", TypeLine: "Enchantment — Saga",
		ManaCost: "{B}{G}", OracleID: seam1003Jimothy, Owner: owner, Controller: owner,
		IsCommander: commander,
	}
}

func TestSeam1003TaleCastAsYourCommanderMakesJimothyACommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(me.ID, true)
	me.Command.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast The Tale of Jimothy from the command zone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	jim := jims[0]
	if !jim.IsCommander {
		t.Fatal("Jimothy is not a commander, though the Tale is its controller's commander")
	}
	if !jim.HasSupertype("Legendary") || jim.Power != 2 || jim.Toughness != 1 {
		t.Errorf("Jimothy = %q %d/%d, want a legendary 2/1", jim.TypeLine, jim.Power, jim.Toughness)
	}
	// Its combat damage is commander damage (CR 903.10a).
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == jim.InstanceID {
				g.Battlefield.Cards[i].SummonedThisTurn = false
				g.Battlefield.Cards[i].EnteredBattlefieldAt = 0
			}
		}
	})
	effectstest.AttackWith(t, g, opp.ID, jim.InstanceID)
	g.ReadSnapshot(func() {
		if got := opp.CommanderDamage[jim.InstanceID]; got != 2 {
			t.Errorf("commander damage from Jimothy = %d, want 2", got)
		}
	})
}

func TestSeam1003TaleThatIsNotACommanderMakesAnOrdinaryJimothy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tale := seam1003TaleCard(me.ID, false)
	me.Hand.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast The Tale of Jimothy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	if jims[0].IsCommander {
		t.Error("Jimothy is a commander, though the Tale is not one")
	}
}

// A Tale an opponent controls is not that player's commander, so the
// Jimothy they create is not one either.
func TestSeam1003StolenTaleMakesAnOrdinaryJimothy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(opp.ID, true)
	tale.Controller = me.ID
	g.Battlefield.PushTop(tale)
	g.WithWriteLock(func() {
		item := &game.StackItem{SourceCardID: tale.InstanceID, Controller: me.ID}
		spec, _ := effects.Lookup(seam1003Jimothy)
		if err := spec.Triggered[0].Effect(g, item); err != nil {
			t.Fatalf("chapter I: %v", err)
		}
	})
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	if jims[0].IsCommander {
		t.Error("the stolen Tale's Jimothy is a commander")
	}
}

// Jimothy grows once per card put into its controller's graveyard from
// their library, and not for another player's.
func TestSeam1003JimothyGrowsPerCardMilled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tale := seam1003TaleCard(me.ID, false)
	me.Hand.PushTop(tale)
	effectstest.ToMainForCost(t, g)
	if err := g.CastSpell(me.ID, tale.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	jims := seam1003Jimothys(g)
	if len(jims) != 1 {
		t.Fatalf("Jimothy tokens = %d, want 1", len(jims))
	}
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	}
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 2); err != nil {
			t.Fatalf("mill: %v", err)
		}
		if err := g.MillNForEffect(opp.ID, 3); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == jims[0].InstanceID {
				if got := c.Counters[game.CounterPlusOne]; got != 2 {
					t.Errorf("+1/+1 counters on Jimothy = %d, want 2", got)
				}
			}
		}
	})
}

// --- The Companion of the Wilds ----------------------------------------------

// seam1003CompanionGame seats two players, seat 0 with The Companion of
// the Wilds as its revealed companion (or, with asSideboard, merely in its
// sideboard), and stops in seat 0's precombat main phase with `mana`
// colourless mana in its pool.
func seam1003CompanionGame(t *testing.T, mana int, asSideboard bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	var compID uuid.UUID
	for i, name := range []string{"P1", "P2"} {
		deck := []game.Card{{
			InstanceID: uuid.New(), Name: "Test Commander " + name, TypeLine: "Legendary Creature — Test",
			Power: 3, Toughness: 3, IsCommander: true,
		}}
		for range 11 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		if i == 0 {
			compID = uuid.New()
			deck = append(deck, game.Card{
				InstanceID: compID, Name: "The Companion of the Wilds", OracleID: seam1003Companion,
				TypeLine: "Legendary Creature — Beast Noble", ManaCost: "{5}", Power: 3, Toughness: 3,
				IsCompanion: !asSideboard, IsSideboard: asSideboard,
			})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(1003, 3)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.Turn.PriorityHolder = 0
		g.Turn.Phase = game.PhasePrecombatMain
		g.Turn.Step = game.StepPrecombatMain
		for range mana {
			me.ManaPool.AddMana(game.ManaToken{Color: "C"})
		}
	})
	return g, me, compID
}

func TestSeam1003CompanionOfTheWildsIsCastFromOutsideTheGame(t *testing.T) {
	g, me, comp := seam1003CompanionGame(t, 5, false)
	if err := g.CastSpell(me.ID, comp, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("cast The Companion of the Wilds from outside the game for {5}: %v", err)
	}
	g.ReadSnapshot(func() {
		if _, ok := me.CompanionCard(); ok {
			t.Error("the companion is still waiting outside the game after its cast")
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	var food, rat, royal int
	var ratID uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			switch {
			case c.Name == "Food":
				food++
			case c.Name == "Rat" && c.IsToken():
				rat++
				ratID = c.InstanceID
			case c.Name == "Royal Role":
				royal++
			}
		}
	})
	if food != 1 || rat != 1 {
		t.Fatalf("Food %d, Rat %d after the entry trigger, want one each", food, rat)
	}
	// Two creatures: the Companion and the Rat. The controller chooses.
	effectstest.AnswerChooseCards(t, g, me.ID, ratID)
	g.ReadSnapshot(func() {
		royal = 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Royal Role" {
				royal++
				if c.AttachedTo.ID != ratID {
					t.Errorf("the Royal Role is attached to %v, want the Rat", c.AttachedTo)
				}
			}
		}
	})
	if royal != 1 {
		t.Fatalf("Royal Roles = %d, want 1", royal)
	}
}

// Four mana is not enough: the cast skips the {3}, not the mana cost.
func TestSeam1003CompanionOfTheWildsStillCostsItsManaCost(t *testing.T) {
	g, me, comp := seam1003CompanionGame(t, 4, false)
	if err := g.CastSpell(me.ID, comp, game.CastSpellParams{FromZone: "outside", Strict: true}); !errors.Is(err, game.ErrInsufficientMana) {
		t.Fatalf("cast for four mana: err %v, want ErrInsufficientMana", err)
	}
}

// Old Companion casts the card only while it is the revealed companion:
// in a sideboard it is just a card outside the game.
func TestSeam1003CompanionOfTheWildsInASideboardIsNotCastable(t *testing.T) {
	g, me, comp := seam1003CompanionGame(t, 5, true)
	if err := g.CastSpell(me.ID, comp, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("a sideboard copy of The Companion of the Wilds was cast from outside the game")
	}
}

// The cast keeps the card's own timing: not on an opponent's turn.
func TestSeam1003CompanionOfTheWildsHasSorceryTiming(t *testing.T) {
	g, me, comp := seam1003CompanionGame(t, 5, false)
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 1
		g.Turn.PriorityHolder = 0
	})
	if err := g.CastSpell(me.ID, comp, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("The Companion of the Wilds was cast on an opponent's turn")
	}
}

// --- Disguise Agent -------------------------------------------------------------

// seam1003AgentTable puts a Disguise Agent under seat 0 (unless noAgent)
// and seat 0's 4/4 commander {2}{U}{U} in its command zone, with
// `casts` previous casts from there, in seat 0's main phase.
func seam1003AgentTable(t *testing.T, casts int, noAgent bool) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.Turn.PriorityHolder = 0
	})
	effectstest.AdvanceToMain(t, g)
	agent := uuid.Nil
	if !noAgent {
		agent = effectstest.PushCatalogPermanent(g, me.ID, "Disguise Agent", "Creature — Vedalken Detective", seam1003Agent, false)
	}
	cmdr := game.NewCommander("Test Commander", me.ID)
	cmdr.TypeLine = "Legendary Creature — Wizard"
	cmdr.ManaCost = "{2}{U}{U}"
	cmdr.Colors = []string{"U"}
	cmdr.Power, cmdr.Toughness = 4, 4
	me.Command.PushTop(cmdr)
	if casts > 0 {
		me.CommanderCasts = map[uuid.UUID]int{cmdr.InstanceID: casts}
	}
	return g, me, agent, cmdr.InstanceID
}

func seam1003CastDisguised(g *game.Game, me *game.Player, id uuid.UUID) error {
	return g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command", AlternativeCost: game.GrantedAltCostDisguiseAtManaCost, Strict: true})
}

func TestSeam1003DisguiseAgentCastsACommanderFaceDownFromTheCommandZone(t *testing.T) {
	g, me, _, cmdr := seam1003AgentTable(t, 0, false)
	effectstest.FloatForTest(g, me, "CC")
	if err := seam1003CastDisguised(g, me, cmdr); err == nil {
		t.Fatal("a disguise cast for two mana was allowed")
	}
	effectstest.FloatForTest(g, me, "C")
	if err := seam1003CastDisguised(g, me, cmdr); err != nil {
		t.Fatalf("disguise cast for {3}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, cmdr)
	if !ok {
		t.Fatal("the commander did not resolve onto the battlefield")
	}
	if !c.FaceDownIsPermanent() || c.FaceDownKind != game.FaceDownDisguisedGranted || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Fatalf("the commander is %v (%s) %d/%d, want a face-down 2/2", c.FaceDown, c.FaceDownKind, c.CurrentPower(), c.CurrentToughness())
	}
	if !c.IsCommander {
		t.Error("the face-down permanent lost its commander designation")
	}
	g.ReadSnapshot(func() {
		if got := me.CommanderCasts[cmdr]; got != 1 {
			t.Errorf("commander casts = %d, want 1: a face-down cast from the command zone counts", got)
		}
	})
}

// The commander tax applies to the {3} (CR 903.8).
func TestSeam1003DisguiseAgentCastPaysTheCommanderTax(t *testing.T) {
	g, me, _, cmdr := seam1003AgentTable(t, 1, false)
	effectstest.FloatForTest(g, me, "CCCC")
	if err := seam1003CastDisguised(g, me, cmdr); err == nil {
		t.Fatal("a taxed disguise cast for four mana was allowed ({3} + {2})")
	}
	effectstest.FloatForTest(g, me, "C")
	if err := seam1003CastDisguised(g, me, cmdr); err != nil {
		t.Fatalf("taxed disguise cast for {5}: %v", err)
	}
}

// It turns face up for its mana cost, even after the Agent has left
// (CR 611.3d keeps the granted disguise on the object).
func TestSeam1003DisguisedCommanderTurnsUpForItsManaCostAfterTheAgentLeaves(t *testing.T) {
	g, me, agent, cmdr := seam1003AgentTable(t, 0, false)
	effectstest.FloatForTest(g, me, "CCC")
	if err := seam1003CastDisguised(g, me, cmdr); err != nil {
		t.Fatalf("disguise cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, agent); err != nil {
		t.Fatalf("move the Agent to the graveyard: %v", err)
	}
	if err := g.PerformSpecialAction(me.ID, cmdr, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up with an empty pool")
	}
	effectstest.FloatForTest(g, me, "CCU")
	if err := g.PerformSpecialAction(me.ID, cmdr, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up without the second {U}")
	}
	effectstest.FloatForTest(g, me, "U")
	if err := g.PerformSpecialAction(me.ID, cmdr, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up for {2}{U}{U}: %v", err)
	}
	c, ok := effectstest.BattlefieldCard(g, cmdr)
	if !ok || c.FaceDown || c.CurrentPower() != 4 {
		t.Fatalf("after turning up: face down %v, power %d, want a face-up 4/4", c.FaceDown, c.CurrentPower())
	}
}

// Without an Agent, or for a card that is not a commander, there is no
// disguise to claim.
func TestSeam1003DisguiseAgentGrantsOnlyItsControllersCommanders(t *testing.T) {
	g, me, _, cmdr := seam1003AgentTable(t, 0, true)
	effectstest.FloatForTest(g, me, "CCC")
	if err := seam1003CastDisguised(g, me, cmdr); err == nil {
		t.Fatal("a commander was cast with disguise and no Disguise Agent")
	}
	g2, me2, _, _ := seam1003AgentTable(t, 0, false)
	bear := effectstest.HandCardFull(me2, "Bear", "Creature — Bear", "{1}{G}", "", []string{"G"})
	effectstest.FloatForTest(g2, me2, "CCC")
	if err := g2.CastSpell(me2.ID, bear, game.CastSpellParams{AlternativeCost: game.GrantedAltCostDisguiseAtManaCost, Strict: true}); err == nil {
		t.Fatal("a card that is not a commander was cast with the Agent's disguise")
	}
	// An opponent's Agent grants nothing to me.
	g3, me3, _, cmdr3 := seam1003AgentTable(t, 0, true)
	effectstest.PushCatalogPermanent(g3, g3.Seats[1].ID, "Disguise Agent", "Creature — Vedalken Detective", seam1003Agent, false)
	effectstest.FloatForTest(g3, me3, "CCC")
	if err := seam1003CastDisguised(g3, me3, cmdr3); err == nil {
		t.Fatal("an opponent's Disguise Agent granted my commander disguise")
	}
}

// --- Barce, Friend Finder (owner answer Q27) ----------------------------------

func TestSeam1003BarceCarriesItsQ27ReadingCaveat(t *testing.T) {
	spec, ok := effects.Lookup(seam1003Barce)
	if !ok {
		t.Fatal("Barce, Friend Finder is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 {
		t.Errorf("Barce: completeness %v, caveats %v, want Full with the one Q27 reading", spec.Completeness, spec.Caveats)
	}
}

// seam1003BarceTable: seat 0 controls Barce and has one commander in its
// command zone (or two, the second on the battlefield).
func seam1003BarceTable(t *testing.T, two bool) (*game.Game, *game.Player, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.Turn.PriorityHolder = 0
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Barce, Friend Finder", "Legendary Creature — Human Wizard", seam1003Barce, false)
	first := game.NewCommander("First Commander", me.ID)
	first.TypeLine = "Legendary Creature — Elf"
	first.ManaCost = "{G}"
	me.Command.PushTop(first)
	out := []uuid.UUID{first.InstanceID}
	if two {
		second := effectstest.PushDiesCreatureForTest(g, me.ID, "Second Commander", "", "Legendary Creature — Elf", 2, 2)
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == second {
					g.Battlefield.Cards[i].IsCommander = true
				}
			}
		})
		out = append(out, second)
	}
	return g, me, opp, out
}

func seam1003Card(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	var ok bool
	g.ReadSnapshot(func() { c, ok = g.LookupCardForEffect(id) })
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c
}

func seam1003ZoneOf(g *game.Game, id uuid.UUID) (game.ZoneKind, uuid.UUID) {
	var kind game.ZoneKind
	var owner uuid.UUID
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			kind, owner = z.Kind, z.Owner
		}
	})
	return kind, owner
}

func TestSeam1003BarceSwapsInADeadLegendForYourOnlyCommander(t *testing.T) {
	g, me, _, cmdrs := seam1003BarceTable(t, false)
	legend := effectstest.PushDiesCreatureForTest(g, me.ID, "Legend", "", "Legendary Creature — Elf", 2, 2)
	effectstest.KillCreature(t, g, me.ID, legend)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if kind, owner := seam1003ZoneOf(g, legend); kind != game.ZoneCommand || owner != me.ID {
		t.Fatalf("the dead legend is in %s of %s, want your command zone", kind, owner)
	}
	if c := seam1003Card(t, g, legend); !c.IsCommander || c.CommanderPlayer() != me.ID {
		t.Error("the dead legend did not become your commander")
	}
	if kind, _ := seam1003ZoneOf(g, cmdrs[0]); kind != game.ZoneGraveyard {
		t.Errorf("the replaced commander is in %s, want its owner's graveyard", kind)
	}
	if c := seam1003Card(t, g, cmdrs[0]); c.IsCommander {
		t.Error("the replaced commander is still a commander")
	}
}

// A legend an opponent owns becomes YOUR commander, in your command zone,
// cast by you with no tax, and comes back to your command zone (CR 903.9a,
// asked of you) when it dies again.
func TestSeam1003BarceMakesAnOpponentsLegendYourCommander(t *testing.T) {
	g, me, opp, cmdrs := seam1003BarceTable(t, false)
	legend := effectstest.PushDiesCreatureForTest(g, opp.ID, "Borrowed Legend", "", "Legendary Creature — Elf", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == legend {
				g.Battlefield.Cards[i].Controller = me.ID
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	effectstest.KillCreature(t, g, opp.ID, legend)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if kind, owner := seam1003ZoneOf(g, legend); kind != game.ZoneCommand || owner != me.ID {
		t.Fatalf("the opponent's legend is in %s of %s, want your command zone", kind, owner)
	}
	c := seam1003Card(t, g, legend)
	if c.Owner != opp.ID || !c.IsCommander || c.CommanderPlayer() != me.ID {
		t.Fatalf("owner %s, commander %v of %s; want still the opponent's card and your commander", c.Owner, c.IsCommander, c.CommanderPlayer())
	}
	if kind, _ := seam1003ZoneOf(g, cmdrs[0]); kind != game.ZoneGraveyard {
		t.Errorf("the replaced commander is in %s, want its owner's graveyard", kind)
	}
	// Cast it from your command zone for {1}{G}: no tax yet.
	effectstest.FloatForTest(g, me, "CG")
	if err := g.CastSpell(me.ID, legend, game.CastSpellParams{FromZone: "command", Strict: true}); err != nil {
		t.Fatalf("cast your new commander from the command zone for {1}{G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if live, ok := effectstest.BattlefieldCard(g, legend); !ok || live.Controller != me.ID {
		t.Fatal("your new commander did not resolve under your control")
	}
	// It dies again: you are asked, and it goes back to your command zone.
	effectstest.KillCreature(t, g, opp.ID, legend)
	g.RunStateChecksForTest()
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	if kind, owner := seam1003ZoneOf(g, legend); kind != game.ZoneCommand || owner != me.ID {
		t.Fatalf("after dying again it is in %s of %s, want your command zone", kind, owner)
	}
	g.ReadSnapshot(func() {
		if got := me.CommanderCasts[legend]; got != 1 {
			t.Errorf("your casts of it = %d, want 1", got)
		}
	})
}

// With two commanders you choose the one it replaces. One on the
// battlefield stops being a commander and stays there.
func TestSeam1003BarceChoosesWhichOfTwoCommandersIsReplaced(t *testing.T) {
	g, me, _, cmdrs := seam1003BarceTable(t, true)
	legend := effectstest.PushDiesCreatureForTest(g, me.ID, "Legend", "", "Legendary Creature — Elf", 2, 2)
	effectstest.KillCreature(t, g, me.ID, legend)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.AnswerChooseCards(t, g, me.ID, cmdrs[1])
	if kind, _ := seam1003ZoneOf(g, legend); kind != game.ZoneCommand {
		t.Fatalf("the dead legend is in %s, want your command zone", kind)
	}
	if c := seam1003Card(t, g, cmdrs[1]); c.IsCommander {
		t.Error("the chosen commander is still a commander")
	}
	if kind, _ := seam1003ZoneOf(g, cmdrs[1]); kind != game.ZoneBattlefield {
		t.Errorf("the replaced commander on the battlefield moved to %s", kind)
	}
	if c := seam1003Card(t, g, cmdrs[0]); !c.IsCommander {
		t.Error("the commander not chosen stopped being one")
	}
}

// Declining leaves everything as it was; a nonlegendary creature and a
// legendary token do not ask.
func TestSeam1003BarceDeclineTokenAndNonlegendary(t *testing.T) {
	g, me, _, cmdrs := seam1003BarceTable(t, false)
	legend := effectstest.PushDiesCreatureForTest(g, me.ID, "Legend", "", "Legendary Creature — Elf", 2, 2)
	effectstest.KillCreature(t, g, me.ID, legend)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if kind, _ := seam1003ZoneOf(g, legend); kind != game.ZoneGraveyard {
		t.Errorf("a declined legend is in %s, want the graveyard", kind)
	}
	if c := seam1003Card(t, g, cmdrs[0]); !c.IsCommander {
		t.Error("declining replaced the commander")
	}
	bear := effectstest.PushDiesCreatureForTest(g, me.ID, "Bear", "", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Error("a nonlegendary creature's death asked")
	}
	tok := effectstest.PushDiesCreatureForTest(g, me.ID, "Legendary Token", "", "Legendary Token Creature — Elf", 2, 2)
	effectstest.KillCreature(t, g, me.ID, tok)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Error("a legendary token's death asked (CR 111.8: it cannot move to the command zone)")
	}
}

// --- Command From the Shadows -------------------------------------------------

// seam1003ShadowsGame seats two players with a commander each; seat 0's
// sideboard holds Command From the Shadows when `conspiracy`.
func seam1003ShadowsGame(t *testing.T, conspiracy bool) (*game.Game, [2]uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	var cmdrs [2]uuid.UUID
	for i, name := range []string{"P1", "P2"} {
		cmdr := game.Card{
			InstanceID: uuid.New(), Name: "Secret Commander " + name, TypeLine: "Legendary Creature — Test",
			ManaCost: "{1}", Power: 3, Toughness: 3, IsCommander: true,
		}
		cmdrs[i] = cmdr.InstanceID
		deck := []game.Card{cmdr}
		for range 11 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		if i == 0 && conspiracy {
			deck = append(deck, game.Card{
				InstanceID: uuid.New(), Name: "Command From the Shadows", TypeLine: "Conspiracy",
				OracleID: seam1003Shadows, IsSideboard: true,
			})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(1003, 9)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	return g, cmdrs
}

func TestSeam1003CommandFromTheShadowsKeepsCommandersSecretUntilCast(t *testing.T) {
	g, cmdrs := seam1003ShadowsGame(t, true)
	p0, p1 := g.Seats[0], g.Seats[1]
	if !g.SecretCommanders() {
		t.Fatal("the table does not have secret commanders")
	}
	known := func(card, viewer uuid.UUID) bool {
		var out bool
		g.ReadSnapshot(func() {
			c, ok := g.LookupCardForEffect(card)
			out = ok && c.IsKnownTo(viewer)
		})
		return out
	}
	// Each commander is its owner's alone, the conspiracy's owner's
	// included, from the mulligans on.
	for i, own := range []*game.Player{p0, p1} {
		other := []*game.Player{p1, p0}[i]
		if !known(cmdrs[i], own.ID) || known(cmdrs[i], other.ID) {
			t.Errorf("commander %d: known to owner %v, to the other %v; want owner only", i, known(cmdrs[i], own.ID), known(cmdrs[i], other.ID))
		}
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	revealed := func(p uuid.UUID) bool {
		var out bool
		g.WithWriteLock(func() { out = g.CommandersAllRevealedForEffect(p) })
		return out
	}
	if revealed(p1.ID) {
		t.Error("a secret commander counts as revealed before its first cast")
	}
	// The first cast reveals it to everyone, and it stays known.
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 1
		g.Turn.PriorityHolder = 1
		g.Turn.Phase = game.PhasePrecombatMain
		g.Turn.Step = game.StepPrecombatMain
	})
	if err := g.CastSpell(p1.ID, cmdrs[1], game.CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast the secret commander: %v", err)
	}
	if !known(cmdrs[1], p0.ID) {
		t.Error("the cast commander is still secret from the other player")
	}
	if !revealed(p1.ID) {
		t.Error("a cast commander does not count as revealed")
	}
	if known(cmdrs[0], p1.ID) {
		t.Error("casting one commander revealed another")
	}
}

func TestSeam1003WithoutTheConspiracyCommandersArePublic(t *testing.T) {
	g, cmdrs := seam1003ShadowsGame(t, false)
	if g.SecretCommanders() {
		t.Fatal("secret commanders without the conspiracy")
	}
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(cmdrs[0])
		if !ok || !c.IsKnownTo(g.Seats[1].ID) {
			t.Error("a commander is hidden at an ordinary table")
		}
	})
}
