package game

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// autotap_7247_test.go — #7247: a payment leaves a held card unpayable
// where another payment of the same cost, spending nothing more, does
// not. Boards from the auto-tap audits, named by seed and round. The
// first three need more than one of the costed plan's choices changed at
// once (autotap_stranded_reserve.go).

// board7247Mana is what each permanent on these boards taps for: a cost
// in front of a colon is the ability's own mana, and "!" marks a
// coloured ability that deals its controller 1 damage.
var board7247Mana = map[string][]string{
	"Forest": {"{G}"}, "Mountain": {"{R}"}, "Plains": {"{W}"}, "Island": {"{U}"},
	"Tundra": {"{W|U}"}, "Sunken Hollow": {"{U|B}"}, "Command Tower": {"{W|U|B|R|G}"},
	"Fellwar Stone": {"{G}"}, "Gemstone Caverns": {"{C}"}, "Dunes of the Dead": {"{C}"},
	"Golgari Rot Farm": {"{B}{G}"}, "Simic Growth Chamber": {"{G}{U}"},
	"Mossfire Valley": {"{1}:{R}{G}"}, "Sunscorched Divide": {"{1}:{R}{W}"},
	"Desolate Mire": {"{1}:{W}{B}"}, "Overflowing Basin": {"{1}:{G}{U}"},
	"Rakdos Signet":    {"{1}:{B}{R}"},
	"Drowned Catacomb": {"{U|B}"}, "Exotic Orchard": {"{W|U|B|R|G}"}, "Selesnya Sanctuary": {"{G}{W}"},
	"Flooded Grove": {"{C}", "{G/U}:{G|U}{G|U}"}, "Fetid Heath": {"{C}", "{W/B}:{W|B}{W|B}"},
	"Cascade Bluffs":        {"{C}", "{U/R}:{U|R}{U|R}"},
	"Rugged Prairie":        {"{C}", "{R/W}:{R|W}{R|W}"},
	"Shivan Reef":           {"{C}", "!{U|R}"},
	"Talisman of Dominance": {"{C}", "!{U|B}"}, "Talisman of Creativity": {"{C}", "!{U|R}"},
	// #7609's boards (autotap_7609_test.go).
	"Azorius Chancery": {"{W}{U}"}, "Izzet Boilerworks": {"{U}{R}"}, "Hallowed Fountain": {"{W|U}"},
	"Azorius Signet": {"{1}:{W}{U}"}, "Izzet Signet": {"{1}:{U}{R}"}, "Selesnya Signet": {"{1}:{G}{W}"},
	"Shadowblood Ridge": {"{1}:{B}{R}"}, "Skycloud Expanse": {"{1}:{W}{U}"},
	"Adarkar Wastes": {"{C}", "!{W|U}"}, "Brushland": {"{C}", "!{G|W}"}, "Talisman of Progress": {"{C}", "!{W|U}"},
	"Wooded Bastion": {"{C}", "{G/W}:{G|W}{G|W}"},
	// tap59's boards (autotap_tap59_two_swaps_test.go).
	"Swamp": {"{B}"}, "Scrubland": {"{W|B}"}, "Dimir Aqueduct": {"{U}{B}"},
	"Mystic Gate": {"{C}", "{W/U}:{W|U}{W|U}"}, "Sunken Ruins": {"{C}", "{U/B}:{U|B}{U|B}"},
	// tap60's boards (autotap_tap60_costed_pair_test.go).
	"Orzhov Signet": {"{1}:{W}{B}"},
	// judged97's board (autotap_costed_min_chain_test.go).
	"Arcane Sanctum": {"{W|U|B}"}, "Tropical Island": {"{G|U}"},
	"Boros Signet": {"{1}:{R}{W}"}, "Dimir Signet": {"{1}:{U}{B}"},
	"Talisman of Curiosity": {"{C}", "!{G|U}"},
}

// board7247 seats a player in their main phase with `board` (comma
// separated, in battlefield order) and nothing in hand.
func board7247(t *testing.T, board string) (*Game, *Player, map[string][]uuid.UUID) {
	t.Helper()
	rider := func(g *Game, controller, _ uuid.UUID) error {
		g.playerByIDLocked(controller).Life--
		return nil
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		name, ok := strings.CutPrefix(oracleID, "test-7247-")
		if !ok {
			return nil
		}
		var out []ManaAbilityShape
		for _, m := range board7247Mana[name] {
			a := ManaAbilityShape{TapCost: true, Label: "Add " + m}
			if cost, made, owes := strings.Cut(m, ":"); owes {
				a.ManaCost, m = cost, made
			}
			if made, pain := strings.CutPrefix(m, "!"); pain {
				a.Rider, a.RiderSelfDamage, m = rider, 1, made
			}
			a.Produced = m
			out = append(out, a)
		}
		return out
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	ids := map[string][]uuid.UUID{}
	for _, name := range strings.Split(board, ",") {
		if board7247Mana[name] == nil {
			t.Fatalf("no mana for %q", name)
		}
		typeLine := "Land"
		if strings.Contains(name, "Signet") || strings.Contains(name, "Talisman") || name == "Fellwar Stone" {
			typeLine = "Artifact"
		}
		ids[name] = append(ids[name], pushBattlefieldForTest(g, p.ID, name, typeLine, "test-7247-"+name))
	}
	return g, p, ids
}

// pay7247 auto-taps `cost` and reports the permanents tapped, failing on
// mana left floating or life paid.
func pay7247(t *testing.T, g *Game, p *Player, cost string) int {
	t.Helper()
	life := p.Life
	if err := castAutoTapped(g, p, cost); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if p.Life != life {
		t.Errorf("life = %d, want %d: no source here needs to be paid for in life", p.Life, life)
	}
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Tapped {
			n++
		}
	}
	return n
}

// wantStillPays7247 fails unless a held `cost` can still be paid for.
func wantStillPays7247(t *testing.T, g *Game, p *Player, cost string) {
	t.Helper()
	if !topUpPays(g, p.ID, costFor(t, cost)) {
		var up []string
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && !c.Tapped {
				up = append(up, c.Name)
			}
		}
		t.Errorf("the payment leaves %v, which can't pay the held %s", up, cost)
	}
}

const drogskolBoard = "Sunscorched Divide,Mountain,Tundra,Fellwar Stone,Desolate Mire,Gemstone Caverns,Plains,Talisman of Dominance,Talisman of Creativity,Rakdos Signet"

// 7522502 r12: Drogskol Reaver {5}{W}{U} with Faeburrow Elder {1}{G}{W}
// held. The engine tapped the Mountain and the Plains, so Fellwar
// Stone's {G} had no {W} beside it. Desolate Mire and Rakdos Signet pay
// in their place, seven permanents either way. Neither Talisman is
// tapped for its coloured mana in either plan, so no life is at stake.
func TestAutoTapLeavesTwoLandsForAHeldCardBesideTwoSignets(t *testing.T) {
	g, p, ids := board7247(t, drogskolBoard)
	pushTypedCardToHandWithCost(p, "Faeburrow Elder", "Creature", "{1}{G}{W}")

	if n := pay7247(t, g, p, "{5}{W}{U}"); n != 7 {
		t.Errorf("tapped %d permanents, want 7", n)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Fellwar Stone": ids["Fellwar Stone"][0]})
	wantStillPays7247(t, g, p, "{1}{G}{W}")
}

// 7523400 r8: Ultimo, Civilization's End {3}{B}{B}, cast with mana of any
// type, with Nashi, Moon Sage's Scion {1}{B}{B} and Drowned Catacomb in
// hand. The engine spent Command Tower, Dunes of the Dead, the Island and
// Simic Growth Chamber, which leaves Sunken Hollow and Overflowing Basin,
// one {B} short with the Catacomb as the land drop. Another four pay it,
// the Basin among them, and leave Nashi castable.
func TestAutoTapSparesASwampSourceUnderAnyTypeMana(t *testing.T) {
	g, p, _ := board7247(t, "Command Tower,Island,Dunes of the Dead,Sunken Hollow,Simic Growth Chamber,Overflowing Basin")
	pushTypedCardToHandWithCost(p, "Nashi, Moon Sage's Scion", "Creature", "{1}{B}{B}")
	land := NewCard("Drowned Catacomb", p.ID)
	land.TypeLine, land.OracleID = "Land", "test-7247-Drowned Catacomb"
	p.Hand.PushTop(land)

	plan, _, ok := g.autoTapFundedLocked(p, widenForAnyColorSpend(costFor(t, "{3}{B}{B}"), true), 0, ManaSpendContext{}, nil, 0)
	if !ok {
		t.Fatal("no plan for {3}{B}{B} with mana of any type")
	}
	if n := plannedPermanents(plan); n != 4 {
		t.Errorf("planned %d permanents, want 4", n)
	}
	out := map[uuid.UUID]bool{}
	for _, e := range plan {
		out[e.CardID] = true
	}
	j := &heldJudge{g: g, controller: p.ID, held: heldCardsFor(g, p.ID, uuid.Nil), lands: landDropColors(g, p.ID), sources: NewManaSourceMemo(g)}
	if len(j.held) != 1 || !j.payable(j.held[0], out) {
		var tapped []string
		for id := range out {
			tapped = append(tapped, g.sourceNameLocked(id))
		}
		t.Errorf("tapping %v leaves Nashi unpayable", tapped)
	}
}

// 70501 r9: Experiment Kraj {2}{G}{G}{U}{U} with The Eagles Are Coming!
// {1}{W} held. The engine left Fetid Heath and Rakdos Signet; the Signet
// pays in Command Tower's place, and the Tower's {W} and the Heath's {C}
// pay for the Eagles.
func TestAutoTapSparesCommandTowerForAHeldCard(t *testing.T) {
	g, p, _ := board7247(t, "Command Tower,Flooded Grove,Fetid Heath,Selesnya Sanctuary,Exotic Orchard,Island,Rakdos Signet")
	pushTypedCardToHandWithCost(p, "The Eagles Are Coming!", "Instant", "{1}{W}")

	if n := pay7247(t, g, p, "{2}{G}{G}{U}{U}"); n != 5 {
		t.Errorf("tapped %d permanents, want 5", n)
	}
	wantStillPays7247(t, g, p, "{1}{W}")
}

// The guard: the Drogskol board with nothing held keeps the plan it had.
// Nothing is at stake, so the reserve is never asked for.
func TestAutoTapPaysDrogskolWithNothingHeldAsBefore(t *testing.T) {
	g, p, _ := board7247(t, drogskolBoard)
	if n := pay7247(t, g, p, "{5}{W}{U}"); n != 7 {
		t.Errorf("tapped %d permanents, want 7", n)
	}
}

// The guard: a held card this board could never pay for changes nothing.
func TestAutoTapPaysDrogskolBesideAHeldCardItCannotPay(t *testing.T) {
	g, p, _ := board7247(t, drogskolBoard)
	pushTypedCardToHandWithCost(p, "Held", "Creature", "{G}{G}{G}{G}")
	if n := pay7247(t, g, p, "{5}{W}{U}"); n != 7 {
		t.Errorf("tapped %d permanents, want 7", n)
	}
}

// 49105 r7: Shambling Shell {1}{B}{G} was paid with Golgari Rot Farm and
// the Mountain, which strands Mossfire Valley. The issue doesn't list the
// rest of the board Deathbloom Ritualist {3}{B}{G} would have been cast
// from, so the three permanents it does list stand alone here, with a
// held card only the Mountain can pay for.
func TestAutoTapFundsMossfireValleyBesideRotFarm(t *testing.T) {
	g, p, ids := board7247(t, "Golgari Rot Farm,Mountain,Mossfire Valley")
	pushTypedCardToHandWithCost(p, "Held", "Creature", "{R}")
	pay7247(t, g, p, "{1}{B}{G}")
	keepCostedTapped(t, g, map[string]uuid.UUID{"Golgari Rot Farm": ids["Golgari Rot Farm"][0], "Mossfire Valley": ids["Mossfire Valley"][0]},
		map[string]uuid.UUID{"Mountain": ids["Mountain"][0]})
}

// 49011 r13: Sludge Monster {3}{U}{U} with Academy Loremaster {U}{U}
// held. Two Plains pay, not the Islands, and the Loremaster stays
// castable.
func TestAutoTapLeavesTheIslandsForAcademyLoremaster(t *testing.T) {
	g, p, ids := board7247(t, "Cascade Bluffs,Island,Plains,Rugged Prairie,Shivan Reef,Island,Plains")
	pushTypedCardToHandWithCost(p, "Academy Loremaster", "Creature", "{U}{U}")
	if n := pay7247(t, g, p, "{3}{U}{U}"); n != 5 {
		t.Errorf("tapped %d permanents, want 5", n)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"a Plains": ids["Plains"][0], "the other Plains": ids["Plains"][1]}, nil)
	wantStillPays7247(t, g, p, "{U}{U}")
}
