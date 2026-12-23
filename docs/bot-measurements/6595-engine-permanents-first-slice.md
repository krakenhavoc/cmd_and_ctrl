# Engine permanents, first slice (#6595, S75)

Two of #6595's eight never-cast engines were mispriced by what the card
in hand looks like rather than what it becomes (`engine_value.go`):

- A planeswalker in hand has no loyalty counters, and the board prices a
  planeswalker by them, so Elspeth, Sun's Champion was cast at 3.00 and
  lost to 2-point creatures for 32 windows. The card view now carries
  `starting_loyalty` (CR 306.5b) and the cast is priced with it as
  counters (`Config.PricePlaneswalkerLoyalty`): Elspeth is 4.60.
- Ashnod's Altar's only mana ability sacrifices a creature, and it was
  priced as a mana source less the card (−0.20 in 65 windows). A mana
  ability now says `sacrifices_other` in every zone, and such a permanent
  is a utility permanent plus Config.DeathPayoff for each death payoff the
  bot controls times each of up to three creature tokens it could
  sacrifice to them (`Config.PriceSacOutlets`).

`heuristic-noengines` seats today's heuristic with both off. The other
six engines (Branching Evolution, Sanguine Bond, Smothering Tithe, Rhythm
of the Wild, Thopter Spy Network, Tribute to the World Tree) need a
declaration of what each produces per turn, which the catalog does not
have yet; they stay on #6595.

Measured on develop `ad5fc7925`, dump from `work/s82-cards` with its
35 `reversible_card` printings flattened, lockstep, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head: two `heuristic` chairs against two `heuristic-noengines`, rotated | 9100–9123, 9200–9223, 9300–9323 (one table each) | 72 (71 decided, 1 stall) | 37 of 71, 52.1% (40.7–63.3) |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 74 of 144, 51.4% (43.3–59.4), Elo +10 |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 72 of 144, 50.0% (41.9–58.1), Elo +0 |

In the head to head, Ashnod's Altar was cast in 2 of the 4 games it was
offered to `heuristic` and 0 of 4 to `heuristic-noengines`; Elspeth was
cast whenever it was offered to either. The stall (seed 9319, table C)
replays exactly. It is the CR 732 loop breaker: a mono-blue-artifacts
seat crewed Thopter Fabricator again and again in an end step, so
automatic passing was suspended and the other live seat held its pass.
That is an existing crew loop that this deal happens to reach. Neither
price touches the crew, and the same deal with every chair on
`heuristic-noengines` plays a different game.
