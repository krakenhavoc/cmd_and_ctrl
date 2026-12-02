package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_token_protection_test.go — #6099's engine half: "Triggered
// abilities you control can't cause you to sacrifice or exile creature
// tokens you control" and "The legend rule doesn't apply to creature
// tokens you control" (The Master, Multiplied). The catalog end-to-end
// cases live in cards/effects/tests/t/the_master_multiplied_test.go.

const masterKey = "test/master-multiplied"

// withMaster stubs the catalog so a card carrying OracleID masterKey has
// both of The Master, Multiplied's statics.
func withMaster(t *testing.T) {
	t.Helper()
	oldP, oldL := CatalogTriggerTokenProtections, CatalogLegendRuleExemptions
	CatalogTriggerTokenProtections = func(key string) []TriggerTokenProtection {
		if key == masterKey {
			return []TriggerTokenProtection{{Label: "x"}}
		}
		return nil
	}
	CatalogLegendRuleExemptions = func(key string) []LegendRuleExemption {
		if key == masterKey {
			return []LegendRuleExemption{{Whose: LegendRuleExemptYourCreatureTokens}}
		}
		return nil
	}
	t.Cleanup(func() { CatalogTriggerTokenProtections, CatalogLegendRuleExemptions = oldP, oldL })
}

func pushMasterTestPermanent(g *Game, controller uuid.UUID, name, typeLine string) uuid.UUID {
	c := NewCard(name, controller)
	c.TypeLine = typeLine
	c.Power, c.Toughness = 2, 2
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

type masterFixture struct {
	g               *Game
	me, opp         *Player
	master          uuid.UUID
	token, nontoken uuid.UUID
	artifactToken   uuid.UUID
}

func newMasterFixture(t *testing.T) masterFixture {
	t.Helper()
	withMaster(t)
	g := newActiveGame(t)
	f := masterFixture{g: g, me: g.Seats[0], opp: g.Seats[1]}
	m := NewCard("The Master", f.me.ID)
	m.TypeLine = "Legendary Creature — Time Lord Rogue"
	m.OracleID = masterKey
	m.Power, m.Toughness = 4, 3
	g.Battlefield.PushTop(m)
	f.master = m.InstanceID
	f.token = pushMasterTestPermanent(g, f.me.ID, "Soldier", "Token Creature — Soldier")
	f.nontoken = pushMasterTestPermanent(g, f.me.ID, "Bear", "Creature — Bear")
	f.artifactToken = pushMasterTestPermanent(g, f.me.ID, "Treasure", "Token Artifact — Treasure")
	return f
}

// resolvingKind parks an item of `kind` controlled by `controller` in the
// resolving slot, with its resolution open.
func resolvingKind(g *Game, controller uuid.UUID, kind StackItemKind) {
	g.resolving = &resolvingItem{item: &StackItem{ID: uuid.New(), Kind: kind, Controller: controller}}
	g.resolutionOpen = true
}

func TestOwnTriggerCantSacrificeACreatureTokenButStillSacrificesTheRest(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.mu.Lock()
	defer g.mu.Unlock()

	if err := g.SacrificePermanentForEffect(f.token); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(f.token) {
		t.Fatal("the player's own trigger sacrificed a creature token")
	}
	if err := g.sacrificePermanentLocked(f.token); err != ErrCantBeSacrificed {
		t.Fatalf("the shared sacrifice body returned %v, want ErrCantBeSacrificed", err)
	}
	if err := g.SacrificePermanentForEffect(f.artifactToken); err != nil || g.Battlefield.Contains(f.artifactToken) {
		t.Fatalf("a noncreature token is not covered (err %v)", err)
	}
	if err := g.SacrificePermanentForEffect(f.nontoken); err != nil || g.Battlefield.Contains(f.nontoken) {
		t.Fatalf("a nontoken creature is not covered (err %v)", err)
	}
}

func TestOwnTriggerSacrificeChoiceLeavesCreatureTokensOut(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.mu.Lock()
	defer g.mu.Unlock()
	got := map[uuid.UUID]bool{}
	for _, id := range g.sacrificeCandidatesLocked(f.me.ID, nil) {
		got[id] = true
	}
	if got[f.token] {
		t.Error("a creature token is a legal choice for the player's own trigger's sacrifice")
	}
	if !got[f.nontoken] || !got[f.master] || !got[f.artifactToken] {
		t.Errorf("the other permanents must stay legal choices: %v", got)
	}
	if !g.CantBeSacrificedForEffect(f.token) || g.CantBeSacrificedForEffect(f.nontoken) {
		t.Error("the exported reader card files use disagrees")
	}
	if n := g.SacrificeAllForEffect(uuid.Nil, []uuid.UUID{f.token, f.nontoken}); n != 1 || !g.Battlefield.Contains(f.token) {
		t.Fatalf("a sacrifice-all sweep moved %d, token still there %v; want only the nontoken", n, g.Battlefield.Contains(f.token))
	}
}

func TestSacrificeOfATokenByNonTriggersIsNotBarred(t *testing.T) {
	for _, tc := range []struct {
		name       string
		kind       StackItemKind
		controller func(f masterFixture) uuid.UUID
	}{
		{"own spell", StackItemSpell, func(f masterFixture) uuid.UUID { return f.me.ID }},
		{"own activated ability", StackItemActivated, func(f masterFixture) uuid.UUID { return f.me.ID }},
		{"opponent's trigger", StackItemTriggered, func(f masterFixture) uuid.UUID { return f.opp.ID }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMasterFixture(t)
			g := f.g
			resolvingKind(g, tc.controller(f), tc.kind)
			g.mu.Lock()
			defer g.mu.Unlock()
			if err := g.SacrificePermanentForEffect(f.token); err != nil {
				t.Fatal(err)
			}
			if g.Battlefield.Contains(f.token) {
				t.Fatal("the token was protected from something that is not its controller's trigger")
			}
		})
	}
}

// A cost is its own ability's: a mana ability's sacrifice paid while the
// trigger resolves still takes a token.
func TestCostSacrificeWhileOwnTriggerResolvesIsNotBarred(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.sacrificeCostBarredLocked(findBattlefieldCard(g, f.token)) {
		t.Fatal("the cost bar refuses a creature token while a trigger resolves")
	}
	if err := g.sacrificeAnsweredLocked(f.token, commanderZoneUnasked, uuid.Nil); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(f.token) {
		t.Fatal("a sacrifice paid as a cost was blocked")
	}
}

// An "unless you sacrifice" a trigger offers can't take the token.
func TestOwnTriggerPayUnlessSacrificeCantTakeAToken(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.mu.Lock()
	defer g.mu.Unlock()
	a := &PayAction{Kind: PayActionSacrifice, Count: 1}
	for _, id := range g.payActionOptionsLocked(f.me.ID, a) {
		if id == f.token {
			t.Fatal("the pay-unless offered the protected token")
		}
	}
	if err := g.validatePayActionLocked(f.me.ID, a, []uuid.UUID{f.token}); err == nil {
		t.Fatal("a payment naming the protected token was accepted")
	}
	if err := g.validatePayActionLocked(f.me.ID, a, []uuid.UUID{f.nontoken}); err != nil {
		t.Fatalf("a payment naming the nontoken was refused: %v", err)
	}
}

// After the resolution closes, a keyed prompt's carried cause still says
// it is a trigger.
func TestCarriedTriggerCauseStillProtectsTheToken(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	g.mu.Lock()
	defer g.mu.Unlock()
	choice := &PendingChoice{PayCauseController: f.me.ID, PayCauseItem: uuid.New(), PayCauseTriggered: true}
	if err := g.withCarriedCauseLocked(carriedCauseOfChoice(choice), func() error {
		return g.SacrificePermanentForEffect(f.token)
	}); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(f.token) {
		t.Fatal("a carried trigger cause sacrificed the token")
	}
	choice.PayCauseTriggered = false
	if err := g.withCarriedCauseLocked(carriedCauseOfChoice(choice), func() error {
		return g.SacrificePermanentForEffect(f.token)
	}); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(f.token) {
		t.Fatal("a carried non-trigger cause was barred")
	}
}

func TestOwnTriggerCantExileACreatureTokenButOtherCausesCan(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := g.ExileCardForEffect(f.token); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(f.token) {
		t.Fatal("the player's own trigger exiled a creature token")
	}
	if n := g.routeAllLocked(zoneRoute{Dst: ZoneExile}, []uuid.UUID{f.token, f.nontoken}); n != 1 || !g.Battlefield.Contains(f.token) {
		t.Fatalf("a batch exile moved %d; want only the nontoken", n)
	}
	// A cost's exile is its own ability's.
	if _, err := g.routeCardToZoneLocked(zoneRoute{CardID: f.token, Dst: ZoneExile, Cause: MoveCause{Kind: MoveCauseCost, Controller: f.me.ID}}); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(f.token) {
		t.Fatal("an exile paid as a cost was barred")
	}

	// A spell's exile is not a trigger's.
	other := pushMasterTestPermanent(g, f.me.ID, "Soldier", "Token Creature — Soldier")
	g.resolving.item.Kind = StackItemSpell
	if err := g.ExileCardForEffect(other); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(other) {
		t.Fatal("the player's own spell could not exile their token")
	}
}

func TestProtectionEndsWithTheMaster(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := g.ExileCardForEffect(f.master); err != nil {
		t.Fatal(err)
	}
	resolvingKind(g, f.me.ID, StackItemTriggered)
	if err := g.SacrificePermanentForEffect(f.token); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(f.token) {
		t.Fatal("the protection outlived The Master")
	}
}

// No resolution open: nothing is barred (a stale slot is not a cause).
func TestStaleTriggerSlotIsNotACause(t *testing.T) {
	f := newMasterFixture(t)
	g := f.g
	resolvingKind(g, f.me.ID, StackItemTriggered)
	g.resolutionOpen = false
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := g.SacrificePermanentForEffect(f.token); err != nil {
		t.Fatal(err)
	}
	if g.Battlefield.Contains(f.token) {
		t.Fatal("a closed resolution still barred the sacrifice")
	}
}

func TestLegendRuleSkipsYourCreatureTokensOnly(t *testing.T) {
	withMaster(t)
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	m := NewCard("The Master", me)
	m.TypeLine = "Legendary Creature — Time Lord Rogue"
	m.OracleID = masterKey
	m.Power, m.Toughness = 4, 3
	g.Battlefield.PushTop(m)
	// A token copy of The Master shares its name with the card: the token
	// is outside the rule, so the card is alone and both stay.
	copyA := pushMasterTestPermanent(g, me, "The Master", "Legendary Token Creature — Time Lord Rogue")
	copyB := pushMasterTestPermanent(g, me, "The Master", "Legendary Token Creature — Time Lord Rogue")
	// A legendary noncreature token is not covered.
	relicA := pushMasterTestPermanent(g, me, "Relic", "Legendary Token Artifact")
	relicB := pushMasterTestPermanent(g, me, "Relic", "Legendary Token Artifact")
	// Nor is an opponent's creature token.
	oppA := pushMasterTestPermanent(g, opp, "Hero", "Legendary Token Creature — Human")
	oppB := pushMasterTestPermanent(g, opp, "Hero", "Legendary Token Creature — Human")

	g.WithWriteLock(func() { g.runStateChecksLocked() })

	for _, id := range []uuid.UUID{m.InstanceID, copyA, copyB} {
		if !onBattlefieldByID(g, id) {
			t.Error("a Master left the battlefield to the legend rule")
		}
	}
	mine := legendPromptFor(g, me)
	if mine == nil || len(mine.PickTargetCards) != 2 {
		t.Fatalf("want one prompt over the two Relics, got %+v", mine)
	}
	for _, id := range mine.PickTargetCards {
		if id != relicA && id != relicB {
			t.Errorf("the prompt offered %v, which is not a Relic", id)
		}
	}
	theirs := legendPromptFor(g, opp)
	if theirs == nil || len(theirs.PickTargetCards) != 2 || !onBattlefieldByID(g, oppA) || !onBattlefieldByID(g, oppB) {
		t.Fatalf("the opponent's legendary tokens must still answer to the rule, got %+v", theirs)
	}
}
