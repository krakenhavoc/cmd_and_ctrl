# #9908: a team shield is kept back from minor saves (owner decision, 12-30)

own-rift, round 11 (A, R209, owner priority), on develop `e017c40f1` (roll-up
190), 2026-12-30 UTC. Decks come from the `work/s82-cards` dump with its
`reversible_card` printings flattened. Every game is lockstep and rotated, turn
budget 40.

## The change

The owner's call was to ship the keep for its decision quality alone, even with no
games gain. This is bot339's `Config.ShieldOptionValue` (`shield_option.go`,
called from `shieldCastValue`), cherry-picked from `feat/bot-r11-bot339-2`. A team
shield in hand (Heroic Intervention, Teferi's Protection, Flawless Maneuver,
Dawn's Truce) is priced at what it would save from a sweep: the bot's creatures
times `1 − 0.93^cards`, over the opponents' hands. It is cast only for a save
above that. The option counts only combat-damage windows with the stack empty;
a lethal save is never charged.

Two additions on top:

- **Only a minor save is kept** (`shieldMinorSave`, 4.0, the counter keep bar). On
  a wide board facing full hands the option could top any save. On the curated
  tables (table 1, seed 1002) Flawless Maneuver was kept at an 11.15 save under
  a 14.84 option, and develop's win in that game went to the pin. That is not a
  minor save.
- An eliminated opponent's hand counts for nothing.

Tests (`shield_option_test.go`, which passes with `-count=20`): seed 288205's
position keeps Heroic Intervention. It is cast against an empty hand, on a
two-token board, for a commander, for a 5/5 and under Wrath of God. A new test,
`TestTeamShieldIsCastForASaveThatIsNotMinor`, casts it for two 4/4s with ten more
at home against a 15-card hand. That test fails without the cap.

## What fires

These counts come from an instrumented build that wasn't committed:

- All four seats heuristic on `selesnya-tokens, group-hug, atraxa-superfriends,
  azorius-counters`, 12 games from seed 288200: the keep fired in 8 windows
  (Heroic Intervention and Ripples of Potential, saves of about 5 against options
  of about 16). The cap then lets a save over 4 go.
- In the curated deal that flipped (table 1, seed 1002, mono-white-weenie):
  Flawless Maneuver was kept at saves of 1.1 to 3.1 on turns 5 to 7, and once at
  11.15 before the cap.

## Head to head: `heuristic` against `heuristic-without:ShieldOptionValue`

| run | games | current wins | share (95% CI) | pairs: current / baseline / split |
|---|---:|---:|---|---|
| bot339-2 as picked (no cap): curated, seeds 9908300–307 | 48 | 24 | 50.0% (36.4–63.6%) | 0 / 0 / 24 |
| bot339-2 as picked: the shield table, seeds 9908300–307 | 16 | 8 | 50.0% (28.0–72.0%) | 0 / 0 / 8 |
| with the cap: the shield table and curated table 1, seeds 9908300–307 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 0 / 16 |

0 stalls.

## Against the pin

`boteval strength --seeds 8 --turn-budget 40`, curated tables:

| build | vs pin | pairs | suite |
|---|---:|---|---|
| develop `e017c40f1` | 30 / 48 (62.5%, 48.4–74.8%) | 6 / 0 / 18 | 2881 / 3067 |
| bot339-2 as picked | 29 / 48 (60.4%, 46.3–73.0%) | 6 / 1 / 17 | 2881 / 3067 |
| this branch (with the cap) | 29 / 48 (60.4%, 46.3–73.0%) | 6 / 1 / 17 | 2881 / 3067, 0 new misses |

47 of the 48 games are identical to develop's. The one that differs is table 1,
seed 1002, swapped: wubrg-dragons won on turn 9 on develop, and mono-green-stompy
(the pin's) won on turn 10 here. The decisions the keep changed in that game are
the minor-save keeps described above. One game in 48 is well inside noise, and
there is no detectable regression. The runs used `--no-tally`.
