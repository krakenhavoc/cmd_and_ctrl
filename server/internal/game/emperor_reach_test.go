package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// emperor_reach_test.go: ADR 0250 §11's range-of-influence gates on
// effects, damage, triggers and choices (emperor_reach.go), one test per
// cited rule of the pinned CR (2026-09-25). Around the table the general
// on seat 0 reaches seats 5 and 1 and not 2, 3 or 4; the emperor on seat
// 1 reaches every seat but 4.

// resolvingAs runs fn as though a spell `ctrl` controls were resolving:
// the resolving slot and the resolution depth the engine sets while an
// item's effect runs (resolving_item.go, resolution_pause.go).
func resolvingAs(g *Game, ctrl uuid.UUID, fn func()) {
	g.WithWriteLock(func() {
		prevR, prevD := g.resolving, g.resolutionDepth
		g.resolving = &resolvingItem{item: &StackItem{ID: uuid.New(), Controller: ctrl}}
		g.resolutionDepth = 1
		defer func() { g.resolving, g.resolutionDepth = prevR, prevD }()
		fn()
	})
}

// CR 801.2 and 801.10: damage dealing is covered by the range of
// influence, so damage from a source to a player or permanent its
// controller can't reach is not dealt, and damage in range is.
func TestEmperorDamageOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var src, farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		src = pushReadyAttackerForTest(g, me.ID, "Pinger", 1)
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
	})
	farLife, nearLife := far.Life, near.Life
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{far.ID, near.ID} {
			if err := g.DealDamageToPlayerForEffect(src, id, 3); err != nil {
				t.Fatalf("damage to player: %v", err)
			}
		}
		for _, id := range []uuid.UUID{farBear, nearBear} {
			if err := g.DealDamageToCreatureForEffect(src, id, 1); err != nil {
				t.Fatalf("damage to creature: %v", err)
			}
		}
	})
	if far.Life != farLife {
		t.Errorf("a player out of range took damage: life %d, was %d", far.Life, farLife)
	}
	if near.Life != nearLife-3 {
		t.Errorf("a player in range took %d, want 3", nearLife-near.Life)
	}
	if c, _ := battlefieldCardByID(g, farBear); c.DamageMarked != 0 {
		t.Errorf("a creature out of range has %d damage marked", c.DamageMarked)
	}
	if c, _ := battlefieldCardByID(g, nearBear); c.DamageMarked != 1 {
		t.Errorf("a creature in range has %d damage marked, want 1", c.DamageMarked)
	}
	// A free-for-all table deals the same damage across the table.
	ffa := newFourPlayerActiveGame(t)
	var s uuid.UUID
	ffa.WithWriteLock(func() { s = pushReadyAttackerForTest(ffa, ffa.Seats[0].ID, "Pinger", 1) })
	life := ffa.Seats[2].Life
	ffa.WithWriteLock(func() { _ = ffa.DealDamageToPlayerForEffect(s, ffa.Seats[2].ID, 3) })
	if ffa.Seats[2].Life != life-3 {
		t.Error("a free-for-all table stopped damage across the table")
	}
}

// CR 801.10: a spell or ability can't affect objects or players outside
// its controller's range; that part of the effect does nothing and the
// rest works normally. "Destroy all creatures", "each player draws",
// "each player loses 2 life" and "each player mills" as cast by the
// general on seat 0.
func TestEmperorEffectsSkipWhatIsOutOfRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farBear, nearBear, mine uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
		mine = pushReadyAttackerForTest(g, me.ID, "My Bear", 2)
	})
	farHand, nearHand := len(far.Hand.Cards), len(near.Hand.Cards)
	farLib, nearLib := len(far.Library.Cards), len(near.Library.Cards)
	farLife, nearLife := far.Life, near.Life
	resolvingAs(g, me.ID, func() {
		for _, id := range []uuid.UUID{farBear, nearBear, mine} {
			_ = g.DestroyPermanentForEffect(id)
		}
		_ = g.DrawNForEffect(far.ID, 1)
		_ = g.DrawNForEffect(near.ID, 1)
		_ = g.LoseLifeEachKeyedForEffect(uuid.Nil, []uuid.UUID{far.ID, near.ID}, 2, KeyedTail{})
		_ = g.MillNForEffect(far.ID, 2)
	})
	if _, ok := battlefieldCardByID(g, farBear); !ok {
		t.Error("a creature out of range was destroyed")
	}
	for _, id := range []uuid.UUID{nearBear, mine} {
		if _, ok := battlefieldCardByID(g, id); ok {
			t.Errorf("a creature in range survived the destroy: %v", id)
		}
	}
	if len(far.Hand.Cards) != farHand || len(near.Hand.Cards) != nearHand+1 {
		t.Errorf("draws: far %d→%d, near %d→%d; want only the near player to draw", farHand, len(far.Hand.Cards), nearHand, len(near.Hand.Cards))
	}
	if far.Life != farLife || near.Life != nearLife-2 {
		t.Errorf("life: far %d→%d, near %d→%d; want only the near player to lose 2", farLife, far.Life, nearLife, near.Life)
	}
	if len(far.Library.Cards) != farLib || len(near.Library.Cards) != nearLib-1 {
		t.Errorf("libraries: far %d→%d, near %d→%d", farLib, len(far.Library.Cards), nearLib, len(near.Library.Cards))
	}
	// Outside a resolution (a player's own action, the sandbox) there is
	// no effect controller and nothing is gated.
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(farBear) })
	if _, ok := battlefieldCardByID(g, farBear); ok {
		t.Error("a destroy outside a resolution was gated")
	}
	// The same effect at a free-for-all table reaches across the table.
	ffa := newFourPlayerActiveGame(t)
	var b uuid.UUID
	ffa.WithWriteLock(func() { b = pushReadyAttackerForTest(ffa, ffa.Seats[2].ID, "Bear", 2) })
	resolvingAs(ffa, ffa.Seats[0].ID, func() { _ = ffa.DestroyPermanentForEffect(b) })
	if _, ok := battlefieldCardByID(ffa, b); ok {
		t.Error("a free-for-all table gated a destroy across the table")
	}
}

// CR 801.7: a triggered ability doesn't trigger unless its trigger event
// happens entirely within the range of influence of its source's
// controller. "Whenever a creature dies" on the general on seat 0 sees
// the near general's creature die and not the far general's; "whenever a
// player casts a spell" sees a cast in range only. The beginning of a
// step is the turn's, and is never gated.
func TestEmperorTriggersOnlyOnEventsInRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
	})
	src := Card{InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
	cases := []struct {
		name string
		ev   Event
		want bool
	}{
		{"far creature", Event{Kind: EventZoneMove, CardID: farBear}, false},
		{"near creature", Event{Kind: EventZoneMove, CardID: nearBear}, true},
		{"far cast", Event{Kind: EventCast, Actor: far.ID}, false},
		{"near cast", Event{Kind: EventCast, Actor: near.ID}, true},
		{"near source damages far player", Event{Kind: EventDealDamage, Actor: near.ID, Target: far.ID}, false},
		{"far upkeep", Event{Kind: EventStepBegan, Actor: far.ID}, true},
	}
	g.WithWriteLock(func() {
		for _, c := range cases {
			if got := g.triggerEventInInfluenceLocked(c.ev, src); got != c.want {
				t.Errorf("%s: triggers %v, want %v", c.name, got, c.want)
			}
		}
	})
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		if !ffa.triggerEventInInfluenceLocked(Event{Kind: EventCast, Actor: ffa.Seats[2].ID}, Card{Controller: ffa.Seats[0].ID}) {
			t.Error("a free-for-all table gated a trigger across the table")
		}
	})
}

// CR 801.5a: a player asked to choose an object or player must choose
// one within their range of influence. The general on seat 0 asked to
// choose any player is offered seats 1 and 5 (and themselves), never 2,
// 3 or 4.
func TestEmperorChoosesOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me := g.Seats[0]
	var all []uuid.UUID
	for _, p := range g.Seats {
		all = append(all, p.ID)
	}
	resetProbes()
	g.WithWriteLock(func() {
		g.QueueChoosePlayerForEffect(ChoosePlayerPrompt{
			Chooser: me.ID, Among: all, Question: "test — choose a player", ThenKey: testProbeOptionThen,
		})
	})
	c := choosePlayerPromptFor(g, me.ID)
	if c == nil {
		t.Fatal("no prompt queued")
	}
	var seats []int
	for _, opt := range c.PickOptions {
		if p := g.playerByIDLocked(opt.Player); p != nil {
			seats = append(seats, p.Seat)
		}
	}
	slices.Sort(seats)
	if want := []int{0, 1, 5}; !slices.Equal(seats, want) {
		t.Errorf("offered seats %v, want %v", seats, want)
	}
	// Permanents too: "as this enters, choose a creature".
	var farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, g.Seats[3].ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, g.Seats[5].ID, "Near Bear", 2)
		g.QueueChoosePermanentAsEntersForEffect(me.ID, uuid.New(), "test — choose a creature", []uuid.UUID{farBear, nearBear})
	})
	var cards []uuid.UUID
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == PendingChoiceChooseCards && pc.Chooser == me.ID {
			cards = pc.ChooseCards
		}
	}
	if !slices.Equal(cards, []uuid.UUID{nearBear}) {
		t.Errorf("offered %v, want only the near creature %v", cards, nearBear)
	}
}

// CR 801.12: the world rule applies to a permanent only if other world
// permanents are within its controller's range of influence. The two
// emperors (seats 1 and 4) can't reach each other, so both their worlds
// stay; a general's newer world within the seat-1 emperor's range sweeps
// the emperor's older one, and stays itself, since that general (seat 2,
// range 1) reaches the emperor but not seat 4.
func TestEmperorWorldRuleOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	e1, e2, gen := g.Seats[1], g.Seats[4], g.Seats[2]
	a, b, c := worldCard(e1.ID, "World A"), worldCard(e2.ID, "World B"), worldCard(gen.ID, "World C")
	e1.Hand.PushTop(a)
	e2.Hand.PushTop(b)
	gen.Hand.PushTop(c)
	worldPut(t, g, a.InstanceID)
	worldPut(t, g, b.InstanceID)
	if wrPerm(g, a.InstanceID) == nil || wrPerm(g, b.InstanceID) == nil {
		t.Fatal("two worlds out of each other's range: the world rule swept one")
	}
	worldPut(t, g, c.InstanceID)
	if wrPerm(g, a.InstanceID) != nil {
		t.Error("the emperor's older world stayed beside a newer one in its range")
	}
	if wrPerm(g, c.InstanceID) == nil {
		t.Error("the newest world left")
	}
	// Seat 4 reaches seat 2 (two seats away), so World B is older than a
	// world in its controller's range and goes too.
	if wrPerm(g, b.InstanceID) != nil {
		t.Error("the far emperor's older world stayed though the general's newer world is within its range")
	}
}

// CR 801.5a: a choice among cards offers only the cards within the
// chooser's range, and its bounds drop with the candidates. A pick of two
// from three graveyards' cards, one of them out of range, offers two.
func TestEmperorChoosesCardsOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me := g.Seats[0] // a general: reaches seats 0, 1 and 5
	put := func(seat int, name string) uuid.UUID {
		c := NewCard(name, g.Seats[seat].ID)
		g.Seats[seat].Graveyard.PushTop(c)
		return c.InstanceID
	}
	mine, near, far := put(0, "Mine"), put(5, "Near"), put(3, "Far")
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(ChooseCardsPrompt{
			Chooser: me.ID, Cards: []uuid.UUID{mine, far, near}, Min: 3, Max: 3,
			Question: "test — choose cards in graveyards",
		})
	})
	var pc *PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceChooseCards && c.Chooser == me.ID {
			pc = c
		}
	}
	if pc == nil {
		t.Fatal("no prompt queued")
	}
	if !slices.Equal(pc.ChooseCards, []uuid.UUID{mine, near}) {
		t.Errorf("offered %v, want %v", pc.ChooseCards, []uuid.UUID{mine, near})
	}
	if pc.ChooseMin != 2 || pc.ChooseMax != 2 {
		t.Errorf("bounds %d–%d, want 2–2", pc.ChooseMin, pc.ChooseMax)
	}
}

// CR 801.5a for a choice among cards when none is in range: "they must
// choose one within their range of influence" leaves nothing to choose,
// so the offer is empty and the pick is of nothing. It used to fall back
// to every card, the free-for-all reading (ADR 0250 §11 until em6).
func TestEmperorChoosesNoCardWhenNoneIsInRange(t *testing.T) {
	g := newEmperorGame(t)
	me := g.Seats[0] // a general: reaches seats 0, 1 and 5
	var far []uuid.UUID
	for _, seat := range []int{2, 3, 4} {
		c := NewCard("Far", g.Seats[seat].ID)
		g.Seats[seat].Graveyard.PushTop(c)
		far = append(far, c.InstanceID)
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(ChooseCardsPrompt{
			Chooser: me.ID, Cards: far, Min: 1, Max: 2,
			Question: "test — choose cards in graveyards",
		})
	})
	var pc *PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceChooseCards && c.Chooser == me.ID {
			pc = c
		}
	}
	if pc == nil {
		t.Fatal("no prompt queued")
	}
	if len(pc.ChooseCards) != 0 {
		t.Errorf("offered %v, want no card: all three are out of range", pc.ChooseCards)
	}
	if pc.ChooseMin != 0 || pc.ChooseMax != 0 {
		t.Errorf("bounds %d–%d, want 0–0", pc.ChooseMin, pc.ChooseMax)
	}
	if err := g.ResolveChooseCards(pc.ID, me.ID, far[:1]); err == nil {
		t.Error("a card out of range was accepted")
	}
	if err := g.ResolveChooseCards(pc.ID, me.ID, nil); err != nil {
		t.Errorf("choosing nothing: %v", err)
	}
}

// CR 801.10 at the keyed entry points (a continuation hangs off the
// answer): a batch leaves out what is out of the controller's range and
// the rest happens, and a keyed life change out of range does nothing.
func TestEmperorKeyedEffectsSkipWhatIsOutOfRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farA, nearA, farB, nearB, farC, nearC uuid.UUID
	g.WithWriteLock(func() {
		farA = pushReadyAttackerForTest(g, far.ID, "Far A", 2)
		nearA = pushReadyAttackerForTest(g, near.ID, "Near A", 2)
		farB = pushReadyAttackerForTest(g, far.ID, "Far B", 2)
		nearB = pushReadyAttackerForTest(g, near.ID, "Near B", 2)
		farC = pushReadyAttackerForTest(g, far.ID, "Far C", 2)
		nearC = pushReadyAttackerForTest(g, near.ID, "Near C", 2)
	})
	farLife, nearLife := far.Life, near.Life
	resolvingAs(g, me.ID, func() {
		_ = g.DestroyPermanentsKeyedForEffect([]uuid.UUID{farA, nearA}, KeyedTail{})
		_ = g.ExileCardsKeyedForEffect([]uuid.UUID{farB, nearB}, KeyedTail{})
		_ = g.BounceCardsToHandKeyedForEffect([]uuid.UUID{farC, nearC}, KeyedTail{})
		_ = g.ChangePlayerLifeKeyedForEffect(uuid.Nil, far.ID, -3, KeyedTail{})
		_ = g.ChangePlayerLifeKeyedForEffect(uuid.Nil, near.ID, -3, KeyedTail{})
	})
	for _, id := range []uuid.UUID{farA, farB, farC} {
		if _, ok := battlefieldCardByID(g, id); !ok {
			t.Errorf("a creature out of range left the battlefield: %v", id)
		}
	}
	for _, id := range []uuid.UUID{nearA, nearB, nearC} {
		if _, ok := battlefieldCardByID(g, id); ok {
			t.Errorf("a creature in range stayed: %v", id)
		}
	}
	if far.Life != farLife || near.Life != nearLife-3 {
		t.Errorf("life: far %d→%d, near %d→%d; want only the near player to lose 3", farLife, far.Life, nearLife, near.Life)
	}
}

// The batches without a continuation leave out what is out of range as the
// single verbs do (#9112).
func TestEmperorBatchEffectsSkipWhatIsOutOfRange(t *testing.T) {
	for name, move := range map[string]func(*Game, []uuid.UUID) int{
		"destroy":   func(g *Game, ids []uuid.UUID) int { return g.DestroyPermanentsForEffect(ids) },
		"exile":     func(g *Game, ids []uuid.UUID) int { return g.ExileCardsForEffect(ids) },
		"return":    func(g *Game, ids []uuid.UUID) int { return g.BounceCardsToHandForEffect(ids) },
		"sacrifice": func(g *Game, ids []uuid.UUID) int { return g.SacrificeAllForEffect(uuid.Nil, ids) },
	} {
		g := newEmperorGame(t)
		var far, near uuid.UUID
		g.WithWriteLock(func() {
			far = pushReadyAttackerForTest(g, g.Seats[3].ID, "Far", 2)
			near = pushReadyAttackerForTest(g, g.Seats[5].ID, "Near", 2)
		})
		resolvingAs(g, g.Seats[0].ID, func() { move(g, []uuid.UUID{far, near}) })
		if _, ok := battlefieldCardByID(g, far); !ok {
			t.Errorf("%s: a creature out of range left the battlefield", name)
		}
		if _, ok := battlefieldCardByID(g, near); ok {
			t.Errorf("%s: a creature in range stayed", name)
		}
	}
}

// CR 801.10 for "each player sacrifices" and "each player discards": a
// player out of the controller's range is not asked. The general on seat
// 0 reaches seats 0, 1 and 5, so three of the six are asked.
func TestEmperorEachPlayerRunsAskOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			pushReadyAttackerForTest(g, p.ID, "Bear", 2)
		}
	})
	var sac, disc int
	resolvingAs(g, g.Seats[0].ID, func() {
		sac = g.EachPlayerSacrificesForEffect(uuid.Nil, uuid.Nil, &TargetSpec{Zones: []ZoneKind{ZoneBattlefield}}, "test — each player sacrifices a creature")
	})
	if sac != 3 {
		t.Errorf("sacrifice asked %d seats, want 3", sac)
	}
	g2 := newEmperorGame(t)
	resolvingAs(g2, g2.Seats[0].ID, func() {
		disc = g2.EachPlayerDiscardsForEffect(uuid.Nil, DiscardPrompt{N: 1})
	})
	if disc != 3 {
		t.Errorf("discard asked %d seats, want 3", disc)
	}
}

// CR 801.5a and 801.5c: an "an opponent" choice names an opponent within
// the controller's range, never a teammate (CR 102.3); when no opponent
// is in range, the closest one to the controller's left is the one, and
// the controller names nobody. Here the emperor on seat 1 has lost both
// opposing generals during the turn, so until the next turn begins (CR
// 801.2c) the opposing emperor on seat 4 is three seats away.
func TestEmperorClosestPlayerToTheLeftDecides(t *testing.T) {
	g := newEmperorGame(t)
	emp, opp := g.Seats[1], g.Seats[4]
	g.WithWriteLock(func() {
		g.noteInfluenceSeatsLocked()
		if got := g.GiftOpponentsLocked(g.Seats[0].ID); !slices.Equal(got, []uuid.UUID{g.Seats[5].ID}) {
			t.Errorf("a general's opponents to choose from are the general beside them only, got %v", got)
		}
		if got := g.GiftOpponentsLocked(emp.ID); !slices.Equal(got, []uuid.UUID{g.Seats[3].ID, g.Seats[5].ID}) {
			t.Errorf("an emperor's opponents to choose from are both opposing generals, got %v", got)
		}
		if d := g.ClosestDeciderToTheLeftForEffect(emp.ID, []uuid.UUID{g.Seats[3].ID, opp.ID, g.Seats[5].ID}); d != uuid.Nil {
			t.Errorf("with opponents in range nobody is found for the emperor, got %v", d)
		}
		g.Seats[3].Eliminated, g.Seats[5].Eliminated = true, true
		if got := g.GiftOpponentsLocked(emp.ID); len(got) != 0 {
			t.Errorf("no opponent is in range, got %v", got)
		}
		if d := g.ClosestDeciderToTheLeftForEffect(emp.ID, []uuid.UUID{g.Seats[3].ID, opp.ID, g.Seats[5].ID}); d != opp.ID {
			t.Errorf("the closest opponent to the left decides: got %v, want seat 4", d)
		}
		if got := g.decidingOpponentsLocked(emp.ID); !slices.Equal(got, []uuid.UUID{opp.ID}) {
			t.Errorf("the deciding opponent is seat 4 alone, got %v", got)
		}
		// CR 801.5a: what an out-of-range decider picks for someone
		// else's spell must be within their own range too.
		all := LegalTargets{}
		for _, p := range g.Seats {
			all.Players = append(all.Players, p.ID)
		}
		got := g.chooserReachesTargetsLocked(g.Seats[0].ID, all).Players
		if want := []uuid.UUID{g.Seats[0].ID, g.Seats[1].ID, g.Seats[5].ID}; !slices.Equal(got, want) {
			t.Errorf("a general picks only within their own range: got %v, want %v", got, want)
		}
	})
	// A free-for-all table finds nobody: the controller always chooses.
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		me := ffa.Seats[0].ID
		if d := ffa.ClosestDeciderToTheLeftForEffect(me, []uuid.UUID{ffa.Seats[2].ID}); d != uuid.Nil {
			t.Errorf("a free-for-all table found a decider: %v", d)
		}
		if got := ffa.GiftOpponentsLocked(me); len(got) != 3 {
			t.Errorf("a free-for-all table offers every other player, got %v", got)
		}
	})
}

// CR 801.13b: a prevention shield a spell or ability made prevents only
// what its controller's range reaches. "Prevent the next N damage that
// would be dealt to any target" names the recipient, so it shields only
// a player in range; "prevent all combat damage" (Fog) names neither,
// so it needs both the source and the recipient in range; a shield on a
// source needs only the source in range. The general on seat 0 reaches
// seats 5 and 1.
func TestEmperorShieldsPreventOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near, oppEmp := g.Seats[0], g.Seats[3], g.Seats[5], g.Seats[4]
	var mine, farSrc, nearSrc uuid.UUID
	g.WithWriteLock(func() {
		mine = pushReadyAttackerForTest(g, me.ID, "Healer", 1)
		farSrc = pushReadyAttackerForTest(g, oppEmp.ID, "Far Pinger", 1)
		nearSrc = pushReadyAttackerForTest(g, near.ID, "Near Pinger", 1)
		for _, who := range []uuid.UUID{near.ID, far.ID} {
			if !g.PreventNextDamageThisTurnForEffect(mine, who, 4, false, "Mending Hands") {
				t.Fatal("the shield was not registered")
			}
		}
	})
	nearLife, farLife := near.Life, far.Life
	g.WithWriteLock(func() {
		for _, who := range []uuid.UUID{near.ID, far.ID} {
			if err := g.DealDamageToPlayerForEffect(farSrc, who, 3); err != nil {
				t.Fatalf("damage: %v", err)
			}
		}
	})
	if near.Life != nearLife {
		t.Errorf("the shield on a player in range prevented nothing: life %d, was %d", near.Life, nearLife)
	}
	if far.Life != farLife-3 {
		t.Errorf("the shield on a player out of range prevented damage: life %d, was %d", far.Life, farLife)
	}

	g.WithWriteLock(func() {
		e := ScopedEffect{Controller: me.ID}
		dmg := func(src, to uuid.UUID) *ReplacementEvent {
			return &ReplacementEvent{Kind: RepEventDamage, DamageSource: src, DamageTarget: to, IsCombatDamage: true}
		}
		fog := Mod{Kind: ModPreventCombatDamage}
		if g.shieldWithinInfluenceLocked(e, fog, dmg(farSrc, near.ID)) {
			t.Error("Fog prevented damage from a source out of range (CR 801.13b's first example)")
		}
		if !g.shieldWithinInfluenceLocked(e, fog, dmg(nearSrc, me.ID)) {
			t.Error("Fog didn't prevent damage with both source and recipient in range")
		}
		if g.shieldWithinInfluenceLocked(e, fog, dmg(nearSrc, far.ID)) {
			t.Error("Fog prevented damage to a recipient out of range")
		}
		onSource := Mod{Kind: ModPreventFromSource}
		if !g.shieldWithinInfluenceLocked(e, onSource, dmg(nearSrc, far.ID)) {
			t.Error("a shield on a source in range didn't apply to its damage out of range")
		}
		if g.shieldWithinInfluenceLocked(e, onSource, dmg(farSrc, me.ID)) {
			t.Error("a shield on a source out of range applied")
		}
	})
	// At a free-for-all table every shield applies as before.
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		if !ffa.shieldWithinInfluenceLocked(ScopedEffect{Controller: ffa.Seats[0].ID}, Mod{Kind: ModPreventCombatDamage},
			&ReplacementEvent{Kind: RepEventDamage, DamageSource: uuid.New(), DamageTarget: ffa.Seats[2].ID}) {
			t.Error("a free-for-all shield was gated")
		}
	})
}

// CR 801.13a: a replacement that would make a spell or ability affect a
// player outside its controller's range does nothing for that part. The
// rule's example is Lava Axe into Captain's Maneuver: the next 3 of 5
// damage to Rob are dealt to Carissa instead, who is out of Alex's range,
// so Rob takes 2 and Carissa none. Here the general on seat 0 deals 5 to
// the general on seat 5, whose redirection sends the next 3 to the
// emperor on seat 4, two seats from seat 0 and out of a general's range.
func TestEmperorRedirectOutOfRangeDoesNothing(t *testing.T) {
	g := newEmperorGame(t)
	me, rob, carissa := g.Seats[0], g.Seats[5], g.Seats[4]
	var axe uuid.UUID
	g.WithWriteLock(func() {
		axe = pushReadyAttackerForTest(g, me.ID, "Lava Axe", 1)
		if !g.RedirectDamageThisTurnForEffect(DamageRedirection{
			Controller: rob.ID, ProtectPlayer: rob.ID, To: carissa.ID, Amount: 3, Label: "Captain's Maneuver",
		}) {
			t.Fatal("the redirection was not registered")
		}
	})
	robLife, carissaLife := rob.Life, carissa.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(axe, rob.ID, 5); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if rob.Life != robLife-2 {
		t.Errorf("Rob took %d, want 2", robLife-rob.Life)
	}
	if carissa.Life != carissaLife {
		t.Errorf("Carissa, out of range, took %d, want 0", carissaLife-carissa.Life)
	}
	// The same redirection to a player in range deals the 3 there.
	ally := g.Seats[1]
	g.WithWriteLock(func() {
		if !g.RedirectDamageThisTurnForEffect(DamageRedirection{
			Controller: rob.ID, ProtectPlayer: rob.ID, To: ally.ID, Amount: 3, Label: "Captain's Maneuver",
		}) {
			t.Fatal("the second redirection was not registered")
		}
	})
	robLife, allyLife := rob.Life, ally.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(axe, rob.ID, 5); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if rob.Life != robLife-2 || ally.Life != allyLife-3 {
		t.Errorf("in range the redirection deals 2 and 3: Rob took %d, seat 1 took %d", robLife-rob.Life, allyLife-ally.Life)
	}
}

// emperorDoorTold counts the runs of a keyed door's continuation, for
// TestEmperorSingleKeyedDoorsSkipWhatIsOutOfRange.
var (
	emperorDoorRuns int
	emperorDoorTold = RegisterTail("test/em5-door-told", func(_ *Game, _ TailOutcome) error {
		emperorDoorRuns++
		return nil
	})
)

// CR 801.10 at the single-object keyed doors: a keyed mill, random
// discard, discard of named cards, counter placement, scry or surveil of
// a player or object out of the resolving effect's controller's range
// does nothing, and its continuation still runs, told nothing happened.
// The same doors aimed in range work. The general on seat 0 reaches
// seat 5, not seat 3.
func TestEmperorSingleKeyedDoorsSkipWhatIsOutOfRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
	})
	tail := KeyedTail{Ref: emperorDoorTold, Player: me.ID}
	farLib, nearLib := far.Library.Size(), near.Library.Size()
	farHand, nearHand := far.Hand.Size(), near.Hand.Size()
	emperorDoorRuns = 0
	resolvingAs(g, me.ID, func() {
		for _, p := range []*Player{far, near} {
			if err := g.MillToZoneKeyedForEffect(p.ID, 2, ZoneGraveyard, MillUntil{}, tail); err != nil {
				t.Errorf("mill: %v", err)
			}
			if err := g.MillToZoneKeyedMovedForEffect(p.ID, 1, ZoneGraveyard, tail); err != nil {
				t.Errorf("mill those cards: %v", err)
			}
			if err := g.DiscardRandomKeyedForEffect(p.ID, 1, tail); err != nil {
				t.Errorf("discard at random: %v", err)
			}
			if err := g.DiscardCardsKeyedForEffect(p.ID, []uuid.UUID{p.Hand.Cards[0].InstanceID}, uuid.Nil, tail); err != nil {
				t.Errorf("discard: %v", err)
			}
		}
		for _, id := range []uuid.UUID{farBear, nearBear} {
			if err := g.AddCounterByKeyedForEffect(me.ID, id, "+1/+1", 1, tail); err != nil {
				t.Errorf("counter: %v", err)
			}
		}
		g.ScryKeyedForEffect(far.ID, uuid.Nil, 2, tail)
		g.SurveilKeyedForEffect(far.ID, uuid.Nil, 2, tail)
	})
	if far.Library.Size() != farLib || far.Hand.Size() != farHand {
		t.Errorf("out of range: library %d→%d, hand %d→%d; want both unchanged", farLib, far.Library.Size(), farHand, far.Hand.Size())
	}
	if near.Library.Size() != nearLib-3 || near.Hand.Size() != nearHand-2 {
		t.Errorf("in range: library %d→%d (want -3), hand %d→%d (want -2)", nearLib, near.Library.Size(), nearHand, near.Hand.Size())
	}
	if c, _ := battlefieldCardByID(g, farBear); c.Counters["+1/+1"] != 0 {
		t.Error("a counter landed on a creature out of range")
	}
	if c, _ := battlefieldCardByID(g, nearBear); c.Counters["+1/+1"] != 1 {
		t.Error("no counter landed on a creature in range")
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == far.ID && (c.Kind == PendingChoiceScry || c.Kind == PendingChoiceSurveil) {
			t.Errorf("a player out of range was asked to %s", c.Kind)
		}
	}
	// The seven doors aimed out of range and the five in range all told
	// their continuation (a scry or surveil of nothing runs it at once).
	if emperorDoorRuns != 12 {
		t.Errorf("the continuations ran %d times, want 12 (every door, in range or not)", emperorDoorRuns)
	}
}

// CR 801.10 for the fire-and-forget batches a mass effect uses: "destroy
// all creatures" (Wrath of God, Damnation, Day of Judgment), "exile all",
// "return all to their owners' hands" and "each player sacrifices all".
// Each does nothing to a permanent out of its controller's range, as the
// keyed batches and the single-permanent doors already didn't (#8523,
// em7). A general on seat 0 reaches seats 1 and 5, never seat 3.
func TestEmperorMassEffectsSkipWhatIsOutOfRange(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func(g *Game, ids []uuid.UUID)
	}{
		{"destroy", func(g *Game, ids []uuid.UUID) { g.DestroyPermanentsForEffect(ids) }},
		{"exile", func(g *Game, ids []uuid.UUID) { g.ExileCardsForEffect(ids) }},
		{"exile linked", func(g *Game, ids []uuid.UUID) { g.ExileCardsLinkedForEffect(ObjectRef{}, ids) }},
		{"bounce", func(g *Game, ids []uuid.UUID) { g.BounceCardsToHandForEffect(ids) }},
		{"sacrifice", func(g *Game, ids []uuid.UUID) { g.SacrificeAllForEffect(uuid.Nil, ids) }},
	} {
		g := newEmperorGame(t)
		me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
		var farBear, nearBear, mine uuid.UUID
		g.WithWriteLock(func() {
			farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
			nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
			mine = pushReadyAttackerForTest(g, me.ID, "My Bear", 2)
		})
		resolvingAs(g, me.ID, func() { c.run(g, []uuid.UUID{farBear, nearBear, mine}) })
		if _, ok := battlefieldCardByID(g, farBear); !ok {
			t.Errorf("%s: a creature out of range left the battlefield", c.name)
		}
		for _, id := range []uuid.UUID{nearBear, mine} {
			if _, ok := battlefieldCardByID(g, id); ok {
				t.Errorf("%s: a creature in range stayed: %v", c.name, id)
			}
		}
	}
}

// CR 801.7a (#9148), the rule's own example: "Carissa controls a
// Runeclaw Bear owned by Alex and they each control an Extractor Demon
// ... The Runeclaw Bear is destroyed and is put into Alex's graveyard.
// The ability of Alex's Extractor Demon doesn't trigger because the
// leaves-the-battlefield event was outside Alex's range of influence. The
// ability of Carissa's Extractor Demon does trigger, even though the
// creature is going to a graveyard outside her range." Carissa is the
// general on seat 0 and Alex sits across, on seat 3: out of each other's
// range.
func TestEmperorLeavesTheBattlefieldLooksBack(t *testing.T) {
	g := newEmperorGame(t)
	carissa, alex := g.Seats[0], g.Seats[3]
	bear := Card{InstanceID: uuid.New(), Name: "Runeclaw Bear", TypeLine: "Creature — Bear", Owner: alex.ID, Controller: alex.ID}
	g.WithWriteLock(func() { alex.Graveyard.PushTop(bear) })
	died := Event{Kind: EventLTB, CardID: bear.InstanceID, LastKnownController: carissa.ID}
	carissasDemon := Card{InstanceID: uuid.New(), Owner: carissa.ID, Controller: carissa.ID}
	alexsDemon := Card{InstanceID: uuid.New(), Owner: alex.ID, Controller: alex.ID}
	g.WithWriteLock(func() {
		if !g.triggerEventInInfluenceLocked(died, carissasDemon) {
			t.Error("Carissa's Extractor Demon doesn't trigger, though the bear left the battlefield under her control")
		}
		if g.triggerEventInInfluenceLocked(died, alexsDemon) {
			t.Error("Alex's Extractor Demon triggers on a leaves-the-battlefield event outside his range")
		}
		// An event with no last-known controller keeps the after-state.
		moved := Event{Kind: EventZoneMove, CardID: bear.InstanceID}
		if !g.triggerEventInInfluenceLocked(moved, alexsDemon) || g.triggerEventInInfluenceLocked(moved, carissasDemon) {
			t.Error("a card in a graveyard is not placed with its owner")
		}
	})
}

// CR 801.7a (#8523) for a control change: "If a trigger event includes an
// object moving out of or into a player's range of influence, use the game
// state before or after the event as appropriate." A permanent's own
// control-change trigger ("when you gain control of ~ from another
// player", "when you lose control of ~") is placed with the player it is
// about, so it triggers though the other player is out of that player's
// range. A watcher that sees another permanent change hands still needs
// both players in range (CR 801.7: the event happens entirely within it).
func TestEmperorControlChangeLooksBeforeOrAfter(t *testing.T) {
	g := newEmperorGame(t)
	gainer, loser, near := g.Seats[0], g.Seats[3], g.Seats[5]
	g.WithWriteLock(func() {
		if g.WithinInfluenceLocked(gainer.ID, loser.ID) || g.WithinInfluenceLocked(loser.ID, gainer.ID) {
			t.Fatal("seats 0 and 3 are in each other's range; the test needs them apart")
		}
		if !g.WithinInfluenceLocked(near.ID, gainer.ID) || g.WithinInfluenceLocked(near.ID, loser.ID) {
			t.Fatal("seat 5 should reach seat 0 and not seat 3")
		}
	})
	moved := Card{InstanceID: uuid.New(), Name: "Risky Move", TypeLine: "Enchantment", Owner: loser.ID, Controller: gainer.ID}
	changed := Event{Kind: EventControlChanged, Actor: gainer.ID, Target: loser.ID, CardID: moved.InstanceID}
	watcher := Card{InstanceID: uuid.New(), Owner: near.ID, Controller: near.ID}
	g.WithWriteLock(func() {
		if !g.triggerEventInInfluenceLocked(changed, moved) {
			t.Error("the permanent's own control-change trigger doesn't trigger, though it came under its new controller")
		}
		if g.triggerEventInInfluenceLocked(changed, watcher) {
			t.Error("a watcher triggers on a control change whose losing player is outside its range")
		}
	})
}
