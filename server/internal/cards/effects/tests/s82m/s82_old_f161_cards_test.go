package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f161Bloodletter = "4a1e67ff-344b-4d58-88d1-bdd4bf1a611b"
	f161Beebles     = "0575ee9a-1940-4b38-b269-5b806b2b6173"
	f161DoubleHdr   = "993c7b64-b30b-444b-a957-01e7ab242676"
	f161Erase       = "bd8bc323-5f9f-4251-845a-b6284661ec50"
	f161FirstCome   = "5bfb9729-607b-455c-bd97-60471072e8c0"
)

func TestF161CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f161Bloodletter: "Bloodletter", f161Beebles: "Bursting Beebles", f161DoubleHdr: "Double Header",
		f161Erase: "Erase (Not the Urza's Legacy One)", f161FirstCome: "First Come, First Served",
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

func f161Perm(g *game.Game, owner uuid.UUID, name, typeLine string, colors []string, facts *game.PrintedFacts) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Colors: colors, Power: 1, Toughness: 1,
		Owner: owner, Controller: owner, Printed: facts,
	})
}

// f161Tough is f161Perm as a 0/9, so it survives the combat a test runs.
func f161Tough(g *game.Game, owner uuid.UUID, name, typeLine string, colors []string, facts *game.PrintedFacts) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Colors: colors, Power: 0, Toughness: 9,
		Owner: owner, Controller: owner, Printed: facts,
	})
}

func f161OnBattlefield(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

// --- Bloodletter ------------------------------------------------------------

func TestF161BloodletterSacrificesAndDamagesWhenThreeNonlandNamesShareALetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	bl := effectstest.B7Put(g, me.ID, "Bloodletter", "Creature — Zombie", f161Bloodletter, 2, 3)
	// Lands and a pair do not count: Bloodletter and the Bear are B (two); Forest a land.
	f161Perm(g, me.ID, "Bear", "Creature — Bear", nil, nil)
	f161Perm(g, them.ID, "Basic Forest", "Basic Land — Forest", nil, nil)
	big := f161Perm(g, them.ID, "Big Bear", "Creature — Bear", nil, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Bloodletter, Bear, Big Bear: three "B" nonland names (the land is not counted).
	// Settled by the state check; resolve the trigger.
	effectstest.PassPriorityAroundTable(t, g)
	if f161OnBattlefield(g, bl) {
		t.Fatal("Bloodletter was not sacrificed with three nonland permanents named with a B")
	}
	if f161OnBattlefield(g, big) {
		t.Error("the 2 damage did not destroy a 1/1")
	}
	if me.Life != 40-2 || them.Life != 40-2 {
		t.Errorf("life %d / %d, want 38 / 38 (2 damage to each player)", me.Life, them.Life)
	}
}

func TestF161BloodletterIgnoresLandsAndSplitLetters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	bl := effectstest.B7Put(g, me.ID, "Bloodletter", "Creature — Zombie", f161Bloodletter, 2, 3)
	f161Perm(g, me.ID, "Bog", "Basic Land — Swamp", nil, nil)
	f161Perm(g, them.ID, "Bay", "Land", nil, nil)
	f161Perm(g, them.ID, "Cat", "Creature — Cat", nil, nil)
	f161Perm(g, them.ID, "Crow", "Creature — Bird", nil, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !f161OnBattlefield(g, bl) {
		t.Error("Bloodletter was sacrificed with only one nonland B and two nonland C names")
	}
}

// --- Double Header ----------------------------------------------------------

func TestF161DoubleHeaderBouncesAPermanentWithATwoWordName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	two := f161Perm(g, them.ID, "Grizzly Bear", "Creature — Bear", nil, nil)
	one := f161Perm(g, them.ID, "Wolf", "Creature — Wolf", nil, nil)
	f161Perm(g, them.ID, "Sword of the Realm", "Artifact", nil, nil)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Double Header", TypeLine: "Creature — Drake", OracleID: f161DoubleHdr, Power: 2, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt for the enters trigger")
	}
	for _, id := range pick.PickTargetCards {
		if id == one {
			t.Error("a one-word name was offered as a target")
		}
	}
	effectstest.AnswerPickTarget(t, g, two)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if f161OnBattlefield(g, two) {
		t.Error("the two-word permanent was not returned to hand")
	}
	inHand := false
	for _, c := range them.Hand.Cards {
		if c.InstanceID == two {
			inHand = true
		}
	}
	if !inHand {
		t.Error("the bounced permanent is not in its owner's hand")
	}
}

func TestF161DoubleHeaderMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	two := f161Perm(g, them.ID, "Grizzly Bear", "Creature — Bear", nil, nil)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Double Header", TypeLine: "Creature — Drake", OracleID: f161DoubleHdr, Power: 2, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerPickTarget(t, g, two)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !f161OnBattlefield(g, two) {
		t.Error("declining still bounced the permanent")
	}
}

// --- Bursting Beebles -------------------------------------------------------

func TestF161BurstingBeeblesIsUnblockableWhileTheDefenderSharesAnArtist(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	beebles := effectstest.B7Put(g, me.ID, "Bursting Beebles", "Creature — Beeble", f161Beebles, 2, 2)
	blocker := f161Perm(g, them.ID, "Blocker", "Creature — Bear", nil, &game.PrintedFacts{Artist: "Pete Venters"})
	effectstest.AttackIntoBlocks(t, g, them.ID, beebles)
	if got := effectstest.BlockRefusal(t, g, blocker, beebles); got != "" {
		t.Fatalf("with one artist-bearing permanent the Beebles was unblockable: %q", got)
	}
	f161Perm(g, them.ID, "Same Artist Land", "Land", nil, &game.PrintedFacts{Artist: "Pete Venters"})
	if effectstest.BlockRefusal(t, g, blocker, beebles) != "" {
		t.Error("two permanents of the same artist counted but one is a land")
	}
	f161Perm(g, them.ID, "Same Artist Enchantment", "Enchantment", nil, &game.PrintedFacts{Artist: "pete venters"})
	if effectstest.BlockRefusal(t, g, blocker, beebles) == "" {
		t.Error("the Beebles was blocked although the defender controls two nonland permanents sharing an artist")
	}
}

// --- First Come, First Served ----------------------------------------------

func TestF161FirstComeFirstServedGivesFirstStrikeToTheLowestCollectorNumbers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	effectstest.B7Put(g, me.ID, "First Come, First Served", "Enchantment", f161FirstCome, 0, 0)
	low := f161Tough(g, me.ID, "Low", "Creature — Bear", nil, &game.PrintedFacts{CollectorNumber: "12"})
	tie := f161Tough(g, me.ID, "Tie", "Creature — Bear", nil, &game.PrintedFacts{CollectorNumber: "12★"})
	high := f161Tough(g, them.ID, "High", "Creature — Bear", nil, &game.PrintedFacts{CollectorNumber: "104"})
	bare := f161Tough(g, them.ID, "Bare", "Creature — Bear", nil, nil)
	idle := f161Tough(g, them.ID, "Idle Lowest", "Creature — Bear", nil, &game.PrintedFacts{CollectorNumber: "1"})
	_ = idle
	effectstest.AttackIntoBlocks(t, g, them.ID, low, tie)
	if err := g.DeclareBlocker(high, low); err != nil {
		t.Fatalf("block: %v", err)
	}
	if err := g.DeclareBlocker(bare, tie); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	for name, tc := range map[string]struct {
		id   uuid.UUID
		want bool
	}{"low": {low, true}, "tie": {tie, true}, "high": {high, false}, "bare": {bare, false}, "idle": {idle, false}} {
		if got := effectstest.EffectiveAbilitiesContain(t, g, tc.id, "first strike"); got != tc.want {
			t.Errorf("%s: first strike %v, want %v", name, got, tc.want)
		}
	}
}

// --- Erase (Not the Urza's Legacy One) ---------------------------------------

func f161CastErase(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID, alt string) error {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Erase (Not the Urza's Legacy One)", TypeLine: "Instant",
			ManaCost: "{2}{W}", Colors: []string{"W"}, OracleID: f161Erase, Owner: me.ID, Controller: me.ID})
	})
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AlternativeCost: alt,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
}

func TestF161EraseIsFreeOnlyWithTwoWhitePermanentsSharingAnArtist(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ench := f161Perm(g, them.ID, "Their Aura", "Enchantment", []string{"U"}, nil)
	if err := f161CastErase(t, g, me, ench, "free"); err == nil {
		t.Fatal("Erase was cast for free with no white permanents")
	}
	f161Perm(g, me.ID, "White One", "Creature — Bear", []string{"W"}, &game.PrintedFacts{Artist: "Pete Venters"})
	f161Perm(g, me.ID, "Blue Two", "Creature — Bear", []string{"U"}, &game.PrintedFacts{Artist: "Pete Venters"})
	if err := f161CastErase(t, g, me, ench, "free"); err == nil {
		t.Fatal("Erase was cast for free with only one white permanent of the artist")
	}
	f161Perm(g, me.ID, "White Two", "Creature — Bear", []string{"W"}, &game.PrintedFacts{Artist: "pete venters"})
	if err := f161CastErase(t, g, me, ench, "free"); err != nil {
		t.Fatalf("Erase was refused for free with two white permanents sharing an artist: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f161OnBattlefield(g, ench) {
		t.Error("the targeted enchantment was not exiled")
	}
}
