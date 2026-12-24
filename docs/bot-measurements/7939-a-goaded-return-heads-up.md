# A goaded return to the last opponent is declined (#7939, S75)

`Config.GoadedReturnNeedsTwo` (`goaded_return.go`, one check in
`valueOfCast` beside the mass goad; off = `heuristic-without:GoadedReturnNeedsTwo`).
It comes with an additive purpose, `ReturnsGoadedToOpponent` (wire
`returns_goaded_to_opponent`, refused off the card), which Immortal
Obligation now declares. With fewer than two live opponents, the cast is
priced at −0.50, below passing. With two or more it keeps its flat price.

**The miss.** #3615 judged62's `judged-3781c5f8-1535-s0`: deal 6262206,
seat 0 (mkc-blame-game), round 9. heuristic3 (Hakbal of the Surging Soul)
was the last opponent. The bot cast Immortal Obligation at +0.40 on Emperor
Mihail II, and all four targets were priced the same. Mihail came back
under heuristic3's control. It can't attack the bot and has nobody else to
attack. The frozen position predates the declaration, so it stays a known
miss on `feat/bot-r11-judged62-1`. The unit tests rebuild the board with
the declaration.

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on
the same seeds), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `30cde900d` (#7907) plus this commit. Decks
come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| judged62's T2: otc-desert-bloom, lcc-explorers-of-the-deep, mkc-blame-game, m3c-eldrazi-incursion | 7939000–015 | 32 | 15 (46.9%) | 30.9–63.6 | 1, switch off (7939012) |

Immortal Obligation was offered 316 times and cast 3 times on each side.
None of those offers came heads-up, so the window the switch changes
didn't recur. 15 of the 16 deals were won by the same chair, deck and turn
in both seatings. Deal 7939012 is the exception, and it replays the same
on a rerun (lockstep is deterministic). The switch-off seats won it in
both seatings: on turn 9 with m3c-eldrazi-incursion and on turn 10 with
mkc-blame-game. All four seats switched off reproduce the turn 9 game. In
both games mkc-blame-game was offered no Immortal Obligation, so that game
differs through some other read, not the cast this changes. One deal is
inside the noise.

**Strength suite:** 2485 of 2752 with the switch on (pin 825), the same
misses as develop. The frozen positions carry the old declaration.

**What the games can't show:** heads-up Immortal Obligation needs the deck
to reach its last opponent with the card in hand and a creature card in
that opponent's graveyard, which these 32 games didn't produce. The
change is kept because it removes a clearly wrong decision, a free
creature handed to the last opponent, and leaves the multiplayer price
alone.
