# #9050: a Curse that declares its Aura purpose keeps the lasting-seat price

bot245, from the table-politics audit (S75). Switch:
`Config.DeclaredCursePicksLastingSeat` (on). `heuristic-without:DeclaredCursePicksLastingSeat`
is develop's behaviour.

## What changed

#8289's `CursePicksLastingSeat` prices an Aura cast at a player by the seat that
keeps it. A Curse that declares `Purpose.Aura = harm` (Curse of the Pierced Heart,
Curse of Death's Hold, Curse of Oblivion, Tenuous Truce) went through the
`PriceAuraPurpose` branch afterwards. That branch replaced the price with
`auraTargetsValue`, which priced the player as damage again, so the Curse went back
on the seat closest to dying. `auraTargetsValue` now prices a player pick with
`cursedSeatValue`, as `auraHostValue` already did.

The window that found it: seed 8030020, turn 41, seat 3 cast Tenuous Truce on a
seat at 8 life (6.00) over the 57-life table leader (3.00). On the logged input with
the switch on, it's 3.00 at the leader and 1.68 at the seat on 8.

## Head to head

`boteval strength --tables precon --seeds 4 --current heuristic --baseline
heuristic-without:DeclaredCursePicksLastingSeat`, develop `69c4e9428`: six precon
tables × deals 1000–1003 × both seatings = 48 games, lockstep, turn budget 60.

| | games | with / without | share (Wilson 95%) | Elo |
|---|---:|---|---|---|
| all six tables | 48 | 24 / 24 | 50.0% (36.4–63.6%) | +0 (−97 to +97) |

Every table split 4 / 4 and there were 0 stalls. The strength suite scored 2766
of 2958, with 0 new misses.

## Against the pin

`boteval strength --tables precon --seeds 4`, heuristic against `heuristic-pinned`
(`7f9090ce8b6f`), the same 48 deals: 36 of 48, 75.0% (61.2–85.1%), Elo +191
(+79 to +302), 0 stalls. That's develop's own figure on these deals (#8030's
strength run, 36 of 48). The suite scored 2766 of 2958 against the pin's 909, with
0 new misses in any area.

## Pressure

focus1's setup (#8030): four heuristic seats, three lineups × four shifts × four
rotated games, seeds `8030000 + 100·lineup + 10·shift + game`, lockstep, `--rotate`,
`--block-grace 0`, 40 life, turn budget 40, `GOMAXPROCS=1`, the `work/s82-cards`
dump with its `reversible_card` printings flattened. All four seats used the same
policy in each run.

| run | four-alive dogpiles | leader ≥ 2× second: Score / harm / life-loss share | games changed | same winner |
|---|---|---|---:|---:|
| without | 1 / 132 | 54% / 26% / 15% | — | — |
| with | 1 / 132 | 54% / 26% / 15% | 2 of 48 (8030020, 8030032) | 48 of 48 |

In both changed games, Tenuous Truce went on the eventual winner, where develop put
it on the seat closest to dying. That winner won sooner, in 12 turns instead of 14
and 11 instead of 14. Truce draws its enchanted player a card each round, so the
Curse price's leader premium is wrong for it. That's #9072, and it's wrong on
develop too, whenever no seat is low.

## What the games can't show

The precon tables hold one Curse of Opulence (no declared purpose) and two Tenuous
Truces. None of the declared harm Curses this fixes is in an arena deck, so the
games can't measure them. The unit test pins the price: the declared Curse is
priced as the undeclared one, seat for seat.
