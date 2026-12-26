# An untap that grows an artifact creature (#7627, S75)

`Config.UntapRowsNeedEffect` (on, `untap_up_to.go`) extends
`UntapPicksSkipUntapped` to Tezzeret, Cruel Captain's "0: Untap target
artifact or creature. If it's an artifact creature, put a +1/+1 counter on
it." The row declares `untaps_targets` and `untap_grows_artifact_creature`
on the card. An untapped artifact creature keeps its pick, since it gains the
counter; any other untapped pick is dropped. When every pick a move names is
dropped and the row adds no loyalty, the activation does nothing, and it is
priced below passing. Off, the row keeps the flat activation price whatever it
names: data69 saw it untap an untapped, non-artifact Atraxa in 37 of 40
activations, once over its own −3 tutor at the same price.
`heuristic-without:UntapRowsNeedEffect` seats today's heuristic without it.
