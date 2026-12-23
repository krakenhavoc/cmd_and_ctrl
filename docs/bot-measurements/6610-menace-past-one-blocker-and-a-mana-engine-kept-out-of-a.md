# Menace past one blocker, and a mana engine kept out of a sacrifice payoff (#6610, #6724, S75)

Two kills the judged study found the bot missing (see
[Menace past a single blocker](../bot.md#menace-past-a-single-blocker-6610-s75)
and [A mana engine is dear fodder](../bot.md#a-mana-engine-is-dear-fodder-for-a-sacrifice-payoff-6724-s75)):
an all-in swing at a seat on 4 that opened with a 0/1 because one blocker
was counted as stopping a menace 5/4 (`judged-2f7be6bc-1300-s2`), and
Ziatora's end-step fling with a seat at 2 (`judged-2a7bade5-1417-s0`).
#6984's sacrifice-payoff price already takes the fling on a live board;
the frozen view now carries its declaration and the bot then sacrificed
the tapped Jegantha, so `PayoffManaEngines` charges the fodder for the mana
its tap makes. Both positions pass with the change and fail without it
(`TestAMenaceAttackerPastOneBlockerIsTheKill`,
`TestZiatoraFlingsTheDragonNotJegantha`). This replaces the returned
`feat/bot-r11-kills3-1`, whose `FlingKills` read the prompt's text beside
#6984's declared seam.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `2414d1280` plus this change, 2026-12-19 UTC. The mixed tables
are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| the same, develop alone | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| head to head against `heuristic-nopayoffmana`, curated | 63000–63007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| strength suite (develop `f0f0d56f6`) | | 1033 positions | 895 against develop's 893: the two positions, no new miss | |

The menace rule's own head to heads (kills3, 272 games on curated and wide
tables) were mirrors. Against the pin every game has develop's winner; 5 of
128 played differently, and two of the bot's wins came one and two turns
sooner. The changes are kept for the clearly wrong decisions they remove.
