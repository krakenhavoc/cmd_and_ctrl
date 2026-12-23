# Judged positions, round 11 (#3615, S75)

The round-10 method repeated on develop `2c5df9b77`: 64 all-heuristic
four-seat games, 8 on each of curated tables A–C, wide tables D–E and the
precon tables blc, lcc and mkc (seeds 24000–24007, 24100–24107, …
24700–24707, `--rotate --lockstep --block-grace 0`, turn budget 60, no
stalls), decks dealt from the `work/s82-cards` dump (its 35
`reversible_card` printings flattened). Layer A's windows were skipped;
the same eleven kinds were sampled, 40 each, five per table, at most one
per game per kind where it could, with attacks and blocks taken at the
first declaration of a step: 440 windows. Ten blind passes judged them on
round 10's sheet (board, commander damage, attackers' targets, stack,
recent log, oracle text, the moves without mana taps). The 67 windows the
heuristic got wrong were re-derived by a second reviewer with the chosen
move shown: 51 kept, 4 extended, 12 dropped. Two more were dropped
because every move was accepted. That left **207 judged** windows (60
trivial, 171 arguable). The in-game picks matched `suite run` on every
window.

| area | judged | heuristic | heuristic-pinned | round 10 heuristic |
|---|---:|---|---|---|
| mulligan | 15 | 14 (93%, 70–99) | 14 (93%, 70–99) | 30/34 (88%) |
| land | 24 | 19 (79%, 60–91) | 12 (50%, 31–69) | 25/32 (78%) |
| cast | 16 | 13 (81%, 57–93) | 14 (88%, 64–97) | 25/31 (81%) |
| tapping | 21 | 17 (81%, 60–92) | 15 (71%, 50–86) | 27/30 (90%) |
| trigger order | 1 (39 of 40 arguable) | **0** | 0 | 1/4 |
| attack | 33 | **26 (79%, 62–89)** | 23 (70%, 53–83) | 30/33 (91%) |
| block | 23 | **18 (78%, 58–90)** | 17 (74%, 54–87) | 33/35 (94%) |
| target | 21 | **7 (33%, 17–55)** | 5 (24%, 11–45) | 18/29 (62%) |
| pass / hold | 15 | 14 (93%, 70–99) | 9 (60%, 36–80) | 26/29 (90%) |
| politics | 26 | 21 (81%, 62–91) | 20 (77%, 58–89) | 21/23 (91%) |
| choice | 12 | **7 (58%, 32–81)** | 7 (58%, 32–81) | 11/18 (61%) |
| **all** | **207** | **156 (75%, 69–81)** | **136 (66%, 59–72)** | 247/298 (83%) |

Each column is a new sample, not a before-and-after, and this round's
judges marked far more windows arguable (171 of 440, against 95 of 484),
which leaves the harder windows in the judged set. Overall agreement is
below round 10's (75% against 83%, intervals just overlapping); today's
heuristic still leads the pin by 20 windows. Targeting is the weakest kind
again and lower than before. Of the 51 misses, 46 are shared with the pin;
the pin misses 25 that today's heuristic gets right, 8 of them land drops
and 5 pass/hold. New kinds of miss are filed: own buffs where they add
nothing (#6895), a ward target it can't pay for (#6896), the attack's
defender (#6897: a planeswalker near its ultimate, an attack tax paid,
the healthiest seat), the blocker picked (#6899), a land's own text
(#6900: Exotic Orchard, Bojuka Bog, City of Brass), choice prompts
(#6901), an X spell cast before the land that raises X (#6902) and casts a
cost reduction or a fetch unlocks (#6903). The rest are windows on #6763,
#6715, #6699, #6767, #6765, #6702, #6724, #6791, #6835, #6764 and #6713,
and six single windows on #3615.

**In the suite.** 86 more `judged` positions, their second tag the kind
and the third the reviewer's cause (`pin-miss` for a window only the pin
misses, `agree` for an agreement): the 51 disagreements, with the bot's
move as a reject and a line in `known-misses.txt` naming the issue, the 25
windows only the pin misses, and one agreement per kind (none for trigger
order). The judged area is 680 positions; today's heuristic passes 471
and the pin 233.
