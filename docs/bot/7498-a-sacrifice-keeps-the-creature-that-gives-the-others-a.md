# A sacrifice keeps the creature that gives the others a keyword (#7498, S75)

Told to sacrifice a creature, the bot gave up Ainok Bond-Kin over a vanilla
2/2, and its 6/11 Treebeard lost first strike. With
`Config.SacrificeKeepsGrants` (`sacrifice_grant.go`) giving up the bot's own
permanent costs what each creature that stays is worth less without the
keywords it gives, read from the view's `keyword_grants`
([ADR 0242](../decisions/0242-what-a-lords-anthem-reaches.md), amended), unless
another permanent that stays gives the same one. An edict asked as a
`choose_cards` prompt charges the permanent's anthems too, which #7401 counted
on a `sacrifice_choice` only. `BaselineConfig()` turns it off;
`heuristic-sacgrantblind` seats today's heuristic without it.
