package testsru

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f215_test.go — the schemes of GAP7 batch f215 (Duskmourn
// Commander; seam S7-19, ADR 0231, #6479). Each test plays the real entry:
// the archenemy's precombat main phase begins and the top scheme is set in
// motion (CR 904.9); its abilities work from the command zone.

var (
	f215Fear         = effectstest.SchemeFixture{Oracle: "b52a46d6-2f5e-4e4e-9382-83264cc8e439", Name: "Fear My Authority", Ongoing: true}
	f215Duskmourn    = effectstest.SchemeFixture{Oracle: "09570ff4-32d9-4a60-97d7-883726ad7c14", Name: "I Am Duskmourn", Ongoing: true}
	f215NeverAlone   = effectstest.SchemeFixture{Oracle: "9c5c163a-2aae-4e1b-835d-120efed8d2da", Name: "I Am Never Alone"}
	f215Untouchable  = effectstest.SchemeFixture{Oracle: "9694dfb6-21db-44a1-93ef-3871c0d51b8a", Name: "I Am Untouchable", Ongoing: true}
	f215Slaughter    = effectstest.SchemeFixture{Oracle: "1b84f43e-88dd-4a9b-ab3d-d707a0f40f3b", Name: "I Call for Slaughter"}
	f215Savor        = effectstest.SchemeFixture{Oracle: "354d3f60-15f7-4fea-ac3f-836b1e7d11d4", Name: "I Will Savor Your Agony"}
	f215Kneel        = effectstest.SchemeFixture{Oracle: "db71864b-3659-462b-9b36-16cdc5114f7b", Name: "Kneel Before My Legions"}
	f215OnlyTruth    = effectstest.SchemeFixture{Oracle: "f7d22899-2400-4482-b893-53e652998985", Name: "Mine Is the Only Truth", Ongoing: true}
	f215Champion     = effectstest.SchemeFixture{Oracle: "79df732b-9414-4a8e-b63d-4cbae8c038bd", Name: "My Champion Stands Supreme", Ongoing: true}
	f215Masterstroke = effectstest.SchemeFixture{Oracle: "b5a2ada4-6142-4f0b-9dff-265aac440eac", Name: "My Crushing Masterstroke"}
)

func TestF215SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f215Fear, f215Duskmourn, f215NeverAlone, f215Untouchable, f215Slaughter,
		f215Savor, f215Kneel, f215OnlyTruth, f215Champion, f215Masterstroke} {
		spec, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if spec.Name != fx.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", fx.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f215InMotion is a scheme game advanced to the archenemy's precombat main
// phase: the scheme under test has just been set in motion.
func f215InMotion(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.SchemeFaceUp(g, arch, fx.Oracle) {
		t.Fatalf("%s was not set in motion as the precombat main phase began", fx.Name)
	}
	return g, arch, effectstest.SchemeID(g, arch, fx.Oracle)
}

// f215Settle passes priority until the stack is empty or a question is
// waiting, then runs the state checks (CR 704.6e).
func f215Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f215Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

// --- Fear My Authority ---------------------------------------------------

func TestF215FearMyAuthorityAnthemAndUpkeepPayment(t *testing.T) {
	g, arch, id := f215InMotion(t, f215Fear)
	mine := effectstest.SeedBear(g, arch.ID)
	theirs := effectstest.SeedBear(g, f215Opponents(g, arch)[0].ID)
	if p := effectstest.PowerOf(t, g, mine); p != 4 {
		t.Errorf("your creature has power %d, want 4 (+2/+2)", p)
	}
	if !effectstest.HasKeywordOf(g, mine, "fear") {
		t.Error("your creature does not have fear")
	}
	if p := effectstest.PowerOf(t, g, theirs); p != 2 || effectstest.HasKeywordOf(g, theirs, "fear") {
		t.Errorf("an opponent's creature was pumped (power %d)", p)
	}
	// Next upkeep: pay 3 life (the second branch) keeps it.
	effectstest.AdvanceToUpkeepOfSeat(t, g, arch.Seat)
	effectstest.PassPriorityUntilChoice(t, g)
	c := f215PayUnless(t, g, arch.ID)
	life := arch.Life
	opt := 1
	if err := g.ResolvePayUnlessWithOption(c.ID, arch.ID, true, &opt, nil); err != nil {
		t.Fatalf("pay 3 life: %v", err)
	}
	f215Settle(t, g)
	if arch.Life != life-3 || !effectstest.SchemeFaceUp(g, arch, f215Fear.Oracle) {
		t.Fatalf("after paying 3 life: life %d (was %d), face up %v", arch.Life, life, effectstest.SchemeFaceUp(g, arch, f215Fear.Oracle))
	}
	// The upkeep after: decline, and it is abandoned.
	effectstest.AdvanceToUpkeepOfSeat(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOfSeat(t, g, arch.Seat)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.AnswerPayUnless(t, g, arch.ID, false)
	f215Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f215Fear.Oracle) {
		t.Fatal("declining did not abandon the scheme")
	}
	if bottom := arch.SchemeDeckCards()[0]; bottom.InstanceID != id {
		t.Error("the abandoned scheme is not on the bottom of the scheme deck")
	}
	if p := effectstest.PowerOf(t, g, mine); p != 2 {
		t.Errorf("the anthem outlived the scheme: power %d", p)
	}
}

func f215PayUnless(t *testing.T, g *game.Game, who uuid.UUID) *game.PendingChoice {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == who {
			return c
		}
	}
	t.Fatalf("no pay-unless prompt for the archenemy (pending %d)", len(g.PendingChoices))
	return nil
}

// --- I Am Duskmourn ------------------------------------------------------

func TestF215IAmDuskmournCastFreeThenAbandon(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Duskmourn)
	f215Settle(t, g)
	spell := effectstest.HandSpell(arch, "Test Ogre", "Creature — Ogre", "{5}{R}{R}")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.MustResolutionCastOffer(t, g, arch.ID, game.MayCastKeywordHandCast, spell)
	if err := effectstest.CastThroughResolutionCast(t, g, arch.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast free: %v", err)
	}
	f215Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f215Duskmourn.Oracle) {
		t.Fatal("casting the spell did not abandon the scheme")
	}
	if z := g.FindCardZoneForEffect(spell); z == nil || z.Kind != game.ZoneBattlefield {
		t.Fatal("the free spell did not resolve")
	}
}

func TestF215IAmDuskmournDecliningKeepsIt(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Duskmourn)
	f215Settle(t, g)
	effectstest.HandSpell(arch, "Test Ogre", "Creature — Ogre", "{5}{R}{R}")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.DeclineResolutionCasts(t, g, arch.ID)
	f215Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f215Duskmourn.Oracle) {
		t.Fatal("declining abandoned the scheme")
	}
}

// --- I Am Never Alone ----------------------------------------------------

func TestF215IAmNeverAloneCopiesYourCommanderNotLegendary(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f215NeverAlone)
	cmdr := game.Card{InstanceID: uuid.New(), Name: "Test Overlord", TypeLine: "Legendary Creature — Demon",
		Power: 6, Toughness: 6, Owner: arch.ID, Controller: arch.ID, IsCommander: true}
	g.WithWriteLock(func() { arch.Command.PushTop(cmdr) })
	effectstest.AdvanceToMain(t, g)
	f215Settle(t, g)
	var tok *game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsToken() && c.Name == "Test Overlord" {
			tok = c
		}
	}
	if tok == nil {
		t.Fatal("no token copy of the commander")
	}
	if tok.Controller != arch.ID || tok.HasSupertype("Legendary") || tok.IsCommander || tok.Power != 6 {
		t.Errorf("token: controller %v, type %q, commander %v, power %d", tok.Controller, tok.TypeLine, tok.IsCommander, tok.Power)
	}
	if !arch.Command.Contains(cmdr.InstanceID) {
		t.Error("the commander left the command zone")
	}
	if effectstest.SchemeFaceUp(g, arch, f215NeverAlone.Oracle) {
		t.Error("the non-ongoing scheme stayed face up (CR 704.6e)")
	}
}

func TestF215IAmNeverAloneWithNoCommanderDoesNothing(t *testing.T) {
	g, _, _ := f215InMotion(t, f215NeverAlone)
	before := len(g.Battlefield.Cards)
	f215Settle(t, g)
	if len(g.Battlefield.Cards) != before {
		t.Fatal("a token was created with no commander")
	}
}

// --- I Am Untouchable ----------------------------------------------------

func TestF215IAmUntouchableHexproofThenScarecrowAndAbandon(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Untouchable)
	f215Settle(t, g)
	mine := effectstest.SeedBear(g, arch.ID)
	if !effectstest.HasKeywordOf(g, mine, "hexproof") {
		t.Error("your permanent does not have hexproof")
	}
	opp := f215Opponents(g, arch)[0]
	var you, them bool
	g.WithWriteLock(func() {
		you = g.PlayerHasKeywordLocked(arch, game.KeywordHexproof)
		them = g.PlayerHasKeywordLocked(opp, game.KeywordHexproof)
	})
	if !you || them {
		t.Errorf("player hexproof: the archenemy %v (want true), an opponent %v (want false)", you, them)
	}
	// Two creatures deal combat damage to the archenemy in one step: one
	// trigger, one Scarecrow, and the scheme is abandoned.
	effectstest.AdvanceToDeclareAttackersOf(t, g, opp.Seat)
	a1 := effectstest.SeedBear(g, opp.ID)
	a2 := effectstest.SeedBear(g, opp.ID)
	effectstest.AttackWith(t, g, arch.ID, a1, a2)
	f215Settle(t, g)
	scarecrows := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Scarecrow" && c.Controller == arch.ID && c.Power == 4 && c.Toughness == 4 {
			scarecrows++
		}
	}
	if scarecrows != 1 {
		t.Fatalf("%d Scarecrows, want 1", scarecrows)
	}
	if effectstest.SchemeFaceUp(g, arch, f215Untouchable.Oracle) {
		t.Fatal("the scheme was not abandoned")
	}
	if effectstest.HasKeywordOf(g, mine, "hexproof") {
		t.Error("hexproof outlived the scheme")
	}
}

// --- I Call for Slaughter ------------------------------------------------

func TestF215ICallForSlaughterDevilsHasteAndPlusOne(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Slaughter)
	f215Settle(t, g)
	var devils []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Devil" && c.Controller == arch.ID {
			devils = append(devils, c.InstanceID)
		}
	}
	if len(devils) != 3 {
		t.Fatalf("%d Devils, want 3", len(devils))
	}
	for _, d := range devils {
		if !effectstest.HasKeywordOf(g, d, "haste") {
			t.Error("a Devil has no haste")
		}
	}
	opp := f215Opponents(g, arch)[0]
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.AttackWith(t, g, opp.ID, devils[0])
	f215Settle(t, g)
	if got := life - opp.Life; got != 2 {
		t.Errorf("a 1/1 Devil dealt %d, want 2 (1 plus 1)", got)
	}
}

// --- I Will Savor Your Agony ---------------------------------------------

func TestF215IWillSavorYourAgonyRepeatsModes(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f215Savor)
	opp := f215Opponents(g, arch)[0]
	victim := effectstest.SeedBear(g, opp.ID)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.ModePickChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no mode pick for the set-in-motion ability")
	}
	if !pick.ModeRepeatable {
		t.Error("the modes are not repeatable")
	}
	if err := g.ResolveModePick(pick.ID, arch.ID, []int{0, 2, 2}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	f215AnswerTargets(t, g, arch.ID, victim, arch.ID)
	life := arch.Life
	f215Settle(t, g)
	if z := g.FindCardZoneForEffect(victim); z == nil || z.Kind == game.ZoneBattlefield {
		t.Error("the creature was not destroyed")
	}
	if arch.Life != life+10 {
		t.Errorf("life %d, want %d (5 twice)", arch.Life, life+10)
	}
}

// f215AnswerTargets answers every target prompt the archenemy gets: a
// card slot with `card`, a player slot with `player`.
func f215AnswerTargets(t *testing.T, g *game.Game, who, card, player uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoicePickTarget && pc.Chooser == who {
				c = pc
				break
			}
		}
		if c == nil {
			return
		}
		ref := game.TargetRef{Kind: game.TargetPlayer, ID: player}
		if len(c.PickTargetPlayers) == 0 {
			ref = game.TargetRef{Kind: game.TargetCard, ID: card}
		}
		if err := g.ResolvePickTarget(c.ID, who, ref); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
}

// --- Kneel Before My Legions ---------------------------------------------

func TestF215KneelBeforeMyLegionsScarecrowMode(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f215Kneel)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.ModePickChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no mode pick")
	}
	effectstest.AnswerMode(t, g, pick, arch.ID, 0)
	f215Settle(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Scarecrow" && c.Power == 4 && c.Toughness == 4 && c.IsArtifact() && len(c.Colors) == 0 &&
			effectstest.HasKeywordOf(g, c.InstanceID, "vigilance") {
			found = true
		}
	}
	if !found {
		t.Fatal("no 4/4 colorless Scarecrow artifact with vigilance")
	}
}

func TestF215KneelBeforeMyLegionsPumpMode(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f215Kneel)
	mine := effectstest.SeedBear(g, arch.ID)
	theirs := effectstest.SeedBear(g, f215Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, arch.ID), arch.ID, 1)
	f215Settle(t, g)
	if p := effectstest.PowerOf(t, g, mine); p != 5 || !effectstest.HasKeywordOf(g, mine, "trample") || !effectstest.HasKeywordOf(g, mine, "vigilance") {
		t.Errorf("your creature: power %d, trample %v, vigilance %v", p, effectstest.HasKeywordOf(g, mine, "trample"), effectstest.HasKeywordOf(g, mine, "vigilance"))
	}
	if p := effectstest.PowerOf(t, g, theirs); p != 2 {
		t.Errorf("an opponent's creature was pumped: power %d", p)
	}
	late := effectstest.SeedBear(g, arch.ID)
	if p := effectstest.PowerOf(t, g, late); p != 2 {
		t.Errorf("a creature that arrived later was pumped: power %d (CR 611.2c)", p)
	}
}

// --- Mine Is the Only Truth ----------------------------------------------

func TestF215MineIsTheOnlyTruthDrawsAndAbandons(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215OnlyTruth)
	f215Settle(t, g)
	hand := arch.Hand.Size()
	opp := f215Opponents(g, arch)[0]
	effectstest.AdvanceToMainOf(t, g, opp.Seat)
	spell := effectstest.HandSpell(opp, "Test Bolt", "Instant", "{0}")
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f215Settle(t, g)
	if got := arch.Hand.Size() - hand; got != 1 {
		t.Fatalf("an opponent's spell drew the archenemy %d cards, want 1", got)
	}
	// The archenemy drew a card during the last turn taken before their
	// next one only if the seat before them made them draw: here the last
	// opponent's turn passes with no draw, so the scheme stays.
	effectstest.AdvanceToUpkeepOfSeat(t, g, arch.Seat)
	f215Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f215OnlyTruth.Oracle) {
		t.Fatal("abandoned although the archenemy drew nothing during the last turn")
	}
	// On their own turn they draw (the draw step); at their next upkeep
	// the turn before was an opponent's, with no draw for them.
	last := g.Seats[(arch.Seat+len(g.Seats)-1)%len(g.Seats)]
	effectstest.AdvanceToMainOf(t, g, last.Seat)
	spell2 := effectstest.HandSpell(last, "Test Bolt", "Instant", "{0}")
	if err := g.CastSpell(last.ID, spell2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f215Settle(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, arch.Seat)
	f215Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f215OnlyTruth.Oracle) {
		t.Fatal("not abandoned although the archenemy drew a card last turn")
	}
}

// --- My Champion Stands Supreme ------------------------------------------

func TestF215MyChampionStandsSupreme(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Champion)
	f215Settle(t, g)
	cmdr := effectstest.B21Commander(g, arch.ID, "Test Champion", "Legendary Creature — Knight", 3, 3)
	opp := f215Opponents(g, arch)[0]
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.AttackWith(t, g, opp.ID, cmdr)
	f215Settle(t, g)
	if p := effectstest.PowerOf(t, g, cmdr); p != 5 {
		t.Fatalf("the attacking commander has power %d, want 5 (two +1/+1 counters)", p)
	}
	// It leaves the battlefield: the scheme is abandoned.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(cmdr); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.AnswerCommanderReturn(t, g, arch.ID, false)
	f215Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f215Champion.Oracle) {
		t.Fatal("the scheme stayed face up after the commander left the battlefield")
	}
}

func TestF215MyChampionWard(t *testing.T) {
	g, arch, _ := f215InMotion(t, f215Champion)
	f215Settle(t, g)
	cmdr := effectstest.B21Commander(g, arch.ID, "Test Champion", "Legendary Creature — Knight", 3, 3)
	spec, _ := effects.Lookup(f215Champion.Oracle)
	ward := spec.Triggered[0]
	source := g.SchemesOf(arch.ID)[0]
	opp := f215Opponents(g, arch)[0]
	ev := game.Event{Kind: game.EventBecomesTarget, CardID: cmdr, Actor: opp.ID, StackItemID: uuid.New()}
	var hit, own bool
	g.WithWriteLock(func() {
		hit = ward.AppliesTo(ev, &source, game.Characteristic{}, g)
		ev.Actor = arch.ID
		own = ward.AppliesTo(ev, &source, game.Characteristic{}, g)
	})
	if !hit || own {
		t.Errorf("ward: an opponent's targeting triggers %v (want true), the archenemy's %v (want false)", hit, own)
	}
}

// --- My Crushing Masterstroke --------------------------------------------

func TestF215MyCrushingMasterstroke(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f215Masterstroke)
	opp := f215Opponents(g, arch)[0]
	bear := effectstest.SeedBear(g, opp.ID)
	land := effectstest.SeedPermanent(g, opp.ID, "Test Land", "Land")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
				g.Battlefield.Cards[i].SummonedThisTurn = true
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	f215Settle(t, g)
	b, _ := g.LookupCardForEffect(bear)
	if b.Controller != arch.ID || b.Tapped || !effectstest.HasKeywordOf(g, bear, "haste") {
		t.Fatalf("the bear: controller %v (want the archenemy), tapped %v, haste %v", b.Controller, b.Tapped, effectstest.HasKeywordOf(g, bear, "haste"))
	}
	if l, _ := g.LookupCardForEffect(land); l.Controller != opp.ID {
		t.Error("a land changed control")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	must := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, want := range g.MustAttackForEffect()[bear] {
			if want == opp.ID {
				must = true
			}
		}
	})
	if !must {
		t.Error("the stolen creature does not have to attack its owner")
	}
}

// A table waiting on a scheme's set-in-motion ability is a restore point.
func TestF215SetInMotionAbilityIsARestorePoint(t *testing.T) {
	g, arch, id := f215InMotion(t, f215Slaughter)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("not a restore point: %v", err)
	}
	if effectstest.ItemsFromScheme(r, id) != 1 {
		t.Fatal("the restore dropped the set-in-motion ability")
	}
	_ = arch
}
