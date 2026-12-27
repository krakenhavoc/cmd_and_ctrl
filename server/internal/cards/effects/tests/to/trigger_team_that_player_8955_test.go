package teststo

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_team_that_player_8955_test.go: #8955. Under shared team turns "that
// player" of a step trigger is the player its event names (CR 805.4d), and
// "the attacking player" is one attacking player, normally the attacking
// creature's controller (CR 805.10c), not always the primary player.

const (
	tp8955Louvaq     = "6068fe7b-2b44-4472-a001-e35dfe52251e"
	tp8955Predatory  = "24547885-2e2c-4118-9d5e-4058471f289b"
	tp8955Cinder     = "9716976e-1b52-4351-932e-b99fe206afbd"
	tp8955Defiler    = "34894b92-7ebd-49be-9a67-7dc6428aaab9"
	tp8955RiskyMove  = "1a4c03ab-519a-4840-893a-769dfc5cf161"
	tp8955Breach     = "70d4f764-fca1-477a-9b0f-bbfcc1f7dfb1"
	tp8955Souls      = "5a12e989-d6bc-441e-88dd-779e68a9fee3"
	tp8955HighGround = "b59053d5-b5f2-44aa-a29c-7f3908d86577"
	tp8955MoggToady  = "77c7ba06-d247-421d-9e0c-54c3000c1b78"
	tp8955LouvaqText = "Protection from modified creatures\nAt the beginning of each player's end step, you may put a +1/+1 counter on target creature that player controls."
	tp8955CinderText = "Whenever any player taps a permanent, that player chooses one of their opponents. The chosen player gains control of that permanent at the beginning of the next end step.\n" +
		"At the beginning of each player's end step, if that player didn't tap any nonland permanents that turn, this enchantment deals 3 damage to that player."
	tp8955PredatoryText = "At the beginning of each opponent's end step, if that player didn't cast a creature spell this turn, create a 2/2 green Lizard creature token."
	tp8955DefilerText   = "Flying\nAt the beginning of each player's upkeep, that player sacrifices a monocolored creature of their choice."
	tp8955RiskyMoveText = "At the beginning of each player's upkeep, that player gains control of this enchantment.\n" +
		"When you gain control of this enchantment from another player, choose a creature you control and an opponent. Flip a coin. If you lose the flip, that opponent gains control of that creature."
)

// tp8955Table is a Two-Headed Giant table: the active team's players, then
// the other team's, each team's primary player first.
func tp8955Table(t *testing.T, oracle, text string) (g *game.Game, ours, theirs []*game.Player, theirSeat int) {
	t.Helper()
	if text != "" {
		effectstest.InstallRulesTexts(t, map[string]string{oracle: text})
	}
	g = newTwoHeadedGiantCatalogGame(t)
	o, th := teamsOf(g)
	if g.Turn.ActiveSeat != o[0] {
		o[0], o[1] = o[1], o[0]
	}
	return g, []*game.Player{g.Seats[o[0]], g.Seats[o[1]]}, []*game.Player{g.Seats[th[0]], g.Seats[th[1]]}, th[0]
}

// tp8955Settle passes priority until the stack is empty, taking trigger
// orders as offered, the only legal target and every "you may".
func tp8955Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 32; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		switch {
		case effectstest.TriggerOrderPrompt(g) != nil:
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
		case effectstest.PendingOfKind(g, game.PendingChoicePickTarget) != nil:
			effectstest.AnswerAnyPendingTargetPrompts(t, g)
		case effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt) != nil:
			c := effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt)
			if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
		default:
			return
		}
	}
	t.Fatal("the table never settled")
}

func tp8955Bear(g *game.Game, p *game.Player, name string, colors ...string) uuid.UUID {
	return effectstest.PushTestPermanent(g, p.ID, game.Card{Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: colors})
}

func tp8955Controller(g *game.Game, id uuid.UUID) uuid.UUID {
	var out uuid.UUID
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			out = c.Controller
		}
	})
	return out
}

func TestLouvaqTargetsACreatureOfEachPlayerOfTheActiveTeam(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp8955Louvaq, tp8955LouvaqText)
	primary, mate := tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")
	effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Louvaq, the Aberrant", "Legendary Creature — Mutant", tp8955Louvaq, false)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	tp8955Settle(t, g)
	for name, id := range map[string]uuid.UUID{"primary player": primary, "teammate": mate} {
		if n := effectstest.LayeredCard(t, g, id).Counters[game.CounterPlusOne]; n != 1 {
			t.Errorf("the %s's creature has %d +1/+1 counters, want 1", name, n)
		}
	}
}

// The primary player cast a creature spell and the teammate did not: the
// teammate's trigger is still good as it resolves, and only that one.
func TestPredatoryAdvantageRechecksThePlayerItsEventNames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		caster int
	}{{"the primary player cast one", 0}, {"the teammate cast one", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, seat := tp8955Table(t, tp8955Predatory, tp8955PredatoryText)
			effectstest.PushCatalogPermanent(g, ours[0].ID, "Predatory Advantage", "Enchantment", tp8955Predatory, false)
			effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
			g.WithWriteLock(func() {
				g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{theirs[tc.caster].ID: {Total: 1}}
			})
			effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
			tp8955Settle(t, g)
			lizards := 0
			for _, c := range g.Battlefield.Cards {
				if c.Controller == ours[0].ID && c.HasSubtype("Lizard") {
					lizards++
				}
			}
			if lizards != 1 {
				t.Errorf("%d Lizards, want 1 for the player who cast no creature spell", lizards)
			}
		})
	}
}

// Each active player who tapped no nonland permanent is dealt 3 damage, and
// nobody else.
func TestBurningCinderFuryDamagesEachPlayerWhoTappedNothing(t *testing.T) {
	for _, tc := range []struct {
		name string
		taps []int
		want []int
	}{
		{"neither tapped", nil, []int{3, 3}},
		{"the primary player tapped", []int{0}, []int{0, 3}},
		{"the teammate tapped", []int{1}, []int{3, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, seat := tp8955Table(t, tp8955Cinder, tp8955CinderText)
			effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
			for _, i := range tc.taps {
				id := tp8955Bear(g, theirs[i], "Tapper")
				g.WithWriteLock(func() {
					if err := g.TapTargetForEffect(id); err != nil {
						t.Fatal(err)
					}
				})
				if n := g.TurnTallyFor(theirs[i].ID).NonlandTapped; n != 1 {
					t.Fatalf("setup: the tap is not counted for its player (%d)", n)
				}
			}
			effectstest.PushCatalogPermanent(g, ours[0].ID, "Burning Cinder Fury of Crimson Chaos Fire", "Enchantment", tp8955Cinder, false)
			effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
			tp8955Settle(t, g)
			for i, p := range theirs {
				dealt := 0
				for _, ev := range g.EventsThisTurn() {
					if ev.Kind == game.EventDealDamage && ev.Target == p.ID {
						dealt += ev.Amount
					}
				}
				if dealt != tc.want[i] {
					t.Errorf("player %d of the team was dealt %d damage, want %d", i, dealt, tc.want[i])
				}
			}
		})
	}
}

func TestDefilerOfSoulsMakesEachPlayerOfTheTeamSacrifice(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp8955Defiler, tp8955DefilerText)
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Defiler of Souls", "Creature — Demon", tp8955Defiler, false)
	primary, mate := tp8955Bear(g, theirs[0], "Primary's Bear", "R"), tp8955Bear(g, theirs[1], "Teammate's Bear", "G")
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	for i := 0; i < 4; i++ {
		tp8955Settle(t, g)
		for j, id := range []uuid.UUID{primary, mate} {
			if effectstest.SacrificeChoiceFor(g, theirs[j].ID) != nil {
				effectstest.AnswerSacrifice(t, g, theirs[j].ID, id)
			}
		}
	}
	if g.Battlefield.Contains(primary) || g.Battlefield.Contains(mate) {
		t.Errorf("still on the battlefield: the primary player's %v, the teammate's %v; want both sacrificed",
			g.Battlefield.Contains(primary), g.Battlefield.Contains(mate))
	}
}

func TestRiskyMoveIsGainedByEachPlayerOfTheTeam(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp8955RiskyMove, tp8955RiskyMoveText)
	move := effectstest.PushCatalogPermanent(g, ours[0].ID, "Risky Move", "Enchantment", tp8955RiskyMove, false)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	tp8955Settle(t, g)
	var gained []uuid.UUID
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventControlChanged && ev.CardID == move {
			gained = append(gained, ev.Actor)
		}
	}
	if len(gained) != 2 || !slices.Contains(gained, theirs[0].ID) || !slices.Contains(gained, theirs[1].ID) {
		t.Errorf("Risky Move was gained %d times, want once by each player of the active team", len(gained))
	}
}

// At each team's upkeep each of its players returns one card they own, on
// that upkeep and on the later ones.
func TestDimensionalBreachReturnsACardForEachPlayerOfTheTeam(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, "", "")
	effectstest.AdvanceToMain(t, g)
	cards := map[uuid.UUID][]uuid.UUID{}
	for _, p := range g.Seats {
		cards[p.ID] = []uuid.UUID{tp8955Bear(g, p, "First Bear"), tp8955Bear(g, p, "Second Bear")}
	}
	effectstest.CastCatalogSpell(t, g, "Dimensional Breach", "Sorcery", tp8955Breach, nil)
	effectstest.PassPriorityAroundTable(t, g)
	back := func(p *game.Player) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Owner == p.ID {
				n++
			}
		}
		return n
	}
	upkeep := func(seat int, team []*game.Player) {
		t.Helper()
		effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
		for i := 0; i < 4; i++ {
			tp8955Settle(t, g)
			for _, p := range team {
				if c := effectstest.ChooseCardsChoiceFor(g, p.ID); c != nil {
					effectstest.AnswerChooseCards(t, g, p.ID, c.ChooseCards[0])
				}
			}
		}
	}
	check := func(when string, wantOurs, wantTheirs int) {
		t.Helper()
		for i := range 2 {
			if a, b := back(ours[i]), back(theirs[i]); a != wantOurs || b != wantTheirs {
				t.Errorf("%s, player %d of each team has %d and %d cards back, want %d and %d", when, i, a, b, wantOurs, wantTheirs)
			}
		}
	}
	ourSeat := g.Turn.ActiveSeat
	check("after the Breach", 0, 0)
	upkeep(seat, theirs)
	check("after the other team's upkeep", 0, 1)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	upkeep(ourSeat, ours)
	check("after our upkeep", 1, 1)
	effectstest.AdvanceToStepOf(t, g, ourSeat, game.StepEnd)
	upkeep(seat, theirs)
	check("after the other team's second upkeep", 1, 2)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	upkeep(ourSeat, ours)
	check("after our second upkeep", 2, 2)
	// Each waiting trigger finds nothing exiled once more, and is gone.
	effectstest.AdvanceToStepOf(t, g, ourSeat, game.StepEnd)
	upkeep(seat, theirs)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	upkeep(ourSeat, ours)
	if len(g.DelayedTriggers) != 0 {
		t.Errorf("%d delayed triggers still wait with no card exiled", len(g.DelayedTriggers))
	}
}

func tp8955PickPlayer(t *testing.T, g *game.Game, chooser, player uuid.UUID) {
	t.Helper()
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if c == nil || c.Chooser != chooser {
		t.Fatalf("no attacking player prompt for the ability's controller: %+v", c)
	}
	for i, o := range c.PickOptions {
		if o.Player == player {
			if err := g.ResolveOptionPick(c.ID, chooser, i); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("the player is not offered")
}

// Souls of the Faultless blocks the teammate's creature: the teammate loses
// the life, whether or not the creature is still there.
func TestSoulsOfTheFaultlessDrainsTheAttackersController(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g, ours, theirs, _ := tp8955Table(t, "", "")
		atk := effectstest.B12Creature(g, ours[1].ID, "Attacker", "Creature — Ogre", 3, 3)
		souls := effectstest.B12Push(g, theirs[0].ID, "Souls of the Faultless", "Creature — Spirit", tp8955Souls, 0, 4)
		effectstest.Pr7bAttack(t, g, theirs[0].ID, atk)
		effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{souls: atk})
		effectstest.Pr7bDamageStep(t, g)
		if dies {
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(atk); err != nil {
					t.Fatal(err)
				}
			})
		}
		tp8955Settle(t, g)
		if a, b := g.TurnTallyFor(ours[0].ID).LifeLost, g.TurnTallyFor(ours[1].ID).LifeLost; a != 0 || b != 3 {
			t.Errorf("attacker dead %v: the primary player lost %d life and the attacker's controller %d, want 0 and 3", dies, a, b)
		}
	}
}

// Souls blocking a creature of each attacking player: its controller chooses
// which one loses all of the life (CR 805.10c).
func TestSoulsOfTheFaultlessBlockingBothPlayersAsksItsController(t *testing.T) {
	g, ours, theirs, _ := tp8955Table(t, "", "")
	a := effectstest.B12Creature(g, ours[0].ID, "Primary's Attacker", "Creature — Ogre", 1, 3)
	b := effectstest.B12Creature(g, ours[1].ID, "Teammate's Attacker", "Creature — Ogre", 2, 3)
	effectstest.PushCatalogPermanent(g, theirs[0].ID, "High Ground", "Enchantment", tp8955HighGround, false)
	souls := effectstest.B12Push(g, theirs[0].ID, "Souls of the Faultless", "Creature — Spirit", tp8955Souls, 0, 4)
	effectstest.Pr7bAttack(t, g, theirs[0].ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for _, atk := range []uuid.UUID{a, b} {
		if err := g.DeclareBlocker(souls, atk); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.Pr7bDamageStep(t, g)
	tp8955Settle(t, g)
	g = effectstest.RestoreRoundTrip(t, g, true)
	tp8955PickPlayer(t, g, theirs[0].ID, ours[1].ID)
	tp8955Settle(t, g)
	if a, b := g.TurnTallyFor(ours[0].ID).LifeLost, g.TurnTallyFor(ours[1].ID).LifeLost; a != 0 || b != 3 {
		t.Errorf("the players lost %d and %d life, want 0 and 3", a, b)
	}
}

// Coveted Jewel goes to the player whose creature got through. With one from
// each attacking player, the Jewel's controller chooses (CR 805.10c).
func TestCovetedJewelGoesToTheUnblockedAttackersController(t *testing.T) {
	for _, tc := range []struct {
		name      string
		attackers []int
		blocked   int
		pick      int
	}{
		{"the teammate's alone", []int{1}, -1, -1},
		{"the primary player's blocked, the teammate's not", []int{0, 1}, 0, -1},
		{"one from each", []int{0, 1}, -1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, _ := tp8955Table(t, "", "")
			jewel := effectstest.B12Push(g, theirs[0].ID, "Coveted Jewel", "Artifact", effectstest.CovetedJewelOracle, 0, 0)
			var atks []uuid.UUID
			byPlayer := map[int]uuid.UUID{}
			for _, i := range tc.attackers {
				byPlayer[i] = effectstest.B12Creature(g, ours[i].ID, "Attacker", "Creature — Ogre", 3, 3)
				atks = append(atks, byPlayer[i])
			}
			blocks := map[uuid.UUID]uuid.UUID{}
			if tc.blocked >= 0 {
				blocks[effectstest.B12Creature(g, theirs[0].ID, "Wall", "Creature — Wall", 0, 5)] = byPlayer[tc.blocked]
			}
			hands := []int{ours[0].Hand.Size(), ours[1].Hand.Size()}
			effectstest.Pr7bAttack(t, g, theirs[0].ID, atks...)
			effectstest.Pr7bBlock(t, g, blocks)
			tp8955Settle(t, g)
			if tc.pick >= 0 {
				tp8955PickPlayer(t, g, theirs[0].ID, ours[tc.pick].ID)
				tp8955Settle(t, g)
			}
			if a, b := ours[0].Hand.Size()-hands[0], ours[1].Hand.Size()-hands[1]; a != 0 || b != 3 {
				t.Errorf("the primary player drew %d and the teammate %d, want 0 and 3", a, b)
			}
			if got := tp8955Controller(g, jewel); got != ours[1].ID {
				t.Error("the teammate did not gain control of the Jewel")
			}
		})
	}
}

// Mogg Toady compares itself with the player whose creature it would block.
func TestMoggToadyComparesWithTheAttackersController(t *testing.T) {
	g, ours, theirs, _ := tp8955Table(t, "", "")
	primarys := effectstest.B12Creature(g, ours[0].ID, "Primary's Bear", "Creature — Bear", 2, 2)
	mates := effectstest.B12Creature(g, ours[1].ID, "Teammate's Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, ours[1].ID, "Teammate's Other Bear", "Creature — Bear", 2, 2)
	toady := effectstest.B12Push(g, theirs[0].ID, "Mogg Toady", "Creature — Goblin", tp8955MoggToady, 2, 2)
	effectstest.B12Creature(g, theirs[0].ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.DeclareAttack(t, g, theirs[0].ID, primarys, mates)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	// Two creatures: more than the primary player's one, not the teammate's two.
	if err := g.Clone().DeclareBlocker(toady, primarys); err != nil {
		t.Errorf("block the primary player's creature with two creatures to one: %v", err)
	}
	effectstest.BrRefusal(t, g.Clone().DeclareBlocker(toady, mates), game.BlockReasonCantBlockAttacker)
}
