package testso

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Do this only once each turn" (CR 603.2h): the ability triggers only if its
// source's controller has not yet taken the action that turn. A "no" is not
// the action; of several instances on the stack, the first to act leaves the
// others nothing to do; a source that left and came back is a new object with
// a use of its own (CR 400.7); and a new controller has taken no action yet.
// One row per way a card reads and writes that record, all of them run through
// the same turns.

// oncePlay is one card on the table: event makes its trigger's event happen
// for p, and acted counts what the instruction has done for p so far.
type oncePlay struct {
	name, typeLine, oracle string
	setup                  func(b *onceTable)
	event                  func(b *onceTable, p *game.Player)
	acted                  func(b *onceTable, p *game.Player) int
}

type onceTable struct {
	t       *testing.T
	g       *game.Game
	me, opp *game.Player
	src     uuid.UUID
	base    map[uuid.UUID]int // what acted counted before the first event
	say     bool              // the answer to each "you may"
	save    bool              // save and restore the table at every question
	picked  map[uuid.UUID]bool
	castAs  game.CastSpellParams
}

func (b *onceTable) lock(f func()) { b.g.WithWriteLock(f) }

func newOnceTable(t *testing.T, c oncePlay) *onceTable {
	t.Helper()
	b := &onceTable{t: t, g: effectstest.NewCatalogGame(t), say: true}
	b.me, b.opp = b.g.Seats[0], b.g.Seats[1]
	effectstest.AdvanceToMain(t, b.g)
	b.src = effectstest.B12Push(b.g, b.me.ID, c.name, c.typeLine, c.oracle, 3, 9)
	// A permanent that was cast has changed zones before: an object's number
	// is not zero (CR 400.7).
	effectstest.BounceAndReturnForTest(t, b.g, b.src, b.me.ID)
	if c.setup != nil {
		c.setup(b)
	}
	b.settle(nil)
	b.base = map[uuid.UUID]int{b.me.ID: c.acted(b, b.me), b.opp.ID: c.acted(b, b.opp)}
	return b
}

// happens makes the event happen and puts the trigger on the stack.
func (b *onceTable) happens(c oncePlay, p *game.Player) {
	b.t.Helper()
	b.g.BeginEventBatchForTest()
	c.event(b, p)
	b.g.RunStateChecksForTest()
	b.answerPicks()
}

// waiting is how many of the source's triggers wait on the stack.
func (b *onceTable) waiting() int {
	n := 0
	for _, it := range b.g.StackMeta {
		if it != nil && it.Kind == game.StackItemTriggered && it.SourceCardID == b.src {
			n++
		}
	}
	return n
}

// answerPicks answers what is asked as triggers go on the stack.
func (b *onceTable) answerPicks() {
	b.t.Helper()
	for i := 0; i < 16; i++ {
		if effectstest.TriggerOrderPrompt(b.g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(b.t, b.g)
			continue
		}
		c := effectstest.LatestChoiceOfKind(b.g, game.PendingChoicePickTarget)
		if c == nil {
			return
		}
		ref := game.TargetRef{Kind: game.TargetCard}
		if len(c.PickTargetCards) > 0 {
			ref.ID = c.PickTargetCards[0]
			// Every instance takes a target of its own when it can.
			for _, id := range c.PickTargetCards {
				if !b.picked[id] {
					ref.ID = id
					break
				}
			}
		} else {
			ref = game.TargetRef{Kind: game.TargetPlayer, ID: c.PickTargetPlayers[0]}
		}
		if b.picked == nil {
			b.picked = map[uuid.UUID]bool{}
		}
		b.picked[ref.ID] = true
		if err := b.g.ResolvePickTarget(c.ID, c.Chooser, ref); err != nil {
			b.t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
}

// settle passes priority and answers every question, until the stack is empty
// or stop says so.
func (b *onceTable) settle(stop func() bool) {
	b.t.Helper()
	must := func(what string, err error) {
		if err != nil {
			b.t.Fatalf("%s: %v", what, err)
		}
	}
	for i := 0; i < 200; i++ {
		if stop != nil && stop() {
			return
		}
		b.answerPicks()
		if b.save && len(b.g.PendingChoices) > 0 {
			b.restore()
		}
		g := b.g
		if len(g.PendingChoices) == 0 {
			if effectstest.StackFullyEmpty(g) {
				return
			}
			must("PassPriority", g.PassPriority())
			continue
		}
		c := g.PendingChoices[len(g.PendingChoices)-1]
		switch c.Kind {
		case game.PendingChoiceTriggerPrompt:
			must("ResolveTriggerPrompt", g.ResolveTriggerPrompt(c.ID, c.Chooser, b.say))
		case game.PendingChoiceConfirm:
			must("ResolveConfirm", g.ResolveConfirm(c.ID, c.Chooser, b.say))
		case game.PendingChoiceChooseCards:
			var picks []uuid.UUID
			if b.say {
				picks = c.ChooseCards[:1]
			}
			must("ResolveChooseCards", g.ResolveChooseCards(c.ID, c.Chooser, picks))
		case game.PendingChoiceSearchLibrary:
			if !b.say || len(b.player(c.Chooser).Library.Cards) == 0 {
				must("ResolveSearchLibrary", g.ResolveSearchLibrary(c.ID, c.Chooser, nil))
				continue
			}
			effectstest.AnswerSearchNamed(b.t, g, c.Chooser, "Plains")
		case game.PendingChoiceDiscardFromHand:
			var picks []uuid.UUID
			if b.say {
				picks = []uuid.UUID{b.player(c.Chooser).Hand.Cards[0].InstanceID}
			}
			must("ResolvePendingChoice", g.ResolvePendingChoice(c.ID, c.Chooser, picks))
		case game.PendingChoiceResolutionCast:
			if !b.say {
				effectstest.DeclineResolutionCast(b.t, g, c.Chooser)
				continue
			}
			must("cast", effectstest.CastThroughResolutionCast(b.t, g, c.Chooser, c.DiscardOptions[0], b.castAs))
		case game.PendingChoiceCopyTarget:
			must("ResolveCopyTarget", g.ResolveCopyTarget(c.ID, c.Chooser, c.CopyOptions[len(c.CopyOptions)-1]))
		default:
			b.t.Fatalf("an unexpected question: %s", c.Kind)
		}
	}
	b.t.Fatal("the stack did not settle")
}

func (b *onceTable) player(id uuid.UUID) *game.Player {
	for _, p := range b.g.Seats {
		if p.ID == id {
			return p
		}
	}
	b.t.Fatal("no such player")
	return nil
}

func (b *onceTable) done(c oncePlay, p *game.Player) int { return c.acted(b, p) - b.base[p.ID] }

func (b *onceTable) want(c oncePlay, p *game.Player, n int, why string) {
	b.t.Helper()
	if got := b.done(c, p); got != n {
		b.t.Fatalf("%s: done %d times, want %d", why, got, n)
	}
}

// restore writes the table out and reads it back.
func (b *onceTable) restore() {
	b.t.Helper()
	b.g = effectstest.RestoreThroughJSON(b.t, b.g)
	b.me, b.opp = b.g.Seats[0], b.g.Seats[1]
}

func (b *onceTable) undoTo(snap *game.Game) {
	b.lock(func() { b.g.RestoreFrom(snap) })
	b.me, b.opp = b.g.Seats[0], b.g.Seats[1]
}

// events counts this turn's events of one kind that ok accepts.
func (b *onceTable) events(kind game.EventKind, ok func(ev game.Event) bool) int {
	n := 0
	for _, ev := range b.g.EventsThisTurn() {
		if ev.Kind == kind && ok(ev) {
			n++
		}
	}
	return n
}

func (b *onceTable) controls(p *game.Player, ok func(c game.Card) bool) int {
	n := 0
	b.g.ReadSnapshot(func() {
		for _, c := range b.g.Battlefield.Cards {
			if c.Controller == p.ID && ok(c) {
				n++
			}
		}
	})
	return n
}

// casts casts a spell with no rules text for p.
func casts(name, typeLine, cost, color string) func(b *onceTable, p *game.Player) {
	return func(b *onceTable, p *game.Player) {
		b.t.Helper()
		id := uuid.New()
		c := game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Power: 1, Toughness: 1, Keywords: []string{"flash"}, Owner: p.ID, Controller: p.ID}
		if color != "" {
			c.Colors = []string{color}
		}
		p.Hand.PushTop(c)
		if err := b.g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
			b.t.Fatalf("cast %s: %v", name, err)
		}
	}
}

func copies(name string) func(b *onceTable, p *game.Player) int {
	return func(b *onceTable, p *game.Player) int {
		return b.controls(p, func(c game.Card) bool { return c.IsToken() && c.Name == name })
	}
}

// graveyardCards puts n creature cards of mana value 1 into each graveyard.
func graveyardCards(n int) func(b *onceTable) {
	return func(b *onceTable) {
		for _, p := range []*game.Player{b.me, b.opp} {
			for i := 0; i < n; i++ {
				effectstest.GyCard(p, "Cheap Bear", "Creature — Bear", "{1}", "")
			}
		}
	}
}

func named(name string) func(b *onceTable, p *game.Player) int {
	return func(b *onceTable, p *game.Player) int {
		return b.controls(p, func(c game.Card) bool { return c.Name == name })
	}
}

func oncePlays() []oncePlay {
	return []oncePlay{
		{
			name: "Nykthos Paragon", typeLine: "Enchantment Creature — Human Soldier", oracle: "367ac7e2-5056-48f3-a296-87d6cb1f7b54",
			event: func(b *onceTable, p *game.Player) {
				b.lock(func() { _ = b.g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, 1) })
			},
			setup: func(b *onceTable) {
				for _, p := range []*game.Player{b.me, b.opp} {
					effectstest.PushVanillaCreature(b.g, p.ID, "Counted Bear", 2, 2)
				}
			},
			acted: func(b *onceTable, p *game.Player) int {
				n := 0
				b.controls(p, func(c game.Card) bool {
					if c.Name == "Counted Bear" {
						n += c.Counters[game.CounterPlusOne]
					}
					return false
				})
				return n
			},
		},
		{
			name: "Ondu Spiritdancer", typeLine: "Creature — Kor Shaman", oracle: "d2ae893f-52af-4645-8712-d62fb78f901e",
			event: func(b *onceTable, p *game.Player) {
				effectstest.B12Push(b.g, p.ID, "Plain Aura", "Enchantment", "", 0, 0)
				b.lock(func() {
					id := b.g.Battlefield.Cards[len(b.g.Battlefield.Cards)-1].InstanceID
					b.g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id, Actor: p.ID, OldZone: game.ZoneHand, NewZone: game.ZoneBattlefield})
				})
			},
			acted: copies("Plain Aura"),
		},
		{
			name: "Ancient Cornucopia", typeLine: "Artifact", oracle: "f0950c95-a297-489d-b166-74bba6af5376",
			event: casts("Red Instant", "Instant", "{R}", "R"),
			acted: func(b *onceTable, p *game.Player) int {
				return b.events(game.EventChangeLife, func(ev game.Event) bool { return ev.Target == p.ID || ev.Actor == p.ID })
			},
		},
		{
			name: "The Everforger", typeLine: "Legendary Artifact Creature — Construct", oracle: "b8354ac6-5285-43dd-9ba5-93064def2e96",
			event: casts("Scrap Hound", "Artifact Creature — Dog", "{1}", ""),
			acted: copies("Scrap Hound"),
		},
		{
			name: "Riveteers Ascendancy", typeLine: "Enchantment", oracle: "71f3168d-9eeb-4570-8437-a3ffc39667e9",
			setup: graveyardCards(5),
			event: func(b *onceTable, p *game.Player) {
				id := effectstest.PushBattlefieldCardWithTimestamp(b.g, game.Card{InstanceID: uuid.New(), Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{5}", Power: 5, Toughness: 5, Owner: p.ID, Controller: p.ID})
				b.lock(func() { _ = b.g.SacrificePermanentForEffect(id) })
			},
			acted: named("Cheap Bear"),
		},
		{
			name: "Amzu, Swarm's Hunger", typeLine: "Legendary Creature — Insect Shaman", oracle: "6777863c-e52c-4a7c-b8d2-a16b1438b3d2",
			setup: graveyardCards(6),
			event: func(b *onceTable, p *game.Player) {
				id := p.Graveyard.Cards[0].InstanceID
				b.lock(func() { _ = b.g.ExileCardForEffect(id) })
			},
			acted: copies("Insect"),
		},
		{
			name: "Deep Gnome Terramancer", typeLine: "Creature — Gnome Wizard", oracle: "d4e3440d-4e34-40d7-8a42-c673225c0332",
			setup: func(b *onceTable) {
				for _, p := range []*game.Player{b.me, b.opp} {
					for i := 0; i < 4; i++ {
						effectstest.PushLibraryCardForTest(p, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
					}
				}
			},
			event: func(b *onceTable, p *game.Player) {
				other := b.g.Seats[2]
				id := effectstest.GyCard(other, "Island", "Basic Land — Island", "", "")
				b.lock(func() { _ = b.g.ReturnFromGraveyardUnderControlForEffect(id, game.ZoneBattlefield, other.ID) })
			},
			acted: named("Plains"),
		},
		{
			name: "Corruption of Towashi", typeLine: "Enchantment", oracle: "242c39b4-5ef0-469a-a852-738f79d93bd6",
			event: func(b *onceTable, p *game.Player) {
				b.lock(func() { b.g.EmitEvent(game.Event{Kind: game.EventTransform, Actor: p.ID, CardID: b.src}) })
			},
			acted: func(b *onceTable, p *game.Player) int {
				return len(p.Hand.Cards)
			},
		},
		{
			name: "G'raha Tia, Scion Reborn", typeLine: "Legendary Creature — Cat Wizard", oracle: "f558c758-8f12-45f9-8683-eee33ba1fb0d",
			event: casts("Red Instant", "Instant", "{R}", "R"),
			acted: copies("Hero"),
		},
		{
			name: "Krile Baldesion", typeLine: "Legendary Creature — Dwarf Wizard", oracle: "546a217a-ac24-4fc0-97a8-424cfe1aafc0",
			setup: graveyardCards(5),
			event: casts("Red Instant", "Instant", "{R}", "R"),
			acted: func(b *onceTable, p *game.Player) int {
				n := 0
				for _, c := range p.Hand.Cards {
					if c.Name == "Cheap Bear" {
						n++
					}
				}
				return n
			},
		},
		{
			name: "Irreverent Gremlin", typeLine: "Creature — Gremlin", oracle: "44594004-52e7-4ce6-8eb0-61f72fd9c73b",
			event: func(b *onceTable, p *game.Player) {
				id := effectstest.B12Push(b.g, p.ID, "Small Bear", "Creature — Bear", "", 1, 1)
				b.lock(func() {
					b.g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id, Actor: p.ID, OldZone: game.ZoneHand, NewZone: game.ZoneBattlefield})
				})
			},
			acted: func(b *onceTable, p *game.Player) int {
				return b.events(game.EventDiscardCard, func(ev game.Event) bool { return ev.Actor == p.ID })
			},
		},
		{
			name: "Planetarium of Wan Shi Tong", typeLine: "Legendary Artifact", oracle: effectstest.AvB20PlanetariumOracle,
			setup: func(b *onceTable) {
				for _, p := range []*game.Player{b.me, b.opp} {
					for i := 0; i < 5; i++ {
						effectstest.AvB20LibraryTop(b.g, p, game.Card{Name: "Free Wurm", TypeLine: "Creature — Wurm", ManaCost: "{6}{G}", Power: 6, Toughness: 6})
					}
				}
			},
			event: func(b *onceTable, p *game.Player) {
				b.lock(func() { b.g.EmitEvent(game.Event{Kind: game.EventScry, Actor: p.ID, Amount: 1}) })
			},
			acted: named("Free Wurm"),
		},
		{
			name: "Emet-Selch of the Third Seat", typeLine: "Legendary Creature — Elder Wizard", oracle: "634475d9-a1d7-4146-9a37-645d3d162af1",
			setup: func(b *onceTable) {
				b.castAs = game.CastSpellParams{AlternativeCost: game.AltCostKeyGrantedCost}
				for _, p := range []*game.Player{b.me, b.opp} {
					for i := 0; i < 5; i++ {
						effectstest.GyCard(p, "Old Spell", "Sorcery", "{0}", "")
					}
				}
			},
			event: func(b *onceTable, p *game.Player) {
				b.lock(func() { _ = b.g.ChangePlayerLifeForEffect(uuid.Nil, b.g.Seats[2].ID, -1) })
			},
			acted: func(b *onceTable, p *game.Player) int {
				return b.events(game.EventCast, func(ev game.Event) bool { return ev.Actor == p.ID })
			},
		},
		{
			name: "Priority Boarding", typeLine: "Enchantment", oracle: "68a9565e-0000-49c9-8036-bc242d6d465e",
			event: func(b *onceTable, p *game.Player) {
				b.lock(func() {
					if _, err := b.g.RollDiceForEffect(game.RandomDraw{Player: p.ID, Source: uuid.New()}, 6, 1); err != nil {
						b.t.Fatalf("roll: %v", err)
					}
				})
			},
			acted: func(b *onceTable, p *game.Player) int {
				return b.events(game.EventRevealCards, func(ev game.Event) bool { return ev.Actor == p.ID })
			},
		},
	}
}

func eachOncePlay(t *testing.T, body func(b *onceTable, c oncePlay)) {
	for _, c := range oncePlays() {
		t.Run(c.name, func(t *testing.T) { body(newOnceTable(t, c), c) })
	}
}

// A "no" is not the action; a "yes" is, and nothing triggers after it.
func TestOnceEachTurnInstructionDeclineLeavesTheUse(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.say = false
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 0, "after a no")
		b.say = true
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "after a no, then a yes")
		b.happens(c, b.me)
		if b.waiting() != 0 {
			b.t.Fatal("it triggered after the action was taken")
		}
		b.settle(nil)
		b.want(c, b.me, 1, "a third event")
	})
}

// Two instances wait together: the first to act leaves the other nothing.
func TestOnceEachTurnInstructionTwoInstancesActOnce(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.happens(c, b.me)
		b.happens(c, b.me)
		if b.waiting() != 2 {
			b.t.Fatalf("%d triggers wait, want 2", b.waiting())
		}
		b.settle(nil)
		b.want(c, b.me, 1, "two instances")
	})
}

// The source leaves and returns between the two instances. Both are the old
// object's, so the second still does nothing; the new object has its own use.
func TestOnceEachTurnInstructionSourceReturnsBetweenInstances(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.happens(c, b.me)
		b.happens(c, b.me)
		b.settle(func() bool { return b.done(c, b.me) == 1 && len(b.g.PendingChoices) == 0 })
		effectstest.BounceAndReturnForTest(b.t, b.g, b.src, b.me.ID)
		b.settle(nil)
		b.want(c, b.me, 1, "the old object's second instance")
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 2, "the new object's own use")
	})
}

// An instance still waiting when its source returns is the old object's: what
// it does is not the new object's action.
func TestOnceEachTurnInstructionOldInstanceLeavesTheNewObjectsUse(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.happens(c, b.me)
		effectstest.BounceAndReturnForTest(b.t, b.g, b.src, b.me.ID)
		b.settle(nil)
		if c.name == "Ondu Spiritdancer" {
			// The token is an enchantment entering, which the new object sees.
			b.want(c, b.me, 2, "the old object's instance and the new object's use")
			return
		}
		b.want(c, b.me, 1, "the old object's instance")
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 2, "the new object's own use")
	})
}

// A player who gains control of the source has not taken the action yet.
func TestOnceEachTurnInstructionNewControllerHasAUse(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "its first controller")
		b.lock(func() {
			b.g.GainControlForEffect(uuid.New(), b.src, b.opp.ID, game.IndefiniteDuration(), "test — take it")
		})
		b.g.RunStateChecksForTest()
		b.happens(c, b.opp)
		b.settle(nil)
		b.want(c, b.opp, 1, "its new controller")
		b.happens(c, b.opp)
		b.settle(nil)
		b.want(c, b.opp, 1, "its new controller again")
	})
}

// The source is a token that stops existing with the trigger on the stack: the
// ability resolves all the same (CR 113.7a), once for its two instances.
func TestOnceEachTurnInstructionSourceTokenGone(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.lock(func() {
			for i := range b.g.Battlefield.Cards {
				if b.g.Battlefield.Cards[i].InstanceID == b.src {
					b.g.Battlefield.Cards[i].TypeLine = "Token " + b.g.Battlefield.Cards[i].TypeLine
				}
			}
		})
		b.happens(c, b.me)
		b.happens(c, b.me)
		b.lock(func() { _ = b.g.ExileCardForEffect(b.src) })
		b.g.RunStateChecksForTest()
		if _, ok := b.g.LookupCardForEffect(b.src); ok {
			b.t.Fatal("the token still exists")
		}
		b.settle(nil)
		b.want(c, b.me, 1, "the token is gone")
	})
}

// The use is saved with the table and spent on it still when it is restored,
// and the record starts over on every turn, an opponent's too.
func TestOnceEachTurnInstructionSavedAndNextTurn(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "the first event")
		b.restore()
		b.happens(c, b.me)
		if b.waiting() != 0 {
			b.t.Fatal("the use came back with the restored table")
		}
		b.settle(nil)
		effectstest.AdvanceToMainOf(b.t, b.g, 1)
		b.settle(nil)
		b.happens(c, b.me)
		if b.waiting() == 0 {
			b.t.Fatal("nothing triggered on the next player's turn")
		}
	})
}

// An undo gives the use back when it takes the action back, and only then.
func TestOnceEachTurnInstructionUndo(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		before := b.g.Clone()
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "the first event")
		after := b.g.Clone()
		b.undoTo(before)
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "the event after the undo")
		b.undoTo(after)
		b.happens(c, b.me)
		if b.waiting() != 0 {
			b.t.Fatal("it triggered with the action still taken")
		}
	})
}

// The table is saved and restored at every question asked while two instances
// resolve: the record names the same object and player from either side.
func TestOnceEachTurnInstructionSavedAtEveryQuestion(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		b.save = true
		b.happens(c, b.me)
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "two instances")
	})
}

// Two copies of the card are two abilities, with a use each.
func TestOnceEachTurnInstructionTwoCopies(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		second := effectstest.B12Push(b.g, b.me.ID, c.name, strings.TrimPrefix(c.typeLine, "Legendary "), c.oracle, 3, 9)
		effectstest.BounceAndReturnForTest(b.t, b.g, second, b.me.ID)
		b.settle(nil)
		b.base[b.me.ID] = c.acted(b, b.me)
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 2, "one event, two copies")
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 2, "a second event")
	})
}

// A trigger that could not do it, its target gone or its hand empty, took no
// action: a later one still may.
func TestOnceEachTurnInstructionNotTakenWhenImpossible(t *testing.T) {
	eachOncePlay(t, func(b *onceTable, c oncePlay) {
		var back []game.Card
		switch c.name {
		case "Riveteers Ascendancy", "Krile Baldesion", "Emet-Selch of the Third Seat":
		case "Irreverent Gremlin":
			back, b.me.Hand.Cards = b.me.Hand.Cards, nil
		case "Planetarium of Wan Shi Tong", "Priority Boarding", "Deep Gnome Terramancer":
			back, b.me.Library.Cards = b.me.Library.Cards, nil
		default:
			b.t.Skip("the action is always possible")
		}
		b.happens(c, b.me)
		for _, it := range b.g.StackMeta {
			if it != nil && it.SourceCardID == b.src && len(it.Targets) == 1 {
				b.lock(func() { _ = b.g.ExileCardForEffect(it.Targets[0].ID) })
			}
		}
		b.settle(nil)
		if c.name == "Deep Gnome Terramancer" {
			// An empty library is searched all the same.
			b.me.Library.Cards = back
			b.happens(c, b.me)
			if b.waiting() != 0 {
				b.t.Fatal("it triggered after the search")
			}
			return
		}
		b.want(c, b.me, 0, "it was impossible")
		if c.name == "Irreverent Gremlin" {
			b.me.Hand.Cards = back
		} else if back != nil {
			b.me.Library.Cards = back
		}
		b.happens(c, b.me)
		b.settle(nil)
		b.want(c, b.me, 1, "the next event")
	})
}

// A doubled trigger is two instances (CR 603.2d), of which one acts.
func TestOnceEachTurnInstructionDoubled(t *testing.T) {
	for _, c := range oncePlays() {
		if c.name != "Ondu Spiritdancer" && c.name != "Irreverent Gremlin" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			b := newOnceTable(t, c)
			effectstest.B12Push(b.g, b.me.ID, "Yarok, the Desecrated", "Legendary Creature — Elemental Horror", "95b53836-18aa-451a-992d-2a111deeeab2", 3, 5)
			b.happens(c, b.me)
			if b.waiting() != 2 {
				t.Fatalf("%d triggers wait, want 2", b.waiting())
			}
			b.settle(nil)
			b.want(c, b.me, 1, "a doubled trigger")
		})
	}
}

// Esix asks what the tokens are in the middle of the action, and the use is
// spent across the question.
func TestOnceEachTurnInstructionAcrossAReplacementQuestion(t *testing.T) {
	for _, c := range oncePlays() {
		if c.name != "Ondu Spiritdancer" && c.name != "Amzu, Swarm's Hunger" && c.name != "G'raha Tia, Scion Reborn" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			b := newOnceTable(t, c)
			b.save = true
			effectstest.B12Push(b.g, b.me.ID, "Esix, Fractal Bloom", "Legendary Creature — Fractal", "9d22960b-babc-4cf3-b228-d32e13bc6014", 4, 4)
			effectstest.PushVanillaCreature(b.g, b.opp.ID, "Chosen Bear", 2, 2)
			tokens := func() int { return b.controls(b.me, func(c game.Card) bool { return c.IsToken() }) }
			b.happens(c, b.me)
			b.happens(c, b.me)
			b.settle(nil)
			if tokens() != 1 {
				t.Fatalf("%d tokens, want 1", tokens())
			}
			b.happens(c, b.me)
			if b.waiting() != 0 {
				t.Fatal("it triggered after the action was taken")
			}
		})
	}
}
