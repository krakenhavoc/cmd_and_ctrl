# Attacks, the shield hold and casts read a seen fog or wipe (#9262, S75)

Three switches: `Config.AttackReadsSeenFog` (`heuristic/seen_fog.go`),
`Config.ShieldHoldReadsSeenWipe` and `Config.CastReadsSeenWipe`
(`heuristic/seen_wipe.go`). The bot page is
[9262-a-seen-fog-or-wipe.md](../bot/9262-a-seen-fog-or-wipe.md). They made no
difference in games. They fix three prices that were plainly wrong once the bot
had been shown an opponent's hand.

## The windows

| test | on | off |
|---|---|---|
| `TestCreatureWaitsOutASeenWipe` | A Wrath of God the bot has seen in seat 1's hand, with four Plains behind it: the Centaur waits (pass). With three Plains, or the Wrath unseen, it is cast. | The Centaur is cast into the seen Wrath. |
| `TestShieldHoldReadsASeenWipe` | A Dragon and an Angel out, Teferi's Protection in hand, and a seen castable Wrath: the bot holds up the shield's three mana. | It casts the Centaur and taps out, on the flat 15% chance. |
| `TestShieldHoldDropsAHandSeenWithoutAWipe` | Seat 1 holds four cards, three of them seen and none a wipe: one unseen card is under `holdWipeHand`, so the Centaur is cast. | It holds the shield on the flat chance (+4.60 over +2.71). |
| `TestKillSwingReadsASeenFog` | With the Giant declared at seat 1 (7 life, no creatures), a seen Holy Day and an open Plains: the Bear stays home against seat 2's two 4/4s. | The Bear joins the "all-in for the kill" that the fog stops. With the Plains tapped, or the Holy Day unseen, both settings join. |
| `TestSeenWipeReadsNoHiddenCard`, `TestSeenFogReadsNoHiddenCard` | An unseen hand card that still carries its name and purpose, ten named Wraths or fogs in the library, another seat's hand and the bot's own hand are never read. | |

## Strength-suite positions

There are four hand-built positions, cut from the tests' tables, all gated on
`heuristic` and pinned by `suite/issue9262_test.go` (each one is missed with
its switch off): `look13-seen-wrath-cast-s0`, `look13-seen-wrath-shield-s0`,
`look13-seen-hand-no-wipe-s0` and `look13-seen-holy-day-s0`.

## Head to head

`boteval strength --baseline
heuristic-without:AttackReadsSeenFog+ShieldHoldReadsSeenWipe+CastReadsSeenWipe
--seeds 48 --seed 1000` ran on the three curated tables, 48 deals × 2
seatings, at branch `9064f32a6e` (on develop `4220ba930f`):

| table | games | on | off | draws | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 96 | 48 | 48 | 0 | 50.0% | 40.2–59.8 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 96 | 48 | 48 | 0 | 50.0% | 40.2–59.8 | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 96 | 47 | 47 | 2 | 50.0% | 40.1–59.9 | +0 |
| all | 288 | 143 | 143 | 2 | 50.0% | 44.2–55.8 | +0 (−40 to +40) |

Deals the same policy won in both seatings: 0 on, 0 off. 143 were split, and
1 had a draw. Every deck won the same number of games for each side, and the
mean winning turn was 10.4 both ways.

The games can't show these switches. On the curated tables the bot is rarely
shown a card in an opponent's hand. look12 counted 0 seen pumps in 48 games for
the same reason (#9257). So the windows are pinned by the suite positions
above rather than by games.

## Against the pin and the suite

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`): this branch and
develop `4220ba930f` played the same 24 games, each with the same winner on the
same turn (14 of 24, 58.3%, 95% CI 38.8–75.5, Elo +58, on both).

| suite | positions | passed | new misses |
|---|---:|---:|---:|
| develop `4220ba930f` | 2964 | 2775 | 0 |
| this branch, switches on | 2968 | 2779 | 0 |
| this branch, switches off | 2968 | 2775 | 4 (the four positions above) |

## Verdict

On. The switches are neutral in games and fix three decisions that ignored a
card the bot had been shown:

- an all-in swing into a seen fog,
- a creature cast into a seen Wrath,
- a shield hold that treated a seen Wrath, and a hand seen to hold no wipe,
  the same as unseen cards.

The rest of #9262's attack windows are #9457: seen instant removal at an
attacker, a seen flash blocker, and the race's damage this turn into a seen
fog.
