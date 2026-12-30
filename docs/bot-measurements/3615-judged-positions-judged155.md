# Judged positions, judged155 (#3615, S75)

64 all-heuristic games on develop `95d501042` (roll-up 192): 40
**four-seat** Commander games and 24 **heads-up** Commander games. Every
table ran `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log --decision-log-mode all
--decision-log-max-mib -1 --no-tally`, with `GOMAXPROCS=1` and decks from
the `work/s82-cards` dump. The dump's 35 `reversible_card` printings were
flattened to their front face, its 2,411 art-series rows were dropped, and
its 27 doubled `X // X` names were cut. The tables were dealt from the 32
precon and wide decks with a seeded shuffle (seed 155), and none is a
table judged153 used. No earlier round used seeds 1555xxxx. There were 0
stalls, 0 rejected moves and 0 fallbacks across 101,340 decisions, and all
64 games ended `last_standing`.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 15550100–103 | dsc-death-toll, otc-most-wanted, m3c-tricky-terrain, m3c-creative-energy | dsc-death-toll 3, m3c-tricky-terrain 1 | 9–12 |
| F2 | 15550200–203 | dsc-miracle-worker, lcc-blood-rites, m3c-graveyard-overdrive, atraxa-superfriends | atraxa-superfriends 3, m3c-graveyard-overdrive 1 | 8–17 |
| F3 | 15550300–303 | mkc-revenant-recon, otc-quick-draw, lcc-veloci-ramp-tor, group-hug | lcc-veloci-ramp-tor 3, group-hug 1 | 14–18 |
| F4 | 15550400–403 | lcc-explorers-of-the-deep, blc-squirreled-away, jund-landfall, dsc-endless-punishment | dsc-endless-punishment 2, lcc-explorers-of-the-deep 1, jund-landfall 1 | 9–13 |
| F5 | 15550500–503 | blc-peace-offering, mkc-blame-game, blc-animated-army, dimir-ninjas | one each | 9–14 |
| F6 | 15550600–603 | blc-family-matters, otc-desert-bloom, dsc-jump-scare, lcc-ahoy-mateys | otc-desert-bloom 3, lcc-ahoy-mateys 1 | 12–14 |
| F7 | 15550700–703 | azorius-counters, golgari-reanimator, mardu-vampires, mkc-deadly-disguise | mardu-vampires 2, mkc-deadly-disguise 1, golgari-reanimator 1 | 10–18 |
| F8 | 15550800–803 | m3c-eldrazi-incursion, selesnya-tokens, otc-grand-larceny, mkc-deep-clue-sea | selesnya-tokens 3, m3c-eldrazi-incursion 1 | 12–14 |
| F9 | 15550900–903 | dsc-death-toll, otc-most-wanted, otc-grand-larceny, azorius-counters | otc-most-wanted 2, azorius-counters 2 | 9–17 |
| F10 | 15551000–003 | dimir-ninjas, mardu-vampires, dsc-endless-punishment, selesnya-tokens | dsc-endless-punishment 3, selesnya-tokens 1 | 11–15 |
| H1 | 15551100–103 | m3c-tricky-terrain / mkc-blame-game | 2 / 2 | 9–19 |
| H2 | 15551200–203 | lcc-explorers-of-the-deep / atraxa-superfriends | 2 / 2 | 9–12 |
| H3 | 15551300–303 | otc-grand-larceny / lcc-ahoy-mateys | 2 / 2 | 9–12 |
| H4 | 15551400–403 | otc-quick-draw / lcc-veloci-ramp-tor | 1 / 3 | 8–11 |
| H5 | 15551500–503 | mardu-vampires / dsc-death-toll | 1 / 3 | 6–11 |
| H6 | 15551600–603 | azorius-counters / dsc-endless-punishment | 0 / 4 | 10–12 |

Every window with two or more moves (64,554) was priced offline by feeding
each seat's logged windows, in order, through one heuristic (Rank, then
Decide, as `boteval redecide` does). The replay matched 64,546 logged
decisions. The 8 that differ are ties between equal-priced moves (two X
values of Toxic Deluge, two Scry 1 orders, Damnation beside an equal
cast). Each window picked for judging was then checked with `boteval
redecide`, and each miss's cause was found with a debug trace of
`holdUp` (not committed).

## The random sample: 64 decisions, 0 clear misses

A seeded sample (seed 155) drew one window per game from rounds 4–12
where the deciding seat had at least two distinct real moves (not passes
or mana). Each window was judged against the board, the deciding seat's
hand and command zone, and the priced candidates. In most the pick was
the top price. The rest were instants or flash creatures held for an
opponent's turn, a wait for the main phase, a plan whose later member was
the top price, a free move made first, or picks under 2 apart.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| four-seat | 40 | 0 | 0–8.8% |
| heads-up | 24 | 0 | 0–13.8% |
| **all** | **64** | **0** | **0–5.7%** |

judged152's sample was 0 of 64 (0–5.7%) and judged153's 0 of 64
(0–5.7%). All the intervals overlap.

## The scans

1. The losing seats' last three rounds: every window where the pick sat
   more than 3 below the window's top price, and every pass with a real
   move priced above 2. Grouped by seat, game and top card, and read when
   the top was above 5 and the seat never made that move afterwards: 21
   groups.
2. Every seat, every round: a pick more than 3 below a top price above 4,
   whose reason names no hold, plan, wait, land drop or lethal line, and
   whose top card was neither cast nor offered again before the seat's
   next turn: 24 windows. This scan found both causes fixed below.

| issue | position | outcome |
|---|---|---|
| **#10309** (new, tier 2): the plan's mana model feeds a Signet the only land of a colour, so held removal of that colour reads as unpayable | `judged-b2b62ad6-728-s2`. Seed 15550103 (F1), round 5, seq 728. m3c-creative-energy had a Plains, two Mountains and Izzet Signet untapped, and held Stroke of Midnight (`{2}{W}`) at Atsushi, the Blazing Sky (+12.21). It cast Sawhorn Nemesis (+2.67), and the Stroke wasn't castable again before its next turn. A trace of `holdUp` showed the hold card at cost 3 and `canPay=false` against base `R R U R`: `manaAvailable` paid the Signet's `{1}` with the Plains, the battlefield's first tied unit | **fixed** (`feat/bot-r11-judged155-1`) |
| **#10312** (new, tier 2): held removal with a life or discard cost makes no hold card, so the turn's line spends its mana | `judged-4304be39-144-s1`. Seed 15551500 (H5, heads-up), round 4, seq 144. dsc-death-toll held Bitter Triumph (`{1}{B}`, plus a discard or 3 life) at Qarsi Revenant (+10.25) and cast The Eldest Reborn (+3.10) with all five mana. A trace showed `holds 0`: `holdCards` reads only plan-eligible casts, and `planEligible` drops every cast with a non-mana cost | **fixed** (`feat/bot-r11-judged155-2`) |
| #10296 (judged153's, now on develop): held removal that one-shot mana makes castable makes no hold | `judged-3c5f6048-1502-s2`. Seed 15550500 (F5), round 9, seq 1502. blc-animated-army at 2 life held Starstorm (X=11 on offer, +7.89, the X counting Domri's +1) and spent the mana on Skullclamp, two Swords and Mind Stone's draw. It died to the next attack. A trace showed the hold card at cost 13 against 12 units | already fixed by `judged153-1` (roll-up 193): develop `8156941295` keeps 12 mana for Starstorm. Added as a position that misses on `95d501042` and passes on `8156941295` |

That's 3 wrong windows from 3 causes in 64 games, **0.05 a game**: 2 in
the 40 four-seat games and 1 in the 24 heads-up games. judged152 had 0.03
and judged153 0.05.

**Looked at, not filed:**
- **Declare-attackers removal at a smaller attacker** (15550102 F1 round
  10, 15550403 F4 round 9, 15550303 F3 round 15). Each time the seat was
  dead to the attack whichever creature it removed. Not a miss.
- **Seed 15550300 (F3), rounds 16–17.** mkc-revenant-recon held Ancient
  Stone Idol (flash) through opponents' turns, as judged153 saw on
  15350503. Working as designed.
- **Seed 15550800 (F8), round 8.** otc-grand-larceny cast Nashi (+2.85)
  over Putrefy at Endbringer (+6.76). The line kept Pongify's mana open,
  and Pongify answers the same Endbringer. Not a miss.
- **Seed 15550200 (F2), round 7.** Abrade at Bloodline Necromancer (+4.62)
  with Terminate (+8.32 at The Master of Keys) held; `removalOverLine`'s
  margin of 5 kept the line, as the judged146 positions decided. Arguable.
- **Seed 15551501 (H5), round 9.** Welcoming Vampire (+3.70) over keeping
  Path to Exile (+7.62): the hold's share (3.81) missed the line plus its
  margin (3.95), and the Vampire and Path both need the one white source.
  Marginal.
- **Seed 15550703 (F7), rounds 7–8.** mkc-deadly-disguise at 7 life held
  Path to Exile for Lumra through golgari-reanimator's turn. Lumra left
  the battlefield before the bot's end step. Not a miss.

## The fixes

**#10309, `feat/bot-r11-judged155-1`.** `manaAvailable` (`plan.go`) runs
each filter on the units already counted, and `addSource` pays a generic
input in the auto-tapper's order (`engineOrder`). Its last tie-break
(`spendBefore`) spends first the unit the later symbols need more, and
`manaAvailable` passed no later symbols, so the battlefield's first tied
unit fed the filter. With `Config.PlanFilterFedLikeForLike`
(`filter_fed_like.go`, on by default) the later symbols are the filter's
own output, so a unit of a colour it gives back goes first. That loses no
colour, and a tie it can't break stays as it was. Replaying seed 15550103
with the branch, the bot holds 3 mana for Stroke of Midnight at seq 728.

**#10312, `feat/bot-r11-judged155-2`.** With `Config.HoldRemovalSideCost`
(`held_removal_side_cost.go`, on by default), `holdCards` also reads a
cast `planEligible` leaves out when it is instant removal from hand on
the held-removal row and its only costs besides mana are life (not a
Phyrexian symbol's) and a discard. A sacrifice, an exile, counters,
energy, an exert or a kicker still keep it out. Replaying seed 15551500,
the bot casts Zulaport Cutthroat and holds 2 mana for Bitter Triumph at
seq 144.

## Measurements

**The suite** (`boteval strength --no-games`, develop's 3071 positions with
this round's three; each branch carries its own):

| | develop `8156941295` | `judged155-1` | `judged155-2` |
|---|---|---|---|
| positions | 3074 (all three) | 3073 (its two) | 3072 (its one) |
| all | 2885 / 3074, **2 new misses** (`judged-b2b62ad6-728-s2`, `judged-4304be39-144-s1`) | 2886 / 3073, 0 new misses | 2885 / 3072, 0 new misses |
| judged | 2455 / 2644 | 2456 / 2643 | 2455 / 2642 |

187 known misses in each, unchanged. `judged-3c5f6048-1502-s2` misses on
`95d501042` and passes on `8156941295` (judged153-1). The two branches'
positions still miss on `8156941295`.

**Strength against the pin** (`boteval strength --tables curated --seeds 4`,
24 games, the same deals, pin `7f9090ce8b6f`):

| | develop `8156941295` | `judged155-1` | `judged155-2` |
|---|---|---|---|
| wins | 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229), pairs 3 / 0 / 9 | the same 24 games, the same winners on the same turns | the same 24 games, the same winners on the same turns |

**Head to head for #10309** (`heuristic-without:PlanFilterFedLikeForLike`):
two seats with the change against two without (one against one
heads-up). Each deal was played in both seatings (two runs with the seats
swapped, same seeds), with `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text`, on tables picked for Signets and
Talismans.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| A: m3c-eldrazi-incursion, dsc-miracle-worker, m3c-creative-energy, otc-quick-draw | 15553100–111 | 24 | 13 | 54.2% (35.1–72.1%) | 1 / 0 / 11 |
| B: dsc-endless-punishment, otc-most-wanted, m3c-creative-energy, dsc-miracle-worker | 15553200–211 | 24 | 13 | 54.2% (35.1–72.1%) | 1 / 0 / 11 |
| C: m3c-creative-energy / m3c-eldrazi-incursion | 15553300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| D: dsc-miracle-worker / otc-quick-draw | 15553400–411 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **96** | **50** | **52.1% (42.2–61.8%)** | **2 / 0 / 46** |

**Head to head for #10312** (`heuristic-without:HoldRemovalSideCost`), the
same way, on tables with dsc-death-toll (Bitter Triumph):

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| E: dsc-death-toll, mardu-vampires, golgari-reanimator, otc-most-wanted | 15554100–111 | 24 | 11 | 45.8% (27.9–64.9%) | 0 / 1 / 11 |
| F: dsc-death-toll, lcc-blood-rites, dimir-ninjas, m3c-graveyard-overdrive | 15554200–211 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| G: dsc-death-toll / mardu-vampires | 15554300–311 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| H: dsc-death-toll / golgari-reanimator | 15554400–411 | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 0 / 12 |
| **all** | | **96** | **47** | **49.0% (39.2–58.8%)** | **0 / 1 / 47** |

There were 0 stalls in either. Both changes are rare in games: replaying
all 64 of this round's games, `judged155-1` changes 2 of 64,554 windows
(both the F1 seat above, rounds 5 and 6) and `judged155-2` changes 1 (the
H5 window). So the head to heads show no regression, and they couldn't
show a gain at this size.

**Tests:** the full `go test ./...` passed on develop `95d501042` and again
on `8156941295` (101 packages ok, exit 0 each; `go test -p 2 -timeout
150m ./...`, local Go 1.27.5, since Docker isn't up). On each branch,
rebased on `8156941295`, `go test ./internal/aiseat/... ./internal/botarena/...
./cmd/boteval/... ./internal/docsguard/...` passed. The new tests
(`TestFilterIsFedAColourItMakes`, `TestSideCostHoldReadsLifeAndDiscardOnly`)
are fixed tables, not randomized, and pass with `-count=20`. `go vet` is
clean, and `golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/...` reports 0 issues on each branch. The two
branches merge cleanly with each other.
