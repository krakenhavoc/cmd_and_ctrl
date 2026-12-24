# Priority windows, judged (#3615 round 9, S75)

Round 9's judged set asks when the heuristic passes priority and when it
acts. 48 all-heuristic four-seat games with decision logs on develop
`800e46342` (curated tables A–C, seeds 12000, 12100, 12200, 10 games each;
wide tables D and E, seeds 12300 (10) and 12400 (8); `--rotate --lockstep
--block-grace 0`; decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened). 80 windows were sampled, at most one
per game, seat and turn, from windows that offered a cast or an activation
priced above 0.5 besides passing: the bot's own main phase with an instant
answer in hand (16), a response to an opponent's stack item (20), the end
step before the bot's turn (10) and another opponent's end step (5), combat
steps (10), its upkeep and draw step (5), its own item on the stack (8), and
an opponent's other windows (6). Two blind passes judged them on the sheet of
[Judged positions](3615-judged-positions.md) with the oracle text of every
visible card, never the bot's pick: 61 judged, 14 arguable, 5 trivial.

| kind | judged | heuristic (with #6691, #6692) | heuristic-pinned |
|---|---:|---:|---:|
| main phase with an answer in hand | 9 | 7 | 5 |
| response to an opponent's item | 15 | 12 | 6 |
| end step before the bot's turn | 6 | 5 | 4 |
| another opponent's end step | 4 | 3 | 1 |
| combat steps | 9 | 9 | 2 |
| upkeep and draw step | 4 | 4 | 4 |
| its own item on the stack | 7 | 5 | 1 |
| an opponent's other windows | 6 | 6 | 1 |
| **all** | **60** | **51 (85%, 74–92)** | **24 (40%, 29–53)** |

Develop `800e46342`'s logged picks agreed on 50 of the 61 judged. One window,
Incinerate at Mulldrifter in response to its own draw trigger, is the
strength position `stack-hold-12d7324b-782-s2` and is not repeated here.
#6691 (held removal fires only at an item that targets its pick), #6692 (a
mana sink waits for the stack) and #6693 (Mirror Entity's X/X after blocks)
came out of the same logs. The nine disagreements are #6696: two casts made
before the bot's own trigger resolves (Dig Through Time before Mana Drain's
mana, Beast Within before Hydroid Krasis's draw), three instant-speed values
missed (Archivist of Oghma held through an opponent's Harrow, Harrow held in
an end step with mana to spare, a free Force of Negation not cast at Grave
Pact), three answers spent for nothing (Lightning Bolt at a lone Carrion
Feeder, Yawgmoth's sacrifice of Teysa at 4 life, a land played from the
graveyard with two cards left in the library) and one sequencing miss
(Mulldrifter before Vedalken Archmage beside Jhoira's Familiar).

**In the suite.** The 60 windows are `judged` positions with the tag
`instant` and the sampled kind: the nine disagreements with the bot's move as
a reject and a line in `known-misses.txt` naming #6696, and 51 agreements.
On develop after #6733 the suite goes from 566 of 675 to 617 of 735, the pin
from 371 to 395.
