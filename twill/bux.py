#!/usr/bin/env python3
# Before one of the webs of go-sgb is typeset with gtwill, this program writes
# two .bux files into that web's directory.
#
#   python3 twill/bux.py web source...     (to be called in the web's directory)
#
# system.bux: For every go-sgb package that the web imports, the @$ lines of its
#   .aux file that belong to exported names (those that begin with a capital letter).
#   That's enough, because Go doesn't let us see any other names of another package.
#   We leave out labels and test functions, which nobody else can use, and aliases
#   like `Graph = gbgraph.Graph' in gbbasic, which would only hide the original
#   definition. If two imported packages define the same name in different ways (for
#   example, the method Next of gbflip and the field Next of gbgraph), we throw that
#   name away altogether. For gtwill doesn't know about types, and would say that
#   r.Next() is an *Arc; no citation at all is better than a wrong one.
#
# web.bux: The hints for this web in twill/hints.txt. They give meanings to names that
#   appear between vertical bars |...| in the commentary, although the code doesn't
#   define them. (Most of them are names from the C original.)
#
# Since gtwill reads system.bux first, then the web's own definitions, then web.bux, the
# web's own definitions override the imported ones, and the hints override both.
# Both files are generated, so they aren't committed.
import os
import re
import subprocess
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
HINTS = os.path.join(ROOT, 'twill', 'hints.txt')
SECTION = re.compile(r'@[ *\t\n]')


def die(msg):
    sys.exit('twill/bux.py: ' + msg)


def webdir(stem):
    for d in (stem, os.path.join('demos', stem), '.'):
        if os.path.exists(os.path.join(ROOT, d, stem + '.gw')):
            return os.path.join(ROOT, d)
    die("can't find the web %s" % stem)


def lines_by_section(path, out=None, n=None):
    """Return (section number, line) for every line of a web, counting also the
    sections of files that are included with @i."""
    if out is None:
        out, n = [], [0]
    for ln in open(path, encoding='utf-8'):
        if ln.startswith('@i '):
            inc = ln[3:].strip().strip('"')
            lines_by_section(os.path.join(os.path.dirname(path), inc), out, n)
            continue
        if SECTION.match(ln):
            n[0] += 1
        out.append((n[0], ln))
    return out


def title(stem):
    w = open(os.path.join(webdir(stem), stem + '.gw'), encoding='utf-8').read()
    m = re.search(r'\\def\\title\{((?:[^{}]|\{[^{}]*\})*)\}', w)
    return m.group(1) if m else stem


def aux_lines(stem):
    path = os.path.join(webdir(stem), stem + '.aux')
    if not os.path.exists(path):
        die("%s doesn't exist: make twill runs gtwill on every web first, to make the .aux files" % path)
    return [l.rstrip('\n') for l in open(path, encoding='utf-8') if l.startswith('@$')]


def system_bux(stem, srcs):
    pkgs = set()
    for s in srcs:
        pkgs |= set(re.findall(r'"github\.com/sjnam/go-sgb/(gb[a-z]+)"', open(s, encoding='utf-8').read()))
    pkgs.discard(stem)
    lines, prog = [], {}
    for p in sorted(pkgs):
        for l in aux_lines(p):
            name, loc = l.split(' ', 2)[:2]
            if not re.match(r'@\$[A-Z]', l) or re.match(r'@\$(Test|Benchmark|Example|Fuzz)', l):
                continue
            if l.endswith('\\twilllabel@>') or re.search(r'=\\PB\{\\ID\{gb[a-z]*\}\\mathord\{\.\}', l):
                continue
            where = re.sub(r'\}\d*$', '}', loc)
            prog[name] = where if prog.get(name, where) == where else None
            lines.append((name, l))
    return [l for name, l in lines if prog[name]]


def typeset(exprs):
    """Let gweave typeset pieces of Go text, and return what it says in \\PB{...}.
    The types that are defined in this repository get an @s, so that they are bold."""
    if not exprs:
        return []
    types = set()
    for d, _, fs in os.walk(ROOT):
        for f in fs:
            if f.endswith('.gw'):
                types |= set(re.findall(r'(?m)^\s*type\s+([A-Za-z_]\w*)',
                                        open(os.path.join(d, f), encoding='utf-8').read()))
    tmp = tempfile.mkdtemp()
    with open(os.path.join(tmp, 'x.gw'), 'w', encoding='utf-8') as f:
        f.write('@i %s/gbtypes.gw\n' % ROOT)
        f.writelines('@s %s int\n' % t for t in sorted(types))
        f.write('@* x.\n')
        f.writelines('|%s|\\par\n' % e for e in exprs)
    subprocess.run(['gweave', 'x.gw'], cwd=tmp, check=True, capture_output=True)
    tex = open(os.path.join(tmp, 'x.tex'), encoding='utf-8').read()
    out, i = [], 0
    while (i := tex.find('\\PB{', i)) >= 0:
        j, depth = i + 3, 0
        while True:
            depth += {'{': 1, '}': -1}.get(tex[j], 0)
            if depth == 0:
                break
            j += 1
        out.append(tex[i:j + 1])
        i = j + 1
    if len(out) != len(exprs):
        die('gweave was given %d expressions but made %d \\PB groups' % (len(exprs), len(out)))
    return out


def hints_for(stem):
    rows, cur = [], None
    for ln in open(HINTS, encoding='utf-8'):
        ln = ln.strip()
        if not ln or ln.startswith("#"):
            continue
        if ln.startswith('== '):
            cur = ln[3:].strip()
        elif cur == stem:
            rows.append(ln.split(None, 2))
    return rows


def in_bars(name, line):
    """Does the name appear as a word between bars (possibly in a comment)?"""
    pat = re.compile(r'(?<![\w])' + re.escape(name) + r'(?![\w])')
    return any(pat.search(span) for span in line.split('|')[1::2])


def location(stem, name, loc, secs):
    """Put the place of a hint into gtwill's format; hints.txt explains the rules."""
    if loc.startswith('"'):
        return loc
    other, _, num = loc.partition('§')
    web = other or stem
    ss = secs if web == stem else lines_by_section(os.path.join(webdir(web), web + '.gw'))
    hits = [n for n, l in ss if n > 0 and in_bars(name, l)]
    if not hits:
        die('%s: %s does not appear between bars in %s' % (stem, name, web))
    if num and int(num) not in hits:
        die('%s: %s does not appear in %s §%s (but in sections %s)' % (stem, name, web, num, hits))
    return '{%s}%s' % (title(web), num or hits[0])


def hint_bux(stem, srcs):
    secs = []
    for s in srcs:
        if s.endswith('.gw'):
            secs = lines_by_section(s)
    rows = hints_for(stem)
    exprs = [m[1:] for _, _, m in rows if m[0] in '=:']
    pbs = iter(typeset(exprs))
    out = []
    for name, loc, mean in rows:
        if mean.startswith('aux:'):
            got = [l for l in aux_lines(mean[4:]) if l.startswith('@$%s ' % name)]
            if not got:
                die('%s: %s.aux has no %s' % (stem, mean[4:], name))
            out.append(got[0])
            continue
        tex = '\\zip' if mean == '-' else ('=' if mean[0] == '=' else '') + next(pbs)
        out.append('@$%s %s %s@>' % (name, location(stem, name, loc, secs), tex))
    return out


def main():
    if len(sys.argv) < 3:
        die('usage: bux.py web source...')
    stem, srcs = sys.argv[1], sys.argv[2:]
    head = '%% Made by twill/bux.py. To change it, change %s.\n'
    with open('system.bux', 'w', encoding='utf-8') as f:
        f.write(head % 'the .gw files of the packages that this web imports')
        f.writelines(l + '\n' for l in system_bux(stem, srcs))
    with open(stem + '.bux', 'w', encoding='utf-8') as f:
        f.write(head % 'twill/hints.txt')
        f.writelines(l + '\n' for l in hint_bux(stem, srcs))


main()
