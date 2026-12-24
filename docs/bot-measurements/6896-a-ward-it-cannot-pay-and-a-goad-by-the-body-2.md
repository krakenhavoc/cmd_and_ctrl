# A ward it cannot pay, and a goad by the body (#6896, S75)

`Config.PriceUnpaidWard` (`ward_targets.go`). Found by #3615's round-11
judged study (`judged-9e8d50de-1102-s3`): Nelly Borca's suspect went at
Watcher of Hours (ward {3}) with every land tapped. Ward counters the
ability unless its cost is paid (CR 702.21a), so a pick of an opponent's
permanent whose ward the bot cannot pay now (mana against its untapped
sources and pool, "Pay N life" against its life, a discard against its
hand) is priced as no pick. A cost the reader does not know is taken as
payable. With the Watcher out the bot then took a summoning-sick 1/3, since
a suspect or goad was priced as removal (a tapped creature discounted, a
commander "coming back"); a suspect or goad is now priced by the whole
untapped body it turns away, so it goes at Morska, heuristic0's commander.
The switch also passes `judged-43361acf-1072-s0` (Rhino Warrior, filed
under #6724).
