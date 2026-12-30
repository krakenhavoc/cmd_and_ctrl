# The race, attrition and the wide swing read seen removal (#9967, S75)

One switch, `Config.AttackPlansReadSeenRemoval` (`heuristic/seen_attack.go`'s
`raceWithoutSeenRemoval`, read in `race.go`, `attrition.go` and
`attack_wide.go`). It follows #9457's `AttackReadsSeenRemoval`, which covers
the all-in kill. The bot page is
[9457-seen-removal-flash-and-fog-race.md](../bot/9457-seen-removal-flash-and-fog-race.md).

## Why all three plans

On #9457's table (the bot with a 6/6 Giant and a 2/2 Bear, a Swords to
Plowshares seen in seat 1's hand with a Plains open, and seat 2's two 4/4s),
the race still sent the Giant on "6 now + 8 next turn ≥ their 7 life", which
counts the Giant the Swords exiles. With only the race reading the Swords, the
same swing came back from the attrition search ("6 sure now, a race within 1
exchange"). With attrition reading it too, the Bear went in from the wide swing
("a swing of 2 at a seat with fewer blockers, 8 through"), which broke #9457's
`look23-seen-swords-s0`. All three now read the board without the attackers
the removal takes. The whole swing is still sent.

## The windows

| test | on | off |
|---|---|---|
| `TestAttackPlansReadSeenRemoval`, Giant declared, the bot and seat 1 both at 9 | pass: the Bear stays home | the Bear joins "8 now + 8 next", with crack-back 8 against the bot's 9 |
| first declaration, the bot at 8, seat 1 at 7 | pass | the Giant goes on "6 now + 8 next" |
| the Swords unseen | the Bear joins the race | the Bear joins the race |

The suite position `look23-seen-swords-race-s0` (the first row) is pinned by
`suite/issue9457_test.go` and missed with the switch off.

## Head to head

`boteval strength --tables curated --seeds 24 --seed 996700 --current heuristic
--baseline heuristic-without:AttackPlansReadSeenRemoval` ran at branch
`90743a38a` (on develop `f957d3f65`, roll-up 148, with `feat/bot-r11-look23-1`
under it). That is 3 tables × 24 deals × 2 seatings, lockstep, with rotation,
and 0 stalls:

| table | games | on | off | draws | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| all | 144 | 72 | 72 | 0 | 50.0% | 41.9–58.1 | +0 (−56 to +56) |

Deals the same policy won in both seatings: 0 on, 0 off, with all 72 split. The
mean winning turn was 10.9 both ways. As with #9457, the curated games rarely
show the bot an opponent's hand.

## Against the pin and the suite

`boteval strength --tables curated --seeds 4` against the pin (`7f9090ce8b6f`):
this branch and develop `f957d3f65` played the same 24 games (16 of 24, 66.7%,
95% CI 46.7–82.0, Elo +120, on both).

| suite | positions | passed | new misses |
|---|---:|---:|---:|
| develop `f957d3f65` | 2999 | 2809 | 0 |
| this branch (with look23-1), switches on | 3003 | 2813 | 0 |
| this branch, `AttackPlansReadSeenRemoval` off | 3003 | 2812 | 1 (`look23-seen-swords-race-s0`) |

## Verdict

On. It's neutral in games, and it removes a race on damage from an attacker the
bot has seen will be exiled.

Still open on #9967: an ordinary undefended attack at a seat with a seen fog is
priced as connecting.
