# The initiative a spell or an activated row takes is priced with it (#8338)

`Config.PriceInitiativeRows` against `heuristic-without:PriceInitiativeRows`,
bot145, develop `f517d34bb` (roll-up 102) plus the branch, 2026-12-26 UTC.

#8332 priced the 18 "When this enters, you take the initiative" rows. Four cards
take it elsewhere and declared nothing:

| card | where it takes the initiative | declared on | priced by |
|---|---|---|---|
| Loot Dispute | its enters row, with a Treasure | the enters row | `crown_cast.go`'s `crownCastValue` (`PriceInitiativeCasts`) |
| From the Catacombs | the spell's text, after its reanimation | the card | `initiative_rows.go`'s `initiativeSpellValue` |
| Explore the Underdark | the spell's text, after its search | the card | `initiative_rows.go`'s `initiativeSpellValue` |
| Dungeoneer's Pack | its `{2}, {T}`, sacrifice row | the activated row | `initiative_rows.go`'s `initiativeTakeValue`, in place of `ActivateBase` |

Each is worth `CrownCards` cards while the bot doesn't hold the initiative and
nothing while it does, as #8332 prices the enters row. The venture into Undercity
that taking it causes (CR 726.5) is left unpriced, as #8332 left it.

`boteval strength --no-suite --current heuristic --baseline
heuristic-without:PriceInitiativeRows --seeds 4 --seed 14510000 --tables curated`:
two chairs of each, every deal in both seatings, lockstep, rotation, with the
`work/s82-cards` dump and its 35 `reversible_card` printings flattened.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| curated | 24 | 12, 50.0% | 31.4–68.6 | 0 / 0 | 12 |

0 stalls, 0 draws. Every deal split: no arena deck plays these four cards.
`initiative_rows_test.go`'s positions are the evidence. With nobody holding the
initiative, or an opponent holding it, Explore the Underdark is cast over a vanilla
3/3 for four; with the switch off the 3/3 wins. Once the bot holds the initiative
the 3/3 wins. Dungeoneer's Pack's row is worth the crown in place of
`ActivateBase`, and the same as before to the holder.
`TestInitiativeOutsideWhenThisEntersDeclareIt` holds the four declarations.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: 15 / 24, 62.5%
(42.7–78.8), Elo +89, pairs 4 / 1, 7 split, identical to develop game for game
(24 of 24). The suite is 2688 / 2893 on both, with 0 new misses.
