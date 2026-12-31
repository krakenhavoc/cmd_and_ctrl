package testsr

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_prevent_all_test.go — #7932: a mandatory "prevent all of that
// damage" beside effects that only change the amount is applied first and
// asks nothing. The engine half is game/replacement_order_skips_test.go.

// preventsAllProblems is what is wrong with a row that declares
// PreventsAll: it must be a mandatory prevention that takes any amount,
// with an additional effect that never reads it.
func preventsAllProblems(r game.ReplacementEffect) (problems []string) {
	defer func() {
		if p := recover(); p != nil {
			problems = append(problems, fmt.Sprintf("Replace reads the game: %v", p))
		}
	}()
	if !r.Prevention || r.Optional || r.Replace == nil || r.BudgetCounters != "" || r.BudgetPerTurn != 0 ||
		r.RedirectsDamage || r.SelfReplacement || r.ThenInstead || r.ActsOnItsSource || r.Modification.Declared() {
		problems = append(problems, "it isn't a plain mandatory prevention")
	}
	if !slices.Equal(r.Watches, []game.EventKind{game.EventDealDamage}) {
		problems = append(problems, "it watches more than damage")
	}
	for _, src := range []*game.Card{{InstanceID: uuid.New()}, {InstanceID: uuid.New(), Power: 9, Counters: map[string]int{game.CounterPlusOne: 3}}} {
		for _, ev := range modificationEvents(game.EventDealDamage) {
			if err := r.Replace(ev, nil, src); err != nil || !ev.Canceled && ev.DamageAmount > 0 {
				problems = append(problems, fmt.Sprintf("%d damage is left (%v)", ev.DamageAmount, err))
			}
		}
	}
	return problems
}

// fixedShieldRiders are the cards whose shield declares PreventsAll beside
// an additional effect. Each was read by hand: it does the same thing
// however much was prevented. A card added here needs that reading.
var fixedShieldRiders = []string{
	"Ironscale Hydra", "Khârn the Betrayer", "Nine Lives", "Oathsworn Knight", "Outfitted Jouster",
	"Phantom Centaur", "Phantom Flock", "Phantom Nantuko", "Phantom Nishoba", "Phantom Nomad", "Phantom Tiger", "Phantom Wurm",
	"Unbreathing Horde", "Undergrowth Champion", "Weeping Angel",
}

func TestPreventsAllIsWhatTheShieldDoes(t *testing.T) {
	declared := 0
	var riders []string
	check := func(name string, r game.ReplacementEffect) {
		if !r.PreventsAll {
			return
		}
		declared++
		if r.Then.Key() != "" {
			riders = append(riders, name)
		}
		for _, p := range preventsAllProblems(r) {
			t.Errorf("%s (%q) declares PreventsAll, but %s", name, r.Label, p)
		}
	}
	for _, spec := range effects.All() {
		for _, r := range spec.Replacements {
			check(spec.Name, r)
		}
		for _, grant := range spec.Grants {
			for _, r := range grant.Replacements {
				check(spec.Name, r)
			}
		}
	}
	if declared < 50 {
		t.Errorf("%d shields found, want at least 50: the test has lost sight of the catalog", declared)
	}
	slices.Sort(riders)
	want := slices.Sorted(slices.Values(fixedShieldRiders))
	if !slices.Equal(riders, want) {
		t.Errorf("shields with a fixed additional effect\n got %q\nwant %q", riders, want)
	}

	half := game.ReplacementEffect{Watches: []game.EventKind{game.EventDealDamage}, Prevention: true, PreventsAll: true,
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error { ev.DamageAmount /= 2; return nil }}
	may := effects.PreventAllDamageDealtTo(effects.PreventionStatic{To: effects.ToYou, Label: "test"})
	may.Optional = true
	if len(preventsAllProblems(half)) == 0 || len(preventsAllProblems(may)) == 0 {
		t.Error("a partial or an optional prevention was accepted")
	}
}

type shieldCase struct {
	name         string
	mine, theirs []string // seat 0 is dealt the damage by seat 1's red Bear
	amount       int
}

func (tc shieldCase) deal(t *testing.T) (*game.Game, map[string]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	ids := map[string]uuid.UUID{}
	for _, n := range tc.mine {
		ids[n] = seedReplacementCard(t, g, n, g.Seats[0].ID)
	}
	for _, n := range tc.theirs {
		ids[n] = seedReplacementCard(t, g, n, g.Seats[1].ID)
	}
	if id, ok := ids["Palisade Giant"]; ok { // it must be able to be dealt damage
		c := effectstest.FindBattlefieldCardForTest(g, id)
		c.TypeLine, c.Power, c.Toughness, c.PrintedPTKnown = "Creature — Giant Soldier", 2, 7, true
	}
	if err := g.DealDamageToPlayerForEffect(redBear(g, g.Seats[1].ID), g.Seats[0].ID, tc.amount); err != nil {
		t.Fatal(err)
	}
	return g, ids
}

func shielded(g *game.Game, ids map[string]uuid.UUID) string {
	return fmt.Sprintf("life %d, incarnation %d, exiled %d", g.Seats[0].Life,
		effectstest.CounterCount(g, ids["Nine Lives"], "incarnation"), len(g.Exile.Cards))
}

func TestAPreventAllShieldIsAppliedFirst(t *testing.T) {
	const nineLives = "life 40, incarnation 1, exiled 0"
	for _, tc := range []struct {
		shieldCase
		want string
	}{
		{shieldCase{"a doubler", []string{"Nine Lives"}, []string{"Angrath's Marauders"}, 5}, nineLives},
		{shieldCase{"everybody's doubler", []string{"Nine Lives", "Dictate of the Twin Gods"}, nil, 1}, nineLives},
		{shieldCase{"plus 2", []string{"Nine Lives"}, []string{"Torbran, Thane of Red Fell"}, 3}, nineLives},
		{shieldCase{"a doubler and plus 2", []string{"Nine Lives"}, []string{"Angrath's Marauders", "Torbran, Thane of Red Fell"}, 3}, nineLives},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ids := tc.deal(t)
			if openOrder(g) != nil || shielded(g, ids) != tc.want {
				t.Fatalf("prompt %v, %s; want no prompt and %s", openOrder(g) != nil, shielded(g, ids), tc.want)
			}
			undeclared(t, func(r *game.ReplacementEffect) { r.PreventsAll = false })
			g, _ = tc.deal(t)
			if openOrder(g) == nil {
				t.Fatal("control: with no declaration nothing is asked either")
			}
			for _, order := range permutations(openOrder(g).ReplacementEffectIDs) {
				g, ids := tc.deal(t)
				c := openOrder(g)
				if err := g.ResolveReplacementOrder(c.ID, c.Chooser, order); err != nil {
					t.Fatal(err)
				}
				if got := shielded(g, ids); openOrder(g) != nil || got != tc.want {
					t.Errorf("order %v: %s, want %s", order, got, tc.want)
				}
			}
		})
	}
}

// The issue's table: three attackers into Nine Lives beside a doubler were
// three prompts. Each is still its own source, so three counters go on.
func TestNineLivesCountsEachAttackerWithoutAPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	nine := seedReplacementCard(t, g, "Nine Lives", opp.ID)
	seedReplacementCard(t, g, "Angrath's Marauders", me.ID)
	var attackers []uuid.UUID
	for range 3 {
		attackers = append(attackers, effectstest.NcdAttacker(g, "Bear", "", 2, 2))
	}
	life := opp.Life
	effectstest.Pr7bAttack(t, g, opp.ID, attackers...)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	if openOrder(g) != nil {
		t.Fatal("the order was asked")
	}
	if n := effectstest.CounterCount(g, nine, "incarnation"); n != 3 || opp.Life != life {
		t.Errorf("%d incarnation counters and %d damage, want 3 and none", n, life-opp.Life)
	}
}

// Take the Bait: a shield a spell made, beside Torbran.
func TestAScopedPreventAllShieldIsAppliedFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seedReplacementCard(t, g, "Torbran, Thane of Red Fell", opp.ID)
	bear := redBear(g, opp.ID)
	deal := func() {
		t.Helper()
		if err := g.DealDamageToPlayerForEffect(bear, me.ID, 2); err != nil {
			t.Fatal(err)
		}
	}
	life := me.Life
	deal()
	if me.Life != life-4 {
		t.Fatalf("control: %d damage with no shield, want 4", life-me.Life)
	}
	life = me.Life
	g.WithWriteLock(func() {
		item := &game.StackItem{Controller: me.ID, SourceCardID: uuid.New(), Label: "Take the Bait"}
		if err := (effects.PreventDamageFromSource{Protect: effects.ShieldYouAndYourPermanents("planeswalker")}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
	deal()
	if openOrder(g) != nil || me.Life != life {
		t.Errorf("prompt %v, %d damage; want neither", openOrder(g) != nil, life-me.Life)
	}
}

// Damage that can't be prevented goes through the shield, is doubled, and
// still puts the one counter on (CR 615.12).
func TestAPreventAllShieldUnderUnpreventableDamage(t *testing.T) {
	tc := shieldCase{"", []string{"Nine Lives"}, []string{"Spider-Punk", "Angrath's Marauders"}, 3}
	g, ids := tc.deal(t)
	if want := "life 34, incarnation 1, exiled 0"; openOrder(g) != nil || shielded(g, ids) != want {
		t.Errorf("prompt %v, %s; want no prompt and %s", openOrder(g) != nil, shielded(g, ids), want)
	}
}

func TestAShieldWhoseOrderMattersStillAsks(t *testing.T) {
	for _, tc := range []shieldCase{
		// Gisela may take the 1 damage first, and Nine Lives gets no counter.
		{"a halving", []string{"Nine Lives", "Gisela, Blade of Goldnight"}, nil, 1},
		{"a halving and a doubler", []string{"Nine Lives", "Gisela, Blade of Goldnight", "Dictate of the Twin Gods"}, nil, 4},
		{"a redirection", []string{"Nine Lives", "Palisade Giant"}, nil, 3},
		// Immortal Coil exiles a card for each 1 damage it prevents.
		{"an additional effect that counts", []string{"Immortal Coil"}, []string{"Angrath's Marauders"}, 1},
		// Selfless Squire gets that many counters.
		{"a trigger that counts", []string{"Nine Lives", "Selfless Squire"}, []string{"Angrath's Marauders"}, 3},
		{"two shields", []string{"Nine Lives", "Immortal Coil"}, nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ids := tc.deal(t)
			if openOrder(g) == nil {
				t.Errorf("no order prompt; %s", shielded(g, ids))
			}
		})
	}
}

// #10376 (the owner's call): Take the Bait prevents all of the damage and
// does nothing more, and Gisela's halving does nothing more either. Every
// order prevents it all, and only the credit differs, which nothing reads,
// so the shield goes first and nothing is asked. A charged shield, a
// redirection and a CR 615.13 watcher still ask; Nine Lives beside Gisela
// is TestAShieldWhoseOrderMattersStillAsks.
func TestTakeTheBaitBesideGisela(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mine   []string
		shield effects.PreventDamageFromSource
		amount int
		asked  bool
	}{
		{"Take the Bait", []string{"Gisela, Blade of Goldnight"}, effects.PreventDamageFromSource{}, 3, false},
		{"Take the Bait, 1 damage", []string{"Gisela, Blade of Goldnight"}, effects.PreventDamageFromSource{}, 1, false},
		{"Take the Bait under Torbran", []string{"Gisela, Blade of Goldnight", "Torbran, Thane of Red Fell"}, effects.PreventDamageFromSource{}, 3, false},
		{"a charged shield", []string{"Gisela, Blade of Goldnight"}, effects.PreventDamageFromSource{Amount: 3}, 4, true},
		{"a redirection", []string{"Gisela, Blade of Goldnight", "Palisade Giant"}, effects.PreventDamageFromSource{}, 3, true},
		{"a watcher", []string{"Gisela, Blade of Goldnight", "Selfless Squire"}, effects.PreventDamageFromSource{}, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			for _, n := range tc.mine {
				id := seedReplacementCard(t, g, n, me.ID)
				if n == "Palisade Giant" { // it must be able to be dealt damage
					c := effectstest.FindBattlefieldCardForTest(g, id)
					c.TypeLine, c.Power, c.Toughness, c.PrintedPTKnown = "Creature — Giant Soldier", 2, 7, true
				}
			}
			bear := redBear(g, opp.ID)
			g.WithWriteLock(func() {
				item := &game.StackItem{Controller: me.ID, SourceCardID: uuid.New(), Label: "Take the Bait"}
				shield := tc.shield
				shield.Protect = effects.ShieldYouAndYourPermanents("planeswalker")
				if err := shield.Apply(effects.NewContext(g, item)); err != nil {
					t.Fatal(err)
				}
			})
			life := me.Life
			if err := g.DealDamageToPlayerForEffect(bear, me.ID, tc.amount); err != nil {
				t.Fatal(err)
			}
			if asked := openOrder(g) != nil; asked != tc.asked {
				t.Fatalf("order prompt %v, want %v (%d damage)", asked, tc.asked, life-me.Life)
			}
			if !tc.asked && me.Life != life {
				t.Errorf("%d damage dealt, want 0", life-me.Life)
			}
		})
	}
}
