# A copy payment with nothing worth copying (#7532, S75)

Aurora Shifter's "you may pay {E}{E}. When you do, this creature becomes a copy
of another target creature you control" asks for the payment before the
reflexive trigger's target. The bot paid whatever it could copy. In judged48
(seeds 7585104 and 7585105) Satya, Aetherflux Genius, its legendary commander,
was the only other creature, so the Shifter became a second Satya and the
legend rule (CR 704.5j) took one. In the second game the Shifter was already
a copy of Aetherstorm Roc. With `Config.CopyPaymentReadsTargets`
(`become_copy_payment.go`), a may-pay of the bot's own whose question reads
"to copy another creature you control" is declined when no other creature it
controls makes a better body than the source has now. A candidate is priced as
#7315's pick prices it (`copyBody`), and a legendary one, or one that copies as
a 0/0, counts as nothing. `BaselineConfig()` turns it off;
`heuristic-copypaysblind` seats today's heuristic without it.
