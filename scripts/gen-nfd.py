# Generates go/ops/nfd_table.go (NFD comparison key for link resolution) from
# Python's unicodedata: python3 -I scripts/gen-nfd.py > go/ops/nfd_table.go
import unicodedata, sys
print(unicodedata.unidata_version, file=sys.stderr)
dec = {}
ccc = {}
for cp in range(0x110000):
    if 0xAC00 <= cp <= 0xD7A3: continue  # Hangul: algorithmic
    if 0xD800 <= cp <= 0xDFFF: continue
    c = chr(cp)
    d = unicodedata.normalize('NFD', c)
    if d != c:
        dec[cp] = d
    k = unicodedata.combining(c)
    if k: ccc[cp] = k
out = []
out.append("// Code generated from Python unicodedata %s; DO NOT EDIT.\n" % unicodedata.unidata_version)
out.append("// Canonical decompositions (full, already recursive) and canonical\n// combining classes: enough for an NFD comparison key without x/text.\n\npackage ops\n\n")
# pack decomps: string of records cp(as rune) followed by its NFD, separated by \x00
def esc(s):
    r = []
    for ch in s:
        o = ord(ch)
        if o < 0x20 or o in (0x22, 0x5c) or 0xD800 <= o <= 0xDFFF or o == 0x7f or (0x80 <= o < 0xA0) or unicodedata.category(ch) in ('Mn','Mc','Me','Cf','Zs','Zl','Zp','Co','Cn'):
            r.append('\\U%08x' % o if o > 0xffff else '\\u%04x' % o)
        else:
            r.append(ch)
    return ''.join(r)
recs = []
for cp in sorted(dec):
    recs.append(esc(chr(cp) + dec[cp]) + '\\x00')
out.append("// nfdData: each record is a rune followed by its NFD, ending in NUL.\nconst nfdData = \"\" +\n")
line = ''
lines = []
for r in recs:
    if len(line) + len(r) > 90:
        lines.append(line); line = ''
    line += r
lines.append(line)
out.append(' +\n'.join('\t"%s"' % l for l in lines) + '\n\n')
# ccc: ranges cp:class packed
items = sorted(ccc.items())
ranges = []
for cp, k in items:
    if ranges and ranges[-1][1] == cp - 1 and ranges[-1][2] == k:
        ranges[-1][1] = cp
    else:
        ranges.append([cp, cp, k])
out.append("// cccRanges: {lo, hi, class}, sorted.\nvar cccRanges = [...][3]int32{\n")
row = []
for lo, hi, k in ranges:
    row.append('{0x%x, 0x%x, %d}' % (lo, hi, k))
    if len(row) == 6:
        out.append('\t' + ', '.join(row) + ',\n'); row = []
if row: out.append('\t' + ', '.join(row) + ',\n')
out.append('}\n')
sys.stdout.write(''.join(out))
print(len(dec), len(ranges), file=sys.stderr)
