# A hand row that discards its card to venture charges the card (#8338)

`Config.PriceHandVentureRows`, bot208, develop `7a5b0cf71` plus the branch,
2026-12-27 UTC, with the `work/s82-cards` dump (its 35 `reversible_card`
printings flattened, art-series rows and doubled `X // X` names dropped),
`GOMAXPROCS=4`.

Radiant Solar's "{W}, Discard this card: Venture into the dungeon and you gain 3
life" now declares `Ventures: 1`. A row activated from the hand has no
battlefield source, so before this change the activation took the flat
`ActivateBase` and nothing was charged for the card it discards. With two Plains
on turn 5 the bot discarded the 6-mana 3/6 for +0.50 over passing. With the
switch, the row is the venture at `PriceVentures`' room less the card's
discard-cost price (`discardsCost`, ADR 0126 §7). That is −1.67 in the same
spot, so the bot passes. A 0/1 with the same row still ventures, above the flat
price. `venture_hand_row_test.go` holds the three positions.

No arena deck plays Radiant Solar or any other venture card, so no game can show
the switch. A head to head against `heuristic-without:PriceHandVentureRows`
would be a mirror.

`boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`:
14 / 24, 58.3% (38.8–75.5%), Elo +58, 0 stalls. That is identical to develop
`7a5b0cf71` game for game: all 24 games have the same winner on the same turn.
The suite is 2756 / 2952 on both, with 0 new misses.

Not covered: the other hand rows that discard their card (channel, Magma Opus,
Sokenzan and the rest) still take the flat `ActivateBase`, with no charge for
the card. They're left for their own issue.
