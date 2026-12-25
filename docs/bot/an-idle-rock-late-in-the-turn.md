# An idle rock late in the turn

A rock cast with no deficit open is priced below zero (−0.20 for a
Signet; see [Mana sources](mana-sources.md)). In the turn's last
main-phase window, a rock with no deficit open is priced at
`LeftoverThreshold` instead. It is cast when no other move is priced
above that bar, so its mana is not wasted
([ADR 0126 §2's amendment of 2026-10-09](../decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-09-an-idle-late-rock)).
This is a price, not part of the plan, so `heuristic-noplan` uses it as
well.
