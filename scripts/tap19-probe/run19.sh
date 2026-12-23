#!/bin/bash
# tap19: ta19k Commander tables, ta19k + precon tables, ta19c cube tables (probe only).
S=${S:?}; cd /home/user/audit19
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-base}; mkdir -p $S/$TAG/snaps; : > $S/$TAG/tables.txt
K=($(grep -o '"ta19k-[^"]*"' server/internal/botarena/zz_ta19_decks.go | sort -u | tr -d '"' | sort))
C=($(grep -o '"ta19c-[^"]*"' server/internal/botarena/zz_ta19_decks.go | sort -u | tr -d '"' | sort))
P=($(ls server/internal/botarena/precondeck_*.go | sed 's/.*precondeck_//;s/\.go//;s/_/-/g' | sort))
G=${G:-12}; jobs=()
for t in $(seq 0 7); do
  d="${K[$t]},${K[$(((t+3)%16))]},${K[$(((t+9)%16))]},${K[$(((t+13)%16))]}"
  echo "a $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3600 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/a$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games $G --seed $((93000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/a$t.md 2>&1")
done
for t in $(seq 0 3); do
  d="${K[$((t+8))]},${P[$(((7*t+3)%24))]},${K[$((t+12))]},${P[$(((7*t+16)%24))]}"
  echo "m $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3600 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/m$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games $G --seed $((94000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/m$t.md 2>&1")
done
for t in $(seq 0 3); do
  d="${C[$t]},${C[$((t+4))]},${C[$(((t+1)%4))]},${C[$((((t+2)%4)+4))]}"
  echo "c $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3600 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/c$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games $G --seed $((95000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/c$t.md 2>&1")
done
printf '%s\n' "${jobs[@]}" | xargs -P ${PAR:-4} -I{} bash -c '{}'
echo ALLDONE
