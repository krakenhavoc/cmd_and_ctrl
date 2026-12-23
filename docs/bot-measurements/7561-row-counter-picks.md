# #7561 and judged49: a +1/+1 counter row's pick, and the round that found it (#3615, S75)

## The round

judged45's method on develop `cb44bff1a`, on cube and combat tables. 128
all-heuristic four-seat games on 16 new lineups drawn with Python's
`random.Random(7590000)` and checked against every lineup named on #6980
and in `docs/bot-testing.md`: twelve of four of tapaudit11's 40-card `ta11c-*` cube
decks and four of two cube decks beside two combat curated decks
(selesnya-tokens, gruul-counters, mardu-vampires, mono-red-aggro). Table
*t* (1–16) played 8 games at seeds 7590000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0`, turn budget 60,
`--decision-log-mode all`, `GOMAXPROCS=1` per game (#7387), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
the cube decks were built into the measuring binary only). No earlier
round used these seeds. 0 stalls, 0 draws.

The sample is judged45's (two or more distinct non-mana moves; ×4 for a
seat that lost, ×3 for rounds 4–10, ×1.5 for three or more non-mana
moves; at most one window per game and kind; the combat quota of 4
attack, 4 block, 2 target, 1 cast, 1 activate and 1 choice per table,
`random.Random(7590022 + t)`). 208 windows. Eight blind passes judged
them (two tables each) with the oracle text of every named card and the
last 30 log lines in view. A second review of the 10 clear windows the
bot got wrong, with its move and the rest of the game shown, kept 4,
called 3 arguable (Tokka & Rahzar kept home at 3 life, a B'Elanna Torres
gang block on a 3/4, Sample Collector's evidence paid with two cards) and
found the judge wrong on 3 (Defiler of Instinct cannot block the flying
Soul Scourge, so Silumgar's block changed nothing; Giant Killer joined a
block on Jewel Thief, not a decayed Zombie; the swing at the seat on 1
life was already lethal).

| kind | judged (arguable, trivial) | heuristic agrees | misses |
|---|---:|---|---:|
| attack | 64 (42, 1) | 20 of 21 (95%, 77–99) | 1 |
| block | 64 (26, 11) | 26 of 27 (96%, 82–99) | 1 |
| target | 32 (9, 1) | 20 of 22 (91%, 72–98) | 2 |
| cast | 16 (4, 0) | 12 of 12 (100%, 76–100) | 0 |
| activate | 16 (4, 3) | 9 of 9 (100%, 70–100) | 0 |
| choice | 16 (7, 3) | 6 of 6 (100%, 61–100) | 0 |
| **all** | **208 (92, 19)** | **93 of 97 (96%, 90–98)** | **4 (1.9%, 0.8–4.8)** |

Over all 208 windows the miss rate is 1.9% (0.8–4.8), against judged47's
4.8% (3–9) and judged45's 3.4% (2–7); over the 97 clear windows 4.1%
(1.6–10.1). Two causes are new: #7561 (Shambling Shell's counter on an
opponent's creature, fixed below) and #7563 (Ambling Stormshell declared
from a two-card library, its attack trigger's three draws undeclared:
two games lost to the empty draw, at 16 and 32 life; fixed on
`feat/bot-r11-judged49-2`). The other two misses are evidence on open
issues: #7099 (Krovikan Plague's 1 damage at a 3/3, tapping and shrinking
the bot's commander) and #6791 (no Plant chump of Purphoros' 9 damage
under Torbran at 21 life with seven spare tokens).

| window | kind | seed, table, round | cause | issue |
|---|---|---|---|---|
| `judged-e6695490-1021-s3` | target | 7590203, T2, round 6 | Shambling Shell's counter on an opponent's Chief Warg's Company | #7561 |
| `judged-7517383c-2190-s0` | attack | 7590105, T1, round 19 | after Ambling Stormshell's attack decks the bot, no all-in swing | #7563 |
| `judged-00bb08ee-565-s3` | target | 7590307, T3, round 4 | Krovikan Plague's 1 damage at Jewel Thief 3/3 | #7099 |
| `judged-591102c2-1494-s0` | block | 7591505, T15, round 10 | no Plant chump of Purphoros 7/5 with Torbran out, at 21 life | #6791 |

**In the suite.** `judged-e6695490-1021-s3`, tagged `judged`, `target`,
`miss`, with the bot's pick as a reject. It passes with the change and needs
no known-miss file; develop and the pin miss it.

## An undeclared +1/+1 counter row is a Beneficial row (#7561)

`Config.RowCounterPicksBeneficial` (`row_counter_pick.go`): the bot's own
activated row whose effect puts +1/+1 counters on "target creature" and
whose clause declares neither way is priced as #6715's Beneficial row.
86 catalog files hold such a row (Benevolent Hydra in `gruul-counters`
among them). `row_counter_pick_test.go` holds the window and a -1/-1
counter row that keeps its pick.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against the switch off (`heuristic-without:RowCounterPicksBeneficial`; measured as a hand-registered `heuristic-rowcounterharm` before #7514, the same config), both seatings, rotated, lockstep: ta11c-12-brg (Shambling Shell), ta11c-09-ug, ta11c-17-ubg, gruul-counters; gruul-counters, ta11c-12-brg, mono-green-stompy, ta11c-03-rg | 7592100–7592115, 7592200–7592215 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split; 0 stalls |
| `boteval strength --seeds 8` against the pin, develop `cb44bff1a` then the change on it (`GOMAXPROCS=4`) | 7593000–7593007 | 48 | 28 / 48 on both, 58.3% (44.3–71.2), Elo +58; all 48 games the same |

The suite is 2055 of 2504 (develop 2054 of 2503, pin 752); no other
position changes. The games cannot tell it from noise; it is kept because
it removes a clearly wrong decision with no regression.

The change was measured on develop `cb44bff1a` and rebased onto `832f7c11d`
(#7528), which moved the switch's arena name to #7514's form; the code is
the same.
