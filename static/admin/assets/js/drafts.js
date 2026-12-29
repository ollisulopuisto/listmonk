// Unsaved campaign edits kept in the browser's localStorage, so that a reload,
// a closed tab or an expired session doesn't lose them.
const PREFIX = 'listmonk_draft';
const MAX_AGE = 30 * 24 * 60 * 60 * 1000;

// Form fields that a save persists.
const FIELDS = [
  'name', 'subject', 'from_email', 'messenger', 'content_type', 'tags', 'lists', 'template_id',
  'body', 'body_source', 'altbody', 'media', 'headersStr', 'attribsStr', 'archive', 'archive_slug',
  'archive_template_id', 'archiveMetaStr', 'sendLater', 'sendAtLocal',
];

export const draftKey = (userID, uuid) => `${PREFIX}:${userID}:${uuid}`;

// Copy the savable fields as plain JSON data.
export function pickFields(form) {
  const out = {};
  FIELDS.forEach((f) => { out[f] = form[f] ?? null; });
  return JSON.parse(JSON.stringify(out));
}

// A string that is equal for two forms with the same content. Lists and media
// count by ID, as their other fields (eg: subscriber counts) change on their own.
// The visual editor renders its body from the source, so only the source counts.
export function fingerprint(form) {
  const f = pickFields(form);
  f.lists = (f.lists || []).map((l) => l.id).sort();
  f.media = (f.media || []).map((m) => m.id).sort();
  f.tags = (f.tags || []).slice().sort();
  if (f.content_type === 'visual' && f.body_source) {
    f.body = null;
    try { f.body_source = JSON.stringify(JSON.parse(f.body_source)); } catch { /* compare as is */ }
  }
  return JSON.stringify(f);
}

// Short hash of a fingerprint, to tell whether the saved campaign has changed
// since a draft was made without storing a second copy of the campaign.
export function hash(str) {
  let a = 0xdeadbeef;
  let b = 0x41c6ce57;
  for (let i = 0; i < str.length; i += 1) {
    const c = str.charCodeAt(i);
    a = Math.imul(a ^ c, 2654435761);
    b = Math.imul(b ^ c, 1597334677);
  }
  return `${str.length}-${(a >>> 0).toString(36)}${(b >>> 0).toString(36)}`;
}

export function readDraft(storage, key) {
  try {
    const d = JSON.parse(storage.getItem(key));
    return d && d.form && typeof d.time === 'number' ? d : null;
  } catch {
    return null;
  }
}

// Returns false if the browser refused to store the draft (full or disabled storage).
export function writeDraft(storage, key, form, base, now = Date.now()) {
  try {
    storage.setItem(key, JSON.stringify({ time: now, base, form: pickFields(form) }));
    return true;
  } catch {
    return false;
  }
}

export function removeDraft(storage, key) {
  try { storage.removeItem(key); } catch { /* storage is disabled */ }
}

// Drop drafts that nobody has come back to.
export function pruneDrafts(storage, now = Date.now()) {
  try {
    Object.keys(storage).filter((k) => k.startsWith(`${PREFIX}:`)).forEach((k) => {
      const d = readDraft(storage, k);
      if (!d || now - d.time > MAX_AGE) {
        storage.removeItem(k);
      }
    });
  } catch { /* storage is disabled */ }
}
