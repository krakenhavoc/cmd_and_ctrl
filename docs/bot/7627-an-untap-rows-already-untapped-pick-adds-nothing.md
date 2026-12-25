# An untap row's already-untapped pick adds nothing (#7627, S75)

`Config.UntapPicksSkipUntapped` (on, `untap_up_to.go`) covers the rows
`IdleUntapPicks` leaves out: planeswalker untaps of "up to N" targets,
where the loyalty is still worth having with no pick (Tezzeret the
Seeker's +1, Tyvar, Jubilant Brawler's +1, Teferi, Temporal Archmage's −1,
Teferi, Timebender's +2, Kiora, Master of the Depths' +1, Nissa, Genesis
Mage's +2). Each row declares `untaps_targets` on the card, and a pick
that is already untapped is dropped before the targets are priced, so a
tapped pick wins and an untapped one is priced as no pick. Off, each
untapped pick of the bot's own added `OwnPermanentTarget`, and bot68 and
data69 counted 83 of 92 walker untaps that untapped only untapped
permanents. `heuristic-without:UntapPicksSkipUntapped` seats today's
heuristic without it.
