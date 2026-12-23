# Held removal and the stack (#6691, S75)

`Config.HoldRemovalThroughStack` is described in
[bot.md](../bot.md#held-removal-and-the-stack-6691-s75). Found by #3615's round-9
pass on when the heuristic passes priority and when it acts: 48 all-heuristic
four-seat games with decision logs on develop `800e46342` (curated tables A,
B and C, 10 games each, seeds 12000, 12100, 12200; wide tables D and E,
seeds 12300 (10 games) and 12400 (8); `--rotate --lockstep --block-grace 0`;
decks from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened), 2026-12-17 UTC.

Re-deciding every logged window with the release limited to an opponent's
item that targets the removal's pick changes 80 decisions: 69 casts become
holds, 11 pick something else (Counterspell at Syr Konrad over Path to Exile
at Wurmcoil Engine, Chaos Warp at Sylvan Library over Emeria Angel). No
stack item in the 80 targeted the pick. Examples of the casts held: Go for
the Throat in response to a Myriad Landscape search, Swords to Plowshares
and Incinerate at Mulldrifter in response to its own draw trigger, Mortify
at Tireless Tracker in response to Falkenrath Noble's cast.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-removalonstack`, curated | 1000–1031 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 (−53 to +45) | 6 / 7, 83 split |
| `boteval strength` against the pin, curated, with this change and #6692 | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106) | 17 / 7 |

Both runs used develop `800e46342` with this change and #6692 (a mana sink
waits for the stack); the head to head differs only in this switch. By table
it is −22 (A), −11 (B), +22 (C). The games cannot tell it from noise; it is
kept for the casts it stops, with no regression. The strength suite gains four
`stack-hold-*` positions (gated): today's heuristic passes all four and the
pin none, and no other position changes (546 of 660 on develop
`cf40c656b`, from 542 of 656). The opening-roll pin's seed 107 keeps its 519
moves; one Lightning Bolt moves from a response to the end step.
