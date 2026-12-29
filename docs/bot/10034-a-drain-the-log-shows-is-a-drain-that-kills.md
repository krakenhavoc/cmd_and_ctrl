# A drain the log shows is a drain that kills (#10034, S75)

The bot already prices two kinds of opposing engine as "what kills it before
its next turn", and doesn't hold instant removal at them. One is a token maker
beside creature-enter payoffs (`token_engine_lethal.go`, #6719). The other is a
draw punisher run against the library clock (`draw_punisher_lethal.go`, #7633).
Both read declarations. A drain set off by other cards' events fits neither.

In look26's seed 2626201 (curated table 3, rounds 9 and 10) gruul-counters was
on 3 life across from orzhov-aristocrats' Mirkwood Bats ("whenever you create or
sacrifice a token, each opponent loses 1 life") beside Smothering Tithe. Every
card a seat drew made a Treasure, and each Treasure made and cracked drained the
bot for 1. That was 6 life in the round before. The Bats' row declares only
`death_payoff`, so nothing priced it as lethal. Lightning Bolt was held at the
Bats in every window: "hold for an opponent's turn" in the bot's own main phase,
where it cast Grumgully instead, and Layer A's "hold the burn: nothing to answer"
in heuristic1's upkeep. The third drain of heuristic1's turn killed it with the
Bolt in hand.

The view's log names the card behind every life change, and every seat sees it.
`aiseat.SeenLossBySource` sums, per card, the life a seat lost and the noncombat
damage it took over the last round: one turn for each seat still in the game.
Combat damage is left out, since blockers stop it. The log is the view's recent
tail, so a round whose start has left it is counted from what remains, which
can only undercount.

With `Config.SeenDrainKills` (`seen_drain_lethal.go`), an opposing permanent
whose count reaches the bot's life is a lethal engine:

- its removal price has the token engine's floor (`engineKillShare`, 1.5 ×
  `LethalClockFloor`);
- instant removal at it isn't held for an opponent's turn (`holdsRemoval`),
  because the hold waits through the next round's drains.

Layer A's held burn (`rules/hold_burn.go`) reads the same count and escalates
such a board, so the filter never passes where the heuristic would release the
kill.

Replayed, the logged windows now Bolt the Bats in the bot's round-9 main phase,
and again in heuristic1's draw step if it had passed there. With the switch off,
both windows decide as the game did.

`BaselineConfig()` turns it off, and `heuristic-without:SeenDrainKills` seats
today's heuristic without it in the arena.
