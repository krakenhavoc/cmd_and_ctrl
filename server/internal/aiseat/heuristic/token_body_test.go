package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_body_test.go — #7011 (creature tokens priced by their declared
// body) and #7010 (precon rows that declared no purpose the price reads).

func flatTokens() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceTokenBodies = false
	return heuristic.NewWithConfig(cfg)
}

// migratoryRoute is the precon sorcery: four 1/1 white Bird tokens with
// flying, as the catalog declares it.
func migratoryRoute(id string) protocol.CardView {
	c := spell(id, 0, "Migratory Route", "{3}{W}{U}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Tokens: 4, CreatureTokens: 4, CreatureTokenPower: 1, CreatureTokenToughness: 1,
		CreatureTokenKeywords: "flying"}
	return c
}

// The logged window (seed 50000, blc-family-matters): five lands open in
// the bot's main phase, Migratory Route and a five-mana 3/3 in hand. The
// Route priced 0.80 and the 3/3 won every such window; four 1/1 fliers
// are the bigger board.
func TestMigratoryRoutePricedByItsBirds(t *testing.T) {
	ogre := creature(cardID(6), 0, "Hill Ogre", 3, 3)
	ogre.ManaCost = "{4}{W}"
	board := forests(5, 40)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(migratoryRoute(cardID(5)), ogre)), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Migratory Route"), castMove(t, 0, cardID(6), "Cast Hill Ogre")}
	route := valueOf(t, heuristic.New(), v, 1, moves...)
	ogreV := valueOf(t, heuristic.New(), v, 2, moves...)
	flat := valueOf(t, flatTokens(), v, 1, moves...)
	if route <= ogreV {
		t.Errorf("Migratory Route scored %.2f, the 3/3 %.2f: want the four fliers", route, ogreV)
	}
	if route <= flat {
		t.Errorf("Migratory Route scored %.2f, %.2f at the flat token weight: want more", route, flat)
	}
}

// A token whose purpose declares no body keeps the flat TokenWeight.
func TestUndeclaredTokenBodyKeepsTheFlatWeight(t *testing.T) {
	c := migratoryRoute(cardID(5))
	c.Purpose.CreatureTokenPower, c.Purpose.CreatureTokenToughness, c.Purpose.CreatureTokenKeywords = 0, 0, ""
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1, withLife(40))},
		withBattlefield(forests(5, 40)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Migratory Route")}
	if with, without := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, flatTokens(), v, 1, moves...); with != without {
		t.Errorf("an undeclared body scored %.2f with the switch, %.2f without: want the same", with, without)
	}
}

// bodiedAntQueen is Ant Queen with its token row, as the catalog declares it.
func bodiedAntQueen(id string) protocol.CardView {
	c := creature(id, 0, "Ant Queen", 5, 5)
	c.ManaCost = "{3}{G}{G}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label: "{1}{G}: Create a 1/1 green Insect creature token.", ManaCost: "{1}{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, Tokens: 1, CreatureTokens: 1,
			CreatureTokenPower: 1, CreatureTokenToughness: 1},
	}}
	return c
}

// Ant Queen's 1/1 is worth more than a Treasure.
func TestAntQueenTokenPricedByItsBody(t *testing.T) {
	board := append(forests(4, 40), bodiedAntQueen(cardID(1)))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), "Ant Queen: {1}{G}: Create a 1/1 green Insect creature token.", nil)}
	if with, without := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, flatTokens(), v, 1, moves...); with <= without {
		t.Errorf("Ant Queen's Insect scored %.2f, %.2f at the flat token weight: want more", with, without)
	}
}

// olivia is Olivia, Opulent Outlaw with her counters row, as the catalog
// now declares it (#7010).
func olivia(id string) protocol.CardView {
	c := creature(id, 0, "Olivia, Opulent Outlaw", 3, 3, keywords("flying", "lifelink"))
	c.ManaCost = "{1}{R}{W}{B}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label:    "{3}, Sacrifice two Treasures: Put two +1/+1 counters on each creature you control. Activate only as a sorcery.",
		ManaCost: "{3}", SorcerySpeed: true,
		Purpose: &protocol.PurposeView{TeamCounters: 2},
	}}
	return c
}

// The logged window (seed 50300, otc-most-wanted): Olivia and two other
// creatures, two Treasures, mana open in her controller's main phase.
// Six counters for two Treasures beat passing; without the declared
// purpose the row priced −0.50.
func TestOliviaPutsCountersOnTheTeam(t *testing.T) {
	board := append(forests(5, 40), olivia(cardID(1)), creature(cardID(2), 0, "Bandit", 2, 2), creature(cardID(3), 0, "Rogue", 2, 1),
		treasure(cardID(7), 0), treasure(cardID(8), 0))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	act := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label:  "Olivia, Opulent Outlaw: {3}, Sacrifice two Treasures: Put two +1/+1 counters on each creature you control. Activate only as a sorcery.",
		Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0, "sacrifice_ids": []string{cardID(7), cardID(8)}}),
	}
	moves := []legal.Move{passMove(0), act}
	if got, pass := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.New(), v, 0, moves...); got <= pass {
		t.Errorf("six counters for two Treasures scored %.2f, passing %.2f: want the counters", got, pass)
	}
}

// monster is a 5/5 with "{5}: Monstrosity 5.", as effects.Monstrosity
// now declares it (#7010: Giggling Skitterspike).
func monster(id string, monstrous bool) protocol.CardView {
	c := creature(id, 0, "Giggling Skitterspike", 1, 4)
	c.ManaCost = "{4}{B}"
	c.Monstrous = monstrous
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label: "{5}: Monstrosity 5.", ManaCost: "{5}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, SourceCounters: 5},
	}}
	return c
}

// Monstrosity 5 with the mana idle in the bot's main phase is five
// counters; on a creature already monstrous it is none (CR 701.37a).
func TestMonstrosityPricedOnce(t *testing.T) {
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), "Giggling Skitterspike: {5}: Monstrosity 5.", nil)}
	for _, monstrous := range []bool{false, true} {
		board := append(forests(5, 40), monster(cardID(1), monstrous))
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
			withBattlefield(board...), withTurn(9, 0, "precombat_main"))
		got, pass := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.New(), v, 0, moves...)
		if !monstrous && got <= heuristic.DefaultConfig().InstantThreshold {
			t.Errorf("Monstrosity 5 scored %.2f: want five counters' worth", got)
		}
		if monstrous && got >= pass {
			t.Errorf("Monstrosity 5 on a monstrous creature scored %.2f, passing %.2f: want below passing", got, pass)
		}
	}
}

// omnathRage is Omnath, Locus of Rage with its landfall row, as the
// catalog declares it (#7684).
func omnathRage(id string, power, toughness int) protocol.CardView {
	c := creature(id, 0, "Omnath, Locus of Rage", 5, 5)
	c.ManaCost = "{3}{R}{R}{G}{G}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{Tokens: 1, TokenPower: power, TokenToughness: toughness})
}

// Omnath's landfall 5/5 is priced as a 5/5; one whose body is not
// declared, or with the switch off, keeps the flat token weight.
func TestLandfallTokenPricedByItsBody(t *testing.T) {
	price := func(cfg heuristic.Config, c protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c, land(cardID(6), 0))), newSeat(1, withLife(40))},
			withBattlefield(forests(7, 40)...), withTurn(9, 0, "precombat_main"))
		return valueOf(t, heuristic.NewWithConfig(cfg), v, 1, passMove(0), castMove(t, 0, cardID(5), "Cast Omnath, Locus of Rage"))
	}
	on := heuristic.DefaultConfig()
	off := on
	off.PriceLandfallTokenBodies = false
	declared, bare := omnathRage(cardID(5), 5, 5), omnathRage(cardID(5), 0, 0)
	if with, without := price(on, declared), price(off, declared); with <= without+3 {
		t.Errorf("Omnath scored %.2f, %.2f at the flat token weight: want at least a 5/5's worth more", with, without)
	}
	if with, without := price(on, bare), price(off, bare); with != without {
		t.Errorf("an undeclared body scored %.2f with the switch, %.2f without: want the same", with, without)
	}
	if small, big := price(on, omnathRage(cardID(5), 1, 1)), price(on, declared); small >= big {
		t.Errorf("a 1/1 a land scored %.2f, a 5/5 %.2f: want the 5/5 worth more", small, big)
	}
}
