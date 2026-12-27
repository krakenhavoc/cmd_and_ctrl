# A spell mode that ventures is priced at its room (#8338)

`Config.PriceModeVentures`, bot201, develop `46216f990` (roll-up 121) plus the
branch, 2026-12-26 UTC, with the `work/s82-cards` dump and its 35
`reversible_card` printings flattened, `GOMAXPROCS=1`.

No arena deck plays You Find a Cursed Idol or any other venture card, so no game
can show the switch. `mode_ventures_test.go`'s positions are the evidence.

`boteval strength --tables curated --seeds 4 --parallel 1` against the pin
`7f9090ce8b6f`: 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 4 / 8 split, 0 stalls.
That is identical to develop `46216f990` game for game (24 of 24: the same winner
on the same turn). The suite is 2742 / 2938 against develop's 2741, with 0 new
misses. The extra pass is `judged-048b60bb-1594-s3`, which develop misses with no
ledger file and which passes on bot201-1 too.
