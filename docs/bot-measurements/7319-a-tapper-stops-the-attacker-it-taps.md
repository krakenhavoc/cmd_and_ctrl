# A tapper stops the attacker it taps (#7319, S75)

`Config.TapStopsAttackers` (`tap_stops.go`) leaves the opposing creature
a tap-only row taps on its controller's turn, before attackers, out of
the crack-backs `TapKeepsBlockers` compares when it charges the tapper's
own {T}, and refuses a tap-only pick of the bot's own permanent. Found by
data33 (#3615): on tapaudit11's 40-card cube decks Giant Killer was used
twice in 948 offers (cube seed 734104 A, seat 0, turns 10–16), passing at
9 life before Goldspan Dragon's attack (the tap priced −2.69, now +0.64)
and once tapping itself in the leftover window. Off is
`heuristic-tapkeepsattacker`.

Measured on develop `ff841eeed` (roll-up 36). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
the cube decks are `work/tapaudit11-probe`'s `ta11c-*` (built into the
measuring binary only, never committed); lockstep, rotation,
`BlockGrace` off, turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-tapkeepsattacker`: cube ta11c-04-wg (Fan Bearer), ta11c-05-wb (Giant Killer), ta11c-13-wrg (Nomad Decoy), ta11c-14-wug (Elite Arrester); cube ta11c-05-wb, ta11c-06-ur, ta11c-04-wg, ta11c-12-brg; precon m3c-creative-energy, m3c-eldrazi-incursion, m3c-tricky-terrain (Drowner of Hope), m3c-graveyard-overdrive; seeds 736000–736015 | 96 | 52 / 44, 54.2% (44.2–63.8), Elo +29; pairs 6 / 2 / 40 split |
| `boteval strength --seeds 8`, branch and develop | 48 | 29 / 19 on both, 60.4% (46.3–73.0), Elo +73; all 48 games the same winner on the same turn |

The suite is 1363 / 1586 on both (pin 559), with no new miss.
`TestATapperTapsTheFlierItCannotBlock` (the turn-11 board) and
`TestATapperDoesNotTapItsOwnCreature` fail with the switch off.
