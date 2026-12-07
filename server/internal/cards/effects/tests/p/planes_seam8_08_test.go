package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planes of seam S8-08 (#6479): triggers whose targets are chosen by a
// player other than the planar controller.

var (
	PlaneJacesCapenna = effectstest.PlaneFixture{Oracle: "ac410778-30be-4f32-9731-0df2e066871a", Name: "Jace's Capenna", TypeLine: "Plane — New Capenna"}
	PlaneGrandOssuary = effectstest.PlaneFixture{Oracle: "fb9651f5-1aec-4812-a044-3c1b60e6651f", Name: "Grand Ossuary", TypeLine: "Plane — Ravnica"}
	PlaneOrzhova      = effectstest.PlaneFixture{Oracle: "c7241e4b-d2c7-4801-96a3-91bb998953a1", Name: "Orzhova", TypeLine: "Plane — Ravnica"}
	PlaneIzzetMaze    = effectstest.PlaneFixture{Oracle: "e5f8b2bb-e9bb-4a0a-aa88-7fa0299f52a9", Name: "Izzet Steam Maze", TypeLine: "Plane — Ravnica"}
	PlaneGlenElendra  = effectstest.PlaneFixture{Oracle: "662e5245-73e4-49ba-aece-c73f1bea7b6a", Name: "Glen Elendra", TypeLine: "Plane — Lorwyn"}
	PlaneImmersturm   = effectstest.PlaneFixture{Oracle: "ece3b5ed-3c07-4586-bf99-72bc1aa6ccef", Name: "Immersturm", TypeLine: "Plane — Valla"}
)

func TestJacesCapennaMakesAnAngelOnPlaneswalkAndUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneJacesCapenna)
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, PlaneJacesCapenna.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 1 {
		t.Fatalf("%d Angels after planeswalking here, want 1", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, next.ID, "Angel")); n != 1 {
		t.Errorf("%d Angels for the new planar controller at their upkeep, want 1", n)
	}
}

func TestJacesCapennaTheDeadAngelsControllerChoosesWhatToDestroy(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	angel := effectstest.B12Creature(g, opp.ID, "Their Angel", "Creature — Angel", 2, 2)
	rock := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, angel); err != nil {
		t.Fatalf("kill the Angel: %v", err)
	}
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if ch.Chooser != opp.ID {
		t.Fatalf("the prompt is for %s, want the dead Angel's controller %s", ch.Chooser, opp.ID)
	}
	if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err == nil {
		t.Fatal("a creature was accepted as a noncreature permanent")
	}
	if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: rock}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the chosen noncreature permanent survived")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature was destroyed")
	}
}

func TestJacesCapennaIgnoresANonAngelDeath(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.OpponentOf(g)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, bear); err != nil {
		t.Fatalf("kill: %v", err)
	}
	g.RunStateChecksForTest()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			t.Fatal("a non-Angel death triggered the plane")
		}
	}
}

func TestJacesCapennaChaosMakesAnAngelPerPlanarRollThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	// No roll this turn: chaos from an effect makes none.
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, uuid.Nil) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 0 {
		t.Fatalf("%d Angels with no roll this turn, want 0", n)
	}
	g.WithWriteLock(func() {
		g.Planechase.RolledTurnSeq = g.Turn.Seq
		g.Planechase.Rolled = []game.PlanarRollCount{{Player: me.ID, N: 2}, {Player: opp.ID, N: 1}}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 3 {
		t.Errorf("%d Angels after three rolls this turn by two players, want 3", n)
	}
}

func TestImmersturmTheEnteringCreaturesControllerChoosesAndDeals(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneImmersturm)
	for _, yes := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, PlaneImmersturm)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		victim := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
		effectstest.EnterFromHand(t, g, opp.ID, "Hill Giant", "Creature — Giant", "")
		ch := effectstest.PickTargetPrompt(t, g)
		if ch.Chooser != opp.ID {
			t.Fatalf("the prompt is for %s, want the entering creature's controller %s (not the planar controller %s)", ch.Chooser, opp.ID, me.ID)
		}
		life := victim.Life
		if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID}); err != nil {
			t.Fatalf("pick: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerConfirmFor(t, g, opp, yes)
		want := life
		if yes {
			want = life - 2 // EnterFromHand's 2/1
		}
		if victim.Life != want {
			t.Errorf("yes=%v: victim life %d → %d, want %d", yes, life, victim.Life, want)
		}
	}
}

func TestImmersturmChaosBlinksTheTargetBackToItsOwner(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneImmersturm)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.B12Creature(g, opp.ID, "Stolen Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].Controller = me.ID
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Fatal("the creature was not exiled (it is the same object)")
	}
	back := s808OnBattlefield(t, g, "Stolen Bear")
	if c := effectstest.TmtB1Card(t, g, back); c.Controller != opp.ID {
		t.Errorf("the creature came back under %s, want its owner %s", c.Controller, opp.ID)
	}
	// It entered, so the first ability asks its controller.
	if ch := effectstest.PickTargetPrompt(t, g); ch.Chooser != opp.ID {
		t.Errorf("the returning creature's entry asked %s, want its owner %s", ch.Chooser, opp.ID)
	}
}

// s808OnBattlefield is the battlefield permanent named name.
func s808OnBattlefield(t *testing.T, g *game.Game, name string) uuid.UUID {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.InstanceID
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return uuid.Nil
}

func TestGrandOssuaryTheDeadCreaturesControllerDistributesItsPower(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneGrandOssuary)
	g, _ := effectstest.NewPlaneGame(t, PlaneGrandOssuary)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	dead := effectstest.B12Creature(g, opp.ID, "Their Giant", "Creature — Giant", 3, 3)
	a := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	b := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, dead); err != nil {
		t.Fatalf("kill: %v", err)
	}
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if ch.Chooser != opp.ID {
		t.Fatalf("the prompt is for %s, want the dead creature's controller %s", ch.Chooser, opp.ID)
	}
	card := func(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(mine)}, nil); err == nil {
		t.Fatal("a creature the chooser does not control was accepted")
	}
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(a), card(b)}, map[uuid.UUID]int{a: 2, b: 2}); err == nil {
		t.Fatal("a division of 4 was accepted for a 3-power creature")
	}
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(a), card(b)}, map[uuid.UUID]int{a: 2, b: 1}); err != nil {
		t.Fatalf("divide: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.TmtB1Card(t, g, a).Counters[game.CounterPlusOne]; got != 2 {
		t.Errorf("the Elf has %d +1/+1 counters, want 2", got)
	}
	if got := effectstest.TmtB1Card(t, g, b).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("the Bear has %d +1/+1 counters, want 1", got)
	}
}

func TestGrandOssuaryChaosTradesEachPlayersCreaturesForSaprolingsThenPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneGrandOssuary)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	m1 := effectstest.B12Creature(g, me.ID, "My Giant", "Creature — Giant", 3, 3)
	m2 := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	o1 := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{m1, m2, o1} {
		if g.Battlefield.Contains(id) {
			t.Error("a creature was not exiled")
		}
	}
	if n := len(s702Tokens(g, me.ID, "Saproling")); n != 5 {
		t.Errorf("%d Saprolings for the planar controller, want 5", n)
	}
	if n := len(s702Tokens(g, opp.ID, "Saproling")); n != 1 {
		t.Errorf("%d Saprolings for the opponent, want 1", n)
	}
	if _, ok := effectstest.FaceUpPlane(g, PlaneGrandOssuary.Oracle); ok {
		t.Error("the planar controller did not planeswalk away")
	}
}

func TestOrzhovaChaosExilesUpToOneCreatureCardFromEachOpponentsGraveyard(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneOrzhova)
	g, _ := effectstest.NewPlaneGame(t, PlaneOrzhova)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	var mine, theirs, theirs2, other, spell uuid.UUID
	g.WithWriteLock(func() {
		mine = effectstest.PushGraveyardCardTyped(me, "My Dead Bear", "Creature — Bear")
		theirs = effectstest.PushGraveyardCardTyped(opp, "Their Dead Bear", "Creature — Bear")
		theirs2 = effectstest.PushGraveyardCardTyped(opp, "Their Dead Elf", "Creature — Elf")
		spell = effectstest.PushGraveyardCardTyped(opp, "Their Spell", "Sorcery")
		other = effectstest.PushGraveyardCardTyped(third, "Third Dead Bear", "Creature — Bear")
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	picked := map[uuid.UUID]bool{}
	for range 4 {
		var ch *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePickTarget {
				ch = c
			}
		}
		if ch == nil {
			break
		}
		if ch.Chooser != me.ID {
			t.Fatalf("the prompt is for %s, want the planar controller", ch.Chooser)
		}
		for _, bad := range []uuid.UUID{mine, spell} {
			if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bad}); err == nil {
				t.Fatal("a card outside an opponent's creature cards was accepted")
			}
		}
		// The opponent's clause takes one card; the second is refused.
		if err := g.ResolvePickTargets(ch.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}, {Kind: game.TargetCard, ID: theirs2}}); err == nil {
			t.Fatal("two cards from one opponent's graveyard were accepted")
		}
		for _, id := range []uuid.UUID{theirs, other} {
			if picked[id] {
				continue
			}
			if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: id}); err == nil {
				picked[id] = true
				break
			}
		}
	}
	if !picked[theirs] || !picked[other] {
		t.Fatalf("picked %v, want one card from each opponent with one", picked)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(theirs) || third.Graveyard.Contains(other) {
		t.Error("a chosen card was not exiled")
	}
	if !opp.Graveyard.Contains(theirs2) || !me.Graveyard.Contains(mine) {
		t.Error("an unchosen card left its graveyard")
	}
}

func TestOrzhovaPlaneswalkingAwayReturnsEveryCreatureCardToItsOwner(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneOrzhova)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	var mine, theirs, spell uuid.UUID
	g.WithWriteLock(func() {
		mine = effectstest.PushGraveyardCardTyped(me, "My Dead Bear", "Creature — Bear")
		theirs = effectstest.PushGraveyardCardTyped(opp, "Their Dead Bear", "Creature — Bear")
		spell = effectstest.PushGraveyardCardTyped(opp, "Their Spell", "Sorcery")
	})
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.PassPriorityAroundTable(t, g)
	for id, owner := range map[uuid.UUID]uuid.UUID{mine: me.ID, theirs: opp.ID} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("a creature card did not return")
			continue
		}
		if c := effectstest.TmtB1Card(t, g, id); c.Controller != owner {
			t.Errorf("a creature returned under %s, want its owner %s", c.Controller, owner)
		}
	}
	if !opp.Graveyard.Contains(spell) {
		t.Error("a noncreature card left the graveyard")
	}
}

func TestIzzetSteamMazeTheCasterCopiesTheirOwnSpell(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneIzzetMaze)
	g, _ := effectstest.NewPlaneGame(t, PlaneIzzetMaze)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	before := me.Life
	effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "{R}",
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	asked := false
	for range 48 {
		if p := effectstest.TriggerOrderPromptFor(g, me.ID); p != nil {
			if err := g.ResolveTriggerOrder(p.ID, me.ID, append([]uuid.UUID(nil), p.TriggerOrderIDs...)); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			continue
		}
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			t.Fatal("the planar controller was asked about the caster's copy")
		}
		if p := effectstest.LatestPickTarget(g, opp.ID); p != nil {
			asked = true
			if err := g.ResolvePickTarget(p.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !asked {
		t.Error("the caster, who copied the spell, was not asked for new targets")
	}
	if me.Life != before-6 {
		t.Errorf("life %d -> %d, want 6 damage (the Bolt and its copy)", before, me.Life)
	}
}

func TestIzzetSteamMazeChaosMakesYourInstantsAndSorceriesCostThreeLessThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneIzzetMaze)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	early := effectstest.TrekB39Hand(g, me, "Early Ponder", "Sorcery", "{3}{U}", "", 0, 0)
	effectstest.FloatMana(t, g, me, "{U}")
	if err := g.CastSpell(me.ID, early, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a sorcery cost {3} less before chaos ensued")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	bear := effectstest.TrekB39Hand(g, me, "Bear", "Creature — Bear", "{3}{U}", "", 2, 2)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a creature spell was reduced")
	}
	spell := effectstest.TrekB39Hand(g, me, "Ponder Later", "Sorcery", "{3}{U}", "", 0, 0)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("the sorcery did not cost {3} less this turn after planeswalking away: %v", err)
	}
}

// s808ToEndOfCombat attacks `defender` with `attacker` and walks to the end
// of combat step, unblocked.
func s808ToEndOfCombat(t *testing.T, g *game.Game, attacker, defender uuid.UUID) {
	t.Helper()
	effectstest.AttackWith(t, g, defender, attacker)
	for i := 0; i < 20 && g.Turn.Step != game.StepEndCombat; i++ {
		if len(g.StackMeta) > 0 {
			effectstest.PassPriorityAroundTable(t, g)
			continue
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if g.Turn.Step != game.StepEndCombat {
		t.Fatalf("never reached end of combat (at %s)", g.Turn.Step)
	}
}

func TestGlenElendraExchangesTheHitterForACreatureOfThePlayerItHit(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneGlenElendra)
	for _, yes := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, PlaneGlenElendra)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
		hitter := effectstest.B12Creature(g, me.ID, "My Hitter", "Creature — Giant", 3, 3)
		idle := effectstest.B12Creature(g, me.ID, "My Idle Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Elk", "Creature — Elk", 2, 2)
		stranger := effectstest.B12Creature(g, third.ID, "Third Elk", "Creature — Elk", 2, 2)
		life := opp.Life
		s808ToEndOfCombat(t, g, hitter, opp.ID)
		if opp.Life != life-3 {
			t.Fatalf("the hitter dealt %d, want 3", life-opp.Life)
		}
		ch := effectstest.PickTargetPrompt(t, g)
		if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: idle}); err == nil {
			t.Fatal("a creature that dealt no combat damage was accepted")
		}
		if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: hitter}); err != nil {
			t.Fatalf("pick the hitter: %v", err)
		}
		ch = effectstest.PickTargetPrompt(t, g)
		if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: stranger}); err == nil {
			t.Fatal("a creature of a player the hitter did not hit was accepted")
		}
		if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err != nil {
			t.Fatalf("pick theirs: %v", err)
		}
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		h, th := effectstest.TmtB1Card(t, g, hitter), effectstest.TmtB1Card(t, g, theirs)
		if yes && (h.Controller != opp.ID || th.Controller != me.ID) {
			t.Errorf("after the exchange: hitter under %s, theirs under %s", h.Controller, th.Controller)
		}
		if !yes && (h.Controller != me.ID || th.Controller != opp.ID) {
			t.Error("declining still exchanged")
		}
	}
}

func TestGlenElendraDoesNotTriggerWithoutAHitThisCombat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneGlenElendra)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	attacker := effectstest.B12Creature(g, me.ID, "My Hitter", "Creature — Giant", 3, 3)
	effectstest.B12Creature(g, opp.ID, "Their Elk", "Creature — Elk", 2, 2)
	// A hit recorded for an earlier combat phase of the turn does not count.
	epoch := effectstest.TmtB1Card(t, g, attacker).ObjectEpoch
	g.WithWriteLock(func() {
		g.TurnTally.CombatDamageByPhase = append(g.TurnTally.CombatDamageByPhase, game.CombatDamagePhaseRecord{
			Source: attacker, Epoch: epoch, Victim: opp.ID, Phase: -1,
		})
	})
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			t.Fatal("the trigger asked for targets with no creature that dealt combat damage this combat")
		}
	}
}

func TestGlenElendraChaosTakesBackACreatureYouOwn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneGlenElendra)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == mine {
				g.Battlefield.Cards[i].Controller = opp.ID
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err == nil {
		t.Fatal("a creature you don't own was accepted")
	}
	if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: mine}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.ToNextUpkeep(t, g)
	g.BumpLayerVersionForTest()
	if c := effectstest.TmtB1Card(t, g, mine); c.Controller != me.ID {
		t.Errorf("the creature is under %s, want its owner %s for good", c.Controller, me.ID)
	}
}
