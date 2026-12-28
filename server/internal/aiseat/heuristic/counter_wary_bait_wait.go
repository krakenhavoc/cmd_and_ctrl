package heuristic

// counter_wary_bait_wait.go is Config.CounterBaitCountsWait (#9592): a
// turn ADR 0246's wait test holds a key spell counts toward
// counterMaxWaits, whether the turn's mana goes to a bait or to nothing.
//
// counterWary counted a wait (noteCounterWait) only on its hold path.
// With the wait test holding the key spell and a cheaper cast on offer it
// returned that cast as "bait before X" first, and a bait that spent the
// key spell's mana left nothing to count: the key spell was not offered
// again that turn. Each turn with a bait to cast was a free wait, so the
// two-wait cap never came. In bot272's seed 2720104 mono-black-aristocrats
// held Living Death behind Grave Pact in round 9, Withering Torment in
// round 12 and Warren Soultrader in round 13, at 63–73% risk, and never
// cast it.
//
// With the switch on, the bait path counts the turn as the hold path
// does (once a turn), so on the third turn the key spell is cast whatever
// the risk. A bait cast while the key spell would not wait (the turn pays
// for both) is not a wait and is not counted. Off (the baseline and the
// arena's `heuristic-without:CounterBaitCountsWait`), only a hold counts.
