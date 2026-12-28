package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gix_discard_x_test.go — #2527: "{4}{B}{B}{B}, Discard X cards: Exile
// the top X cards of target opponent's library. You may play lands and
// cast spells from among cards exiled this way without paying their
// mana costs." The variable-count discard cost (game.DiscardCost.
// CountFromX, ADR 0113's 2026-10-07 amendment) and the free play it
// pays for.

const gixYawgmothPraetorOracle = "928d977e-cff0-4e0e-83bb-16d73a754f35"

// gixTable is a table with Gix on seat 0's battlefield, seven black
// mana in the pool, three cards in seat 0's hand and a three-card
// opposing library (top first: a creature, a land, a spell).
func gixTable(t *testing.T) (g *game.Game, me, opp *game.Player, gix uuid.UUID, hand []uuid.UUID, top []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	gix = effectstest.PushCatalogPermanent(g, me.ID, "Gix, Yawgmoth Praetor", "Legendary Creature — Phyrexian Praetor", gixYawgmothPraetorOracle, false)
	for i := 0; i < 7; i++ {
		me.ManaPool.AddMana(game.ManaToken{Color: "B"})
	}
	for _, n := range []string{"Fodder A", "Fodder B", "Fodder C"} {
		hand = append(hand, effectstest.CcHandCard(me, n, "Sorcery", "{2}"))
	}
	opp.Library.Cards = nil
	// Pushed bottom-up: the LAST pushed is the top of the library.
	for _, c := range []game.Card{
		{Name: "Their Spell", TypeLine: "Sorcery", ManaCost: "{5}{R}{R}"},
		{Name: "Their Island", TypeLine: "Basic Land — Island"},
		{Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{6}{G}", Power: 2, Toughness: 2},
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = opp.ID, opp.ID
		opp.Library.PushTop(c)
		top = append([]uuid.UUID{c.InstanceID}, top...)
	}
	return g, me, opp, gix, hand, top
}

func gixTarget(opp *game.Player) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
}

func gixInExile(g *game.Game, id uuid.UUID) bool { return g.Exile.Contains(id) }

// X = 2: two cards leave the hand as the cost is paid, the top two
// cards of the opponent's library go to exile, the mana is the printed
// seven whatever X is, and the third library card stays put.
func TestGixDiscardsXAndExilesTheTopX(t *testing.T) {
	g, me, opp, gix, hand, top := gixTable(t)
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue:     2,
		DiscardIDs: hand[:2],
		Targets:    gixTarget(opp),
	}); err != nil {
		t.Fatalf("activate at X=2: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("mana pool = %d, want all seven spent — X buys cards, not mana", me.ManaPool.Total())
	}
	for _, id := range hand[:2] {
		if me.Hand.Contains(id) || !me.Graveyard.Contains(id) {
			t.Errorf("discarded card %v is not in the graveyard", id)
		}
	}
	if !me.Hand.Contains(hand[2]) {
		t.Error("the card that was not named left the hand")
	}
	// The discards are paid with the ability on the stack, before it resolves.
	if gixInExile(g, top[0]) {
		t.Fatal("the library was exiled before the ability resolved")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !gixInExile(g, top[0]) || !gixInExile(g, top[1]) {
		t.Fatal("the top two cards of the opponent's library are not in exile")
	}
	if gixInExile(g, top[2]) || !opp.Library.Contains(top[2]) {
		t.Error("the third card should still be in the library")
	}
}

// The announcement and the payment have to agree, in both directions,
// and a refusal leaves everything where it was.
func TestGixDiscardCountMustEqualX(t *testing.T) {
	g, me, opp, gix, hand, _ := gixTable(t)
	handBefore := me.Hand.Size()
	for _, tc := range []struct {
		why string
		p   game.ActivateAbilityParams
	}{
		{"X=2 with one card", game.ActivateAbilityParams{XValue: 2, DiscardIDs: hand[:1]}},
		{"X=1 with two cards", game.ActivateAbilityParams{XValue: 1, DiscardIDs: hand[:2]}},
		{"X=2 naming one card twice", game.ActivateAbilityParams{XValue: 2, DiscardIDs: []uuid.UUID{hand[0], hand[0]}}},
		{"X=1 naming a card not in hand", game.ActivateAbilityParams{XValue: 1, DiscardIDs: []uuid.UUID{uuid.New()}}},
		{"X=1 with no cards", game.ActivateAbilityParams{XValue: 1}},
		{"X=-1", game.ActivateAbilityParams{XValue: -1}},
	} {
		tc.p.Targets = gixTarget(opp)
		err := g.ActivateCatalogAbility(me.ID, gix, 0, tc.p)
		if err == nil {
			t.Errorf("%s: activation accepted", tc.why)
			continue
		}
		if me.ManaPool.Total() != 7 || me.Hand.Size() != handBefore {
			t.Fatalf("%s: a refused activation spent something (pool %d, hand %d)", tc.why, me.ManaPool.Total(), me.Hand.Size())
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue: 1, DiscardIDs: []uuid.UUID{opp.Library.Cards[0].InstanceID}, Targets: gixTarget(opp),
	}); !errors.Is(err, game.ErrCardNotFound) && !errors.Is(err, game.ErrInvalidParam) {
		t.Errorf("discarding a library card: err = %v", err)
	}
}

// X may be zero: a legal, empty payment that exiles nothing.
func TestGixXZeroPaysNothingAndExilesNothing(t *testing.T) {
	g, me, opp, gix, _, top := gixTable(t)
	handBefore := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue: 0, Targets: gixTarget(opp),
	}); err != nil {
		t.Fatalf("activate at X=0: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range top {
		if gixInExile(g, id) {
			t.Error("X=0 exiled a card")
		}
	}
	if me.Hand.Size() != handBefore {
		t.Errorf("hand = %d, want %d", me.Hand.Size(), handBefore)
	}
}

// Only an opponent is a legal target, and a library shorter than X
// exiles what is there.
func TestGixTargetsAnOpponentAndExilesAShortLibrary(t *testing.T) {
	g, me, opp, gix, hand, top := gixTable(t)
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue: 1, DiscardIDs: hand[:1], Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}); err == nil {
		t.Fatal("Gix's controller is not a legal target")
	}
	opp.Library.Cards = opp.Library.Cards[2:] // only the top card is left
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue: 3, DiscardIDs: hand, Targets: gixTarget(opp),
	}); err != nil {
		t.Fatalf("activate at X=3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !gixInExile(g, top[0]) || opp.Library.Size() != 0 {
		t.Errorf("exile has the top card = %v, library = %d, want the one card exiled and nothing left", gixInExile(g, top[0]), opp.Library.Size())
	}
}

// gixResolve activates Gix with X = 2 in the main phase and resolves it up to
// the offer.
func gixResolve(t *testing.T, played int) (g *game.Game, me *game.Player, top []uuid.UUID) {
	t.Helper()
	g, me, opp, gix, hand, top := gixTable(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	g.WithWriteLock(func() { g.LandsPlayedThisTurn = map[uuid.UUID]int{me.ID: played} })
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{
		XValue: 2, DiscardIDs: hand[:2], Targets: gixTarget(opp),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, top
}

func gixOver(t *testing.T, g *game.Game, me *game.Player, ids ...uuid.UUID) {
	t.Helper()
	if g.ResolutionPaused() || len(g.PendingChoices) != 0 || len(me.CastPermissions) != 0 {
		t.Fatalf("still open: %+v, permissions %+v", g.PendingChoices, me.CastPermissions)
	}
	for _, id := range ids {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
			t.Error("a card not played as the ability resolved was played later")
		}
		if !gixInExile(g, id) {
			t.Error("a card not played left exile")
		}
	}
}

// "You may play lands and cast spells from among cards exiled this way without
// paying their mana costs", as the ability resolves (#9256, the 2022-10-14
// ruling): both are taken, in any order, and the land is a land play.
func TestGixFreePlayOfASpellAndALand(t *testing.T) {
	for _, landFirst := range []bool{true, false} {
		g, me, top := gixResolve(t, 0)
		bear, island := top[0], top[1]
		effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPlayOrFree, bear, island)
		g = effectstest.RestoreRoundTrip(t, g, true)
		me = g.PlayerByIDForEffect(me.ID)
		order := []uuid.UUID{bear, island}
		if landFirst {
			order = []uuid.UUID{island, bear}
		}
		for _, id := range order {
			if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
				t.Fatalf("land first %v: %v", landFirst, err)
			}
		}
		gixOver(t, g, me)
		effectstest.CastInsideTheResolution(t, g, bear)
		if c, ok := effectstest.BattlefieldCard(g, island); !ok || c.Controller != me.ID {
			t.Error("the land did not enter under Gix's controller")
		}
		if got := g.LandsPlayedThisTurnFor(me.ID); got != 1 {
			t.Errorf("%d lands played, want 1", got)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c, ok := effectstest.BattlefieldCard(g, bear); !ok || c.Controller != me.ID {
			t.Error("the creature did not enter under Gix's controller")
		}
		// The offer is the activator's: another seat cannot play a card.
		if err := g.CastSpell(g.Seats[2].ID, top[2], game.CastSpellParams{FromZone: "exile"}); err == nil {
			t.Error("a card nobody exiled this way is playable")
		}
	}
}

func TestGixDeclinedCardsCannotBePlayedLater(t *testing.T) {
	g, me, top := gixResolve(t, 0)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	gixOver(t, g, me, top[:2]...)
}

// The cards can't be kept (the 2022-10-14 ruling): on a later turn there is no
// permission left.
func TestGixPermissionDoesNotOutlastTheResolution(t *testing.T) {
	g, me, top := gixResolve(t, 0)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	g.WithWriteLock(func() {
		g.Turn.Seq++
		me.TurnsBegun += 2
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	gixOver(t, g, me, top[:2]...)
}

// A land needs a land play left, and the activator's own turn.
func TestGixOffersALandOnlyWithALandPlay(t *testing.T) {
	g, me, top := gixResolve(t, 1)
	if c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPlayOrFree, top[0]); len(c.DiscardOptions) != 1 {
		t.Errorf("no land play left: offered %d cards, want the creature alone", len(c.DiscardOptions))
	}

	g, me, opp, gix, hand, top := gixTable(t)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	for i := 0; i < 7; i++ {
		me.ManaPool.AddMana(game.ManaToken{Color: "B"})
	}
	effectstest.PassTo(t, g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{XValue: 2, DiscardIDs: hand[:2], Targets: gixTarget(opp)}); err != nil {
		t.Fatalf("activate on another turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPlayOrFree, top[0]); len(c.DiscardOptions) != 1 {
		t.Errorf("another player's turn: offered %d cards, want the creature alone", len(c.DiscardOptions))
	}
}

// Each land face of an exiled card is a play (CR 712.12, #9151).
func TestGixPlaysEitherLandFace(t *testing.T) {
	for face := range 2 {
		g, me, opp, gix, hand, _ := gixTable(t)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		pathway := effectstest.MdfcCard(opp.ID, "", game.LayoutModalDFC,
			game.Face{Name: "Test Branch", TypeLine: "Land"}, game.Face{Name: "Test Boulder", TypeLine: "Land"})
		opp.Library.PushTop(pathway)
		if err := g.ActivateCatalogAbility(me.ID, gix, 0, game.ActivateAbilityParams{XValue: 1, DiscardIDs: hand[:1], Targets: gixTarget(opp)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, pathway.InstanceID, game.CastSpellParams{Face: face}); err != nil {
			t.Fatalf("play face %d: %v", face, err)
		}
		if c, ok := effectstest.BattlefieldCard(g, pathway.InstanceID); !ok || c.ActiveFace != face {
			t.Errorf("on the battlefield %v, face %d, want %d", ok, c.ActiveFace, face)
		}
	}
}

// A game saved by the old code has a permission for as long as the card is
// exiled: it still plays, on a later turn too.
func TestGixOldPermissionStillPlays(t *testing.T) {
	g, me, opp, _, _, _ := gixTable(t)
	bear := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: bear, Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{6}{G}", Toughness: 2, Owner: opp.ID, Controller: opp.ID})
		g.GrantCastPermissionOverCardForEffect(bear, game.CastPermission{Player: me.ID, Zone: game.ZoneExile, Cost: "{0}", Duration: game.WhileInZoneDuration()})
	})
	g = effectstest.RestoreRoundTrip(t, g, true)
	g.WithWriteLock(func() {
		g.Turn.Seq++
		g.PlayerByIDForEffect(me.ID).TurnsBegun += 2
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Errorf("the saved permission no longer casts: %v", err)
	}
}

// Gix's other half still works beside the new one.
func TestGixIsCatalogedFull(t *testing.T) {
	spec, ok := effects.Lookup(gixYawgmothPraetorOracle)
	if !ok {
		t.Fatal("Gix is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness = %v, caveats = %v, want Full with none", spec.Completeness, spec.Caveats)
	}
	if !spec.XMatters {
		t.Error("Gix's whole effect is X, so XMatters keeps the bot off the X=0 no-op")
	}
	if len(spec.Activated) != 1 || !spec.Activated[0].Cost.DemandsX() {
		t.Error("the ability should demand an announced X")
	}
}

// --- the registry refuses the shapes that cannot work ------------------

func TestRegisterRejectsDiscardXMisuse(t *testing.T) {
	noop := func(*game.Game, *game.StackItem) error { return nil }
	cases := []struct {
		name string
		spec effects.Spec
		want string
	}{
		{"{X} in the mana cost beside it", effects.Spec{OracleID: "dx-guard-two-x", Name: "dx-guard-two-x", Activated: []effects.ActivatedAbility{{
			Label: "x", Cost: effects.Plus(effects.ManaCost("{X}{B}"), effects.DiscardX("X cards")), Effect: noop,
		}}}, "one announced X cannot pay both"},
		{"sacrifice X beside it", effects.Spec{OracleID: "dx-guard-sac-x", Name: "dx-guard-sac-x", Activated: []effects.ActivatedAbility{{
			Label: "x", Cost: effects.Plus(effects.SacrificeX("X creatures", effects.Creature()), effects.DiscardX("X cards")), Effect: noop,
		}}}, "one announced X cannot pay both"},
		{"another card out of the hand beside it", effects.Spec{OracleID: "dx-guard-hand", Name: "dx-guard-hand", Activated: []effects.ActivatedAbility{{
			Label: "x", Cost: effects.Plus(effects.PutACardFromHandOnTop(), effects.DiscardX("X cards")), Effect: noop,
		}}}, "another card from the hand"},
		{"a mana ability", effects.Spec{OracleID: "dx-guard-mana", Name: "dx-guard-mana", ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{DiscardCards: effects.DiscardX("X cards").DiscardCards}, Produced: "{C}",
		}}}, "announces no X"},
		{"a count as well", effects.Spec{OracleID: "dx-guard-count", Name: "dx-guard-count", Activated: []effects.ActivatedAbility{{
			Label: "x", Cost: game.AbilityCost{DiscardCards: &game.DiscardCost{N: 2, CountFromX: true, Label: "x"}}, Effect: noop,
		}}}, "also declares a count"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			effectstest.ExpectRegisterPanic(t, tc.want, func() { effects.Register(tc.spec) })
		})
	}
}
