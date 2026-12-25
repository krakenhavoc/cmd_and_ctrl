# A creature cast into the bot's own entering damage (#7461, S75)

`Config.DoomedCastBodies` (`doomed_cast_body.go`). A nontoken creature the
bot casts while its own permanents deal damage to each creature entering
under its control (Marauding Raptor's declared `entering_damage`, 2; two
Raptors 4) dies as it enters when that damage reaches its toughness. Its
toughness counts its declared +1/+1 and -1/-1 entry counters and, as an
upper bound, every positive toughness anthem on the battlefield; an
indestructible creature or one with protection is spared. Such a cast is
priced without its lasting body (`purposeSet.doomedBody`:
`resolvedValueFor` prices no body), and without the yields a permanent
that stays brings (landfall payoffs, engine rows, a damage amplifier).
Its enters effect, its commander bonus and its targets keep their price.
It is #7183's `doomedTokenBody` for a creature spell.

In #3615 judged44 (`judged-d1c33589-1332-s3`) the bot cast Malcolm,
Keen-Eyed Navigator (2/2) and then Benthic Biomancer (1/1) into its own
Raptor, and both died, while Pitiless Plunderer (1/4) and Seafloor Oracle
(2/3) were castable. `BaselineConfig()` turns it off, and
`heuristic-doomedcastbody` seats today's heuristic without it.
