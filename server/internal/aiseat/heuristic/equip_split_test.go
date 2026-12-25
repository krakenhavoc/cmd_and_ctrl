package heuristic_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_split_test.go — #7150's Config.EquipSplitsKill (equip_split.go), and
// the two counts of a kill it needs, TrimCountsLethalCombat and
// MarginReadsAnswerMana (lethal_push.go).

// splitBoard is judged-8f93164a-1548-s1 at a readable size: a bare 6/6 Angel
// and 3/3 Knight, both fliers, and `gear` Equipment of +2/+0 each on the
// creature named by `on`. Seat 1 is on `life` and nobody has a blocker.
type splitBoard struct {
	step string
	life int
	on   []string // the wearer of each Equipment
	mana string   // each equip's cost
	opp  []protocol.CardView
}

func (b splitBoard) input(t *testing.T) aiseat.Input {
	t.Helper()
	angel := creature(cardID(1), 0, "Angel", 6, 6, keywords("flying"))
	knight := creature(cardID(2), 0, "Knight", 3, 3, keywords("flying"))
	cards := []protocol.CardView{}
	moves := []legal.Move{passMove(0)}
	for i, on := range b.on {
		e := equipment(cardID(10+i), 0, "Bonesplitter", attachedToCard(on))
		e.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature gets +2/+0."}}
		e.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Equip", ManaCost: b.mana, SorcerySpeed: true, Equip: true}}
		cards = append(cards, e)
		for _, c := range []*protocol.CardView{&angel, &knight} {
			if c.InstanceID == on {
				c.Power += 2
			}
			m := equipMove(t, 0, e.InstanceID, c.InstanceID)
			if b.mana != "" {
				m.Cost = &legal.MoveCost{Mana: b.mana}
			}
			moves = append(moves, m)
		}
	}
	cards = append(cards, angel, knight)
	cards = append(cards, manaLands(5, 0, 200)...)
	cards = append(cards, b.opp...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(b.life)), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 0, b.step))
	return input(0, v, moves...)
}

func noEquipSplit() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.EquipSplitsKill = false })
}

func TestAnEquipFreesTheBiggerAttackerFromAKill(t *testing.T) {
	angel, knight := cardID(1), cardID(2)
	onKnight := 2 // pass, equip the Angel, equip the Knight
	one := splitBoard{step: "precombat_main", life: 5, on: []string{angel}}
	if d := decide(t, heuristic.New(), one.input(t)); d.Index != onKnight {
		t.Errorf("chose %d (%s); want the Equipment on the Knight, which then kills seat 1 alone", d.Index, d.Reason)
	}
	if d := decide(t, noEquipSplit(), one.input(t)); d.Index != 0 {
		t.Errorf("switch off: chose %d (%s); the test shows nothing", d.Index, d.Reason)
	}
	for _, tc := range []struct {
		name string
		edit func(*splitBoard)
	}{
		{"no kill in reach", func(b *splitBoard) { b.life = 30 }},
		{"the Knight kills without it", func(b *splitBoard) { b.life = 3 }},
		{"after combat", func(b *splitBoard) { b.step = "postcombat_main" }},
		{"the mana costs more than the damage", func(b *splitBoard) { b.mana = "{5}" }},
		{"two blockers stop the kill", func(b *splitBoard) {
			b.opp = []protocol.CardView{
				creature(cardID(50), 1, "Drake", 9, 9, keywords("flying")),
				creature(cardID(51), 1, "Drake", 9, 9, keywords("flying")),
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := one
			tc.edit(&b)
			if d := decide(t, heuristic.New(), b.input(t)); d.Index == onKnight {
				t.Errorf("moved the Equipment: %s", d.Reason)
			}
		})
	}
	// Already on the Knight, the bigger body does not take it back before
	// combat: without this rule it does, and the two would loop (#2449).
	back := splitBoard{step: "precombat_main", life: 5, on: []string{knight}}
	if d := decide(t, heuristic.New(), back.input(t)); d.Index != 0 {
		t.Errorf("chose %d (%s); want the Equipment left on the Knight", d.Index, d.Reason)
	}
	if d := decide(t, noEquipSplit(), back.input(t)); d.Index != 1 {
		t.Errorf("switch off: chose %d (%s); the hazard is gone and the test shows nothing", d.Index, d.Reason)
	}
}

// A clamp that kills a host for its cards comes before damage alone (#7146).
// On the Knight it frees the Angel from seat 1's kill; on the 1/1 it draws two.
func TestAClampsCardsComeBeforeSplitDamage(t *testing.T) {
	choose := func(token bool) int {
		angel := creature(cardID(1), 0, "Angel", 7, 5, keywords("flying"))
		knight := creature(cardID(2), 0, "Knight", 3, 3, keywords("flying"))
		clamp := equipment(cardID(10), 0, "Skullclamp", attachedToCard(angel.InstanceID))
		clamp.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature gets +1/-1."},
			{Kind: "triggered", Label: "Draw two cards."}}
		clamp.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Equip", SorcerySpeed: true, Equip: true}}
		cards := []protocol.CardView{clamp, angel, knight}
		moves := []legal.Move{passMove(0), equipMove(t, 0, clamp.InstanceID, knight.InstanceID)}
		if token {
			// Sick, so it adds nothing to either attack.
			cards = append(cards, creature(cardID(3), 0, "Human", 1, 1, sick()))
			moves = append(moves, equipMove(t, 0, clamp.InstanceID, cardID(3)))
		}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(4)), newSeat(2), newSeat(3)},
			withBattlefield(cards...), withTurn(9, 0, "precombat_main"))
		return decide(t, heuristic.New(), input(0, v, moves...)).Index
	}
	if got := choose(false); got != 1 {
		t.Errorf("no 1/1: chose %d, want the clamp on the Knight", got)
	}
	if got := choose(true); got != 2 {
		t.Errorf("chose %d, want the clamp on the 1/1 for two cards", got)
	}
}

// Every {0} equip offered again after each move: the bot passes within one
// move an Equipment, whichever creature each starts on.
func TestFreeEquipsComeToRestBeforeCombat(t *testing.T) {
	angel, knight := cardID(1), cardID(2)
	for _, life := range []int{1, 3, 5, 6, 7, 9, 11, 13, 40} {
		for start := range 8 {
			b := splitBoard{step: "precombat_main", life: life}
			for i := range 3 {
				b.on = append(b.on, []string{angel, knight}[start>>i&1])
			}
			p, moves := heuristic.New(), 0
			seen := []string{strings.Join(b.on, ",")}
			for {
				d := decide(t, p, b.input(t))
				if d.Index <= 0 {
					break
				}
				b.on = slices.Clone(b.on)
				b.on[(d.Index-1)/2] = []string{angel, knight}[(d.Index-1)%2]
				key := strings.Join(b.on, ",")
				if slices.Contains(seen, key) {
					t.Fatalf("life %d, start %d: back to a board already had (%s)", life, start, d.Reason)
				}
				seen = append(seen, key)
				if moves++; moves > 6 {
					t.Fatalf("life %d, start %d: %d equips in one main phase", life, start, moves)
				}
			}
		}
	}
}

// A double striker's kill secures the seat, and the rest of the team goes
// elsewhere.
func TestADoubleStrikersKillEndsThePush(t *testing.T) {
	choose := func(p *heuristic.Policy, opts ...cardOpt) string {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(6)), newSeat(2)},
			withBattlefield(
				creature(cardID(1), 0, "Paladin", 3, 2, append([]cardOpt{keywords("flying"), attacking(1), tapped()}, opts...)...),
				creature(cardID(2), 0, "Angel", 9, 5, keywords("flying"))),
			withTurn(9, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(2), 2))
		return chose(t, in, decide(t, p, in))
	}
	off := withConfig(func(c *heuristic.Config) { c.TrimCountsLethalCombat = false })
	if got := choose(heuristic.New(), keywords("double strike")); !strings.HasPrefix(got, "Attack Seat2 ") {
		t.Errorf("chose %q; the Paladin's 6 already kills seat 1", got)
	}
	if got := choose(off, keywords("double strike")); !strings.HasPrefix(got, "Attack Seat1 ") {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
	if got := choose(heuristic.New()); !strings.HasPrefix(got, "Attack Seat1 ") {
		t.Errorf("chose %q; without double strike the kill still needs the Angel", got)
	}
}

// One colourless mana answers no kill; a coloured one, or two, may.
func TestAKillIsAnswerableOnlyWithManaForAnAnswer(t *testing.T) {
	waste := func(id string) protocol.CardView {
		return land(id, 1, func(c *protocol.CardView) { c.ManaAbilities[0].Produced = "{C}" })
	}
	choose := func(p *heuristic.Policy, open ...protocol.CardView) string {
		bf := append([]protocol.CardView{
			creature(cardID(1), 0, "Lyra", 5, 5, keywords("flying"), attacking(1), tapped()),
			creature(cardID(2), 0, "Pridemate", 3, 3, attacking(1), tapped()),
			creature(cardID(3), 0, "Human", 1, 1, func(c *protocol.CardView) { c.IsToken = true }),
		}, open...)
		v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(8), withHandCount(3)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
			withBattlefield(bf...), withTurn(20, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(3), 1), attackMove(t, 0, cardID(3), 2), attackMove(t, 0, cardID(3), 3))
		return chose(t, in, decide(t, p, in))
	}
	atKill := func(s string) bool { return strings.HasPrefix(s, "Attack Seat1 ") }
	off := withConfig(func(c *heuristic.Config) { c.MarginReadsAnswerMana = false })
	if got := choose(heuristic.New(), waste(cardID(90))); atKill(got) {
		t.Errorf("one {C} open: chose %q, margin against nothing", got)
	}
	if got := choose(off, waste(cardID(90))); !atKill(got) {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
	if got := choose(heuristic.New(), waste(cardID(90)), waste(cardID(91))); !atKill(got) {
		t.Errorf("two {C} open: chose %q, want margin", got)
	}
	if got := choose(heuristic.New(), land(cardID(90), 1)); !atKill(got) {
		t.Errorf("a red mana open: chose %q, want margin", got)
	}
}
