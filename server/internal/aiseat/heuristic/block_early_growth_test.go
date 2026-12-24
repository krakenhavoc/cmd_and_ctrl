package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_early_growth_test.go pins Config.BlockEarlyGrowth
// (block_early_growth.go, #7477) on the bot27 audit's window (seed
// 7550107, round 10, seat 3): a Saproling chumps Edgar Markov, whose
// first strike kills it before regular damage, and that death makes
// Yahenni, Undying Partisan 7/7 before Brightcap Badger and Bello deal
// it 6.

// growsOnOpposingDeaths gives c Yahenni's growth row as the catalog
// declares it.
func growsOnOpposingDeaths(c protocol.CardView) protocol.CardView {
	c.AbilityRows = append(append([]protocol.AbilityRowView{}, c.AbilityRows...), protocol.AbilityRowView{
		Kind: "triggered", Label: "Whenever a creature an opponent controls dies, put a +1/+1 counter on Yahenni.",
		Purpose: &protocol.PurposeView{Fires: "opponent_creature_dies", SourceCounters: 1}})
	return c
}

// auditBoard is the audit's window at life 18: Yahenni and the first
// striker attack, with the seat's other attackers left out. yahenni is
// the attacker the pair would kill.
func auditBoard(yahenni protocol.CardView, edgar ...string) blockTable {
	return blockTable{
		life: 18,
		attackers: []protocol.CardView{
			creature(cardID(901), 1, "Edgar Markov", 6, 6, keywords(edgar...)),
			yahenni,
		},
		blockers: []protocol.CardView{
			asToken(creature(cardID(1), 0, "Saproling", 1, 1)),
			creature(cardID(2), 0, "Brightcap Badger", 3, 4),
			creature(cardID(3), 0, "Bello, Bard of the Brambles", 3, 3),
		},
		others: []protocol.CardView{
			asToken(creature(cardID(904), 1, "Vampire", 1, 1, tapped())),
			creature(cardID(906), 2, "Bear", 2, 2), creature(cardID(907), 3, "Bear", 2, 2),
		},
		opp: []seatOpt{withHandCount(2)},
	}
}

func noEarlyGrowth(c *heuristic.Config) { c.BlockEarlyGrowth = false }

// afterChump is the blocks the bot adds once the Saproling blocks the
// first striker, as the audit's window had it.
func afterChump(t *testing.T, b blockTable, tweak func(*heuristic.Config)) []string {
	t.Helper()
	sap := b.blockers[0]
	sap.BlockingTarget = b.attackers[0].InstanceID
	b.others = append(append([]protocol.CardView{}, b.others...), sap)
	b.blockers = b.blockers[1:]
	return b.declareAll(t, tweak)
}

func TestNoGangBlockOnAnAttackerFirstStrikeDeathsGrow(t *testing.T) {
	// Without the sacrifice row, so BlockSelfSaves does not decide it.
	y := growsOnOpposingDeaths(creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 6, keywords("haste")))
	b := auditBoard(y, "first strike")
	if got := afterChump(t, b, nil); onYahenni(got) == 2 {
		t.Fatalf("declared %q; want no double block on a Yahenni that is 7/7 by regular damage", got)
	}
	if off := afterChump(t, b, noEarlyGrowth); onYahenni(off) != 2 {
		t.Fatalf("switch off: declared %q; want the old double block on Yahenni", off)
	}
}

// The audit's Yahenni, with the sacrifice row too.
func TestTheAuditWindowsDoubleBlockIsGone(t *testing.T) {
	b := auditBoard(growsOnOpposingDeaths(yahenni()), "first strike")
	if got := afterChump(t, b, nil); onYahenni(got) == 2 {
		t.Fatalf("declared %q; want no double block on Yahenni", got)
	}
}

// Good double blocks stay: no death comes before regular damage, or the
// death puts nothing on the attacker, or the pair kills it grown too.
func TestGoodGangBlocksAreStillMade(t *testing.T) {
	plain := creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 6, keywords("haste"))
	small := creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 5, keywords("haste"))
	frozen := growsOnOpposingDeaths(plain)
	frozen.CantHaveCounters = true
	for _, c := range []struct {
		name string
		b    blockTable
	}{
		{"no first striker", auditBoard(growsOnOpposingDeaths(plain))},
		{"no growth row", auditBoard(plain, "first strike")},
		{"can't have counters", auditBoard(frozen, "first strike")},
		{"the pair kills it grown", auditBoard(growsOnOpposingDeaths(small), "first strike")},
	} {
		if got := afterChump(t, c.b, nil); onYahenni(got) != 2 {
			t.Errorf("%s: declared %q; want the double block that kills Yahenni", c.name, got)
		}
	}
}

// Two first strikers kill Yahenni in the first step, at the same time as
// the Saproling dies: the counter comes too late to save it.
func TestAFirstStrikeGangBeatsTheGrowth(t *testing.T) {
	b := auditBoard(growsOnOpposingDeaths(creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 6)), "first strike")
	b.blockers[1] = creature(cardID(2), 0, "Brightcap Badger", 3, 4, keywords("first strike"))
	b.blockers[2] = creature(cardID(3), 0, "Bello, Bard of the Brambles", 3, 3, keywords("first strike"))
	if got := afterChump(t, b, nil); onYahenni(got) != 2 {
		t.Fatalf("declared %q; want the first strikers' double block", got)
	}
}

// A death_payoff row's team counters (Cordial Vampire) come in the same
// step.
func TestTeamCountersGrowTheBlockedAttacker(t *testing.T) {
	v := creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 6)
	v.TypeLine = "Creature — Vampire"
	b := auditBoard(v, "first strike")
	cordial := creature(cardID(908), 1, "Cordial Vampire", 1, 1, tapped())
	cordial.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever this creature or another creature dies, put a +1/+1 counter on each Vampire you control.",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, TeamCounters: 1, TeamSubtype: "Vampire"}}}
	b.others = append(b.others, cordial)
	if got := afterChump(t, b, nil); onYahenni(got) == 2 {
		t.Fatalf("declared %q; want no double block on a Vampire the chump's death grows", got)
	}
	if off := afterChump(t, b, noEarlyGrowth); onYahenni(off) != 2 {
		t.Fatalf("switch off: declared %q; want the old double block", off)
	}
}
