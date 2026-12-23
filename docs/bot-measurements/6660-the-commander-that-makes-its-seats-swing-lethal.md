# The commander that makes its seat's swing lethal (#6660, S75)

`Config.CommanderSwingLethal` (see
[Removal priced by the threat to the bot](../bot.md#removal-priced-by-the-threat-to-the-bot-6719-6660-s75)).
#6660's last known miss, `judged-c3ad5edc-1189-s2`: two seats left, the bot
on 32 with three blockers cast Verdurous Gearhulk while the opponent's
19/4 Adeline stood beside fifteen Humans. Her seat's swing puts 29 through
without her and 32 with her and her Human, so she now loses #2679's cap and
Bite Down kills her. The frozen view's Adeline row carries #6659's
`you_attack` declaration, as a live view does (additive). The window is
narrow: the margin is the one token. `TestBiteDownTakesTheAdelineThatMakesTheSwingLethal`
fails with the switch off, and `TestRemovalGoesAtTheCommanderThatMakesTheSwingLethal`
checks that the cap still stands when neither swing kills.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `2414d1280` plus this change, 2026-12-19 UTC. The mixed tables
are #3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 62000–62007 | 128 | 67 / 61, 52.3% (43.7–60.8), Elo +16 | 15 current, 12 pinned, 37 split |
| the same, develop alone | 62000–62007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 14 current, 12 pinned, 38 split |
| head to head against `heuristic-noswinglethal`, curated | 63000–63007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| strength suite (develop `f0f0d56f6`) | | 1033 positions | 894 against develop's 893: this position, no new miss | |

Against the pin, 4 of 128 games played differently and one changed winner,
to the bot (M3, seed 62000, second seating). The head to head is a mirror.
The change is kept for the clearly wrong decision it removes.
