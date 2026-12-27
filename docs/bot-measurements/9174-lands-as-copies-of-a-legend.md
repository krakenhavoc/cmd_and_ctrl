# Lands aren't made copies of the bot's own legend (#9174, S75)

`Config.LandCopiesReadLegends` (`heuristic/land_copies.go`; the switch is in
`config_lands.go`; off = `heuristic-without:LandCopiesReadLegends`). On in
`DefaultConfig`, off in `BaselineConfig`.

Nothing the bot is sent said that March from Velis Vel makes copies, so the card now
declares `lands_become_copies`: its controller's lands of a type chosen as it
resolves each become a copy of its target. The bot reads the declaration, never the
name. March is the only card that declares it.

- A cast at a legend the bot controls is declined, below passing.
- If one resolves at such a legend anyway, the bot names the land type the fewest of
  its lands have.
- A creature that isn't legendary keeps its price, and the type of the most lands.

## The issue's windows

m3c precon table, seed 9200201, seat 1, replayed from the recorded views. They were
recorded before the declaration existed, so it was added to them by hand.

| window | switch off | switch on |
|---|---|---|
| flashback offered, 8 lands | March on Omo, then Floriferous Vinewall (+2.62) | Floriferous Vinewall (+0.42) |
| the land type, once cast at Omo | Mine, 5 lands lost | Cave, 4 lands lost |

In the second window four lands had an everything counter, so no type took fewer
than four.

Playing seed 9200201 again with the switch on, the bot declined Omo each time March was
offered. It cast March once, at Elvish Rejuvenator. The game goes another way from
the first decline, so it doesn't reach the issue's turn.

## Suite and games

| run | result |
|---|---|
| `boteval strength --no-games`, this switch and #9181's off | 2769 / 2960 |
| the same, both on | 2769 / 2960, 0 new misses |
| head to head, both on against both off | 25 / 48, 52.1% (Wilson 95% 38.3–65.5); 0 stalls |

The head to head covers this switch and
[#9181's](9181-a-declined-put-reads-hand-room.md) together: lockstep, both seatings,
seeds 9174000–9174002, 9174010–9174012, 9174020–9174022 and 9174030–9174032 on two
tables.

| table | switches on won |
|---|---:|
| lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor | 13 / 24 |
| m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-eldrazi-incursion, m3c-creative-energy | 12 / 24 |

Of the 24 deals, 20 split, 3 went to the switches in both seatings and 1 against
them in both. The games show no regression and can't show a gain: both switches fire
rarely. The binary was built from the fixes before they were committed, so its tally
and report name the parent, `2dc9f18a5`. The Scryfall dump held only the cards of the
built-in decks.

## What it doesn't see

An effect that turns the legend rule off, which the view doesn't carry. Nor a deck
that wants its lands in the graveyard.
