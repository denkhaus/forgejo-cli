#!/usr/bin/env python3
"""Unify cobra Name/ArgsUsage fields per ADR 0002 (revised):
  - subcommand Names (cli.Command)  -> constants.<Pascal>
  - flag Names (cli.*Flag)          -> literal
  - ArgsUsage                        -> literal
Edits files in place. Use --dry-run to preview. Run, then gofmt+build+lint.
"""
import os, re, sys

DRY = '--dry-run' in sys.argv

def pascal(s):
    return ''.join(w.capitalize() for w in re.split(r'[^A-Za-z0-9]+', s) if w)

def parse_consts(path):
    try: txt = open(path).read()
    except FileNotFoundError: return {}
    return {m.group(1): m.group(2) for m in re.finditer(r'\b([A-Z][A-Za-z0-9]*)\s*=\s*"([^"]*)"', txt)}

CONST_SRC = ['internal/constants/idents.go','internal/constants/commands.go','internal/constants/state.go']
constants_all = {}
for cf in CONST_SRC: constants_all.update(parse_consts(cf))
output_fields = parse_consts('internal/output/fields.go')

cmd_files = []
for root,_,files in os.walk('commands'):
    for f in files:
        if f.endswith('.go') and not f.endswith('_test.go'):
            cmd_files.append(os.path.join(root,f))
local_consts = {p: parse_consts(p) for p in cmd_files}
# Per-package union of consts (consts in args.go are visible package-wide).
pkg_consts = {}
for p in cmd_files:
    d = os.path.dirname(p)
    pkg_consts.setdefault(d, {})
    pkg_consts[d].update(local_consts[p])

def scan(path):
    txt=open(path).read()
    i=0;n=len(txt);line=1;stack=[];depth=0
    in_str=None;in_back=False;in_lc=False;in_bc=False; sites=[]
    while i<n:
        c=txt[i]
        if c=='\n': line+=1;in_lc=False;i+=1;continue
        if in_lc: i+=1;continue
        if in_bc:
            if c=='*' and i+1<n and txt[i+1]=='/': in_bc=False;i+=2;continue
            i+=1;continue
        if in_back:
            if c=='`': in_back=False
            i+=1;continue
        if in_str:
            if c=='\\': i+=2;continue
            if c=='"': in_str=None
            i+=1;continue
        if c=='/' and i+1<n and txt[i+1]=='/': in_lc=True;i+=2;continue
        if c=='/' and i+1<n and txt[i+1]=='*': in_bc=True;i+=2;continue
        if c=='`': in_back=True;i+=1;continue
        if c=='"': in_str='"';i+=1;continue
        if c=='{':
            m=re.search(r'cli\.([A-Za-z]+)\s*$', txt[max(0,i-40):i])
            depth+=1;stack.append((m.group(1) if m else None,depth));i+=1;continue
        if c=='}':
            if stack and stack[-1][1]==depth: stack.pop()
            depth-=1;i+=1;continue
        if c in ('N','A'):
            matched_kw=False
            for kw in ('Name:','ArgsUsage:'):
                if txt[i:i+len(kw)]==kw:
                    i+=len(kw); matched_kw=True
                    j=i
                    while j<n and txt[j] in ' \t': j+=1
                    enc=stack[-1][0] if stack else None
                    if j<n and txt[j]=='"':
                        mm=re.match(r'"([^"]*)"',txt[j:])
                        if mm: sites.append((line,kw.rstrip(':'),enc,'LITERAL',mm.group(1)))
                    else:
                        mm=re.match(r'([A-Za-z_.][A-Za-z0-9_.]*)',txt[j:])
                        if mm: sites.append((line,kw.rstrip(':'),enc,'CONST',mm.group(1)))
                    break
            if matched_kw: continue
            i+=1; continue
        i+=1
    return sites

def value_of(p, token):
    base=token.split('.')[-1]
    if token.startswith(('constants.','output.','shared.')):
        return constants_all.get(base) or output_fields.get(base)
    return pkg_consts[os.path.dirname(p)].get(base)

# value -> existing constant name (prefer reusing constants.*)
val_to_existing = {}
for k,v in constants_all.items():
    if k in ('StateOpen','StateClosed'): continue
    val_to_existing.setdefault(v, k)

# Pass 1: vocab for subcommand names.
vocab = {}  # pascal -> value
def canon(value):
    if value in val_to_existing:
        return val_to_existing[value]
    p = pascal(value)
    if p in vocab and vocab[p]!=value:
        p = p + '_'
    vocab[p] = value
    return p

new_consts_needed = {}  # pascal -> value (only the NEW ones to add to commands.go)
def reg_subcmd(value):
    if value in val_to_existing:
        return val_to_existing[value]
    p = pascal(value)
    if p not in constants_all and p not in new_consts_needed:
        new_consts_needed[p] = value
    elif p in new_consts_needed and new_consts_needed[p]!=value:
        p2 = p + '_'; new_consts_needed[p2] = value; return p2
    return p

# First gather all subcommand values
all_sites = {p: scan(p) for p in cmd_files}
for p in cmd_files:
    for (ln,fld,enc,form,val) in all_sites[p]:
        if fld!='Name' or enc!='Command': continue
        if form=='LITERAL':
            reg_subcmd(val)
        elif form=='CONST':
            base=val.split('.')[-1]
            if base in constants_all: continue
            v = pkg_consts[os.path.dirname(p)].get(base)
            if v: reg_subcmd(v)

def subcmd_const_for(form, val, p):
    """Return the constants.<Name> to use for a Command-Name site."""
    if form=='CONST':
        base=val.split('.')[-1]
        if base in constants_all:
            return 'constants.'+base
    v = val if form=='LITERAL' else pkg_consts[os.path.dirname(p)].get(val.split('.')[-1], val)
    name = reg_subcmd(v)
    return 'constants.'+name

# Pass 2: per-file edits.
plan = {}
for p in cmd_files:
    lines = open(p).read().splitlines(keepends=True)
    edits = {}
    for (ln,fld,enc,form,val) in all_sites[p]:
        idx=ln-1
        if idx>=len(lines): continue
        old=lines[idx]; new=old; is_flag = enc is not None and enc!='Command'
        if fld=='ArgsUsage' and form=='CONST':
            v=value_of(p,val)
            if v is None: continue
            new=old.replace(val, '"'+v+'"', 1)
        elif fld=='Name' and is_flag and form=='CONST':
            v=value_of(p,val)
            if v is None: continue
            new=old.replace(val, '"'+v+'"', 1)
        elif fld=='Name' and enc=='Command' and form=='LITERAL':
            repl=subcmd_const_for(form,val,p)
            new=old.replace('"'+val+'"', repl, 1)
        elif fld=='Name' and enc=='Command' and form=='CONST':
            base=val.split('.')[-1]
            if val.startswith('constants.'): continue
            repl=subcmd_const_for(form,val,p)
            new=re.sub(r'\b'+re.escape(base)+r'\b', repl, old, count=1)
        if new!=old: edits[idx]=new
    if edits: plan[p]=edits

total = sum(len(e) for e in plan.values())
print(f"=== PLAN: {total} line edits across {len(plan)} files; {len(new_consts_needed)} new constants to add ===")
print(f"new constants: {sorted(new_consts_needed)}")

if DRY:
    shown=0
    for p in sorted(plan):
        lines=open(p).read().splitlines(keepends=True)
        for idx in sorted(plan[p])[:3]:
            print(f"  {p}:{idx+1}")
            print(f"    - {lines[idx].rstrip()}")
            print(f"    + {plan[p][idx].rstrip()}")
            shown+=1
        if shown>=30: break
    sys.exit(0)

# APPLY
for p in plan:
    lines=open(p).read().splitlines(keepends=True)
    for idx in sorted(plan[p], reverse=True):
        lines[idx]=plan[p][idx]
    open(p,'w').write(''.join(lines))
print("applied Name/ArgsUsage edits.")

# Write merged commands.go (existing command-namespace consts + new subcommand names).
existing_cmd = parse_consts('internal/constants/commands.go')
merged = dict(existing_cmd); merged.update(new_consts_needed)
out = ['package constants', '',
       '// Command and subcommand name constants — the CLI command surface.',
       '// Subcommand Names (cli.Command) reference these; flag Names and ArgsUsage',
       '// stay as literals. See ADR 0002 (revised).',
       'const (']
for name in sorted(merged):
    out.append(f'\t{name} = "{merged[name]}"')
out.append(')')
out.append('')
open('internal/constants/commands.go','w').write('\n'.join(out))
print(f"wrote commands.go with {len(merged)} constants.")
