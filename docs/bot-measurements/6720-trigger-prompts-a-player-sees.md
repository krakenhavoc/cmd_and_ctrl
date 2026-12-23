# Trigger prompts a player sees (#6720, S75)

How often a seat is asked a trigger question, and whether any of those
answers is forced. Decision logs of 20 all-heuristic four-seat games,
4 each on curated tables A, B and C and wide tables D and E (seeds
11000–11003, 11100–11103, 11200–11203, 11300–11303, 11400–11403,
`--rotate --lockstep --decision-log`), decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, 2026-12-17 UTC.
Each prompt a seat owed was counted once (by game and choice id), as a
human in that seat would see it.

| prompt | count | per game | forced? |
|---|---:|---:|---|
| `trigger_order` (CR 603.3b) | 131 (449 triggers) | 6.6 | none. No batch of identical copies was asked (#1968 skips them); 107 named a row the engine cannot describe, 17 a permanent that reacts, 7 another conflict |
| `pick_target` for a trigger (CR 603.3d) | 124 | 6.2 | none. No prompt had one legal candidate and a minimum of 1; the smallest had 2 |
| `trigger_prompt` ("you may") | 71 | 3.6 | 54 offer a standing answer (ADR 0127); the 17 that do not each carry a real choice (Sun Titan's and Ob Nixilis' targets, Reclamation Sage or Noxious Gearhulk destroying one of yours, Hammer of Nazahn's attach) |

No forced trigger prompt was left to remove. On the first 12 games
(tables A–C), the 79 order prompts held 296 triggers: placed by hand
that is 375 clicks, and one click each since #6689 pre-sorts the prompt
(`trigger_order_suggested`). The game ordered 59 more batches itself
(151 triggers), which #6697 now logs. A seat in "never" mode still gets
the triggered order rather than the suggested one (#6721).

**The 320-game rerun.** The audit was rerun at scale on develop
`98c3df32e`: 320 all-heuristic four-seat games, 40 on each of curated
tables A–C, wide tables D–E and the precon tables blc, lcc and mkc
(seeds 12000 + 100 × table + game, rotation, lockstep, no stall), decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, the views carrying printed ability text as the live server's
do (#6752), 2026-12-17 UTC. `TestPromptAudit`
(`botarena/prompt_audit_test.go`) reruns it: set
`CMDCTRL_PROMPT_AUDIT_OUT` to a JSONL path and `CMDCTRL_SCRYFALL_DUMP`
(`CMDCTRL_PROMPT_AUDIT_GAMES` sets the games per table). It writes each
prompt a seat owed once, by game and choice id, with what a human in that
seat would be offered: a pick's legal targets and count, the moves that
answer it, a trigger order's batch with its printed text and the view's
suggested order. Counts are for the whole table; a seat sees about a
quarter.

| prompt | count | per game (median, 90th percentile) | one legal answer | what a player sees |
|---|---:|---|---:|---|
| `pick_target` (CR 603.3d) | 3,823 | 11.9 (7, 29) | 578 (15%) | the client picks the lone target without a click (#3264's `lonePick`) |
| `trigger_order` (CR 603.3b) | 2,668 (8,650 triggers) | 8.3 (7, 16) | 0 | one click: pre-sorted (#6689); identical batches never ask (#1968) |
| `trigger_prompt` ("you may", CR 603.5) | 2,073 | 6.5 (3, 16) | 0 | 1,752 (85%) offer a standing answer (ADR 0127); the 321 that do not each carry a real choice |
| `mode_pick` (CR 603.3c) | 156 | 0.5 (0, 1) | 5 | asked; #6805 |
| `pay_unless` (an "unless" a trigger asks) | 1,271 | 4.0 (1, 12) | 473 (37%) decline only | asked; #6804 asks the owner |

The 20-game count above found no lone target; at scale 15% of trigger
target picks have one legal answer ("target opponent" with one opponent
left, 175; Clavileño's "target attacking Vampire that isn't a Demon",
71; a graveyard with one creature card, 53). Those were already answered
for the player by the client. Answering them in the engine instead was
tried and left out: it broke 11 engine tests, one of them a real
change (an eliminated controller's targeted trigger was built instead of
dropped), for a prompt the player already does not click. A mode pick
with one choosable mode (5) has no such answer yet (#6805), and a
pay-unless the asked player cannot pay (473, mostly Mystic Remora,
Rhystic Study, Esper Sentinel, Smothering Tithe and ward) is a policy
question, since CR 605.3a lets a player make mana while paying (#6804).
Nothing a player could answer differently was removed.

**The pre-sort against an expert.** 100 of the 2,668 order prompts,
sampled at random (Python `random.seed(6720)`), were ordered by hand
from the batch, its printed text and the seat's life, and compared with
the suggested order on develop:

| | develop | with #6751, #6799, #6766 |
|---|---:|---:|
| the expert's order, or no order changes the game | 97 | 99 |
| wrong order | 1 | 0 |
| right order for a wrong reason | 1 | 0 |
| left to the player (Mimic Vat: which creature to keep imprinted) | 1 | 1 |

The wrong one (seed 12726, turn 11) kept Tesak, Judith's Hellhound's
"add {R} for each attacking creature" ahead of Ainok Strike Leader's
attacking Goblins; the other (seed 12518, turn 15) put Deep Forest
Hermit's Squirrels ahead of Whiptongue Hydra because "for each creature
destroyed this way" read as a board count, which with flying tokens puts
them into the Hydra's sweep (#6799). Over all 2,668 prompts the pre-sort
reorders 13 batches on develop and 12 with the fixes; 7 changed, each to
the expert's order. #6751 (abilities a clause quotes, such as a Clue's
"Draw a card") changed no order in these games but stops a Food maker
being put ahead of a lethal City of Brass ping as life gain. #6766 fixes
three round-10 judged strength-suite positions with the same rules.
