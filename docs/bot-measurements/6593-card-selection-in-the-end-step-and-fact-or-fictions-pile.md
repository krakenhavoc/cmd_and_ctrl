# Card selection in the end step, and Fact or Fiction's pile (#6593, round 13, S75)

`Config.HoldSelectionForEndStep` and `Config.PricePileHalf`
([bot.md](../bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75)),
both off in `heuristic-noselection`. Develop `2c5df9b77` plus the change,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `--rotate --lockstep --block-grace 0`, turn budget
60, 2026-12-18 UTC, no stalls. Intervals are Wilson 95%.

**Casts.** All-heuristic games with decision logs, 24 on curated table A
(seeds 9100–9123) and 24 on table C (9300–9323), develop and then the
change. Counted from the logs: games the card was offered in, games it
was cast in, and where each cast was made.

| card | develop | this change |
|---|---|---|
| Dig Through Time | 9 of 11 games; 9 casts, all in its own main phase or beginning of combat | 6 of 11; 4 in its own main phase, 2 in an opponent's end step |
| Fact or Fiction | 6 of 15; 4 in its own main phase, 2 in the end step before its turn | 5 of 13; 3 and 2 |
| Pull from Tomorrow | 2 of 14; both in its own main phase | 3 of 14; 2 and 1 in the end step before its turn |

Dig Through Time's remaining main-phase casts leave mana for what it
finds, or come in a game that ended before the end step (seed 9309: held
on turns 7 and 8, the bot then won in combat). Fact or Fiction and Pull
from Tomorrow still lose most of their windows to a land drop, the
commander, a wipe or a bigger creature at sorcery speed, as in rounds 4
and 5 (#6593's comments); the half-card the pile gains moves few of those.

**Games.**

| measurement | seeds | games | result | deals won both seatings (current / other) |
|---|---|---:|---|---|
| `boteval strength --baseline heuristic-castninjas` | 13400–13423 | 48 | 24 / 23, 1 draw, 51.1% (37.2–64.7), Elo +7 (−91 to +105); `dimir-ninjas` won 6 holding, 4 casting | 3 / 2, 18 split |
| this change against the pin | 13400–13423 | 48 | 27 / 19, 2 draws, 58.7% (44.3–71.7), Elo +61 (−40 to +162) | 7 / 2, 13 split |
| #6878 against the pin, same deals (its PR) | 13400–13423 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 4 / 1 |

The games are noise. **Suite:** develop `009b43f68` and this change both
pass 799 of 1003; no position changes.
