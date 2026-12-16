# Heuristic strength: the first measurement (#3615, S75)

The first run of `boteval strength` and the strength suite on develop at
`7f7d04618`, whose heuristic is the one pinned at `7f9090ce8b6f` (no
behaviour change landed between them). How to run both, and what they
are, is in [bot-testing.md](bot-testing.md#strength-against-the-pinned-baseline-3615-s75).
The cloud machine had no Scryfall access; the curated decks were dealt
from the dump on `work/s82-cards`, with its 35 `reversible_card` printings
flattened as in the earlier arena passes.

## 1. Games

### Today's heuristic against the pin

Three curated tables, 8 deals each, every deal played twice with the
chairs swapped: 48 games, seeds 1000–1007, lockstep, rotation, turn
budget 60. No stalls, no draws. 7 minutes on four cores.

| table | games | current wins | pinned wins | current share (95% CI) | Elo |
|---|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 16 | 8 | 8 | 50.0% (28.0–72.0) | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 16 | 8 | 8 | 50.0% (28.0–72.0) | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 16 | 8 | 8 | 50.0% (28.0–72.0) | +0 |
| **all** | 48 | 24 | 24 | **50.0% (36.4–63.6)** | **+0 (−97 to +97)** |

All 24 deal-pairs split: the same chair won both seatings. That is the
expected result, and the harness's own A/A check: today's heuristic IS the
pinned one, lockstep games are deterministic, so swapping which label sits
in which chair cannot change a game. Every later run starts from here; a
routine that improves the heuristic shows up as pairs that one policy wins
in both seatings.

### Today's heuristic against the pre-S66 heuristic

The same harness with `--baseline heuristic-baseline` (`heuristic.BaselineConfig`, the
heuristic's prices as they were before S66, ADR 0126): 16 deals per table, 96 games, seeds 1000–1015. No stalls, no draws.
16 minutes on four cores. This is what the harness looks like when there
is a real difference to find.

| table | games | current wins | baseline wins | current share (95% CI) | Elo |
|---|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 32 | 25 | 7 | 78.1% (61.2–89.0) | +221 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 32 | 24 | 8 | 75.0% (57.9–86.7) | +191 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 32 | 30 | 2 | 93.8% (79.9–98.3) | +470 |
| **all** | 96 | 79 | 17 | **82.3% (73.5–88.6)** | **+267 (+177 to +357)** |

- **pairs** (the two seatings of one deal): same policy won both 37 (current 34, baseline 3), split 11, with a draw 0
- **mean turns of a win**: current 11.2, baseline 11.0

By deck (wins by that deck, current holding it vs baseline holding it, 16
games each): the gain is largest on the decks with the most decisions to
make, orzhov-aristocrats 10 vs 0, boros-voltron 9 vs 1,
izzet-spellslinger 8 vs 0, simic-ramp 8 vs 1, and smallest on the two
creature-only aggro decks, mono-green-stompy 3 vs 3 and mono-white-weenie
7 vs 4. The S66–S75 prices, taken together, are worth about +270 Elo; each
pass on its own was too small for its 150–400 game head to head to
resolve, which is consistent with the passes reporting "noise" one at a time.

## 2. The strength suite

(Since grown to 228 by #6572, with windows the heuristic has no rule for
and a ledger of known misses; see [bot-testing.md](bot-testing.md#strength-against-the-pinned-baseline-3615-s75).)

161 positions mined from the decision logs of 32 games: the three tables
above, 8 games each (seeds 8100–8107, 8200–8207, 8300–8307), and 8 games
of the synthetic tricks and answers decks (8400–8407). Each is a window where one answer is
right by a rule nobody at the table would argue with; the note on each
says why. The suite is a seeded random sample of each rule's windows plus
every distinct window the heuristic got wrong in play, so its misses are
over-represented on purpose.

| area | positions | today | pinned |
|---|---:|---:|---:|
| combat | 50 | 49 (98%) | 49 (98%) |
| targeting | 32 | 28 (88%) | 28 (88%) |
| mana | 28 | 28 (100%) | 28 (100%) |
| multiplayer | 16 | 16 (100%) | 16 (100%) |
| choice | 35 | 33 (94%) | 33 (94%) |
| **all** | **161** | **154 (96%)** | **154 (96%)** |

The rates over EVERY window each rule matched in the 32 games (1,328
distinct windows, the heuristic's choice in play) are the honest
denominator:

| rule | area | windows | misses |
|---|---|---:|---:|
| never remove your own permanent | targeting | 270 | 3 |
| never burn your own face | targeting | 459 | 0 |
| don't spend removal on a token while a commander is a target | targeting | 36 | 1 |
| don't attack into a blocker that kills the attacker for free | combat | 11 | 1 |
| block or die | combat | 14 | 0 |
| don't chump-block at 25+ life | combat | 49 | 0 |
| a free kill on a block | combat | 5 | 0 |
| attack when no opponent has a creature | combat | 15 | 0 |
| swing for a kill that no block can stop | multiplayer | 55 | 0 |
| give an edict a token, not the commander | choice | 8 | 2 |
| commander to the command zone | choice | 98 | 0 |
| take the land a search offers | choice | 136 | 0 |
| take a free card, land, token or counter | choice | 75 | 0 |
| mulligan a 0-, 1- or 7-land seven / keep a three-land curve | mana | 82 | 0 |
| cast the creature rather than pass the main phase | mana | 13 | 0 |
| make the land drop before the turn ends | mana | 2 | 0 |

The heuristic is reliable on every rule that is about its own resources
and its own life. All seven misses are in two places: **choosing what a
removal spell or an edict hits** (6 of 7, all in a main phase or the end
step) and **one attack that ignored a blocker** (declare attackers).

## 3. Where the bot loses

### What it gets wrong (the suite's misses)

1. **Removal with no opposing target is cast at its own board.** With no
   creature of an opponent's on the battlefield, Go for the Throat priced
   every target at the generic `cast spell` +0.40 and destroyed the bot's own
   Consecrated Sphinx (turn 7) and its own 42/42 Miirym (turn 11); Despark
   exiled its own Sorin, Lord of Innistrad at an end step. The trace shows
   all targets tied at +0.40 and the first one, its own, taken.
   Positions `own-removal-d5c44239-1229-s2`, `own-removal-e13bb4f5-1655-s0`,
   `own-removal-167a1bb7-1142-s2`.
2. **An edict takes the commander.** Dictate of Erebos's "each opponent
   sacrifices a creature" made the Sai deck sacrifice Sai, Master
   Thopterist (its commander) with three Thopter tokens on the board,
   twice in one game (`sacrifice the least`, Sai priced at −2.8 against the
   tokens). Positions `sacrifice-token-579c770a-2197-s2` and `-2280-s2`.
3. **Removal at a 1/1 token while the opposing commander is a target.**
   Mortify went at a Thopter token with Veyran, Voice of Duality on the
   table; the tokens priced 3.79 against the commander's 3.60.
   Position `wasted-removal-df62b272-1044-s2`.
4. **An attack that a free block eats.** A 4/4 Zombie attacked into an
   untapped 4/6 Consecrated Sphinx on the reasoning "two-turn race — 0 now
   + 46 next turn": the race counted the attack but not the block that kills
   the attacker. Position `bad-attack-392ede8a-2554-s3`.

### How seats die (all-heuristic games)

Over the 24 curated games (42 eliminations), reconstructed from the game
log in the decision records:

- **37 of 42 deaths are combat damage**, all on an opponent's turn; 5 are
  noncombat damage or life loss (Kokusho, Elas il-Kor, Bastion of
  Remembrance drains).
- **In 33 of those 37 combat deaths the dying seat had no block on
  offer**: 24 times it had no creature at all, 9 times only creatures that
  could not block the attackers (flyers, menace, restrictions). In the
  other 4 it blocked and died anyway.
- Not one death came from declining a block that would have saved it: the
  "block or die" rule matched 14 windows and the bot blocked in all 14.

So the bot does not lose games by misplaying the blocks it has. It loses
them with an empty board in front of an opponent's swing. Whether that is
the deck (board wipes, creature-light control lists) or the bot (spending
its creatures on attacks, holding no defence against the player who can
kill it next) is the next question, and a measurable one.

## 4. Follow-up issues

Filed from these findings, labelled `enhancement` and `tier:2-standard`:

- #6566 — removal cast at the bot's own permanents when no opponent has a target (targeting)
- #6567 — an edict takes the commander while creature tokens are on the board (choice)
- #6568 — one-for-one removal at a 1/1 token while the opposing commander is a target (targeting)
- #6569 — the two-turn race attacks into an untapped blocker that kills the attacker (combat)
- #6570 — 33 of 37 combat deaths with no block on offer: measure, then price defence (multiplayer)
- #6571 — run `boteval strength` in the nightly and keep the Elo series (measurement)
- #6572 — grow the strength suite with windows the heuristic has no rule for (measurement)

## 5. The wide tables: is the bot tuned to the twelve curated decks?

Every heuristic change since S66 was measured on the same three curated
tables. `boteval strength --tables wide` (docs/bot-testing.md) adds two
tables of archetypes none of the twelve has, dealt from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened).
First run on 2026-12-16 UTC, commit `7aa906948` (develop `22ed7d590` plus
the decks), against the pin `7f9090ce8b6f`, seeds 1000–1063, both
seatings, lockstep, rotation. The curated tables were run on the same
commit and seeds for comparison.

| tables | games | current / pinned | share (95% CI) | Elo (95% CI) | won both seatings, current / pinned | sign test p |
|---|---:|---|---|---|---|---:|
| D: tokens, counterspells, reanimator, Vampires | 128 | 67 / 60 | 52.8% (44.1–61.2) | +19 (−41 to +79) | 15 / 12 | 0.70 |
| E: landfall, superfriends, group hug, Ninjas | 128 | 68 / 59 | 53.5% (44.9–62.0) | +25 (−36 to +85) | 15 / 11 | 0.56 |
| **wide, both** | **256** | **135 / 119** | **53.1% (47.0–59.2)** | **+22 (−21 to +65)** | **30 / 23** | **0.41** |
| curated, all three (same commit) | 384 | 223 / 161 | 58.1% (53.1–62.9) | +57 (+21 to +92) | 60 / 29 | 0.001 |

Neither wide table shows the bot losing to the pin, and no wide deck's
interval lies below 50%. The gain over the pin is smaller on the
unfamiliar archetypes (+22 against +57 Elo), but the two shares do not
differ significantly (two-proportion z = 1.24, p ≈ 0.21). Wins by deck,
with the current heuristic holding the deck / with the pin holding it,
of 64 games each:

| deck | current / pinned | current share (95% CI) |
|---|---|---|
| selesnya-tokens | 19 / 15 | 56% (39–71) |
| azorius-counters | 6 / 4 | 60% (31–83) |
| golgari-reanimator | 15 / 15 | 50% (33–67) |
| mardu-vampires | 27 / 26 | 51% (38–64) |
| jund-landfall | 13 / 9 | 59% (39–77) |
| atraxa-superfriends | 37 / 34 | 52% (41–63) |
| group-hug | 8 / 7 | 53% (30–75) |
| dimir-ninjas | 10 / 9 | 53% (32–73) |

`azorius-counters` won 10 of its 128 games under either policy, which
says the counterspell deck is weak in the bot's hands, not which policy
is better. Two games were draws: one table where the last two seats
died together, and one stall at turn 21, where the PINNED heuristic
crewed Hedge Shredder in an end step until the CR 732 loop breaker
suspended passing (#6615, already fixed in today's heuristic). A first
run with Scute Swarm in two decks stalled four games at the wall clock
(317 copies by turn 9), so it was taken out.
