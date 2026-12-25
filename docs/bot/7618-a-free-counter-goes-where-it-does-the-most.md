# A free counter goes where it does the most (#7618, S75)

Agitator Ant's two counters went on the first creature listed, a 1/1 Squirrel
over Mycoloth. Fight Rigging's went on the first too, because the "fight" in its
name read as removal. Any other trigger's counter went on the biggest body,
whatever its abilities did with counters. `Config.PriceCounterHosts`
(`counter_hosts.go`) prices each of the bot's creatures by what the counters add:

- the lasting growth, as `attach_host.go` prices an attachment's pump: power
  counts half on a creature blockers can stop and a quarter more on the commander,
  plus a quarter more on a lifelinker;
- `LethalBonus` when the growth makes this turn's attack kill;
- its own declared triggers: one firing of a `fires: counters_on_self` row
  (Exemplar of Light's draw, unless the log shows it spent this turn), and a token
  per counter for a row whose `tokens_counted` is `source_plus_one_counters`, over
  two turns for an upkeep's (Mycoloth);
- a tenth of its body, as a tiebreak.

The gain only ranks the bot's own creatures. An opponent's creature stays below
all of them, and an optional gift is taken or declined as before. Agitator Ant's
goad is not priced. An activated row's counters are not read here.
`BaselineConfig()` turns it off; `heuristic-without:PriceCounterHosts` seats
today's heuristic without it.
