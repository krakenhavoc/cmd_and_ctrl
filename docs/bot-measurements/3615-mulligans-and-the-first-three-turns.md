# Mulligans and the first three turns (#3615, S75)

Round 7 of #3615, on the keep or mulligan and the bot's own turns 1–3.
Develop `22ed7d590`, 144 all-heuristic four-seat games on the curated
tables (48 per table, seeds 13000–13047, 14000–14047 and 15000–15047,
`--rotate --lockstep --block-grace 0`, turn budget 4 so each game ends
after every seat's third turn, decision logs in `all` mode), decks
dealt from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. The free first mulligan is CR 103.5c's (ADR 0168).

**Keeps, all 757 keep windows.** Every 0–1 land seven with a free
mulligan on offer was mulliganed (159 of 159), and every six-land one
(6 of 6). A two-land seven with nothing castable by two mana was
mulliganed when the mulligan was free (14 of 15) and kept when it cost
a card (13 of 13), as `KeepNeedsCast` (#2693) intends. Six hands could
cast none of their spells for colour; four were kept.

**Turns 1–3.** In the precombat-main windows where a ramp card (a rock,
a dork or a land-fetching spell) was castable, the bot cast a ramp card
in 337, another spell in 76 and passed in 6. The six passes were rocks
cast later in the postcombat main (`IdleLateRocks`), or a hand holding
up Cyclonic Rift. No turn played no land while one was in hand.

**Judged blind.** Two judging passes saw a sampled window's board, hand,
command zone and legal moves, never the bot's pick: 32 keep windows,
sampled by hand shape (more of the borderline ones), and 36 turn 1–3
windows (land choice, ramp against another spell, several casts).

| sample | windows | clear | bot agrees on clear | arguable | bot agrees on arguable |
|---|---:|---:|---:|---:|---:|
| keep or mulligan | 32 | 19 | 17 | 13 | 7 |
| turns 1–3 | 36 | 25 | 11 | 11 | 7 |

The clear disagreements:

- #6653: two keeps of a hand whose lands cast none of its spells, or
  only a one-mana burn spell (2).
- #6654: which land to play (7): an untapped land tied on price with a
  better one, so the move order chose (5), and a fastland not played
  while it still enters untapped (2).
- #6655: turn 2–3 casts with no single cause (7): the commander on
  curve, dorks over a rock with no land in hand, a rock over a two-drop,
  removal at a small creature over Mind Stone.

**In the suite.** The 44 clear windows are strength-suite positions in
the area `judged` (`judged-<game>-<seq>-s<seat>`, second tag `mulligan`
or `opening`, third the hand shape or window kind): the 19 keep windows
with #6653's change, the 25 turn 1–3 windows with #6654's. Disagreements
reject the bot's move and sit in `known-misses.txt` until fixed.

## A hand that casts nothing (#6653)

`Config.KeepNeedsColour` ([bot.md](../bot.md#the-mulligan-checks-for-something-to-cast-2693)).
Develop `22ed7d590` plus the change, `boteval strength --baseline
heuristic-keepscrewed --seeds 32` (curated tables, seeds 1000–1031, two
seatings, rotated, lockstep), 2026-12-16 UTC, no stalls:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| against `heuristic-keepscrewed` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 0 / 96 |
| this change against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |

No deal in the 192 games dealt a seat such a hand, so the games are the
same game for game, and against the pin (seeds 1000–1031) the change
plays develop's games: develop `22ed7d590` gives the same 110 / 82. The change is kept for the clear mistake it
removes: `judged-82bca27a-5-s3` (two Plains and five black spells,
kept with a card's mulligan on offer) passes, and no other position
changes: with the 19 keep windows the suite is 374 positions, of which
develop passes 352, this change 353 and the pin 239.
`judged-479e2886-1-s3` (two Mountains, Wild Slash and white spells)
stays a known miss.

## Which land to play (#6654)

`Config.LandDropColours` ([bot.md](../bot.md#which-land-to-play-by-the-colours-the-hand-asks-for-6654-s75)).
Develop `22ed7d590` plus the change, curated tables, two seatings,
rotated, lockstep, 2026-12-16 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandcolours` | 1000–1031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 17 / 14 / 65 |
| the same | 2000–2031 | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 14 / 11 / 71 |
| both batches | | 384 | 198 / 186 | 51.6% (46.6–56.5) | +11 (−24 to +46) | 31 / 25 / 136 |
| develop against the pin | 1000–1031 | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| this change and #6653's against the pin | 1000–1031 | 192 | 106 / 86 | 55.2% (48.1–62.1) | +36 (−13 to +86) | 22 / 12 / 62 |

The head to head leans the change's way in both batches and cannot
tell it from noise. Against the pin it is four games behind develop on
the same deals, well inside either interval; the pin's games and
develop's part at their first different move, so that comparison is
the noisier one. It is kept because it removes the judged mistakes:
`judged-cd4ba2ab-316-s3` (Forest, not Mountain, into a green hand),
`-e96c9333-430-s3` (Forest over Rogue's Passage), `-ba2fb40c-403-s2`
(Island over Treasure Vault), `-791dca7d-354-s3` (Volcanic Island over
a basic Island) and `-2485a7fe-445-s1` (Scrubland over Silent Clearing)
now pass, and no other position changes. With the 25 turn 1–3 windows
the suite is 399 positions: develop passes 363, this change and
#6653's 369, the pin 249. The nine misses left are #6655's casts, one
#6625 tapland and the two fastland windows. The opening-roll pin's
three seeds play the same moves; only the logged land-drop prices
change, so their digests are re-pinned.


**The fastland (round 9).** A fastland's "enters tapped unless you
control two or fewer other lands" now crosses as
`land_entry_other_lands_at_most`, and the land order reads it by the
bot's own land count and plays a fastland while it still enters
untapped. `judged-287e7f5a-334-s0` and `judged-2485a7fe-231-s0` pass, so
all seven of the issue's windows do; the frozen views showing a fastland
carry the new field, as a live view does (additive). On develop
`800e46342` plus the change, curated tables, both seatings, lockstep,
rotation, 2026-12-17 UTC, no stalls: against `heuristic-nolandcolours`
(the whole `LandDropColours` switch), seeds 1000–1015, 96 games, 50 / 46,
52.1% (42.2–61.8), Elo +14 (−55 to +84), deals won both ways 7 / 5;
against the pin, the same seeds, 59 / 37, Elo +81 (+10 to +152), the same
winner in all 96 games as develop on the same deals.
