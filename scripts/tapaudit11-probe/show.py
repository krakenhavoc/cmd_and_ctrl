import json,sys,glob,os,re
d=sys.argv[1]
tot={'k':0,'c':0};recs=[]
for f in glob.glob(d+'/[kc]*.jsonl'):
    b=os.path.basename(f); kind=b[0]; t=int(b[1:-6])
    base=(45000 if kind=='k' else 46000)+100*t
    for l in open(f):
        r=json.loads(l)
        if 'a' in r: tot[kind]+=1
        elif 'x' in r: pass
        else: r['seed']=base+r['seq']; r['kind']=kind; recs.append(r)
recs.sort(key=lambda r:(r['kind'],r['seed'],r['turn']))
for k in 'kc':
    n=sum(1 for r in recs if r['kind']==k); print(k,'audited',tot[k],'worse',n,'per100 %.3f'%(100*n/max(tot[k],1)))
for r in recs:
    c=r['chosen'];b=r['better']
    diff=[k for k in ('Life','Sacs','Cards','Energy','Keep','Left') if c[k]!=b[k]]
    if c['Held']!=b['Held']: diff.append('Held')
    print(r['kind'],r['seed'],'t%d'%r['turn'],r['card'],r['cost'],'| why',{k:(c[k],b[k]) for k in diff},'| locks',r['locks'],'| snap',r.get('snap',''))
    print('    chosen',c['Used'],'pool',c['Pool']); print('    better',b['Used'],'pool',b['Pool'])
    if '-v' in sys.argv: print('    board',r['board']); print('    hand',r['hand'])
