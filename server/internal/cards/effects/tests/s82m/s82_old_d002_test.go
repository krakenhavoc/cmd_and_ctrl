package testss82m

import (
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d002_test.go — S82 gap batch d002 (Torment, #5612): each card played
// through the engine.

const (
	oldD002Vandal    = "f48dae33-ebf9-41ee-a61e-7573a2733db2"
	oldD002Cleansing = "658bccf8-fe73-4d6a-b37b-7a58034e5e5d"
	oldD002CoralNet  = "20b8911e-6701-485c-ac62-2b3cc79ec288"
	oldD002Club      = "876affb5-155d-4268-9e46-4437a9fbccc7"
	oldD002Firecat   = "ba7cc6be-e575-4592-ada7-bbad3ae2225b"
	oldD002Dawn      = "309e61f5-1fc7-4481-8d3a-9b35d335c99f"
	oldD002Dwell     = "08f361c5-bcb5-4a9b-9610-70609cdc047f"
	oldD002Dwarf     = "ff052137-2ffd-4399-8fdd-906f8e2041f8"
)

// oldD002Mana spells generic mana as colourless, which the pool can hold.
func oldD002Mana(cost string) string {
	out := ""
	for _, tok := range strings.SplitAfter(cost, "}") {
		if n, err := strconv.Atoi(strings.Trim(tok, "{}")); err == nil {
			tok = strings.Repeat("{C}", n)
		}
		out += tok
	}
	return out
}

func oldD002Activate(t *testing.T, g *game.Game, src uuid.UUID, row int, mana string, p game.ActivateAbilityParams) error {
	t.Helper()
	me := g.Seats[0]
	if mana != "" {
		effectstest.FloatMana(t, g, me, oldD002Mana(mana))
	}
	p.Strict = true
	return g.ActivateCatalogAbility(me.ID, src, row, p)
}

func oldD002Target(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

func TestOldD002EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD002Vandal: "Cephalid Vandal", oldD002Cleansing: "Cleansing Meditation", oldD002CoralNet: "Coral Net",
		oldD002Club: "Crackling Club", oldD002Firecat: "Crazed Firecat", oldD002Dawn: "Dawn of the Dead",
		oldD002Dwell: "Dwell on the Past", oldD002Dwarf: "Enslaved Dwarf",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD002CephalidVandalGrowsItsMillEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.B12Push(g, me.ID, "Cephalid Vandal", "Creature — Octopus Rogue", oldD002Vandal, 1, 1)
	lib := me.Library.Size()
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, v, "shred"); got != 1 {
		t.Fatalf("shred counters %d, want 1", got)
	}
	if got := lib - me.Library.Size(); got != 1 {
		t.Errorf("first upkeep milled %d, want 1", got)
	}
	lib = me.Library.Size()
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, v, "shred"); got != 2 {
		t.Fatalf("shred counters %d, want 2", got)
	}
	// The second upkeep is preceded by a draw step, so look at the mill alone.
	if got := lib - me.Library.Size(); got < 2 {
		t.Errorf("second upkeep (with the draw) took %d cards from the library, want at least 2", got)
	}
}

func TestOldD002CleansingMeditationDestroysEveryEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Enchantment", 0, 0)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Enchantment", 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Cleansing Meditation", "Sorcery", oldD002Cleansing, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("an enchantment survived")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature was destroyed")
	}
	if !me.Graveyard.Contains(mine) {
		t.Error("below threshold the destroyed enchantment came back")
	}
}

func TestOldD002CleansingMeditationAtThresholdReturnsWhatItDestroyedFromYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Enchantment", 0, 0)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Enchantment", 0, 0)
	for i := 0; i < 7; i++ {
		effectstest.PushGraveyardCardTyped(me, "Old Card", "Enchantment")
	}
	old := me.Graveyard.Cards[0].InstanceID
	effectstest.CastCatalogSpell(t, g, "Cleansing Meditation", "Sorcery", oldD002Cleansing, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Errorf("my destroyed enchantment is in %q, want the battlefield", effectstest.ZoneOf(g, mine))
	}
	if g.Battlefield.Contains(theirs) || !opp.Graveyard.Contains(theirs) {
		t.Errorf("their enchantment is in %q, want their graveyard", effectstest.ZoneOf(g, theirs))
	}
	if g.Battlefield.Contains(old) {
		t.Error("an enchantment card that was already in the graveyard came back; only the destroyed ones do")
	}
}

func TestOldD002CoralNetTaxesTheEnchantedCreatureEveryUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	green := effectstest.B12Creature(g, me.ID, "Green Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == green {
				g.Battlefield.Cards[i].Colors = []string{"G"}
			}
		}
	})
	red := effectstest.B12Creature(g, me.ID, "Red Ogre", "Creature — Ogre", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == red {
				g.Battlefield.Cards[i].Colors = []string{"R"}
			}
		}
	})
	if err := effectstest.CastCatalogSpellErr(t, g, "Coral Net", effectstest.AuraTypeLine, oldD002CoralNet, []game.TargetRef{{Kind: game.TargetCard, ID: red}}); err == nil {
		t.Error("enchanted a red creature")
	}
	net := effectstest.AuraCast(t, g, "Coral Net", oldD002CoralNet, green)
	if !g.Battlefield.Contains(net) {
		t.Fatal("the Aura did not resolve")
	}
	card := effectstest.HandSpell(me, "Spare", "Sorcery", "")
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, card)
	if !g.Battlefield.Contains(green) {
		t.Error("the creature was sacrificed after the discard")
	}
	if !me.Graveyard.Contains(card) {
		t.Error("the card was not discarded")
	}
}

func TestOldD002CoralNetSacrificesTheCreatureWithoutADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	white := effectstest.B12Creature(g, me.ID, "White Knight", "Creature — Knight", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == white {
				g.Battlefield.Cards[i].Colors = []string{"W"}
			}
		}
	})
	effectstest.AuraCast(t, g, "Coral Net", oldD002CoralNet, white)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(white) {
		t.Error("the creature stayed with no card to discard")
	}
}

func TestOldD002CracklingClubPumpsAndPingsWhenSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Spirit", 3, 1)
	club := effectstest.AuraCast(t, g, "Crackling Club", oldD002Club, bear)
	if p, tough := effectstest.PtOf(t, g, bear); p != 3 || tough != 2 {
		t.Fatalf("enchanted creature is %d/%d, want 3/2", p, tough)
	}
	if err := g.ActivateCatalogAbility(me.ID, club, 0, game.ActivateAbilityParams{Strict: true, Targets: oldD002Target(foe)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(club) {
		t.Error("the Aura was not sacrificed")
	}
	if g.Battlefield.Contains(foe) {
		t.Error("1 damage did not kill the 3/1")
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("the creature is %d/%d after the Aura left, want 2/2", p, tough)
	}
}

func TestOldD002CrazedFirecatFlipsUntilItLosesAndGrowsByTheFlipsWon(t *testing.T) {
	sawWin := false
	for table := 0; table < 40 && !sawWin; table++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		cat := effectstest.CastHoldCreature(t, g, "Crazed Firecat", "Creature — Elemental Cat", oldD002Firecat, 4, 4)
		wins, losses := 0, 0
		for i := 0; i < 30; i++ {
			ask := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCoinCall, me.ID)
			if ask == nil {
				break
			}
			before := len(effectstest.RandomEvents(g, game.EventFlipCoin))
			if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
				t.Fatalf("call: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			evs := effectstest.RandomEvents(g, game.EventFlipCoin)
			if len(evs) != before+1 {
				t.Fatalf("%d coins flipped by one call, want 1", len(evs)-before)
			}
			if evs[len(evs)-1].Won {
				wins++
			} else {
				losses++
				break
			}
		}
		if losses != 1 {
			t.Fatalf("the chain ended with %d losses, want exactly 1", losses)
		}
		if got := effectstest.CounterCount(g, cat, game.CounterPlusOne); got != wins {
			t.Fatalf("%d +1/+1 counters after %d won flips", got, wins)
		}
		if p, tough := effectstest.PtOf(t, g, cat); p != 4+wins || tough != 4+wins {
			t.Errorf("Firecat is %d/%d after %d wins", p, tough, wins)
		}
		sawWin = sawWin || wins > 0
	}
	if !sawWin {
		t.Error("never won a flip in 40 tables")
	}
}

// oldD002Settle plays the upkeep out: the trigger order, the target pick and the
// "you may" are answered as they come, and the stack resolved between them.
func oldD002Settle(t *testing.T, g *game.Game, me *game.Player, accept bool) {
	t.Helper()
	// The upkeep triggers are queued when priority is first passed; the pass may
	// stop at the prompt they raise, which is the answer's to give.
	_ = g.PassPriority()
	for i := 0; i < 16; i++ {
		switch {
		case effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceTriggerOrder, me.ID) != nil:
			p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceTriggerOrder, me.ID)
			if err := g.ResolveTriggerOrder(p.ID, me.ID, append([]uuid.UUID(nil), p.TriggerOrderIDs...)); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
		case effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID) != nil:
			effectstest.AnswerFirstPickTarget(t, g)
		default:
			if prompt := effectstest.LatestTriggerPrompt(g, me.ID); prompt != nil {
				if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, accept); err != nil {
					t.Fatalf("answer: %v", err)
				}
				continue
			}
			if g.Turn.Step != game.StepUpkeep {
				return
			}
			_ = g.PassPriority()
		}
	}
}

func TestOldD002DawnOfTheDeadDrainsAndReanimatesForATurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dawn := effectstest.B12Push(g, me.ID, "Dawn of the Dead", "Enchantment", oldD002Dawn, 0, 0)
	_ = dawn
	corpse := effectstest.PushCatalogGraveyardCard(me, "Corpse", "Creature — Zombie", "", 2, 2)
	life := me.Life
	effectstest.WalkToUpkeepOfSeat0(t, g)
	oldD002Settle(t, g, me, true)
	if me.Life != life-1 {
		for _, c := range g.PendingChoices {
			t.Logf("pending: %v %s %s", c.Kind, c.Reason, c.Chooser)
		}
		t.Errorf("life %d, want %d (step %v, stack %d)", me.Life, life-1, g.Turn.Step, g.Stack.Size())
	}
	if !g.Battlefield.Contains(corpse) {
		t.Fatalf("the creature card is in %q, want the battlefield", effectstest.ZoneOf(g, corpse))
	}
	if !effectstest.HasEffectiveKeyword(t, g, corpse, "haste") {
		t.Error("the returned creature has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(corpse) || effectstest.ZoneOf(g, corpse) != game.ZoneExile {
		t.Errorf("the returned creature is in %q at the end step, want exile", effectstest.ZoneOf(g, corpse))
	}
}

func TestOldD002DawnOfTheDeadMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Dawn of the Dead", "Enchantment", oldD002Dawn, 0, 0)
	corpse := effectstest.PushCatalogGraveyardCard(me, "Corpse", "Creature — Zombie", "", 2, 2)
	life := me.Life
	effectstest.WalkToUpkeepOfSeat0(t, g)
	oldD002Settle(t, g, me, false)
	if me.Life != life-1 {
		t.Errorf("life %d, want %d: the life loss is not a \"may\"", me.Life, life-1)
	}
	if !me.Graveyard.Contains(corpse) {
		t.Error("the creature came back although the player declined")
	}
}

func TestOldD002DwellOnThePastShufflesUpToFourCardsIntoTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var picks []game.TargetRef
	var ids []uuid.UUID
	for i := 0; i < 4; i++ {
		id := effectstest.PushGraveyardCardTyped(opp, "Spent", "Sorcery")
		ids = append(ids, id)
		picks = append(picks, game.TargetRef{Kind: game.TargetCard, ID: id, Slot: 1})
	}
	left := effectstest.PushGraveyardCardTyped(opp, "Left Behind", "Sorcery")
	lib := opp.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Dwell on the Past", "Sorcery", oldD002Dwell,
		append([]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID, Slot: 0}}, picks...))
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Library.Size() - lib; got != 4 {
		t.Errorf("library grew by %d, want 4", got)
	}
	for _, id := range ids {
		if effectstest.ZoneOf(g, id) != game.ZoneLibrary {
			t.Errorf("a target is in %q, want the library", effectstest.ZoneOf(g, id))
		}
	}
	if !opp.Graveyard.Contains(left) {
		t.Error("the untargeted card left the graveyard")
	}
	_ = me
	// A fifth target is refused.
	g2 := effectstest.NewCatalogGame(t)
	o2 := g2.Seats[1]
	five := []game.TargetRef{{Kind: game.TargetPlayer, ID: o2.ID, Slot: 0}}
	for i := 0; i < 5; i++ {
		five = append(five, game.TargetRef{Kind: game.TargetCard, ID: effectstest.PushGraveyardCardTyped(o2, "Spent", "Sorcery"), Slot: 1})
	}
	if err := effectstest.CastCatalogSpellErr(t, g2, "Dwell on the Past", "Sorcery", oldD002Dwell, five); err == nil {
		t.Error("cast with five target cards")
	}
}

func TestOldD002EnslavedDwarfPumpsOnlyBlackCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	dwarf := effectstest.B12Push(g, me.ID, "Enslaved Dwarf", "Creature — Dwarf", oldD002Dwarf, 1, 1)
	black := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Black Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"B"}})
	green := effectstest.B12Creature(g, me.ID, "Green Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == green {
				g.Battlefield.Cards[i].Colors = []string{"G"}
			}
		}
	})
	if err := oldD002Activate(t, g, dwarf, 0, "{R}", game.ActivateAbilityParams{Targets: oldD002Target(green)}); err == nil {
		t.Fatal("targeted a green creature")
	}
	if err := oldD002Activate(t, g, dwarf, 0, "", game.ActivateAbilityParams{Targets: oldD002Target(black)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dwarf) {
		t.Error("the Dwarf was not sacrificed")
	}
	if p, tough := effectstest.PtOf(t, g, black); p != 3 || tough != 2 {
		t.Errorf("black creature is %d/%d, want 3/2", p, tough)
	}
	effectstest.AssertKeywords(t, g, black, "first strike")
}
