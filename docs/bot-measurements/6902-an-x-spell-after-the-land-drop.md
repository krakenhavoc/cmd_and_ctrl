# An X spell after the land drop (#6902, S75)

A cast with X is offered at the most the bot's mana pays, so a cast made
before the turn's land drop left the land's mana out of X (#3615 round
11, judged: Jacked Rabbit for X=7 with a Forest in hand,
blc-peace-offering, seed 24505). `Config.LandBeforeX`
(`land_hold.go`, beside #6787's land before a hold) plays an untapped
land drop priced above the bar first, in the bot's own main phase with an
empty stack; the cast is decided again with the land's mana. Off in
`BaselineConfig` and as the arena's `heuristic-xbeforeland`.
`TestXSpellWaitsForTheLandDrop` pins the judged window.

| run | seeds | games | result | same policy won both seatings |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-xbeforeland` (curated) | 1000–1031 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 | 0 / 1, 95 split |
| head to head, `--tables precon --baseline heuristic-xbeforeland` | 1000–1007 | 96 | 47 / 49, 49.0% (39.2–58.8), Elo −7 | 0 / 1, 47 split |
| `boteval strength` against the pin (curated) | 1000–1023 | 144 | 94 / 50, 65.3% (57.2–72.6), Elo +110 | 28 / 6, 38 split |

The rule changes few games: one deal in 96 and one in 48 went
differently, inside noise. The strength suite passes one more judged
position (472 of 680) and loses none.
