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
| `TestAttackPlansReadSeenRemoval`, Giant declared, the bot at 15, seat 1 at 9 | pass: the Bear stays home | the Bear joins "8 now + 8 next", with crack-back 7 against the bot's 15 |
| first declaration, the bot and seat 1 at 9 | pass | the Giant goes on "6 now + 8 next" |
| the Swords unseen | the Bear joins the race | the Bear joins the race |

The suite position `look23-seen-swords-race-s0` (the first row) is pinned by
`suite/issue9457_test.go` and missed with the switch off. These are the
roll-up 183 tables (look39): seat 2's Troll is a 3/3 and the bot's life is
raised, so the race survives #10112's second crack-back and #9813's check
without the read; see the 9457 page's last section.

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

The second window, an ordinary attack into a seen fog, is below.

## Window 2: an ordinary attack into a seen fog (look39)

`Config.AttackPriceReadsSeenFog` (`heuristic/seen_fog_attack.go`, read in
`combat.go`'s attack loop and in `attack_wide.go`'s `planWide`). `AttackReadsSeenFog`
already stopped the all-in kill reading a seat with a seen castable fog, and
`RaceReadsSeenFog` the race banking this turn's damage there. The attack price
still paid for the damage. On `seenRaceTable` (the bot on 9 with the Giant and
the Bear, seat 1 on 10 with no creatures and Holy Day seen with a Plains open,
seat 2 with a 4/4 and a 3/3), the Bear went in at "undefended (threat ×0.32)
(toward next turn's kill: life 10, reach 8) (needed at home −1.23) (+1.96)". On
`seenAttackTable` with seat 1 on 7, the wide swing sent both for "a swing of 2
at a seat with fewer blockers, 8 through".

With the switch on, an attack declared now at such a seat:

- keeps no gain from its damage: its price is the lower of 0 and what the
  blocks cost it,
- adds nothing that rides on the damage connecting: the threat scale, the
  focus, the monarch or initiative, hit triggers, next turn's kill and the
  commander track,
- still pays what it costs at home, so a creature needed as a blocker stays,
- and the wide swing skips the seat.

Attack triggers and a face-up turn need no damage and are still priced. Boards
the attrition search reads on later turns (`laterTurn`) don't read the fog.

| test (`TestAttackPriceReadsASeenFog`) | on | off |
|---|---|---|
| Holy Day seen, seat 1 on 10 | pass: the Bear stays home | the Bear attacks "undefended" |
| Holy Day seen, seat 1 on 7 (wide swing) | pass | the Giant leads "a swing of 2 … 8 through" |
| Holy Day seen, the Plains tapped | the Giant races "6 now + 8 next" | the same |
| Holy Day unseen | the Giant races "6 now + 8 next" | the same |

The fair-play test, `TestSeenFogAttackReadsNoHiddenCard`, gets no read from an
unseen hand fog that carries its name and purpose, from a library of seen fogs,
from another seat's hand, or with the switch off. The suite position
`look39-seen-fog-attack-s0` (the first row) is pinned in
`suite/issue9457_test.go` and missed with the switch off.

### Head to head

`boteval strength --tables curated --seeds 12 --seed 3939500 --current heuristic
--baseline heuristic-without:AttackPriceReadsSeenFog` at `feat/bot-r11-look39-2`
`deaea43ce` (develop `615cb5c9d`, roll-up 183, with look39-1 under it): 3
tables × 12 deals × 2 seatings, lockstep, rotated, 0 stalls.

| table | games | on | off | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 24 | 12 | 12 | 50.0% | 31.4–68.6 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 24 | 12 | 12 | 50.0% | 31.4–68.6 | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 24 | 12 | 12 | 50.0% | 31.4–68.6 | +0 |
| all | 72 | 36 | 36 | 50.0% | 38.7–61.3 | +0 (−80 to +80) |

Deals the same policy won in both seatings: 0, with all 36 split. Mean winning
turn 10.9 both ways. The curated decks rarely show the bot a fog in an
opponent's hand, so the window is pinned by the suite position.

Suite: 2875 / 3060, 0 new misses (judged 2448 / 2633, 185 known).

Against the pin, `boteval strength --tables curated --seeds 4` (`7f9090ce8b6f`):
this branch and develop `615cb5c9d` played the same 24 games, game for game (15
of 24, 62.5%, Elo +89, on both).

### Verdict

On: neutral in games, and it stops a creature leaving home to deal damage the
bot has seen will be prevented. Still open, and not in this switch: a
one-attacker "lethal, unblockable" price at a seat with seen removal.
