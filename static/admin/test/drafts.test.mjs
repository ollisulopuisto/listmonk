import test from 'node:test';
import assert from 'node:assert/strict';
import {
  draftKey, fingerprint, hash, pruneDrafts, readDraft, removeDraft, writeDraft,
} from '../assets/js/drafts.js';

// A stand-in for localStorage: entries are own keys, methods aren't.
function storage() {
  return Object.create({
    getItem(k) { return Object.hasOwn(this, k) ? this[k] : null; },
    setItem(k, v) { this[k] = String(v); },
    removeItem(k) { delete this[k]; },
  });
}

const form = (o = {}) => ({ name: 'A', body: 'text', content_type: 'markdown', lists: [], media: [], tags: [], ...o });

test('a draft comes back as it was written, one per user and campaign', () => {
  const s = storage();
  assert.equal(writeDraft(s, draftKey(1, 'x'), form(), 'base', 5), true);
  const d = readDraft(s, draftKey(1, 'x'));
  assert.equal(d.base, 'base');
  assert.equal(d.form.body, 'text');
  assert.equal(readDraft(s, draftKey(2, 'x')), null);
  removeDraft(s, draftKey(1, 'x'));
  assert.equal(readDraft(s, draftKey(1, 'x')), null);
});

test('every edit of a saved field changes the fingerprint', () => {
  const a = fingerprint(form());
  for (const o of [{ name: 'B' }, { body: 'text ' }, { altbody: '' }, { archive: true }, { lists: [{ id: 1 }] }, { media: [{ id: 1 }] }, { sendAtLocal: '2027-01-01T00:00' }]) {
    assert.notEqual(fingerprint(form(o)), a, JSON.stringify(o));
    assert.notEqual(hash(fingerprint(form(o))), hash(a), JSON.stringify(o));
  }
});

test('changes that nobody made by editing do not count', () => {
  const v = (o) => fingerprint(form({ content_type: 'visual', body_source: '{"a":1}', ...o }));
  assert.equal(v({ body: 're-rendered' }), v({}));
  assert.equal(v({ body_source: '{ "a": 1 }' }), v({}));
  assert.notEqual(v({ body_source: '{"a":2}' }), v({}));
  assert.equal(fingerprint(form({ lists: [{ id: 1, subscriber_count: 1 }] })), fingerprint(form({ lists: [{ id: 1, subscriber_count: 2 }] })));
  assert.equal(fingerprint(form({ testEmails: ['a@b.c'] })), fingerprint(form()));
});

test('a full or broken storage is reported, not thrown', () => {
  const full = { getItem() { throw new Error('off'); }, setItem() { throw new Error('quota'); }, removeItem() { throw new Error('off'); } };
  assert.equal(writeDraft(full, 'k', form(), ''), false);
  assert.equal(readDraft(full, 'k'), null);
  removeDraft(full, 'k');
  const s = storage();
  s.setItem('k', '{broken');
  assert.equal(readDraft(s, 'k'), null);
});

test('only old and broken drafts are pruned', () => {
  const s = storage();
  const day = 24 * 60 * 60 * 1000;
  writeDraft(s, draftKey(1, 'old'), form(), '', 0);
  writeDraft(s, draftKey(1, 'new'), form(), '', 30 * day);
  s.setItem(draftKey(1, 'bad'), '{');
  s.setItem('theme', 'dark');
  pruneDrafts(s, 31 * day);
  assert.deepEqual(Object.keys(s).sort(), [draftKey(1, 'new'), 'theme']);
});
