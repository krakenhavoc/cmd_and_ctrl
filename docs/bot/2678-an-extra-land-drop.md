# An extra land drop (#2678)

`purpose.extra_land_drops` is declared on every card with the engine's
`AdditionalLandPlays` (Oracle of Mul Daya, Exploration, Dryad of the
Ilysian Grove, Azusa, …), and on Explore for its one-turn drop. With
`PriceExtraLandDrops` on, a cast adds one land this turn for each drop
the bot has a land in hand for and could not otherwise play (its turn,
lands in hand beyond the drops left), at `ManaSource` plus the ramp
premium, and, for a permanent, `ExtraLandDropRecurring` (0.50) per drop
while the bot has fewer than `RampWantCap` sources.
