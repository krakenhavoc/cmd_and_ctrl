package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// #7005: a cast memo (NewCastManaSourceMemo) answers one cast's wished
// gathers, and its plans are the plans made without it, for every
// exclusion set one cast move's keep-lock probes ask.
func TestCastManaSourceMemoPlansAsWithout(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	var ids []uuid.UUID
	put := func(c Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		g.Battlefield.PushTop(c)
		ids = append(ids, c.InstanceID)
		return c.InstanceID
	}
	for range 3 {
		put(Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
		put(Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
		put(Card{Name: "Island", TypeLine: "Basic Land — Island"})
		put(Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []ManaAbilityShape{{
			TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
		}}})
		put(Card{Name: "Dimir Signet", TypeLine: "Artifact", ManaAbilities: []ManaAbilityShape{{
			TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}",
		}}})
		put(Card{Name: "Elf", TypeLine: "Creature — Elf", ManaAbilities: []ManaAbilityShape{{
			TapCost: true, Produced: "{G}", Label: "{T}: Add {G}",
		}}})
	}
	spell := Card{InstanceID: uuid.New(), Owner: p.ID, Controller: p.ID, Name: "Kokusho", TypeLine: "Legendary Creature — Dragon Spirit", ManaCost: "{5}{B}{B}"}
	p.Hand.Cards = []Card{spell, {InstanceID: uuid.New(), Owner: p.ID, Controller: p.ID, Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}"}}
	spend := ManaSpendForCast(spell)
	cost, err := ParseCost(spell.ManaCost)
	if err != nil {
		t.Fatal(err)
	}
	// The keep-lock walk: the base, then one more source excluded each
	// probe, and a sacrifice-named (FALSE) entry along the way.
	var sets []map[uuid.UUID]bool
	ex := map[uuid.UUID]bool{}
	sets = append(sets, map[uuid.UUID]bool{})
	for i, id := range ids {
		ex[id] = i%5 != 3
		c := make(map[uuid.UUID]bool, len(ex))
		for k, v := range ex {
			c[k] = v
		}
		sets = append(sets, c)
	}
	g.WithWriteLock(func() {
		pass := NewManaSourceMemo(g)
		memo := NewCastManaSourceMemo(g, pass)
		paid := 0
		for i, excluded := range sets {
			want, wok := g.AutoTapPlanToppingUpForEffectMemo(nil, p.ID, cost, 0, spend, excluded)
			got, gok := g.AutoTapPlanToppingUpForEffectMemo(memo, p.ID, cost, 0, spend, excluded)
			if wok != gok || !reflect.DeepEqual(got, want) {
				t.Fatalf("probe %d: through the cast memo %v %+v, want %v %+v", i, gok, got, wok, want)
			}
			if g.AutoTapTopUpForEffectExcludingMemo(memo, p.ID, cost, 0, spend, excluded) != wok {
				t.Fatalf("probe %d: the affordability probe through the cast memo disagrees with the plan", i)
			}
			if wok {
				paid++
			}
		}
		if paid < 3 || paid == len(sets) {
			t.Fatalf("%d of %d probes paid; the walk must cross from payable to not", paid, len(sets))
		}
		if memo.Gathers == 0 || memo.Gathers > 8 || memo.Hits < len(sets) {
			t.Errorf("cast memo made %d gathers and answered %d over %d probes, want a few gathers (one per key) and the rest answered",
				memo.Gathers, memo.Hits, len(sets))
		}
	})
}

// A cast memo keys a wished gather by the wish's own switches, and sends
// a neutral one to its parent.
func TestCastManaSourceMemoKeysTheWish(t *testing.T) {
	g := newActiveGame(t)
	pass := NewManaSourceMemo(g)
	memo := NewCastManaSourceMemo(g, pass)
	cast := &autoTapWish{g: g, spend: ManaSpendContext{Purpose: SpendPurposeCast}, sources: memo}
	if cast.memoFor(g) != memo {
		t.Fatalf("a cast memo did not answer a cast's wish")
	}
	if (&autoTapWish{g: g, spend: ManaSpendContext{Purpose: SpendPurposeCast}, sources: pass}).memoFor(g) != nil {
		t.Fatalf("a pass memo answered a cast's wish")
	}
	if cast.key() == cast.withoutRestricted().key() {
		t.Errorf("the costed planner's plain wish shares the cast's key")
	}
	if (&autoTapWish{g: g, sources: memo}).key() != (wishKey{}) {
		t.Errorf("a neutral wish has a wish key")
	}
	p := g.Seats[0]
	neutral := &autoTapWish{g: g, controller: p.ID, sources: memo}
	g.WithWriteLock(func() {
		gatherSources(g, p.ID, nil, neutral, false)
	})
	if pass.Gathers != 1 || memo.Gathers != 0 {
		t.Errorf("a neutral gather through the cast memo: pass %d gathers, cast %d; want it on the pass memo", pass.Gathers, memo.Gathers)
	}
}
