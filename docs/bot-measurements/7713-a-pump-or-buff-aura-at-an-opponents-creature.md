# #7713 and judged52: a pump or a buff Aura at an opponent's creature, and the round that found it (#3615, S75)

## The round

judged49's method on develop `ff31426c5`, on cube and combat tables. 128
all-heuristic four-seat games on 16 new lineups drawn with Python's
`random.Random(7840000)` and checked against every lineup named on #6980
and in `docs/bot-testing.md` and `docs/bot-measurements/` (two draws were
skipped as already played): twelve of four of tapaudit11's 40-card
`ta11c-*` cube decks and four of two cube decks beside two combat curated
or wide decks (jund-landfall, mono-green-stompy, selesnya-tokens,
gruul-counters, dimir-ninjas, mono-red-aggro). Table *t* (1–16) played 8
games at seeds 7840000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0`, turn budget 60, `--decision-log-mode all`, `GOMAXPROCS=1`
per process (#7387), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened and its art-series rows dropped; the
cube decks were built into the measuring binary only, with their deck
check skipped there, since develop now holds a 40-card Standard deck to
Standard's rules). No earlier round used these seeds. 0 stalls, 0 draws.

| table | decks |
|---:|---|
| 1 | ta11c-10-wub, ta11c-14-wug, ta11c-04-wg, ta11c-12-brg |
| 2 | ta11c-05-wb, ta11c-01-ub, ta11c-10-wub, ta11c-15-wbg |
| 3 | ta11c-09-ug, ta11c-10-wub, ta11c-06-ur, ta11c-13-wrg |
| 4 | ta11c-03-rg, ta11c-06-ur, ta11c-05-wb, ta11c-10-wub |
| 5 | ta11c-13-wrg, ta11c-03-rg, ta11c-15-wbg, ta11c-14-wug |
| 6 | ta11c-05-wb, ta11c-14-wug, ta11c-13-wrg, ta11c-09-ug |
| 7 | ta11c-06-ur, ta11c-02-br, ta11c-03-rg, ta11c-00-wu |
| 8 | ta11c-04-wg, ta11c-12-brg, ta11c-00-wu, ta11c-07-bg |
| 9 | ta11c-18-wbr, ta11c-13-wrg, ta11c-06-ur, ta11c-05-wb |
| 10 | ta11c-14-wug, ta11c-13-wrg, ta11c-17-ubg, ta11c-08-wr |
| 11 | ta11c-17-ubg, ta11c-05-wb, ta11c-00-wu, ta11c-02-br |
| 12 | ta11c-17-ubg, ta11c-16-wur, ta11c-15-wbg, ta11c-02-br |
| 13 | jund-landfall, ta11c-19-urg, mono-green-stompy, ta11c-01-ub |
| 14 | ta11c-13-wrg, jund-landfall, ta11c-09-ug, mono-green-stompy |
| 15 | ta11c-07-bg, selesnya-tokens, ta11c-02-br, gruul-counters |
| 16 | ta11c-13-wrg, ta11c-07-bg, dimir-ninjas, mono-red-aggro |

The sample is judged45's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind;
mulligans, trigger orders, damage assignment and commander returns left
out), with the combat quota per table: 4 attack, 4 block, 2 target, 1
cast, 1 activate, 1 choice (`random.Random(7840022 + t)`). 208 windows.
Eight blind passes judged them (two tables each) with the oracle text of
every named card and the last 30 log lines in view; a window Layer A
absorbs was rendered with its board too. A second review of the 18 clear
windows the bot got wrong, with its move and the rest of the turn shown,
kept 13, called 2 arguable (Resolute Rider trading with Loki on a lost
board; Fan Bearer's tap of an untapped blocker, where the miss was the
Arm the Cathars never cast after it) and found the judge wrong on 3 (the
swing Standing Troops was kept out of was already exactly lethal;
Niblis's block was half of a double block that killed Chief Warg's
Company; Knight of Glory 2/1 trades with Hemosymbic Mite rather than
surviving it). `suite run` reproduced the in-game pick on all 122 clear
windows. The arguable column below counts those 5 too.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 64 (30, 1) | 33 of 33 (100%, 90–100) | 0 | 26 |
| block | 64 (20, 8) | 36 of 36 (100%, 90–100) | 0 | 35 |
| target | 32 (9, 2) | 11 of 21 (52%, 32–72) | 10 | 10 |
| cast | 16 (6, 0) | 9 of 10 (90%, 60–98) | 1 | 7 |
| activate | 16 (3, 4) | 9 of 9 (100%, 70–100) | 0 | 9 |
| choice | 16 (2, 1) | 11 of 13 (85%, 58–96) | 2 | 8 |
| **all** | **208 (70, 16)** | **109 of 122 (89%, 83–94)** | **13 (6.2%, 3.7–10.4)** | **95** |

Over all 208 windows the miss rate is 6.2% (3.7–10.4), against judged49's
1.9% (0.8–4.8) and judged47's 4.8% (3–9); over the 122 clear windows it is
10.7% (6.3–17.4). Attacks and blocks miss none of 69 clear windows;
targets carry 10 of the 13. The pin misses 27 of the 122, 11 of the 13
misses among them. One cause is new: #7713 (fixed below). The other
eleven misses are evidence on open, claimed issues, commented there:

| window | kind | seed, round | cause | issue |
|---|---|---|---|---|
| `judged-f6ec5581-1390-s1` | target | 7840902, round 7 | Presumed Dead on an opponent's Radiant Essence | #7713 |
| `judged-af90e39f-506-s2` | target | 7841305, round 4 | Gigantiform on an opponent's Delighted Halfling, no creature of its own | #7713 |
| `judged-1d7b5be3-872-s3` | choice | 7840704, round 5 | This Is How It Ends: loses 5 life when the shuffle branch does nothing | #7593 |
| `judged-99c88904-1027-s3` | target | 7840403, round 6 | Duct Crawler's can't-block at a tapped creature | #7627 |
| `judged-eb72e924-965-s3` | target | 7840502, round 6 | Duct Crawler's can't-block at a tapped creature, Dockside's mana spent | #7627 |
| `judged-560c3b2e-1817-s2` | target | 7841204, round 10 | Gustcloak Cavalier taps a tapped Sludge Monster through its ward | #7627 |
| `judged-f8be8075-1132-s0` | target | 7841600, round 7 | Nomad Decoy taps Torbran in its own main phase | #7627 |
| `judged-7fd929d2-1965-s1` | target | 7841107, round 11 | Seasinger at its own creature, no opponent with an Island | #7613 |
| `judged-68f374fa-1524-s3` | target | 7841302, round 8 | D'Vana Tendi untaps an opponent's Lotus Cobra | #7613 |
| `judged-1f267d35-871-s2` | target | 7841406, round 5 | Hemosymbic Mite's pump on a creature not in combat | #7618 |
| `judged-6057c064-786-s1` | cast | 7840202, round 5 | Twinblade Assassins before Prosperous Innkeeper's Treasure | #7622 |
| `judged-9f30b188-1068-s3` | choice | 7840802, round 6 | Miasmic Mummy discards Leaping Ambush over an uncastable Storm of Memories | #7242 |
| `judged-eb932d80-102-s3` | target | 7841403, round 1 | Seal of Fire for 2 at a 40-life face on turn 1 | #7629 |

**In the suite.** 35 `judged` positions, tagged by kind with a third tag
`miss`, `pin-miss` or `agree`: the 13 misses with the bot's move as a
reject (11 with a file in `known-misses/` naming the issue), the 16 clear
windows only the pin misses, and one agreement per kind
(`random.Random(7840099)`).

## A pump or a buff Aura at an opponent's creature (#7713)

`Config.HelpfulCastSparesOpponents` (`helpful_cast_pick.go`): a spell's
pick of another player's creature through a statement whose answers only
help it (`pump` or `survive`, with `protect`, `prevent`, `combat_grant` or
`animate` beside them, no `remove`) is priced as a gift, below passing,
and its removal price is taken back; a cast whose every pick is another
player's permanent, that way or through a buff Aura, keeps none of the
card's own value. A scan of every cast in judged52's 128 games, by the
final move's targets: Presumed Dead at another player's creature in 24 of
24 casts, Tezzeret's Touch 4 of 6, Gigantiform 2 of 2, Rancor 1 of 11;
the other 87 casts of declared pump and buff-Aura cards went to the bot's
own. `helpful_cast_pick_internal_test.go` replays both windows with the
switch on and off.
