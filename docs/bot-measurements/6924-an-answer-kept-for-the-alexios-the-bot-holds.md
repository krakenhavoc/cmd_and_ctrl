# An answer kept for the Alexios the bot holds (#6924, S75)

#6951 prices removing Alexios, Deimos of Kosmos as removing the
opponent's threat it becomes, even while the bot holds it, and #7016
keeps the wipe that kills it. A single-target answer was still kept or
discarded by its mana value alone: holding Alexios, the bot could give up
Deadly Rollick at cleanup though Alexios would come back at it as an
opponent's hasty trampler after the next upkeep.

`Config.KeepAnswerForPassing` (`passing_damage.go`; off as the arena's
`heuristic-nopassingkeep`) gives an answer in hand whose legal targets
include a permanent the bot holds that passes on at the next upkeep
(`ControlPassesEachUpkeep`) a keep value of at least the larger of:

- the damage it is expected to deal the bot over the opponents' next
  turns: its power shared among the players each holder can attack (less
  any player its attack restrictions name, such as Alexios' owner),
  priced with `Weights.LifeCostValue` from the bot's life;
- the removal price of the opponent's threat it becomes
  (`cardTargetValue`, the price #6951's cast uses).

At 30 life life is cheap (a 9/9's 12 expected damage costs 1.44), so the
removal price keeps the answer; at 9 life a 5/5's damage does
(`passing_damage_test.go`). The hold decision needs no change: the bot
holds Alexios only in its own turn, where instant removal is held for the
opponents' turns, and from the next upkeep Alexios is an opponent's
creature priced as one.

Measured 2026-12-21 UTC on develop `ca9f29188`, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nopassingkeep` | wide table 2 (jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas) | 87000–87015 | 32 | 16 / 16, 50.0% (33.6–66.4); pairs 0 / 0 / 16 split |
| against the pin, this change | mixed M1–M8 | 85000–85003 | 64 | 30 / 34, 46.9% (35.2–58.9), Elo −22 |
| against the pin, develop, same deals | mixed M1–M8 | 85000–85003 | 64 | 30 / 34; every game the same winner (63 the same turn) |
| strength suite | | 1038 positions | | 913, as develop; no new miss |

The window is rare (Alexios is in one wide deck), so the games cannot
tell; the change is kept for the decision its tests pin.
