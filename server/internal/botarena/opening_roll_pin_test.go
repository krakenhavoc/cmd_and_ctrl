package botarena_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
)

// opening_roll_pin_test.go — ADR 0121 §1 and §9: the arena keeps the
// automatic opening roll (StartWithFirstPlayerRoll), which now runs on
// the same window a person rolls in, with the shuffle and the deal moved
// after the choice. A seeded arena game must be the same game it was
// before that change: the same starting seat, the same opening hands
// and therefore the same moves, turn for turn, to the same result.
//
// The digests below were captured from the engine BEFORE ADR 0121
// (origin/develop at dc4f1844) and must never be regenerated. A
// lockstep game is a pure function of its seed (#1503), so its move log
// is the whole game: a different starting seat, a different hand or a
// different library order changes it.
//
// One deliberate exception, re-pinned by hand rather than regenerated
// (#2275, 2026-10-05): CR 117.4's passes in succession. In seed 1503 a
// random seat taps a Mountain for mana while holding priority in
// another player's upkeep, after three seats have passed. A mana
// ability is an action (CR 117.3c), so those three seats pass again
// before the step ends — three more "Pass priority" lines and nothing
// else: the same opening, the same hands, every other move identical.
// The other two seeds never act between passes and are unchanged.
//
// A second deliberate exception, re-pinned by hand (#2237, 2026-10-05):
// CR 103.5 mulligans in turn order. Keep and mulligan are now answered
// starting with the starting seat, so the SAME decisions appear in a
// different order, and the log's seat labels (the order of first
// appearance) are renumbered because the starting seat now acts first.
// Checked against the pre-change engine on seed 1503: the same starting
// seat, the same keeps and mulligans (a random seat mulligans to seven,
// then six, then keeps; the heuristic seats keep on four and three
// lands), the same 359 moves and the same turn count. Only the order of
// the opening lines and the labels differ. The digests below are of the
// new order.
//
// A third deliberate exception, re-pinned by hand (#2462, 2026-10-07):
// no attack after the active seat's pass. In seed 31, turn 8, seat 0
// declares its Drake, keeps its Bear home and passes; the lockstep
// schedule then steps seat 0 again while seat 1 holds priority, and the
// enumerator used to offer it "Attack heuristic0 with Bear" as its only
// legal move, which it took (move 270). Now it is offered nothing, the
// Bear stays home, and from move 270 on the game differs: no block, and
// 412 moves to the same turn 9 instead of 411. Checked by diffing the
// two move logs: the first 269 lines are identical.
//
// A fourth deliberate exception, re-pinned by hand (#2690, 2026-10-08):
// a commander that dies in combat costs its next cast's tax. In seed 31,
// turn 8, seat 1's 3/3 commander attacked into seat 0's untapped 3/3
// commander at "blocked at a loss (focus) (+1.54)", and the two traded
// (move 293). With the tax priced the attack is −0.46 and gets no focus
// bonus (#2675), so seat 1 passes, and from move 293 on the game
// differs: 398 moves to the same turn 9 instead of 412. Checked by
// diffing the two move logs, the second with the three knobs of
// #2675, #2690 and #2676 turned off, which still gives the old digest:
// the first 292 lines are identical.
//
// A fifth deliberate exception, re-pinned by hand (#2689, 2026-10-08):
// declared damage at a player is priced per point (ADR 0126's amendment
// of 2026-10-08, D1, `DamageByLethality`). The battle deck's Lightning
// Bolt at a player on 40 life was "cast spell (+1.20)", the flat attack
// price; it is now 3 × DamageToOpponent through the opposition weights,
// less the card, +0.15 at two seats, so the heuristic seat holds it. In
// every seed the first difference is that cast: seed 1503 at move 57
// (346 moves to the same turn 3 instead of 359), seed 31 at move 9 (399
// moves to the same turn 9 instead of 398), and seed 107 at move 14,
// whose first declared attack now comes after 576 moves instead of 440.
// Checked by diffing the move logs with DamageByLethality off, which
// still gives the old digests: every line before those is identical.
//
// A sixth deliberate exception, re-pinned by hand (ADR 0136 PR 4,
// 2026-10-08): the turn plan names itself in the reason. The move log
// records each decision's reason, and on top of #2689's re-pin only
// seed 31 changes: the heuristic makes the same moves, and some of its
// reasons now name its plan. Seed 107's Lightning Bolt, whose reason
// changed before #2689, is now held, so its digest is #2689's. Every
// move, turn and winner is the same as #2689's pin.
//
// A seventh deliberate exception, re-pinned by hand (#2457, 2026-10-12):
// the bot waits for its main phase (ADR 0126's amendment of 2026-10-12,
// `WaitForMain`). In its own upkeep or draw step, with an empty stack,
// an instant waits. Seed 31's first difference is move 126: seat 1 held
// "Lightning Bolt targeting Drake" (+5.12) through its upkeep and draw
// step and cast it in its main phase, at move 131. Seed 107's is move
// 366: seat 0 held a Bolt at a Bear (+1.93), then in its main phase
// played a Mountain and cast its commander (+3.71) with that mana. Seed
// 31 still ends at turn 9 after 399 moves; seed 107's first declared
// attack now comes after 479 moves instead of 576. Seed 1503 is
// unchanged. Checked by diffing the move logs with WaitForMain off,
// which still gives the digests above it (SelfReplacingDiscards, on,
// changes no move in these seeds): every line before those is identical.
//
// #2899 (CR 508.8): a combat nothing attacks in no longer has a declare
// blockers or combat damage step, so the passes a seat made in them
// are gone. Seed 1503 now takes 287 moves to the same turn 3 (it was
// 346) and seed 31 355 moves to the same turn 9 (it was 399); the
// turns and the winner are unchanged. Seed 107 is pinned up to its
// first declared attack, but the turns before it had combats nobody
// attacked in: its first attack now comes after 399 moves instead of
// 479.
//
// ADR 0168 (#2799, the London mulligan): a mulligan now draws seven
// and a keep owes cards to the bottom (a two-player game has no free
// mulligan, CR 103.5c), so the openings of seeds 31 and 1503 play out
// differently from their mulligans on. Seed 1503
// now takes 288 moves to the same turn 3 (it was 287) and seed 31 353
// moves to the same turn 9 (it was 355); the turns and the winner are
// unchanged. Seed 107's four heuristic seats keep without a counted
// mulligan, so its opening is unchanged.
//
// #3615 (PriceStackDoom): removal at a creature the stack already
// kills is worth nothing. In seed 107, move 185, seat 2 Bolts seat 1's
// Bear, and seat 0 used to answer with two more Bolts at the same Bear
// (moves 188 and 189, "cast spell (declared purpose) (+1.93)" each);
// now it passes and keeps both. Seats 1503 and 31 are unchanged. Seed
// 107's first declared attack now comes after 481 moves instead of
// 399. Checked by diffing the move logs with PriceStackDoom off, which
// still gives the digest above it: the first 187 lines are identical.
//
// #3615 (CommanderFirstCastBonus): a commander never cast is worth more
// than a recast. In seed 31, move 88, seat 0 casts its Commander Bear
// from the command zone instead of a Drake ("cast permanent (+5.21)"
// over +4.06), and seat 1 does the same at move 108; seed 31 now takes
// 346 moves to the same turn 9 (it was 353), with no winner as before.
// In seed 107 the first move that differs is 350, seat 1's Commander
// Bear over a Drake (move 312 is the same cast at a higher price), and
// its first declared attack now comes after 644 moves instead of 481.
// Seed 1503 is unchanged. Checked by diffing the move logs with
// CommanderFirstCastBonus at 0, which still gives the digests above it.
//
// #6596 (HoldInstantRemoval): instant removal that opens no attack waits
// for an opponent's turn. In seed 31, move 68, seat 1 casts its Bear in
// its main phase instead of Bolting seat 0's Bear ("cast permanent
// (+1.41)"), and seed 31 now takes 376 moves to the same turn 9, with no
// winner as before. In seed 107 the first move that differs is 185:
// seat 2 passes, "hold for an opponent's turn: Cast Lightning Bolt
// targeting Bear (+1.93)", where it used to cast it; its first declared
// attack now comes after 519 moves instead of 644. Seed 1503 is
// unchanged. Checked by diffing the move logs with the arena's
// `heuristic-noholdremoval` seats, which still give the digests above
// it.
//
// #6608 (AttackKeepsBlockers): an attacker is charged what it is worth
// at home. Seed 31 plays the same 376 moves to turn 9; only the reason
// logged with move 344, seat 0's Drake attack, changes ("(needed at home
// −0.36) (+1.18)" where it was "(+1.54)"), and the digest reads it.
// Seeds 1503 and 107 are unchanged. Checked by diffing the move logs
// with the arena's `heuristic-noblockersathome` seats, which still give
// the digest above it once the seat names are read the same.
//
// #6608 and #6609, round 6 (FocusByDamage and the attack prices of
// attack_blocks.go): seed 31 plays the same 376 moves to turn 9; only
// the values logged with its attacks change, the focus bonus now sized
// by each attacker's power (move 95, seat 0's Bear: "(focus) (+0.86)"
// where it was "(+1.36)"). Seeds 1503 and 107 are unchanged. Checked by
// diffing the move logs with the arena's `heuristic-noround6attacks`
// seats, which give the same moves.
//
// #6654 (LandDropColours): the tie between land drops is broken by the
// colours the hand asks for. All three seeds play the same moves; only
// the price logged with a land drop changes (seed 31, move 67: "land
// drop (+8.07)" where it was "(+8.00)"), and the digests read it.
// Checked by diffing the move logs with the arena's
// `heuristic-nolandcolours` seats, which give the same moves once the
// seat names and the logged reasons are read the same.
//
// #6677, #6678 (KeepManaSources): a cast names the mana sources the bot
// keeps in `locked_sources`. Seeds 31 and 107 play the same moves; only
// a cast's payload gains the list (seed 31, move 155: "Cast Drake" with
// `"locked_sources":["#5"]`), and the digests read it. Checked by
// diffing the move logs with the arena's `heuristic-nokeepmana` seats,
// which give the same moves once the seat names are read the same.
//
// #6691 (HoldRemovalThroughStack): held instant removal is no longer
// released by an opponent's stack item that does not target its pick.
// Seed 107's opening keeps its 519 moves, but seat 0's Lightning Bolt at
// the Bear (#13) moves from seat 3's Bear cast on the stack (move 263) to
// the end step before seat 0's turn (move 287), and its second Bolt
// follows; the digest reads the new order.
//
// #6719 (HoldOpensAttackMin): held instant removal is no longer released
// by a chip attack it opens. In seed 31 seat 1's Lightning Bolt was
// released at move 156 because a pick at the Commander Bear opened its
// own Bear's swing for 2, and went at the Drake, the card's best pick
// (#6800); it is held instead, and the game runs 347 moves to the same
// turn budget. In seed 107 seat 1's Bolt at the Commander Bear (move 506)
// is held the same way, so the first declared attack moves from move 601
// to 627; the opening is the 626 lines before it.
//
// Config.OpeningBottom (#3615): the London mulligan's bottom pick is
// priced by the hand it keeps. Seed 31 plays the same 347 moves to the
// same turn 9 and bottoms the same Lightning Bolt at move 4; only the
// reason logged with that pick changes ("bottom what the opening needs
// least" where it was "name the worst, keep the rest"), and the digest
// reads it. Seeds 1503 and 107 are unchanged. Checked by diffing the
// move logs with the arena's `heuristic-oldbottoms` seats, which give
// the same moves once the seat names and the logged reasons are read the
// same.
//
// #7213 (LeaderTieRatio 1.1): a near-tied leader's removal boost falls
// toward 1. Seed 107 plays the same 626 opening moves; only the prices
// logged with seat 0's, seat 1's and seat 3's held Lightning Bolts change
// (the Bear at +1.55 where it was +1.93, the Drake at +3.18 to +4.41
// where it was +5.12, the Commander Bear at +1.74 where it was +2.28), and
// two of seat 0's passes say "nothing worth doing" where they named the
// Bolt at the Commander Bear. The digest reads them. Seeds 1503
// and 31 are unchanged. Checked by diffing the move logs with the arena's
// `heuristic-notieboost` seats, which give the old digest, and with the
// reasons stripped the two logs are identical.
//
// #7186 (DuelFaceBurnReach): with one opponent left, burn at a face out
// of reach keeps none of its pick's price. In seed 31 seat 0's Lightning
// Bolt at seat 1 on 40 life (move 38, "leftover mana (+0.15)") is no
// longer cast, and the game runs 370 moves to the same turn 9 instead of
// 347. Checked by diffing the move logs with the arena's
// `heuristic-earlyfaceburn` seats: the first 37 lines are identical.
// Seeds 1503 and 107 have four seats and are unchanged. On develop after
// #7142's BlockSpareKill (roll-up 27) the game runs 372 moves: the first
// 267 are the 370-move game's, then at move 268 seat 0 adds its Bear
// (#21) to its Ogre's block of seat 1's Ogre ("gang block, a kill with
// damage to spare (+0.72)") where it was done blocking, and seat 1
// assigns all 4 to the Ogre. Checked by diffing the move logs with the
// arena's `heuristic-blockexactkills` seats, which still play the
// 370-move game line for line once the seat names are read the same.
//
// #7533 (rules.RuleHoldBurn): Layer A passes a quiet window that offers
// only burn, where the heuristic used to be asked and passed. All three
// seeds play the same moves; only the reason logged with those passes
// changes ("hold the burn: nothing to answer, ..." where it was "nothing
// worth doing" or "hold for an opponent's turn: ..."), and the digests
// read it. Checked by diffing the move logs with the rule off, which
// still gives the digests above it: with the reasons stripped the logs
// are identical, seed 107's to its last move.
//
// #7851 (Config.AttackOutnumberTrades): a blocker that trades with an
// outnumbering attacker exposes it. In seed 31 the first 185 moves are
// the 372-move game's; at move 186 seat 0's Commander Bear no longer
// attacks "outnumbers their blockers (focus) (+1.65)" into seat 1's
// untapped Commander Bear, which blocked it and traded, and seat 0
// passes. The game runs 352 moves to the same turn 9, no winner.
// Checked by diffing the move logs with the switch off, which gives the
// 372-move digest. Seeds 1503 and 107 are unchanged.
//
// It is also a function of the policies, so a change to how the
// heuristic attacks or blocks changes a long game after its opening.
// The four-heuristic case is therefore pinned only up to its first
// declared attack (`opening`): the opening roll, the deal, the
// mulligans and every move of the turns before combat, which is what
// ADR 0121 promises to keep. Its digest is of those 440 lines of the
// pre-ADR-0121 game: #1548 derived it from develop at d9291462, whose
// whole move log still matched the full-game digest kept below (and
// checked it again at ca8e4d29, after #2275's passes in succession), and
// the heuristic's gang blocks and attrition horizon part from that
// game only at move 770, in turn 8's combat.
func TestArenaSeededGameIsTheSameGameAfterTheOpeningRollWindow(t *testing.T) {
	cases := []struct {
		name   string
		cfg    botarena.Config
		moves  int
		turns  int
		winner int
		digest string
		// opening pins only the move log before the first declared
		// attack; moves is its length, and turns and winner are not
		// asked.
		opening bool
	}{
		{
			name: "four seats, two rounds",
			cfg: botarena.Config{
				Seats: []botarena.SeatSpec{
					{Tier: tiers.Heuristic}, {Tier: tiers.Random},
					{Tier: tiers.Heuristic}, {Tier: tiers.Random},
				},
				Games: 1, Seed: 1503, TurnBudget: 2, Wall: 2 * time.Minute, Lockstep: true,
			},
			moves: 288, turns: 3, winner: -1, digest: "c8db994e5cceca2b92581b68f664c3492542a6f0e925d5c4899ff92b9b439d9e",
		},
		{
			name: "two seats, eight rounds",
			cfg: botarena.Config{
				Seats: []botarena.SeatSpec{{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}},
				Games: 1, Seed: 31, TurnBudget: 8, Wall: 2 * time.Minute, Lockstep: true,
			},
			moves: 352, turns: 9, winner: -1, digest: "dbd63e19241134a036ab4e23517719947bb267f1925d3f86a3b1d5097afd9a12",
		},
		{
			name: "four heuristic seats to a winner",
			cfg: botarena.Config{
				Seats: []botarena.SeatSpec{
					{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
					{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
				},
				Games: 1, Seed: 107, TurnBudget: 60, Wall: 5 * time.Minute, Lockstep: true,
			},
			// The whole pre-ADR-0121 game was 1971 moves, turn 15,
			// winner 3, digest 45805e9a5f0e48125e8c6330c38df972d884df355fef683eac69c852b57acf08.
			opening: true, moves: 626, digest: "187f4657e8a2c87b81ef91cd8156141c81bcc3228f2ebcd77eb19d91184847eb",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Parallel (#2766): each case is its own lockstep game, and
			// the digest it pins is the proof that a neighbour changes
			// nothing.
			t.Parallel()
			res, lines := playLogged(t, c.cfg)
			if res.Stalled {
				t.Fatalf("the game stalled:\n%s", res.StallDump)
			}
			if c.opening {
				for i, l := range lines {
					if strings.Contains(l, `applied=true "Attack `) {
						lines = lines[:i]
						break
					}
				}
				res.Turns, res.Winner = c.turns, c.winner
			}
			sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
			got := hex.EncodeToString(sum[:])
			if c.digest == "" {
				t.Fatalf("capture: moves: %d, turns: %d, winner: %d, digest: %q", len(lines), res.Turns, res.Winner, got)
			}
			if len(lines) != c.moves || res.Turns != c.turns || res.Winner != c.winner || got != c.digest {
				t.Fatalf("seed %d is no longer the same game:\n got  %d moves, turn %d, winner %d, digest %s\n want %d moves, turn %d, winner %d, digest %s",
					c.cfg.Seed, len(lines), res.Turns, res.Winner, got, c.moves, c.turns, c.winner, c.digest)
			}
		})
	}
}
