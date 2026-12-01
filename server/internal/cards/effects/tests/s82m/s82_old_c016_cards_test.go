package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c016_cards_test.go — S82 gap batch c016 (#5560 Commander 2013,
// #5562 Duel Decks: Phyrexia vs. the Coalition). Every test plays the real
// catalog entry through the engine.

const (
	c016Dirge        = "be7b16ef-32aa-40d5-b287-c5e79d52d6b9"
	c016Roost        = "b5ff42a1-1ac4-472b-8479-5e3749845305"
	c016Mirari       = "8f6a2fce-719e-4745-80d3-aabce5c9bafa"
	c016Molten       = "21390513-1ed0-48f2-a7fa-020da8f803c0"
	c016RoughTumble  = "5e2bf834-7f92-4da5-beac-0dad817dc233"
	c016Skyscribing  = "c3416e6c-ec46-410c-ab80-6e8fdb89f42d"
	c016SoulManip    = "419c2ae1-fec7-4c27-a7a0-99f777abb4de"
	c016Thunderstaff = "1a88a378-051c-42b4-bd0e-9c40ae8efea6"
	c016Uyo          = "93da1e63-54d6-4b05-af91-f13e7e111176"
	c016Equenaut     = "028335db-58f6-47fe-8c6a-f336d0d91fb1"
)

func TestS82OldC016EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c016Dirge: "Dirge of Dread", c016Roost: "Leafdrake Roost", c016Mirari: "Mirari", c016Molten: "Molten Disaster",
		c016RoughTumble: "Rough", c016RoughTumble + "#1": "Tumble", c016Skyscribing: "Skyscribing",
		c016SoulManip: "Soul Manipulation", c016Thunderstaff: "Thunderstaff", c016Uyo: "Uyo, Silent Prophet",
		c016Equenaut: "Freewind Equenaut",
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

// c016Split puts Rough // Tumble in `owner`'s hand as a split card.
func c016Split(owner *game.Player) uuid.UUID {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: c016RoughTumble, Layout: game.LayoutSplit, Owner: owner.ID, Controller: owner.ID,
		Faces: []game.Face{
			{Name: "Rough", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleText: "Rough deals 2 damage to each creature without flying."},
			{Name: "Tumble", TypeLine: "Sorcery", ManaCost: "{5}{R}", OracleText: "Tumble deals 6 damage to each creature with flying."},
		},
	}
	c.SettleImported()
	owner.Hand.PushTop(c)
	return c.InstanceID
}

func TestS82OldC016RoughHitsGroundCreaturesAndTumbleHitsFlyers(t *testing.T) {
	for _, tc := range []struct {
		face               int
		wantBird, wantBear int
	}{{0, 0, 2}, {1, 6, 0}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
			Power: 1, Toughness: 9, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 9)
		id := c016Split(me)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Face: tc.face}); err != nil {
			t.Fatalf("face %d: cast: %v", tc.face, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.DamageMarkedOn(g, bird); got != tc.wantBird {
			t.Errorf("face %d: the flyer took %d, want %d", tc.face, got, tc.wantBird)
		}
		if got := effectstest.DamageMarkedOn(g, bear); got != tc.wantBear {
			t.Errorf("face %d: the ground creature took %d, want %d", tc.face, got, tc.wantBear)
		}
	}
}

func c016CastMolten(t *testing.T, g *game.Game, me *game.Player, x int, kicked bool) uuid.UUID {
	t.Helper()
	id := effectstest.HandCardFull(me, "Molten Disaster", "Sorcery", "{X}{R}{R}", c016Molten, []string{"R"})
	effectstest.FillPoolColored(me, "R", 3)
	effectstest.FillPool(me, x)
	params := game.CastSpellParams{XValue: x}
	if kicked {
		params.OptionalCosts = []int{0}
	}
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast Molten Disaster (kicked=%v): %v", kicked, err)
	}
	return id
}

func TestS82OldC016MoltenDisasterHitsNonFlyersAndEveryPlayerForX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 9, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 9)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	c016CastMolten(t, g, me, 3, false)
	if g.SplitSecondActive {
		t.Error("an unkicked Molten Disaster has split second")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bear); got != 3 {
		t.Errorf("the ground creature took %d, want 3", got)
	}
	if got := effectstest.DamageMarkedOn(g, bird); got != 0 {
		t.Errorf("the flyer took %d, want 0", got)
	}
	for _, p := range g.Seats {
		if p.Life != before[p.ID]-3 {
			t.Errorf("a player's life %d → %d, want -3", before[p.ID], p.Life)
		}
	}
}

func TestS82OldC016MoltenDisasterHasSplitSecondOnlyWhenKicked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	id := c016CastMolten(t, g, me, 1, true)
	if !g.SplitSecondActive {
		t.Fatal("a kicked Molten Disaster on the stack does not have split second")
	}
	if !g.SpellHasSplitSecondForEffect(id) {
		t.Error("the spell is not reported as having split second")
	}
	// Nobody can respond while it is on the stack.
	bolt := effectstest.HandCardFull(opp, "Shock", "Instant", "", "", []string{"R"})
	if err := g.CastSpell(opp.ID, bolt, game.CastSpellParams{Strict: true}); !errors.Is(err, game.ErrSplitSecondActive) {
		t.Errorf("a response was not refused for split second: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.SplitSecondActive {
		t.Error("split second outlived the spell")
	}
	// The kicker really was paid and X was 1: one damage to each player.
	if opp.Life != life-1 {
		t.Errorf("life %d → %d, want -1", life, opp.Life)
	}
}

func TestS82OldC016SkyscribingDrawsXForEachPlayerAndForecastsOncePerUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		for i := 0; i < 6; i++ {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	}
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = len(p.Hand.Cards)
	}
	id := effectstest.HandCardFull(me, "Skyscribing", "Sorcery", "{X}{U}{U}", c016Skyscribing, []string{"U"})
	hands[me.ID]++
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.FillPool(me, 2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	hands[me.ID]--
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if len(p.Hand.Cards) != hands[p.ID]+2 {
			t.Errorf("a player's hand %d → %d, want +2", hands[p.ID], len(p.Hand.Cards))
		}
	}

	// Forecast: only in my upkeep, only once, and the card stays in hand.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	for _, p := range g2.Seats {
		for i := 0; i < 6; i++ {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	}
	card := effectstest.HandCardFull(me2, "Skyscribing", "Sorcery", "{X}{U}{U}", c016Skyscribing, []string{"U"})
	effectstest.AdvanceToMain(t, g2)
	effectstest.FillPoolColored(me2, "U", 1)
	effectstest.FillPool(me2, 2)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("forecast was activated outside the upkeep")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g2)
	effectstest.AdvanceToUpkeepOf(t, g2, 0)
	hands2 := map[uuid.UUID]int{}
	for _, p := range g2.Seats {
		hands2[p.ID] = len(p.Hand.Cards)
	}
	effectstest.FillPoolColored(me2, "U", 1)
	effectstest.FillPool(me2, 4)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	for _, p := range g2.Seats {
		if len(p.Hand.Cards) != hands2[p.ID]+1 {
			t.Errorf("forecast: a player's hand %d → %d, want +1", hands2[p.ID], len(p.Hand.Cards))
		}
	}
	if !effectstest.HandHasID(me2, card) {
		t.Error("the forecast card left the hand")
	}
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("forecast was activated twice in one turn")
	}
}

func TestS82OldC016SoulManipulationCountersAndReturnsInOrder(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	dead := effectstest.PushCatalogGraveyardCard(me, "Dead Bear", "Creature — Bear", "", 2, 2)
	bear := effectstest.B13HandCard(me, "Spell Bear", "Creature — Bear", "")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Bear: %v", err)
	}
	sm := effectstest.B13HandCard(me, "Soul Manipulation", "Instant", c016SoulManip)
	if err := g.CastSpell(me.ID, sm, game.CastSpellParams{Modes: []int{0, 1}, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: bear}, {Kind: game.TargetCard, ID: dead},
	}}); err != nil {
		t.Fatalf("cast Soul Manipulation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || !me.Graveyard.Contains(bear) {
		t.Error("the creature spell was not countered")
	}
	if !effectstest.HandHasID(me, dead) {
		t.Error("the creature card was not returned to hand")
	}
}

func TestS82OldC016SoulManipulationReturnModeAloneAndNoInstantCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	dead := effectstest.PushCatalogGraveyardCard(me, "Dead Bear", "Creature — Bear", "", 2, 2)
	sm := effectstest.B13HandCard(me, "Soul Manipulation", "Instant", c016SoulManip)
	if err := g.CastSpell(me.ID, sm, game.CastSpellParams{Modes: []int{1}, Targets: effectstest.B16TargetCard(dead)}); err != nil {
		t.Fatalf("cast the return mode alone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HandHasID(me, dead) {
		t.Error("the creature card was not returned to hand")
	}
	// The counter mode cannot target a noncreature spell.
	opp := g.Seats[1]
	bolt := effectstest.B13OpponentCasts(t, g, opp, "Their Bolt", "Instant", "", "{R}", nil)
	sm2 := effectstest.B13HandCard(me, "Soul Manipulation", "Instant", c016SoulManip)
	if err := g.CastSpell(me.ID, sm2, game.CastSpellParams{Strict: true, Modes: []int{0}, Targets: effectstest.B16TargetCard(bolt)}); err == nil {
		t.Error("Soul Manipulation countered an instant spell")
	}
}

func c016RunMirari(t *testing.T, pay bool) int {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Mirari", "Legendary Artifact", c016Mirari, false)
	life := opp.Life
	effectstest.CastFromSeat(t, g, me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	effectstest.AnswerPayUnless(t, g, me.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("retarget: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	return life - opp.Life
}

func TestS82OldC016MirariCopiesAnInstantOrSorceryWhenYouPayThree(t *testing.T) {
	if got := c016RunMirari(t, true); got != 6 {
		t.Errorf("paid: the opponent lost %d, want 6 (Bolt and its copy)", got)
	}
	if got := c016RunMirari(t, false); got != 3 {
		t.Errorf("declined: the opponent lost %d, want 3 (no copy)", got)
	}
}

func TestS82OldC016ThunderstaffPreventsOneCombatDamageWhileUntappedAndPumpsAttackers(t *testing.T) {
	for _, tc := range []struct {
		tapped bool
		want   int
	}{{false, 2}, {true, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		staff := effectstest.PushCatalogPermanent(g, me.ID, "Thunderstaff", "Artifact", c016Thunderstaff, false)
		if tc.tapped {
			effectstest.TapForTest(t, g, staff)
		}
		effectstest.AdvanceToMainOf(t, g, 1)
		attacker := effectstest.B12Creature(g, g.Seats[1].ID, "Ogre", "Creature — Ogre", 3, 3)
		life := me.Life
		effectstest.DeclareAttack(t, g, me.ID, attacker)
		effectstest.LockInAttacks(t, g)
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		if got := life - me.Life; got != tc.want {
			t.Errorf("tapped=%v: combat damage taken %d, want %d", tc.tapped, got, tc.want)
		}
	}
	// Noncombat damage from a creature is not prevented.
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Thunderstaff", "Artifact", c016Thunderstaff, false)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(ogre, me.ID, 3) })
	if got := life - me.Life; got != 3 {
		t.Errorf("noncombat damage taken %d, want 3", got)
	}
}

func TestS82OldC016ThunderstaffPumpsAttackingCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	staff := effectstest.PushCatalogPermanent(g, me.ID, "Thunderstaff", "Artifact", c016Thunderstaff, false)
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, staff, 0, game.ActivateAbilityParams{})
	if p, _ := effectstest.PtOf(t, g, attacker); p != 3 {
		t.Errorf("the attacker has power %d, want 3", p)
	}
	if p, _ := effectstest.PtOf(t, g, idle); p != 2 {
		t.Errorf("the idle creature has power %d, want 2", p)
	}
	if !effectstest.PermanentTapped(g, staff) {
		t.Error("the staff was not tapped to pay")
	}
}

func TestS82OldC016UyoCopiesASpellForTwoLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	uyo := effectstest.B12Push(g, me.ID, "Uyo, Silent Prophet", "Legendary Creature — Moonfolk Wizard", c016Uyo, 4, 4)
	if !effectstest.HasKeywordOnBattlefield(t, g, uyo, "flying") {
		t.Error("no flying")
	}
	l1 := effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	l2 := effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	life := opp.Life
	bolt := effectstest.CastFromSeat(t, g, me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, uyo, 0, game.ActivateAbilityParams{Strict: true,
		ReturnIDs: []uuid.UUID{l1, l2}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bolt}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(l1) || g.Battlefield.Contains(l2) {
		t.Error("the lands were not returned as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		_ = g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
		effectstest.PassPriorityAroundTable(t, g)
	}
	if opp.Life != life-6 {
		t.Errorf("life %d → %d, want -6 (Bolt and its copy)", life, opp.Life)
	}
	// With fewer than two lands it cannot be activated.
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, uyo, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no lands to return")
	}
}

func TestS82OldC016DirgeOfDreadGivesEveryCreatureFearAndCyclesForOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Dirge of Dread", "Sorcery", c016Dirge, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "fear") {
			t.Errorf("creature %s has no fear", id)
		}
	}

	// Cycling: a card in hand, the cycle trigger gives one creature fear.
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	effectstest.AdvanceToMain(t, g2)
	target := effectstest.B12Creature(g2, opp2.ID, "Target", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g2, me2.ID, "Other", "Creature — Bear", 2, 2)
	card := effectstest.HandCardFull(me2, "Dirge of Dread", "Sorcery", "{2}{B}", c016Dirge, []string{"B"})
	me2.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me2.ID, Controller: me2.ID})
	effectstest.FillPoolColored(me2, "B", 1)
	effectstest.FillPool(me2, 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	for i := 0; i < 8; i++ {
		switch {
		case c016PendingKind(g2, game.PendingChoicePickTarget):
			effectstest.AnswerFirstPickTarget(t, g2)
		case c016PendingKind(g2, game.PendingChoiceTriggerPrompt):
			effectstest.AnswerLatestTriggerPrompt(t, g2, me2.ID, true)
		default:
			effectstest.PassPriorityAroundTable(t, g2)
		}
	}
	got := 0
	for _, id := range []uuid.UUID{target, other} {
		if effectstest.HasEffectiveKeyword(t, g2, id, "fear") {
			got++
		}
	}
	if got != 1 {
		t.Errorf("%d creatures have fear after the cycling trigger, want exactly 1", got)
	}
}

func TestS82OldC016LeafdrakeRoostLetsTheLandMakeDrakes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.GaPut(g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.PushAuraOnLand(t, g, me.ID, "Leafdrake Roost", c016Roost, land)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, land)
	if idx < 0 {
		t.Fatal("the enchanted land has no granted ability")
	}
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.FillPoolColored(me, "U", 1)
	if err := g.ActivateCatalogAbility(me.ID, land, idx, game.ActivateAbilityParams{Ref: ref}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	drake := effectstest.BattlefieldTokenNamed(t, g, "Drake")
	if p, tough := effectstest.PtOf(t, g, drake.InstanceID); p != 2 || tough != 2 {
		t.Errorf("the Drake is %d/%d, want 2/2", p, tough)
	}
	colors := effectstest.EffectiveColors(t, g, drake.InstanceID)
	if len(colors) != 2 {
		t.Errorf("the Drake's colours are %v, want green and blue", colors)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, drake.InstanceID, "flying") {
		t.Error("the Drake has no flying")
	}
	if !effectstest.PermanentTapped(g, land) {
		t.Error("the land was not tapped for the cost")
	}
}

func TestS82OldC016FreewindEquenautPingsACombatantOnlyWhileEnchanted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	eq := effectstest.B12Push(g, me.ID, "Freewind Equenaut", "Creature — Human Archer", c016Equenaut, 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, eq, "flying") {
		t.Error("no flying")
	}
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, eq); idx >= 0 {
		t.Fatal("it has the ability while unenchanted")
	}
	effectstest.PushAuraOnLand(t, g, me.ID, "Test Aura", "", eq)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, eq)
	if idx < 0 {
		t.Fatal("it has no ability while enchanted")
	}
	attacker := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Ogre", 3, 9)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Ogre", 3, 9)
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.DeclareAttack(t, g, me.ID, attacker)
	if err := g.ActivateCatalogAbility(me.ID, eq, idx, game.ActivateAbilityParams{Ref: ref, Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: idle}}}); err == nil {
		t.Error("it pinged a creature that is not attacking or blocking")
	}
	if err := g.ActivateCatalogAbility(me.ID, eq, idx, game.ActivateAbilityParams{Ref: ref, Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: attacker}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, attacker); got != 2 {
		t.Errorf("the attacker took %d, want 2", got)
	}
}

func c016PendingKind(g *game.Game, kind game.PendingChoiceKind) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind {
			return true
		}
	}
	return false
}
