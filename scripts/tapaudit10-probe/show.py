import json,sys,glob,os
d=sys.argv[1]
tot=0;x=0;recs=[]
for f in sorted(glob.glob(d+'/t*.jsonl'), key=lambda p:int(os.path.basename(p)[1:-6])):
    t=int(os.path.basename(f)[1:-6])
    for l in open(f):
        r=json.loads(l)
        if 'a' in r: tot+=1
        elif 'x' in r: x+=1
        else:
            r['seed']=41000+100*t+r['seq']; recs.append(r)
print('audited',tot,'xskipped',x,'worse',len(recs),'per100 %.2f'%(100*len(recs)/max(tot,1)))
for r in recs:
    c=r['chosen'];b=r['better']
    diff=[k for k in ('Life','Sacs','Cards','Energy','Keep','Left') if c[k]!=b[k]]
    if c['Held']!=b['Held']: diff.append('Held')
    print(r['seed'],'t%d'%r['turn'],r['card'],r['cost'],'| why',{k:(c[k],b[k]) for k in diff},'| locks',r['locks'])
    print('    chosen',c['Used'],'pool',c['Pool']); print('    better',b['Used'],'pool',b['Pool'])
    if '-v' in sys.argv: print('    board',r['board']); print('    hand',r['hand'])
