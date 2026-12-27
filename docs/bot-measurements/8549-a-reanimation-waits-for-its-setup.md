# A reanimation spell waits for the creature its enabler sets up (#8549, S75)

`Config.ReanimationWaitsForSetup` ([bot page](../bot/8549-a-reanimation-waits-for-its-setup.md),
[ADR 0247 amendment 6](../decisions/0247-draw-aware-evaluation.md#amendment-6-2026-12-27-8549-the-creatures-the-decks-own-spells-return)).
The win rate did not move. The plays the issue names did.

No committed deck plays Entomb or Buried Alive. These games use a local Karador
list that is not committed: four cards that search a creature card into
the graveyard, Survival of the Fittest, Putrid Imp, nine reanimation spells and
eleven bombs. In a deck without such cards
the switch does nothing.

## Head to head

`boteval strength --baseline heuristic-without:ReanimationWaitsForSetup`,
48 deals × 2 seatings a table, seeds 8549500–8549547:

| table | games | on | off | share | 95% CI |
|---|---:|---:|---:|---:|---|
| Karador, golgari-reanimator, m3c-graveyard-overdrive, mkc-revenant-recon | 96 | 47 | 49 | 49.0% | 39.2–58.8 |
| Karador, golgari-reanimator, dsc-death-toll, mono-black-aristocrats | 96 | 49 | 47 | 51.0% | 41.2–60.8 |
| all | 192 | 96 | 96 | 50.0% | 43.0–57.0 |

The Karador list won 30 of its 96 games on either side. In 94 of the 96 deals
the two seatings split, so the switch almost never decided a game.

## What it changes

The first table's seeds 8549500–8549539, played twice with only the Karador
chair's policy changed. That chair played differently in 13 of 40 games, and won
17 of 40 both ways.

| | on | off |
|---|---:|---:|
| targeted reanimation spells cast | 72 | 67 |
| of them on Ghalta, Stampede Tyrant | 26 | 19 |

- Seed 8549518: Buried Alive and Animate Dead on Ghalta on turn 3. Off, Animate
  Dead goes on an opponent's Dimir Spybug on turn 4, and Buried Alive after it.
- Seed 8549519: Buried Alive on turn 3, Animate Dead on Ghalta on turn 4. Off,
  Animate Dead goes on an opponent's Dogged Detective on turn 4.
- Seed 8549535: Entomb is cast in the bot's own main phase on turn 2, where the
  old bot held it for the end step. The credit does not know that an instant can
  wait, so opponents see the card sooner than they need to.

## Against the pin

`boteval strength` on the same two tables, 24 deals × 2 seatings, seeds
8549600–8549623: 66 of 96 (68.8%, 95% CI 58.9–77.1), no regression. That is the
whole heuristic since the pin, not this switch.
