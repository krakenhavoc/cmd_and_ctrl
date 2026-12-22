package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combatDoomPick is the label of the move the policy takes in in.
func combatDoomPick(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func bfCard(t *testing.T, in aiseat.Input, name string) *protocol.CardView {
	t.Helper()
	cards := in.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name == name {
			return &cards[i]
		}
	}
	t.Fatalf("%s is not on the battlefield", name)
	return nil
}

// TestReckonerSkipsWhatCombatAlreadyKills pins #7099's
// judged-02507ae5-587-s1: in the first-strike damage step, Kellogg (3/2,
// first strike) is still blocked by Ainok Survivalist (2/1), whose regular
// damage kills it, so Boros Reckoner's trigger goes at Olivia, the 3/3
// lifelink flier attacking unblocked.
func TestReckonerSkipsWhatCombatAlreadyKills(t *testing.T) {
	in := loadStrengthPosition(t, "judged-02507ae5-587-s1")
	const kellogg = "any target targeting Kellogg, Dangerous Mind"
	const olivia = "any target targeting Olivia, Opulent Outlaw"
	if got := combatDoomPick(t, DefaultConfig(), in); got != olivia {
		t.Errorf("picked %q, want %q", got, olivia)
	}
	off := DefaultConfig()
	off.PriceCombatDoom = false
	if got := combatDoomPick(t, off, in); got != kellogg {
		t.Errorf("switch off: picked %q; the test no longer shows the difference (want %q)", got, kellogg)
	}
}

// TestCombatDoomReadsTheDamageStillToCome: only damage still to be dealt
// dooms a creature. A first-strike blocker has dealt its damage by the
// first-strike step, a double striker deals again, and a blocker that
// cannot kill does not doom.
func TestCombatDoomReadsTheDamageStillToCome(t *testing.T) {
	cases := []struct {
		name string
		step string
		edit func(ainok, kellogg *protocol.CardView)
		doom bool
	}{
		{"regular blocker after first strike", "first_strike_damage", func(a, k *protocol.CardView) {}, true},
		{"first-strike blocker has dealt its damage", "first_strike_damage", func(a, k *protocol.CardView) {
			a.Abilities = append(a.Abilities, "first strike")
		}, false},
		{"double striker deals again", "first_strike_damage", func(a, k *protocol.CardView) {
			a.Abilities = append(a.Abilities, "double strike")
		}, true},
		{"too small to kill", "first_strike_damage", func(a, k *protocol.CardView) { a.Power = 1 }, false},
		{"deathtouch kills on any damage", "first_strike_damage", func(a, k *protocol.CardView) {
			a.Power = 1
			a.Abilities = append(a.Abilities, "deathtouch")
		}, true},
		{"indestructible", "first_strike_damage", func(a, k *protocol.CardView) {
			k.Abilities = append(k.Abilities, "indestructible")
		}, false},
		{"before damage the first striker kills it first", "declare_blockers", func(a, k *protocol.CardView) {}, false},
		{"before damage a blocker it cannot kill", "declare_blockers", func(a, k *protocol.CardView) { a.Toughness = 4 }, true},
		{"after combat damage", "combat_damage", func(a, k *protocol.CardView) {}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := loadStrengthPosition(t, "judged-02507ae5-587-s1")
			in.View.Turn.Step = tc.step
			ainok, kellogg := bfCard(t, in, "Ainok Survivalist"), bfCard(t, in, "Kellogg, Dangerous Mind")
			tc.edit(ainok, kellogg)
			st := NewWithConfig(DefaultConfig()).newState(in)
			if got := st.combatDoomed(st.bf[kellogg.InstanceID]); got != tc.doom {
				t.Errorf("combatDoomed = %v, want %v", got, tc.doom)
			}
		})
	}
}

// TestCombatDoomReadsTheBotsAttacker: an opposing creature that is the only
// blocker of the bot's attacker takes that attacker's damage; Olivia,
// attacking unblocked, takes none.
func TestCombatDoomReadsTheBotsAttacker(t *testing.T) {
	in := loadStrengthPosition(t, "judged-02507ae5-587-s1")
	st := NewWithConfig(DefaultConfig()).newState(in)
	if st.combatDoomed(st.bf[bfCard(t, in, "Olivia, Opulent Outlaw").InstanceID]) {
		t.Error("an unblocked attacker is not doomed")
	}
	// Turn it round: Goreclaw (4/3, an opponent's) blocks the bot's Ainok,
	// pumped to 3 power, in a combat of the bot's.
	in = loadStrengthPosition(t, "judged-02507ae5-587-s1")
	in.View.Turn.Step = "declare_blockers"
	ainok, goreclaw := bfCard(t, in, "Ainok Survivalist"), bfCard(t, in, "Goreclaw, Terror of Qal Sisma")
	for i := range in.View.Battlefield.Cards {
		in.View.Battlefield.Cards[i].BlockingTarget = ""
		in.View.Battlefield.Cards[i].AttackingTarget = ""
	}
	ainok.Power = 3
	ainok.AttackingTarget = goreclaw.Controller
	goreclaw.BlockingTarget = ainok.InstanceID
	st = NewWithConfig(DefaultConfig()).newState(in)
	if !st.combatDoomed(st.bf[goreclaw.InstanceID]) {
		t.Error("the only blocker of a 3-power attacker, at 3 toughness, is doomed")
	}
}

// TestCombatDoomSparesABlockerThatKillsTheAttacker: Goreclaw dies to
// the pumped Ainok it blocks, but it kills the Ainok too, so a pick at
// it still saves the bot's attacker and is priced as before (#6767).
func TestCombatDoomSparesABlockerThatKillsTheAttacker(t *testing.T) {
	in := loadStrengthPosition(t, "judged-02507ae5-587-s1")
	in.View.Turn.Step = "declare_blockers"
	ainok, goreclaw := bfCard(t, in, "Ainok Survivalist"), bfCard(t, in, "Goreclaw, Terror of Qal Sisma")
	for i := range in.View.Battlefield.Cards {
		in.View.Battlefield.Cards[i].BlockingTarget = ""
		in.View.Battlefield.Cards[i].AttackingTarget = ""
	}
	ainok.Power = 3
	ainok.AttackingTarget = goreclaw.Controller
	goreclaw.BlockingTarget = ainok.InstanceID
	st := NewWithConfig(DefaultConfig()).newState(in)
	g := st.bf[goreclaw.InstanceID]
	if !st.combatDoomed(g) {
		t.Fatal("Goreclaw is not doomed: the test shows nothing")
	}
	if st.combatDoomedAtNothing(g, true) {
		t.Error("a pick at the blocker that kills the bot's attacker is priced at nothing")
	}
	if !st.combatDoomedAtNothing(g, false) {
		t.Error("with CombatDoomFreesAttackers off the doomed blocker is not priced at nothing")
	}
}
