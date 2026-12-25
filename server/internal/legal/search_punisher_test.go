package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// search_punisher_test.go — #8236. A flash permanent that pays out when
// an opponent searches their library is a real answer to that opponent's
// tutor or fetch on top of the stack: cast now, it is on the battlefield
// for the search (CR 405.5, 608.1). pass52 saw the bot cast Wan Shi Tong,
// Librarian under an opponent's Myriad Landscape while smart auto-pass
// passed the window (seed 5200000, turn 10). The search is read off the
// declarations (ADR 0126), never the card's text.

const (
	oracleWanShiTongLibrarian = "2bace3ea-7d28-4a1c-857a-d3c3a1c11b59"
	oracleArchivistOfOghma    = "08b13e1f-27ca-40a8-b5ed-88ac933d24bf"
	oracleOppositionAgent     = "1f438b8f-fe23-4f3b-ab2e-f6c33676c462"
	oracleHarrowSP            = "705509e9-a034-4a5a-9c65-66f58748b8a2"
	oracleEvolvingWildsSP     = "a75445d3-1303-4bb5-89ad-26ea93fecd48"

	oracleBeseechSP       = "cf94cafc-527e-4b27-8a28-7807435aaccf"
	oracleRangerCaptainSP = "cada3481-cc2b-4412-b9b5-0436af53aad2"

	oidDivinationSP = "8236a000-0000-4000-8000-000000000001"
)

// punisherBoard is an opponent's precombat main phase with the seat
// holding priority, six Islands, three Plains and three Swamps, and Wan
// Shi Tong, Archivist of Oghma and Opposition Agent in hand.
func punisherBoard(t *testing.T) (g *game.Game, me, opp *game.Player, held map[string]uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	lands(g, me, "Island", "Island", 6)
	lands(g, me, "Plains", "Plains", 3)
	lands(g, me, "Swamp", "Swamp", 3)
	held = map[string]uuid.UUID{
		"Wan Shi Tong": handCard(me, game.Card{Name: "Wan Shi Tong, Librarian", TypeLine: "Legendary Creature — Bird Spirit", ManaCost: "{X}{U}{U}", OracleID: oracleWanShiTongLibrarian, Power: 1, Toughness: 1}),
		"Archivist":    handCard(me, game.Card{Name: "Archivist of Oghma", TypeLine: "Creature — Human Cleric", ManaCost: "{1}{W}", OracleID: oracleArchivistOfOghma, Power: 2, Toughness: 2}),
		"Agent":        handCard(me, game.Card{Name: "Opposition Agent", TypeLine: "Creature — Human Rogue", ManaCost: "{2}{B}", OracleID: oracleOppositionAgent, Power: 3, Toughness: 2}),
	}
	return g, me, opp, held
}

// punisherVerdicts is every cast verdict of each held card, by name.
func punisherVerdicts(t *testing.T, g *game.Game, me *game.Player, held map[string]uuid.UUID) map[string][]string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	out := map[string][]string{}
	for name, id := range held {
		got := movesFrom(moves, id, legal.KindCast)
		if len(got) == 0 {
			t.Fatalf("no cast of %s: %v", name, labels(moves))
		}
		for _, m := range got {
			out[name] = append(out[name], verdictString(m.AnswersNow))
		}
	}
	return out
}

func wantEvery(t *testing.T, what string, verdicts map[string][]string, match bool) {
	t.Helper()
	for name, vs := range verdicts {
		for _, v := range vs {
			if (v == "true") != match {
				t.Errorf("%s: %s answers_now %s, want true=%v", what, name, v, match)
			}
		}
	}
}

func TestAnswersNowSearchPunisherUnderAnOpponentsSearch(t *testing.T) {
	t.Run("an opponent's Harrow declares its search", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Harrow", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleHarrowSP})
		wantEvery(t, "under Harrow", punisherVerdicts(t, g, me, held), true)
	})
	t.Run("an opponent's Beseech the Queen declares its search", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Beseech the Queen", TypeLine: "Sorcery", ManaCost: "{2/B}{2/B}{2/B}", OracleID: oracleBeseechSP})
		wantEvery(t, "under Beseech the Queen", punisherVerdicts(t, g, me, held), true)
	})
	t.Run("an opponent's fetch ability declares the land it puts in", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		card := game.Card{Name: "Evolving Wilds", TypeLine: "Land", OracleID: oracleEvolvingWildsSP}
		wilds := battlefieldCard(g, opp, card)
		ref, label := activatedRefAW(t, card, "Search your library")
		pushAbilityAW(g, opp, wilds, game.StackItemActivated, label, ref)
		wantEvery(t, "under a fetch", punisherVerdicts(t, g, me, held), true)
	})
}

func TestAnswersNowSearchPunisherOtherwiseUnchanged(t *testing.T) {
	t.Run("an opponent's draw spell searches nothing", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", OracleID: oidDivinationSP})
		wantEvery(t, "under Divination", punisherVerdicts(t, g, me, held), false)
	})
	t.Run("the seat's own search pays nothing", func(t *testing.T) {
		g, me, _, held := punisherBoard(t)
		pushSpellAW(g, me, game.Card{Name: "Harrow", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleHarrowSP})
		wantEvery(t, "under the seat's own Harrow", punisherVerdicts(t, g, me, held), false)
	})
	t.Run("an opponent's search under their other item waits until it is on top", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Harrow", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: oracleHarrowSP})
		pushSpellAW(g, opp, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", OracleID: oidDivinationSP})
		wantEvery(t, "under Divination over Harrow", punisherVerdicts(t, g, me, held), false)
	})
	t.Run("an opponent's ability that searches nothing", func(t *testing.T) {
		g, me, opp, held := punisherBoard(t)
		card := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier", OracleID: oracleRangerCaptainSP, Power: 3, Toughness: 3}
		captain := battlefieldCard(g, opp, card)
		ref, label := activatedRefAW(t, card, "Sacrifice")
		pushAbilityAW(g, opp, captain, game.StackItemActivated, label, ref)
		wantEvery(t, "under the Captain's sacrifice", punisherVerdicts(t, g, me, held), false)
	})
}
