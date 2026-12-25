# An untap paid for a permanent already untapped (#7425, S75)

`Config.IdleUntapPayments` (on, `untap_payment.go`) declines a "you may
pay … to untap it?" of the bot's own permanent while that permanent is
already untapped: Mana Vault's upkeep {4}, Brass Man's {1}, Jasconian
Isle's and Island Fish Jasconius's. The payment buys nothing, and
tapaudit18 saw the bot pay the Vault's {4} with the Vault untapped in 6
upkeeps of 64 games, tapping four lands or rocks before its main phase.
A tapped source is answered as before, and players keep the prompt.
`heuristic-payuntapped` seats today's heuristic without the rule.
