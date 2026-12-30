# Judged positions, judged152 (#3615, S75)

64 all-heuristic games on develop `b2301f066` (roll-up 186): 40
**four-seat** Commander games and 24 **heads-up** Commander games. Every
table ran `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log --decision-log-mode all
--decision-log-max-mib -1 --no-tally`, with `GOMAXPROCS=1` and decks from
the `work/s82-cards` dump. The dump's 35 `reversible_card` printings were
flattened to their front face, its 2,411 art-series rows were dropped, and
its 27 doubled `X // X` names were cut. The tables were dealt from the 32
precon and wide decks with a seeded shuffle (seed 152). No earlier round
used seeds 1525xxxx. There were 0 stalls, 0 rejected moves and 0
fallbacks across 106,605 decisions, and all 64 games ended
`last_standing`.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| F1 | 15250100–103 | golgari-reanimator 1, mkc-deep-clue-sea 0, group-hug 0, dsc-endless-punishment 3 | 12–15 |
| F2 | 15250200–203 | otc-desert-bloom 1, dimir-ninjas 2, lcc-veloci-ramp-tor 0, mkc-revenant-recon 1 | 8–14 |
| F3 | 15250300–303 | atraxa-superfriends 1, mkc-blame-game 1, jund-landfall 1, blc-family-matters 1 | 14–18 |
| F4 | 15250400–403 | dsc-death-toll 4, dsc-miracle-worker 0, m3c-graveyard-overdrive 0, otc-grand-larceny 0 | 11–13 |
| F5 | 15250500–503 | lcc-explorers-of-the-deep 2, otc-quick-draw 2, mkc-deadly-disguise 0, m3c-creative-energy 0 | 9–15 |
| F6 | 15250600–603 | m3c-eldrazi-incursion 1, mardu-vampires 3, blc-squirreled-away 0, blc-animated-army 0 | 8–12 |
| F7 | 15250700–703 | dsc-jump-scare 1, blc-peace-offering 0, selesnya-tokens 2, lcc-ahoy-mateys 1 | 11–16 |
| F8 | 15250800–803 | otc-most-wanted 2, lcc-blood-rites 1, m3c-tricky-terrain 1, azorius-counters 0 | 8–19 |
| F9 | 15250900–903 | golgari-reanimator 0, blc-peace-offering 2, lcc-ahoy-mateys 0, lcc-explorers-of-the-deep 2 | 11–12 |
| F10 | 15251000–003 | lcc-veloci-ramp-tor 2, lcc-blood-rites 2, mkc-deadly-disguise 0, azorius-counters 0 | 9–18 |
| H1 | 15251100–103 | golgari-reanimator 3, blc-animated-army 1 | 5–23 |
| H2 | 15251200–203 | m3c-eldrazi-incursion 1, azorius-counters 3 | 9–12 |
| H3 | 15251300–303 | otc-most-wanted 2, lcc-explorers-of-the-deep 2 | 8–11 |
| H4 | 15251400–403 | otc-grand-larceny 2, otc-most-wanted 2 | 8–16 |
| H5 | 15251500–503 | m3c-graveyard-overdrive 2, jund-landfall 2 | 7–12 |
| H6 | 15251600–603 | blc-family-matters 1, lcc-veloci-ramp-tor 3 | 8–12 |

## The random sample: 64 decisions, 0 clear misses

A seeded sample (seed 152) drew one window per game from rounds 4–12
where the deciding seat had at least two distinct real moves (not passes
or mana). Each window was judged against the board, the deciding seat's
hand and command zone, and the priced candidates. In 37 the pick was the
top price. The other 27 were instants or flash creatures held for an
opponent's turn, a wait for the main phase, a plan whose later member was
the top price, or picks under 2 apart.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| four-seat | 40 | 0 | 0–8.8% |
| heads-up | 24 | 0 | 0–13.8% |
| **all** | **64** | **0** | **0–5.7%** |

judged150's sample was 0 of 128 (0–2.9%) and judged151's 0 of 80
(0–4.6%). All the intervals overlap.

## The scans

1. The losing seats' last three rounds: every window where the pick sat
   more than 3 below the window's top price, and every pass with a real
   move priced above 2. That gave 1,403 windows in 132 groups (one seat,
   one top card, one game). Nearly all were instants held for an
   opponent's turn.
2. For each group whose top was priced above 5, whether the seat ever
   made a move with that card before it died: 26 groups never did. Each
   was read.

| issue | position | outcome |
|---|---|---|
| **#10277** (new, tier 1): a bounce land played "before the hold" with every land untapped strands the held removal | `judged-b7b38529-137-s0`. Seed 15251100 (H1), round 3, seq 137. golgari-reanimator, at 34 life against Evercoat Ursine 6/5 and Scion of Calamity 5/5, held Forest, Forest and Overgrown Tomb for Putrefy (+10.65 at the Ursine). In its second main phase `landBeforeHold` played Golgari Rot Farm (+0.50), which returned an untapped Forest. Putrefy was never castable on the opponent's turn, the seat took 16, and it died the next round | **fixed** (`feat/bot-r11-judged152-1`) |
| **#10278** (new, tier 2): the mana keep locks sources that can't pay a held card's alternative cost | Seed 15250802 (F8), round 8, seq 1515. otc-most-wanted at 3 life, the last opponent holding Ulvenwald Hydra 10/10 and two Polygoyf 5/6, "held up 2 mana for Baleful Mastery" (`{1}{B}`, +15.34 at the Hydra) and cast Olivia with `locked_sources` set to Plains and Mountain. Olivia's payment tapped all four black sources, so Baleful Mastery's alternative cost couldn't be paid, and the seat died with it in hand | filed, with the suggested change. The keep (`newManaKeep`) reserves the printed `{3}{B}` and is in `keep_mana.go`, the pricing lane's file. No position, because the lock is in the move's params, not the choice |

That's 2 wrong windows from 2 causes in 64 games, **0.03 a game**: 1 in 40
four-seat games and 1 in 24 heads-up games. judged151 had 0.05 and
judged150 0.05.

**Looked at, not filed:**
- **Seed 15250501 (F5), round 7, seq 1393.** At 1 life, m3c-creative-energy
  held Evacuation through its main phase and cast it in its own declare
  attackers step. Creatures returned to hand come back summoning-sick,
  so that still stops the next attack. Not a miss.
- **Seed 15250603 (F6), round 10, seq 1840.** Starstorm X=5 was cast in
  the bot's own declare attackers step, after it attacked with Alchemist's
  Talent. An opponent's turn would also have hit their new creatures.
  Marginal.
- **Seed 15250402 (F4), round 9, seq 1447.** otc-grand-larceny passed
  Toxic Deluge X=8 (+11.68) to hold six lands for Silent-Blade Oni's
  ninjutsu, and it made the ninjutsu. A real line. Arguable.
- **Seed 15250801 (F8), rounds 10–12.** azorius-counters held Wan Shi Tong
  and Swords to Plowshares through a four-seat race and died at 1 life,
  with no single wrong window. Not filed.
- **Seed 15250101 (F1), round 8, seq 1501.** "Land drop before the X spell"
  played a Forest before Hooded Hydra X=12. Working as designed.

## The fix

**#10277, `feat/bot-r11-judged152-1`.** `landBeforeHold` (`land_hold.go`,
#6787) plays the turn's land drop in place of the pass that keeps a hold,
because "the land would have added mana for the very card being held".
A bounce land (`Purpose.ReturnsLandOnEntry`) played while none of the
bot's other lands is tapped does the opposite: it enters tapped and
returns an untapped land. `holdBounceCostsMana` skips such a land there.
The pass then keeps the hold, and the bounce land waits for a turn when
it can return a tapped land. It is under the existing
`Config.LandBeforeHold`, with no new Config field, because `config_*`
belongs to the pricing lane (bot369). For the head to head, a local
measurement-only field (`ZZBounceHold`, never committed) gated the change
and was seated as `heuristic-without:ZZBounceHold`.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3058 positions with
this round's one):

| | develop `b2301f066` | `judged152-1` |
|---|---|---|
| all | 2873 / 3059, **1 new miss** (`judged-b7b38529-137-s0`) | 2874 / 3059, 0 new misses |
| judged | 2445 / 2631 | 2446 / 2631 (185 known misses) |

**Head to head for #10277** (`ZZBounceHold`, built on the branch): two
seats with the change against two without (one against one heads-up),
each deal in both seatings (two runs with the seats swapped, same seeds),
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`. The
tables were picked for bounce lands: golgari-reanimator, lcc-blood-rites,
lcc-explorers-of-the-deep, otc-grand-larceny, m3c-tricky-terrain,
dsc-death-toll, dsc-jump-scare, dsc-miracle-worker and both blc decks
carry them.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| A: golgari-reanimator, blc-animated-army, dsc-death-toll, lcc-explorers-of-the-deep | 15253100–111 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| B: m3c-tricky-terrain, otc-grand-larceny, dsc-miracle-worker, lcc-blood-rites | 15253200–211 | 24 | 13 | 54.2% (35.1–72.1%) | 1 / 0 / 11 |
| C: golgari-reanimator / blc-animated-army | 15253300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| D: dsc-jump-scare / blc-squirreled-away | 15253400–411 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **96** | **49** | **51.0% (41.2–60.8%)** | **1 / 0 / 47** |

There were 0 stalls. The change is rare in games: the rule fires only on a
pass that keeps a hold, in the last main phase, with a bounce land in hand
and every land untapped. Replaying seed 15251100 with decision logs, the
branch passes at seq 137 ("hold up: 3 mana for Putrefy") and casts Putrefy
at Evercoat Ursine in the opponent's round-4 main phase (seq 147).
golgari-reanimator still loses, in round 6 instead of 5.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals):

| | develop `b2301f066` | `judged152-1` |
|---|---|---|
| wins | 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 / 9 | the same 24 games, the same winners on the same turns |

**Tests:** `TestStrengthSuite` passes with the position and no ledger
file. The position is a fixed window, and no randomized test was added,
so there was nothing to run at `-count=20`. The full `go test ./...`
passed on develop `b2301f066`: 101 packages ok, exit 0 (`go test -p 2
-timeout 110m ./...`, local Go 1.27.5; Docker isn't up). With the branch on top it passed
again: 101 packages ok, exit 0, the same command, including
`aiseat/suite`, `cmd/boteval` and `docsguard`. `golangci-lint run
./internal/aiseat/heuristic/...` reports 0 issues.
