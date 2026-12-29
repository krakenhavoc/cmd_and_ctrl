package game

import "testing"

// mana_symbol_kinds_order_test.go — #9774 (tap94): the pool spends mana
// that pays no extra symbol before snow, legendary or rainbow mana of the
// same restriction tier, whatever order the mana went into the pool.

func snowOrderPool(snowFirst bool) ManaPool {
	snow := ManaToken{Color: "U", SourceKinds: ManaSourceSnow | ManaSourceLand | ManaSourceBasicLand}
	plain := ManaToken{Color: "U", SourceKinds: ManaSourceLand | ManaSourceBasicLand}
	if snowFirst {
		return ManaPool{snow, plain}
	}
	return ManaPool{plain, snow}
}

func TestPoolSpendsPlainManaBeforeSnowMana(t *testing.T) {
	for _, cost := range []string{"{U}", "{1}"} {
		for _, snowFirst := range []bool{true, false} {
			p := snowOrderPool(snowFirst)
			spent, ok := p.SpendManaFor(mustParseCost(t, cost), 0, ManaSpendContext{})
			if !ok {
				t.Fatalf("%s, snow first %v: refused", cost, snowFirst)
			}
			if len(spent) != 1 || spent[0].SourceKinds.Has(ManaSourceSnow) {
				t.Errorf("%s, snow first %v: spent %+v, want the plain {U}", cost, snowFirst, spent)
			}
			if len(p) != 1 || !p[0].SourceKinds.Has(ManaSourceSnow) {
				t.Errorf("%s, snow first %v: left %+v, want the snow {U}", cost, snowFirst, p)
			}
			if !p.CanPayFor(mustParseCost(t, "{S}"), 0, ManaSpendContext{}) {
				t.Errorf("%s, snow first %v: the {S} a held card needs is gone", cost, snowFirst)
			}
		}
	}
}

// A cost with both pips is payable in either order, as it was before.
func TestPoolPaysUAndSFromSnowAndPlainInEitherOrder(t *testing.T) {
	for _, snowFirst := range []bool{true, false} {
		p := snowOrderPool(snowFirst)
		if _, ok := p.SpendManaFor(mustParseCost(t, "{U}{S}"), 0, ManaSpendContext{}); !ok || len(p) != 0 {
			t.Errorf("snow first %v: {U}{S} ok=%v, left %+v", snowFirst, ok, p)
		}
	}
}

// Restrictions still order first: a restricted plain {C} is spent before
// unrestricted snow and plain {C}, and then the plain one.
func TestPoolSymbolKindsOrderInsideARestrictionTier(t *testing.T) {
	p := ManaPool{
		{Color: "C", SourceKinds: ManaSourceSnow},
		{Color: "C", Restrictions: []string{ManaRestrictCast}},
		{Color: "C"},
	}
	order := spendOrder(p, ManaSpendForCast(Card{Name: "Golem", TypeLine: "Artifact", ManaCost: "{2}"}))
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 0 {
		t.Errorf("order = %v, want [1 2 0]: restricted, plain, snow", order)
	}
}

// A spell that reads snow mana spent (#1212's wish kinds) still takes the
// snow mana first.
func TestPoolWishForSnowStillSpendsSnowFirst(t *testing.T) {
	p := snowOrderPool(false)
	ctx := ManaSpendContext{wish: &spendWish{kinds: ManaSourceSnow}}
	spent, ok := p.SpendManaFor(mustParseCost(t, "{U}"), 0, ctx)
	if !ok || len(spent) != 1 || !spent[0].SourceKinds.Has(ManaSourceSnow) {
		t.Errorf("spent %+v ok=%v, want the snow {U} for a spell that wants snow", spent, ok)
	}
}

// tap113: how long mana lasts (#9832) orders before its source kinds. A
// snow {U} that empties at this step's end is spent before a plain {U}
// marked to last the turn: the snow mana is lost at the step's end
// whatever it could have paid, and the plain {U} still pays later.
func TestPoolSpendsManaThatEmptiesBeforeLastingPlainMana(t *testing.T) {
	for _, snowFirst := range []bool{true, false} {
		snow := ManaToken{Color: "U", SourceKinds: ManaSourceSnow | ManaSourceLand}
		plain := ManaToken{Color: "U", SourceKinds: ManaSourceLand,
			Riders: []ManaSpendRider{{Kind: ManaRiderKeepUntilEndOfTurn}}}
		p := ManaPool{plain, snow}
		if snowFirst {
			p = ManaPool{snow, plain}
		}
		spent, ok := p.SpendManaFor(mustParseCost(t, "{U}"), 0, ManaSpendContext{})
		if !ok || len(spent) != 1 || !spent[0].SourceKinds.Has(ManaSourceSnow) {
			t.Errorf("snow first %v: spent %+v ok=%v, want the snow {U} that empties", snowFirst, spent, ok)
		}
		if len(p) != 1 || !p[0].hasKeepMark() {
			t.Errorf("snow first %v: left %+v, want the lasting plain {U}", snowFirst, p)
		}
	}
}
