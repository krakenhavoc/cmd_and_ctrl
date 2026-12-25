# When it plans

It plans only in its own first or second main phase, with an empty stack
(§1). A land drop on offer comes first. While a land is the best move,
the bot plays it and plans the rest in the next window. Every other
window is decided one move at a time, as before.

A plan is rebuilt in every window from what the bot can see. After the
Signet resolves, the next window plans again with the Signet on the
battlefield. If a draw finds something better, the new plan uses it.
The bot keeps only two pieces of plan state between windows, both
described below: the plan it chose this phase, for an opponent's tax,
and the instants it held this turn.
