package teststo

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsa "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/a"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_warp_exile_9122_test.go — #9122: warp's "exile it at
// the beginning of the next end step" declares its footprint. Each board has
// it beside other end-step triggers of one player at a four-seat table. The
// batches whose order can't matter open no prompt and end in one state in
// both orders, and those whose order can matter still ask.

func w9122(name string, steps ...effects.Applier) string {
	row := effects.AtYourEndStep(name+" — at the beginning of your end step", effects.Do(steps...))
	return k8089("End Step "+name, &row)
}

func w9122Watch(name string, kind game.EventKind) string {
	row := effects.On(kind, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.Kind == kind && g.Exile.Contains(ev.CardID)
	}, name+" — gain 1 life", effects.Do(effects.GainLife{Amount: 1}))
	return k8089("End Step "+name, &row)
}

var (
	w9122Frie   = effectstest.OracleByName("Frie, Displaced in Time")
	w9122Life   = w9122("Life Probe", effects.GainLife{Amount: 5})
	w9122Draw   = w9122("Draw Probe", effects.DrawCards{N: 1})
	w9122Scry   = w9122("Scry Probe", effects.Scry{N: 1})
	w9122Spirit = w9122("Spirit Probe", effects.CreateToken{Template: game.Card{Name: "Spirit", TypeLine: "Token Creature — Spirit", Power: 1, Toughness: 1}, N: 1})
	w9122Team   = w9122("Team Counter Probe", effects.CounterOnEachCreatureYouControl{N: 1})

	w9122Leaves = w9122Watch("Leave Watch Probe", game.EventLTB)
	w9122Moves  = w9122Watch("Exile Watch Probe", game.EventZoneMove)

	// w9122Swarm gets +0/+1 for each creature its controller controls.
	w9122Swarm = k8089("End Step Swarm Probe", nil, game.StaticAbility{Label: "This creature gets +0/+1 for each creature you control.",
		Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].IsCreature() && g.Battlefield.Cards[i].Controller == source.Controller {
					c.Toughness++
				}
			}
		}})
)

// w9122Board is one end step of me's: the listed cards on me's side, and the
// warp trigger of a 2/2 Warped of me's, changed by shape as it is made.
type w9122Board struct {
	cards []string
	shape func(g *game.Game, c *game.Card)
	setup func(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID)
}

// w9122Unpinned makes every scheduled warp trigger the one a restore point
// written before warp/exile pinned its card holds: a turn floor, one past the
// turn it was scheduled on, and no pin.
func w9122Unpinned(g *game.Game) {
	g.WithWriteLock(func() {
		for _, dt := range g.DelayedTriggers {
			if dt.Body == game.WarpExileBody {
				dt.Params = game.EffectParams{Amount: g.Turn.Seq + 1}
			}
		}
	})
}

// w9122Schedule queues the trigger warp's cast queues (CR 702.185a).
func w9122Schedule(g *game.Game, controller, id uuid.UUID) {
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: controller, SourceCardID: id,
			Label: "Warped — Warp {R}, exile it", Cards: []uuid.UUID{id}, Body: game.WarpExileBody})
	})
}

func w9122Move(t *testing.T, g *game.Game, id uuid.UUID, from, to game.ZoneRef) {
	t.Helper()
	if err := g.MoveCardByID(from, to, id); err != nil {
		t.Fatalf("move %s to %s: %v", from.Kind, to.Kind, err)
	}
}

var w9122Field = game.ZoneRef{Kind: game.ZoneBattlefield}

func w9122Play(t *testing.T, b w9122Board, mode string) (asked bool, final string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushVanillaCreature(g, me.ID, "Mine", 3, 3)
	for _, o := range b.cards {
		spec, ok := effects.Lookup(o)
		if !ok {
			t.Fatalf("%s is not registered", o)
		}
		line, tou := "Enchantment", 0
		switch o {
		case platoonDispenserOracle:
			line, tou = "Artifact Creature — Construct", 4
		case w9122Swarm:
			line, tou = "Creature — Insect", 1
		}
		id := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, line, o, false)
		u9494Set(g, id, func(c *game.Card) { c.Toughness = tou })
	}
	warped := effectstest.PushVanillaCreature(g, me.ID, "Warped", 2, 2)
	if b.shape != nil {
		u9494Set(g, warped, func(c *game.Card) { b.shape(g, c) })
	}
	w9122Schedule(g, me.ID, warped)
	if b.setup != nil {
		b.setup(t, g, me, warped)
	}
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	if mode != "" {
		me.TriggerOrder = game.TriggerOrderAlways
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked = true
				order := slices.Clone(ch.TriggerOrderIDs)
				if mode == "reversed" {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, order)
			case game.PendingChoiceScry:
				err = g.ResolveScry(ch.ID, ch.Chooser, ch.ScryCards, nil)
			case game.PendingChoiceCommanderReturn:
				err = g.ResolveCommanderReturn(ch.ID, ch.Chooser, false)
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) || g.State != game.StateActive {
			return asked, w9122Final(g)
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false, ""
}

// w9122Final is u9494Final with each exiled card's counters and who may cast
// it, from which turn on.
func w9122Final(g *game.Game) string {
	out := u9494Final(g)
	var exiled []string
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			line := fmt.Sprintf("exiled %s counters %v", c.Name, c.Counters)
			if p := g.CastPermissionOnCardByIDForEffect(c.InstanceID); p != nil {
				for i, s := range g.Seats {
					if s.ID == p.Player {
						line += fmt.Sprintf(" castable by seat %d from turn +%d warped %v", i, p.NotBeforeSeq-g.Turn.Seq, p.Warped)
					}
				}
			}
			exiled = append(exiled, line)
		}
	})
	slices.Sort(exiled)
	return out + "\n" + strings.Join(exiled, "\n")
}

func w9122With(cards ...string) w9122Board { return w9122Board{cards: cards} }

func (b w9122Board) as(shape func(g *game.Game, c *game.Card)) w9122Board {
	b.shape = shape
	return b
}

func (b w9122Board) after(setup func(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID)) w9122Board {
	b.setup = setup
	return b
}

func w9122Dies(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
	w9122Move(t, g, warped, w9122Field, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID})
}

func w9122Bounced(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
	w9122Move(t, g, warped, w9122Field, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID})
}

// w9122Back moves the creature to exile and back under the same instance ID.
func w9122Back(t *testing.T, g *game.Game, _ *game.Player, warped uuid.UUID) {
	w9122Move(t, g, warped, w9122Field, game.ZoneRef{Kind: game.ZoneExile})
	w9122Move(t, g, warped, game.ZoneRef{Kind: game.ZoneExile}, w9122Field)
}

// w9122DiesAndReturns puts the creature in the graveyard, with an end-step
// trigger that returns it to the battlefield.
func w9122DiesAndReturns(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
	w9122Dies(t, g, me, warped)
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(warped)
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: me.ID, Label: "Agyrem — return it",
			Cards: []uuid.UUID{warped}, Body: cardsa.AgyremReturnToBattlefieldBody,
			Params: game.EffectParams{Object: game.ObjectRef{ID: warped, Epoch: c.ObjectEpoch}}})
	})
}

// w9122Stolen is a Warped another player owns.
func w9122Stolen(g *game.Game, c *game.Card) { c.Owner = u9494SeatAfter(g, c.Controller, 1).ID }

func TestWarpExileAsksNothingWhereTheOrderCannotShow(t *testing.T) {
	for name, c := range map[string]struct {
		b w9122Board
		// want is a line the batch must end with, so the exile is known to
		// have happened, or not to have.
		want string
	}{
		"God-Pharaoh's Statue": {w9122With(godPharaohsStatueOracle), "exiled Warped counters map[] castable by seat 0 from turn +1 warped true"},
		"a life gain":          {w9122With(w9122Life), "castable by seat 0"},
		"a draw":               {w9122With(w9122Draw), "castable by seat 0"},
		"a scry":               {w9122With(w9122Scry), "castable by seat 0"},
		"a creature token":     {w9122With(w9122Spirit), "castable by seat 0"},
		"another warped creature": {w9122With().after(func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			w9122Schedule(g, me.ID, effectstest.PushVanillaCreature(g, me.ID, "Second", 1, 1))
		}), "exiled Second counters map[] castable by seat 0"},
		"a token's sacrifice": {w9122With().after(func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, vanillaToken(g, me.ID))
		}), "castable by seat 0"},
		"a drain, its owner another player": {w9122With(godPharaohsStatueOracle).as(w9122Stolen), "castable by seat 1"},
		"a drain, under another player's control": {w9122With(godPharaohsStatueOracle).as(func(g *game.Game, c *game.Card) {
			c.Controller = u9494SeatAfter(g, c.Controller, 1).ID
		}), "castable by seat 0"},
		// The body skips a card that has left, so no watcher sees a thing.
		"a life gain and three watchers, the creature dead": {w9122With(w9122Life, w9122Frie, w9122Leaves, w9122Moves).after(w9122Dies), "graveyard [Warped]"},
		"a life gain, the creature back in hand":            {w9122With(w9122Life).after(w9122Bounced), "hand 9"},
		// It is a new object (CR 400.7), so nothing any item does brings the
		// exile back to it.
		"a drain, the creature gone and back":    {w9122With(godPharaohsStatueOracle).after(w9122Back), "[Test] 2/2"},
		"a count of creatures, it gone and back": {w9122With(platoonDispenserOracle).after(w9122Back), "[Test] 2/2"},
		"a draw, the creature back in hand":      {w9122With(w9122Draw).after(w9122Bounced), "hand 10"},
		"a return of the creature, now dead":     {w9122With().after(w9122DiesAndReturns), "[Test] 2/2"},
		// A trigger with no pin.
		"a drain, from an older restore point": {w9122With(godPharaohsStatueOracle).after(func(_ *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
			w9122Unpinned(g)
		}), "castable by seat 0 from turn +1"},
		"a drain, gone and back, from an older restore point": {w9122With(godPharaohsStatueOracle).after(func(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
			w9122Unpinned(g)
			w9122Back(t, g, me, warped)
		}), "castable by seat 0 from turn +1"},
	} {
		t.Run(name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) {
				asked, final := w9122Play(t, c.b, mode)
				if !strings.Contains(final, c.want) {
					t.Errorf("no %q in the final state:\n%s", c.want, final)
				}
				return asked, final
			})
		})
	}
}

func TestWarpExileStillAsksWhereTheOrderCanShow(t *testing.T) {
	for name, c := range map[string]struct {
		b w9122Board
		// differs marks a board whose two orders really end differently.
		differs bool
	}{
		"Frie, Displaced in Time":             {b: w9122With(w9122Frie, w9122Life)},
		"a watcher of permanents leaving":     {b: w9122With(w9122Leaves, w9122Life)},
		"a watcher of cards moving to exile":  {b: w9122With(w9122Moves, w9122Life)},
		"a count of creatures you control":    {b: w9122With(platoonDispenserOracle), differs: true},
		"a counter on each creature":          {b: w9122With(w9122Team)},
		"a creature its leaving could shrink": {b: w9122With(w9122Swarm, w9122Spirit).after(w9122Hurt), differs: true},
		"another exile of the same creature": {b: w9122With().after(func(_ *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, warped)
		}), differs: true},
		// With no pin, the exile takes whatever has the card's ID.
		"a return of the creature, now dead, from an older restore point": {b: w9122With().after(func(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
			w9122Unpinned(g)
			w9122DiesAndReturns(t, g, me, warped)
		}), differs: true},
		// Its owner answers CR 903.9a after the exile.
		"a draw, the creature a commander": {b: w9122With(w9122Draw).as(func(_ *game.Game, c *game.Card) { c.IsCommander = true })},
		"a life gain, the creature face down": {b: w9122With(w9122Life).as(func(_ *game.Game, c *game.Card) {
			c.FaceDown = true
		})},
		"a drain, a static on the creature": {b: w9122With(godPharaohsStatueOracle).as(func(_ *game.Game, c *game.Card) { c.OracleID = k8089Lord })},
		"a drain its owner could lose to": {b: w9122With(godPharaohsStatueOracle).as(w9122Stolen).after(func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			u9494SeatAfter(g, me.ID, 1).Life = 1
		})},
		"a draw, the creature back in hand, from an older restore point": {b: w9122With(w9122Draw).after(func(t *testing.T, g *game.Game, me *game.Player, warped uuid.UUID) {
			w9122Unpinned(g)
			w9122Bounced(t, g, me, warped)
		})},
	} {
		t.Run(name, func(t *testing.T) {
			if asked, _ := w9122Play(t, c.b, ""); !asked {
				t.Error("no trigger-order prompt opened")
			}
			_, a := w9122Play(t, c.b, "offered")
			_, b := w9122Play(t, c.b, "reversed")
			if c.differs && a == b {
				t.Errorf("both orders give one game, so this case shows no choice:\n%s", a)
			}
		})
	}
}

// w9122Hurt leaves the Swarm Probe (toughness 4 beside Mine and Warped) one
// creature away from lethal damage.
func w9122Hurt(_ *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
	u9494Set(g, u9494ID(g, "End Step Swarm Probe"), func(c *game.Card) { c.DamageMarked = 3 })
}

// A warp trigger whose params are more than the turn floor is not the one warp
// makes, so its declaration doesn't speak for it.
func TestWarpExileWithOtherParamsIsNotDescribed(t *testing.T) {
	for name, params := range map[string]game.EffectParams{
		"a player as well":  {Amount: 5, Player: uuid.New()},
		"a cost as well":    {Amount: 5, Cost: "{1}"},
		"an object as well": {Amount: 5, Object: game.ObjectRef{ID: uuid.New(), Epoch: 1}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		pushStatue(g, me.ID)
		id := effectstest.PushVanillaCreature(g, me.ID, "Warped", 2, 2)
		g.WithWriteLock(func() {
			g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: me.ID, Label: "Warp probe",
				Cards: []uuid.UUID{id}, Body: game.WarpExileBody, Params: params})
		})
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if effectstest.SettleUntilOrderPrompt(t, g) == nil {
			t.Errorf("%s: no prompt, want one", name)
		}
	}
}

// The issue's repro, end to end: a creature cast for its warp cost beside
// God-Pharaoh's Statue. Nothing asks, the opponents lose 1, and its owner
// casts it from exile on their next turn.
func TestAWarpedCreatureBesideStatueDoesNotAskAndIsCastLater(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	pushStatue(g, me.ID)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Weftstalker Ardent", TypeLine: "Creature — Drix Artificer", ManaCost: "{2}{R}",
		OracleID: effectstest.WeftstalkerWarpOracle, Owner: me.ID, Controller: me.ID, Power: 2, Toughness: 3})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "warp"}); err != nil {
		t.Fatalf("warp cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if !g.Exile.Contains(id) || opp.Life != life-1 {
		t.Fatalf("exiled %v, opponent at %d, want the card in exile and %d", g.Exile.Contains(id), opp.Life, life-1)
	}
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("the card was cast from exile on the turn it was warped")
	}
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("cast from exile on a later turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Error("the card cast from exile did not enter")
	}
}
