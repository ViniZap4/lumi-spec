#!/usr/bin/env node
// Reference executor for vectors/crdt (level "crdt") on yjs 13.6.
//
// This recovers the role of the `wave1/vectors.mjs` script cited by
// docs/CRDT-CLIENT-PROTOCOL.md §9, which was never committed. It is the
// executable proof that the JSON vectors match yjs; yrs (server), yswift
// (Apple) and the Go 3-way path (TUI) must reproduce the same results.
//
// lumi-spec has no node_modules of its own. Point it at any checkout that
// has yjs installed (the web client does):
//
//   YJS=../web-client/node_modules/yjs/dist/yjs.mjs node tools/crdt-ref/run.mjs [vectors/crdt]
//
// Session-level vectors (V15–V17, V17-ext) describe client behaviour and
// are executed by each client's own harness; this script lists them as
// skipped.

import { readFileSync, readdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const yjsPath = process.env.YJS;
if (!yjsPath) {
  console.error('set YJS to the path of yjs/dist/yjs.mjs');
  process.exit(2);
}
const Y = await import(pathToFileURL(resolve(yjsPath)).href);
const dir = process.argv[2] ?? new URL('../../vectors/crdt', import.meta.url).pathname;

// ---- text helpers (UTF-16, surrogate safe) -------------------------------

const isHigh = (c) => c >= 0xd800 && c <= 0xdbff;
const isLow = (c) => c >= 0xdc00 && c <= 0xdfff;

/** §3.2 prefix/suffix diff of `cur` → `next`, as ordered edits. */
export function prefixSuffix(cur, next, offset = 0) {
  if (cur === next) return [];
  let p = 0;
  const max = Math.min(cur.length, next.length);
  while (p < max && cur.charCodeAt(p) === next.charCodeAt(p)) p++;
  let s = 0;
  const smax = Math.min(cur.length, next.length) - p;
  while (s < smax && cur.charCodeAt(cur.length - 1 - s) === next.charCodeAt(next.length - 1 - s)) s++;
  if (p > 0 && isHigh(cur.charCodeAt(p - 1))) p--;
  if (s > 0 && isLow(cur.charCodeAt(cur.length - s))) s--;
  const edits = [];
  const del = cur.length - p - s;
  if (del > 0) edits.push({ op: 'delete', index: offset + p, length: del });
  const ins = next.slice(p, next.length - s);
  if (ins.length > 0) edits.push({ op: 'insert', index: offset + p, text: ins });
  return edits;
}

/** Word-level LCS diff with per-hunk prefix/suffix trimming. Edits come
 *  right to left (descending index) so they can be applied in order. */
export function minimalHunks(cur, next) {
  const tok = (s) => s.match(/\s+|[^\s]+/gu) ?? [];
  const a = tok(cur), b = tok(next);
  const n = a.length, m = b.length;
  const L = Array.from({ length: n + 1 }, () => new Int32Array(m + 1));
  for (let i = n - 1; i >= 0; i--) for (let j = m - 1; j >= 0; j--)
    L[i][j] = a[i] === b[j] ? L[i + 1][j + 1] + 1 : Math.max(L[i + 1][j], L[i][j + 1]);
  const hunks = [];
  let i = 0, j = 0, ai = 0, h = null;
  const flush = () => { if (h) { hunks.push(h); h = null; } };
  while (i < n || j < m) {
    if (i < n && j < m && a[i] === b[j]) { flush(); ai += a[i].length; i++; j++; continue; }
    if (!h) h = { at: ai, del: '', ins: '' };
    if (j < m && (i >= n || L[i][j + 1] >= L[i + 1][j])) { h.ins += b[j]; j++; }
    else { h.del += a[i]; ai += a[i].length; i++; }
  }
  flush();
  const edits = [];
  for (const k of hunks.reverse()) edits.push(...prefixSuffix(k.del, k.ins, k.at));
  return edits;
}

function applyEdits(ytext, edits) {
  for (const e of edits) {
    if (e.op === 'delete') ytext.delete(e.index, e.length);
    else ytext.insert(e.index, e.text);
  }
}

// ---- executor ------------------------------------------------------------

function run(v) {
  const peers = new Map();
  const snaps = new Map();
  const updates = new Map();
  const lastUpdate = new Map();
  const relpos = new Map();
  const fail = [];
  const mk = (name, clientID) => {
    const d = new Y.Doc();
    d.clientID = clientID;
    d.on('update', (u) => lastUpdate.set(name, u));
    peers.set(name, d);
    return d;
  };
  const txt = (name) => peers.get(name).getText('content');
  const s = mk('S', v.setup.seed_client_id ?? 1000);
  s.transact(() => txt('S').insert(0, v.setup.seed));
  const check = (cond, msg) => { if (!cond) fail.push(msg); };
  const checkEdits = (step, got) => {
    if (!step.expect_edits) return;
    if (step.exact === false) {
      const b = step.bounds ?? {};
      const del = got.filter((e) => e.op === 'delete').reduce((n, e) => n + e.length, 0);
      const ins = got.filter((e) => e.op === 'insert').reduce((n, e) => n + e.text.length, 0);
      const hunks = new Set(got.map((e) => e.index)).size;
      check(b.max_hunks == null || hunks <= b.max_hunks, `${step.op}: ${hunks} hunks > ${b.max_hunks}`);
      check(b.max_deleted == null || del <= b.max_deleted, `${step.op}: deleted ${del} > ${b.max_deleted}`);
      check(b.max_inserted == null || ins <= b.max_inserted, `${step.op}: inserted ${ins} > ${b.max_inserted}`);
    } else {
      check(JSON.stringify(got) === JSON.stringify(step.expect_edits), `${step.op}: edits ${JSON.stringify(got)} != ${JSON.stringify(step.expect_edits)}`);
    }
  };
  for (const st of v.steps) {
    switch (st.op) {
      case 'empty': mk(st.peer, st.client_id); break;
      case 'fork': Y.applyUpdate(mk(st.peer, st.client_id), Y.encodeStateAsUpdate(peers.get(st.from))); break;
      case 'insert': txt(st.peer).insert(st.index, st.text); break;
      case 'delete': txt(st.peer).delete(st.index, st.length); break;
      case 'replace_all': {
        const t = txt(st.peer);
        peers.get(st.peer).transact(() => { t.delete(0, t.length); t.insert(0, st.text); });
        break;
      }
      case 'set_text': {
        const t = txt(st.peer);
        const cur = t.toString();
        if (st.before != null) check(cur === st.before, `set_text: before ${JSON.stringify(cur)}`);
        const edits = prefixSuffix(cur, st.text);
        checkEdits(st, edits);
        peers.get(st.peer).transact(() => applyEdits(t, edits));
        break;
      }
      case 'system_replace': {
        const t = txt(st.peer);
        const cur = t.toString();
        if (st.before != null) check(cur === st.before, 'system_replace: before mismatch');
        const next = cur.slice(0, st.index) + st.text + cur.slice(st.index + st.length);
        const edits = minimalHunks(cur, next);
        checkEdits(st, edits);
        peers.get(st.peer).transact(() => applyEdits(t, edits));
        break;
      }
      case 'sync': {
        const [x, y] = st.peers.map((p) => peers.get(p));
        const ux = Y.encodeStateAsUpdate(x, Y.encodeStateVector(y));
        const uy = Y.encodeStateAsUpdate(y, Y.encodeStateVector(x));
        Y.applyUpdate(y, ux);
        Y.applyUpdate(x, uy);
        break;
      }
      case 'snapshot': snaps.set(st.as, Y.encodeStateAsUpdate(peers.get(st.peer))); break;
      case 'three_way': {
        const base = snaps.get(st.base);
        const d = new Y.Doc();
        d.clientID = st.client_id;
        Y.applyUpdate(d, base);
        const t = d.getText('content');
        if (st.expect_base_text != null) check(t.toString() === st.expect_base_text, 'three_way: base text');
        const edits = prefixSuffix(t.toString(), st.text);
        d.transact(() => applyEdits(t, edits));
        Y.applyUpdate(peers.get(st.to), Y.encodeStateAsUpdate(d, Y.encodeStateVectorFromUpdate(base)));
        break;
      }
      case 'capture': updates.set(st.as, lastUpdate.get(st.peer)); break;
      case 'apply': {
        const d = peers.get(st.peer);
        const sv = Y.encodeStateVector(d).toString();
        const before = d.getText('content').toString();
        Y.applyUpdate(d, updates.get(st.update));
        const changed = sv !== Y.encodeStateVector(d).toString() || before !== d.getText('content').toString();
        if (st.expect_changed != null) check(changed === st.expect_changed, `apply: changed=${changed}`);
        break;
      }
      case 'relpos': relpos.set(st.as, Y.createRelativePositionFromTypeIndex(txt(st.peer), st.index)); break;
      default: throw new Error(`unknown op ${st.op}`);
    }
  }
  const e = v.expect;
  for (const [p, want] of Object.entries(e.text ?? {})) check(txt(p).toString() === want, `text ${p}: ${JSON.stringify(txt(p).toString())} != ${JSON.stringify(want)}`);
  for (const [p, n] of Object.entries(e.utf16_length ?? {})) check(txt(p).length === n, `utf16_length ${p}`);
  if (e.server_unchanged) check(txt('S').toString() === v.setup.seed, 'server changed');
  if (e.converged) check(new Set(e.converged.map((p) => txt(p).toString())).size === 1, 'not converged');
  for (const [k, r] of Object.entries(e.relpos ?? {})) {
    const abs = Y.createAbsolutePositionFromRelativePosition(relpos.get(k), peers.get(r.peer));
    check(abs?.index === r.index, `relpos ${k}: ${abs?.index} != ${r.index}`);
  }
  return fail;
}

let failed = 0, ran = 0, skipped = 0;
for (const f of readdirSync(dir).filter((f) => /^v\d.*\.json$/.test(f)).sort()) {
  const v = JSON.parse(readFileSync(join(dir, f), 'utf8'));
  if (v.level !== 'crdt') { skipped++; console.log(`skip ${v.id} (${v.level})`); continue; }
  ran++;
  const errs = run(v);
  if (errs.length) { failed++; console.log(`FAIL ${v.id} ${f}\n  ${errs.join('\n  ')}`); }
  else console.log(`ok   ${v.id}`);
}
// §3.2 whole-text diff cases: the JS reference must agree with the Go one.
const td = JSON.parse(readFileSync(join(dir, 'textdiff.cases.json'), 'utf8'));
for (const c of td.cases) {
  ran++;
  const got = prefixSuffix(c.from, c.to);
  if (JSON.stringify(got) !== JSON.stringify(c.edits)) { failed++; console.log(`FAIL textdiff ${c.name}: ${JSON.stringify(got)}`); }
}
console.log(`ok   textdiff (${td.cases.length} cases checked)`);
console.log(`${ran} ran, ${failed} failed, ${skipped} skipped (session level)`);
process.exit(failed ? 1 : 0);
