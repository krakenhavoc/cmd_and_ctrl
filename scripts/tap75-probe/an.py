import json,sys,glob,collections
S='/tmp/claude-0/-home-user-cmd-and-ctrl/cc0dd003-0ee5-5354-b374-7291950b7354/scratchpad/r/'
tot=collections.Counter(); recs=[]
for d in sorted(glob.glob(S+'*/out.jsonl')):
    n=d.split('/')[-2]
    for l in open(d):
        r=json.loads(l)
        if r.get('a'): tot[n]+=1
        if 'chosen' in r: r['t']=n; recs.append(r)
print('payments',dict(tot))
for r in recs:
    c,b=r['chosen'],r['better']
    ax=[k for k in ('Life','Sacs','Cards','Energy','Keep') if b[k]<c[k]]
    if b['Left']>c['Left']: ax.append('Left')
    if b['Held']!=c['Held']: ax.append('Held')
    r['ax']=ax
    if ax==['Keep'] and 'all' not in sys.argv: continue
    print(f"[{r['t']} g{r['seq']} r{r['turn']} {r['step']}] {r['kind']} {r['card']} {r['cost']} X={r['x']} axes={ax}")
    print('   chosen',c['Used'],{k:c[k] for k in ('Life','Sacs','Keep','Left','Held')})
    print('   better',b['Used'],{k:b[k] for k in ('Life','Sacs','Keep','Left','Held')})
    print('   board',r['board']); print('   hand',r['hand'])
print(collections.Counter(tuple(r['ax']) for r in recs))
