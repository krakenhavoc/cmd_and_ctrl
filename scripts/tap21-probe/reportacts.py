import json,sys,glob,os,collections
d=sys.argv[1]
cnt=collections.Counter(); recs=[]; fails=0; games=set()
for f in sorted(glob.glob(d+'/[am]*.jsonl')):
    t=int(os.path.basename(f)[1:-6])
    for l in open(f):
        r=json.loads(l)
        if 'a' in r:
            k=r['kind'].split(':')[0]
            if r['n']==0: continue
            cnt[(k,r['inst'])]+=1; games.add((t,r['seq']))
        elif 'f' in r: fails+=1
        elif 'l' in r: cnt['locked-skip']+=1
        else:
            r['seed']=(7520000 if os.path.basename(f)[0]=='a' else 7521000)+100*t+r['seq']; recs.append(r)
tot=sum(v for k,v in cnt.items() if k!='locked-skip')
print('games',len(games),'payments with a tap',tot,'fails',fails)
for k,v in sorted(cnt.items(),key=str): print('  ',k,v)
cnt_locked=cnt.pop('locked-skip',0); print('bot-locked casts skipped',cnt_locked)
nonc=sum(v for (k,i),v in cnt.items() if not (k=='cast' and not i))
wc=[r for r in recs if not (r['kind']=='cast' and not r['inst'])]
print('worse',len(recs),'per100 %.2f'%(100*len(recs)/max(tot,1)),'| outside sorcery-speed non-X casts:',len(wc),'of',nonc,'per100 %.2f'%(100*len(wc)/max(nonc,1)))
for r in recs:
    c=r['chosen'];b=r['better']
    diff=[k for k in ('Life','Sacs','Cards','Energy','Keep','Left') if c[k]!=b[k]]
    if c['Held']!=b['Held']: diff.append('Held')
    print(r['seed'],'t%d'%r['turn'],r['kind'],'inst' if r['inst'] else '',r['step'],r['card'],r['cost'],'x=%d'%r['x'],'| why',{k:(c[k],b[k]) for k in diff},'| locks',r['locks'])
    print('    chosen',c['Used'],'pool',c['Pool'],'pool0',r['pool0']); print('    better',b['Used'],'pool',b['Pool'])
    if '-v' in sys.argv: print('    board',r['board']); print('    hand',r['hand'])
