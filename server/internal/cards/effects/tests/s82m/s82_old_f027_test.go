package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f027GarbageCascade   = "20593b29-2987-4b3b-8956-66f91dfe8a13"
	f027GarbageBattleCry = "9f10e977-25b5-4505-a56c-65bf1dfca64a"
	f027GroundPounder    = "6cde5aa5-729f-40d3-a4c7-3516f9dbf7f5"
	f027HammerHelper     = "fb9d7439-2108-4407-9c85-943efe71b106"
	f027LobeLobber       = "7671f563-dca5-480e-8454-211907e8e809"
	f027MadScience       = "da3f2cd9-50d1-4d30-867e-3e6400d6ca62"
	f027SlySpy           = "f531d6e6-4d79-425b-afc2-51530c474712"
)

func TestF027CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f027GarbageCascade: "Garbage Elemental", f027GarbageBattleCry: "Garbage Elemental",
		f027GroundPounder: "Ground Pounder", f027HammerHelper: "Hammer Helper", f027LobeLobber: "Lobe Lobber",
		f027MadScience: "Mad Science Fair Project", f027SlySpy: "Sly Spy",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s (%s) is not registered", name, oracle)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f027Dice(g *game.Game, from int) []int {
	var out []int
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRollDie {
			out = append(out, ev.Amount)
		}
	}
	return out
}

func f027Tokens(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if effects.IsToken(c) && c.Name == name {
			n++
		}
	}
	return n
}

// "Cascade. When this creature enters, roll a six-sided die. This creature
// deals damage equal to the result to target opponent or planeswalker."
func TestGarbageElementalCascadeDealsTheRollToTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	life := opp.Life
	from := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Garbage Elemental", "Creature — Elemental", f027GarbageCascade, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	dice := f027Dice(g, from)
	if len(dice) != 1 {
		t.Fatalf("rolled %v, want one die", dice)
	}
	if opp.Life != life-dice[0] {
		t.Errorf("opponent life %d, want %d - %d", opp.Life, life, dice[0])
	}
}

// "Battle cry. When this creature enters, roll two six-sided dice. Create a
// number of 1/1 red Goblin tokens equal to the difference."
func TestGarbageElementalBattleCryMakesGoblinsEqualToTheDifference(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	from := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Garbage Elemental", "Creature — Elemental", f027GarbageBattleCry, nil)
	effectstest.PassPriorityAroundTable(t, g)
	dice := f027Dice(g, from)
	if len(dice) != 2 {
		t.Fatalf("rolled %v, want two dice", dice)
	}
	want := dice[0] - dice[1]
	if want < 0 {
		want = -want
	}
	if got := f027Tokens(g, "Goblin"); got != want {
		t.Errorf("%d Goblins for dice %v, want %d", got, dice, want)
	}
}

func TestGarbageElementalBattleCryPumpsTheOtherAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	elemental := effectstest.B12Push(g, me.ID, "Garbage Elemental", "Creature — Elemental", f027GarbageBattleCry, 3, 2)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, elemental, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.B38PT(t, g, bear); p != 3 {
		t.Errorf("the other attacker has power %d, want 3", p)
	}
	if p, _ := effectstest.B38PT(t, g, elemental); p != 3 {
		t.Errorf("the Elemental has power %d, want 3 (battle cry is each OTHER attacker)", p)
	}
}

// "{3}{G}: Roll a six-sided die. This creature gets +X/+X until end of turn.
// Whenever you roll a 5 or higher on a die, this creature gains trample."
func TestGroundPounderPumpsByTheRollAndTramplesOnAFiveOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Ground Pounder", "Creature — Goblin Warrior", f027GroundPounder, 2, 2)
	total := 2
	sawHigh, sawLow := false, false
	for i := 0; i < 60 && !(sawHigh && sawLow); i++ {
		for _, c := range []string{"G", "C", "C", "C"} {
			me.ManaPool.AddMana(game.ManaToken{Color: c})
		}
		from := len(g.Events)
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		dice := f027Dice(g, from)
		if len(dice) != 1 {
			t.Fatalf("rolled %v", dice)
		}
		total += dice[0]
		if p, tough := effectstest.B38PT(t, g, id); p != total || tough != total {
			t.Fatalf("%d/%d after +%d, want %d/%d", p, tough, dice[0], total, total)
		}
		if dice[0] >= 5 {
			sawHigh = true
		} else {
			sawLow = true
		}
		if want := sawHigh; effectstest.HasEffectiveKeyword(t, g, id, "trample") != want {
			t.Fatalf("trample=%v after rolling %d (a 5 or higher seen: %v)", !want, dice[0], sawHigh)
		}
	}
	if !sawHigh || !sawLow {
		t.Fatalf("never saw both a low and a high roll (high %v, low %v)", sawHigh, sawLow)
	}
}

// "Gain control of target creature until end of turn. Untap that creature
// and roll a six-sided die. Until end of turn, it gains haste and gets +X/+0."
func TestHammerHelperStealsUntapsAndPumpsByTheRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	victim := effectstest.B12Push(g, opp.ID, "Victim", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	from := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Hammer Helper", "Sorcery", f027HammerHelper, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	dice := f027Dice(g, from)
	if len(dice) != 1 {
		t.Fatalf("rolled %v", dice)
	}
	if effectstest.ControllerOf(t, g, victim) != me.ID {
		t.Error("control did not change")
	}
	if effectstest.TappedNow(g, victim) {
		t.Error("the creature is still tapped")
	}
	if !effectstest.HasEffectiveKeyword(t, g, victim, "haste") {
		t.Error("no haste")
	}
	if p, _ := effectstest.B38PT(t, g, victim); p != 2+dice[0] {
		t.Errorf("power %d, want %d", p, 2+dice[0])
	}
}

// "Whenever this creature deals combat damage to a player, roll a six-sided
// die. That player loses life equal to the result."
func TestSlySpyDrainsTheDamagedPlayerByTheRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	spy := effectstest.B12Push(g, me.ID, "Sly Spy", "Creature — Human Spy", f027SlySpy, 2, 2)
	life := opp.Life
	from := len(g.Events)
	effectstest.DeclareAttack(t, g, opp.ID, spy)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	dice := f027Dice(g, from)
	if len(dice) != 1 {
		t.Fatalf("rolled %v, want one die", dice)
	}
	if want := life - 2 - dice[0]; opp.Life != want {
		t.Errorf("opponent life %d, want %d (2 combat damage and a roll of %d)", opp.Life, want, dice[0])
	}
}

// Equipped creature has "{T}: This creature deals 1 damage to target player
// or planeswalker. Roll a six-sided die. On a 5 or higher, untap it."
func TestLobeLobberPingsRollsAndUntapsOnAFiveOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	lobber := effectstest.SeedEquipment(g, me.ID, "Lobe Lobber", f027LobeLobber)
	effectstest.AttachForTest(t, g, lobber, bear)
	seenUntap, seenStay := false, false
	for i := 0; i < 60 && !(seenUntap && seenStay); i++ {
		life := opp.Life
		from := len(g.Events)
		if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
		}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		dice := f027Dice(g, from)
		if len(dice) != 1 {
			t.Fatalf("rolled %v", dice)
		}
		if opp.Life != life-1 {
			t.Fatalf("life %d, want %d", opp.Life, life-1)
		}
		if untapped := !effectstest.TappedNow(g, bear); untapped != (dice[0] >= 5) {
			t.Fatalf("roll %d: untapped=%v", dice[0], untapped)
		}
		if dice[0] >= 5 {
			seenUntap = true
		} else {
			seenStay = true
			g.WithWriteLock(func() {
				for j := range g.Battlefield.Cards {
					if g.Battlefield.Cards[j].InstanceID == bear {
						g.Battlefield.Cards[j].Tapped = false
					}
				}
			})
		}
	}
	if !seenUntap || !seenStay {
		t.Fatalf("never saw both outcomes (untap %v, stay tapped %v)", seenUntap, seenStay)
	}
}

// "{T}: Roll a six-sided die. On a 3 or lower, target player adds {C}.
// Otherwise, that player adds one mana of any color they choose."
func TestMadScienceFairProjectAddsColorlessOnALowRollAndAnyColorOtherwise(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	seenLow, seenHigh := false, false
	for i := 0; i < 60 && !(seenLow && seenHigh); i++ {
		id := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Mad Science Fair Project", "Artifact", f027MadScience)
		from := len(g.Events)
		me.ManaPool = nil
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
		}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		dice := f027Dice(g, from)
		if len(dice) != 1 {
			t.Fatalf("rolled %v", dice)
		}
		if dice[0] <= 3 {
			seenLow = true
			if len(me.ManaPool) != 1 || me.ManaPool[0].Color != "C" {
				t.Fatalf("roll %d: pool %v, want one {C}", dice[0], me.ManaPool)
			}
			continue
		}
		seenHigh = true
		pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMana, me.ID)
		if pick == nil {
			t.Fatalf("roll %d asked for no colour", dice[0])
		}
		if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
			t.Fatalf("choosing a colour: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(me.ManaPool) != 1 || me.ManaPool[0].Color != "R" {
			t.Fatalf("roll %d: pool %v, want the chosen {R}", dice[0], me.ManaPool)
		}
	}
	if !seenLow || !seenHigh {
		t.Fatalf("never saw both a low and a high roll")
	}
}

var _ = uuid.Nil
