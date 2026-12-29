import { test, expect } from '@playwright/test';
import { confirm, resetDB } from '../helpers.js';

// Unsaved campaign text survives a reload, and campaigns can be written on a phone.
const EDITED = 'Text that nobody saved';
const VISUAL = JSON.stringify({
  root: { type: 'EmailLayout', data: { childrenIds: ['text'] } },
  text: { type: 'Text', data: { props: { text: 'Original' }, style: {} } },
});
const PHONE = { width: 390, height: 664 };
const button = (scope, name) => scope.getByRole('button', { name, exact: true });
const notice = (page) => page.locator('.draft-notice');
const drafts = (page) => page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('listmonk_draft:')).length);

async function data(response) {
  expect(response.ok(), await response.text()).toBeTruthy();
  return (await response.json()).data;
}

const get = async (page, id) => data(await page.request.get(`/api/campaigns/${id}`));

async function open(page, format, overrides = {}) {
  const c = await data(await page.request.post('/api/campaigns', { data: {
    name: `Writing ${format}`, subject: 'Subject', type: 'regular', content_type: format, lists: [1],
    body: format === 'richtext' || format === 'html' ? '<p>Original</p>' : 'Original',
    ...(format === 'visual' ? { body: '<p>Original</p>', body_source: VISUAL } : {}), ...overrides,
  } }));
  await page.goto(`/admin/campaigns/${c.id}#tab=content`);
  await ready(page);
  return c;
}

const ready = (page) => expect(page.locator('.editor-body')).not.toHaveClass(/is-loading/);

function editor(page, format) {
  if (format === 'visual') return page.frameLocator('#visual-editor').locator('body');
  if (format === 'richtext') return page.locator('.rte-content');
  if (format === 'plain') return page.locator('textarea[name="content"]');
  return page.locator('.editor-body .cm-content');
}

async function write(page, format, text = EDITED) {
  if (format === 'visual') {
    const frame = page.frameLocator('#visual-editor');
    await frame.getByText('Original', { exact: true }).click();
    await frame.getByRole('textbox', { name: 'Content', exact: true }).fill(text);
  } else {
    await editor(page, format).fill(text);
  }
}

async function shows(page, format, text) {
  await ready(page);
  if (format === 'plain') await expect(editor(page, format)).toHaveValue(text);
  else await expect(editor(page, format)).toContainText(text);
}

async function save(page, id) {
  const [r] = await Promise.all([
    page.waitForResponse((x) => x.url().endsWith(`/api/campaigns/${id}`) && x.request().method() === 'PUT'),
    button(page, 'Save changes').click(),
  ]);
  return data(r);
}

test.beforeAll(async ({ browser }) => { await resetDB(browser); });

for (const format of ['richtext', 'html', 'markdown', 'emailmd', 'plain', 'visual']) {
  test(`unsaved ${format} text survives a reload and can be saved`, async ({ page }) => {
    const c = await open(page, format);
    // Opening a campaign isn't an edit.
    await page.waitForTimeout(700);
    expect(await drafts(page)).toBe(0);

    await write(page, format);
    if (format === 'visual') await expect.poll(() => drafts(page)).toBe(1);
    await page.reload();
    await expect(notice(page)).toContainText('restored');
    await shows(page, format, EDITED);
    expect((await get(page, c.id)).body).toContain('Original');

    // A second reload without touching anything keeps it as well.
    await page.reload();
    await shows(page, format, EDITED);
    const saved = await save(page, c.id);
    expect(saved.body).toContain(EDITED);
    if (format === 'visual') expect(saved.body_source).toContain(EDITED);
    await expect(notice(page)).toHaveCount(0);
    await page.reload();
    await shows(page, format, EDITED);
    await expect(notice(page)).toHaveCount(0);
    expect(await drafts(page)).toBe(0);
  });
}

test('keeps every field, a changed format and edits made after a save', async ({ page }) => {
  const c = await open(page, 'markdown', { tags: ['b', 'a'] });
  await page.locator('button[popovertarget="content-settings"]').click();
  await page.locator('#content-settings select[name="content_type"]').selectOption('plain');
  await confirm(page);
  await page.getByRole('tab', { name: 'Campaign', exact: true }).click();
  await page.locator('input[name="subject"]').fill('Another subject');
  await page.reload();
  await expect(page.locator('input[name="subject"]')).toHaveValue('Another subject');
  await page.getByRole('tab', { name: 'Content', exact: true }).click();
  await shows(page, 'plain', 'Original');

  await save(page, c.id);
  await write(page, 'plain', 'After the save');
  await page.reload();
  await expect(notice(page)).toContainText('restored');
  await shows(page, 'plain', 'After the save');
});

test('discarding brings back the saved campaign', async ({ page }) => {
  await open(page, 'markdown');
  await write(page, 'markdown');
  await page.reload();
  await button(notice(page), 'Discard changes').click();
  await confirm(page);
  await expect(notice(page)).toHaveCount(0);
  await shows(page, 'markdown', 'Original');
  await page.reload();
  await shows(page, 'markdown', 'Original');
  expect(await drafts(page)).toBe(0);
});

test('asks first when the campaign was saved elsewhere since', async ({ page }) => {
  const c = await open(page, 'markdown');
  await write(page, 'markdown');
  await expect.poll(() => drafts(page)).toBe(1);
  await data(await page.request.put(`/api/campaigns/${c.id}`, { data: { ...c, lists: [1], body: 'From the computer' } }));
  await page.reload();
  await shows(page, 'markdown', 'From the computer');
  await expect(notice(page)).toContainText('saved elsewhere');

  // Undecided, the draft stays.
  await page.reload();
  await button(notice(page), 'Restore changes').click();
  await shows(page, 'markdown', EDITED);
  await save(page, c.id);
  expect((await get(page, c.id)).body).toBe(EDITED);
});

test('warns before leaving if the browser refuses to keep the edits', async ({ page }) => {
  await open(page, 'markdown');
  await page.evaluate(() => { Storage.prototype.setItem = () => { throw new Error('full'); }; });
  await editor(page, 'markdown').click();
  await page.keyboard.type('x');
  const [dialog] = await Promise.all([page.waitForEvent('dialog'), page.close({ runBeforeUnload: true })]);
  expect(dialog.type()).toBe('beforeunload');
  await dialog.dismiss();
});

test.describe('on a phone', () => {
  test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

  test('save and the editor tools stay in view and on top while scrolling', async ({ page }) => {
    const c = await open(page, 'richtext', { body: '<p>Original</p>'.repeat(60) });
    const seen = (loc) => loc.evaluate((el) => {
      const r = el.getBoundingClientRect();
      const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
      return r.top >= 0 && r.bottom <= window.innerHeight && r.left >= 0 && r.right <= window.innerWidth && el.contains(hit);
    });
    for (const y of [700, 1200]) {
      await page.evaluate((top) => window.scrollTo(0, top), y);
      for (const name of ['Send test message', 'Preview', 'Save changes', 'More']) {
        await expect.poll(() => seen(button(page, name)), `${name} at ${y}`).toBe(true);
      }
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(PHONE.width);
    await save(page, c.id);
  });

  test('new campaigns start as Markdown and visual is not on offer', async ({ page }) => {
    await page.goto('/admin/campaigns/new');
    const format = page.locator('select#content_type');
    await expect(format).toHaveValue('markdown');
    await expect(format.locator('option[value="visual"]')).toHaveAttribute('disabled');
  });

  test('a visual campaign can be previewed and saved without changing its content', async ({ page }) => {
    const c = await open(page, 'visual');
    await expect(page.locator('visual-editor')).toHaveCount(0);
    await button(page.locator('.visual-on-phone'), 'Preview').click();
    await expect(page.frameLocator('.preview-modal iframe').locator('body')).toContainText('Original');
    await button(page.locator('.preview-modal'), 'Close').click();
    const before = await get(page, c.id);
    await page.getByRole('tab', { name: 'Campaign', exact: true }).click();
    await page.locator('input[name="subject"]').fill('Fixed on the phone');
    const after = await save(page, c.id);
    expect(after.subject).toBe('Fixed on the phone');
    expect([after.content_type, after.body, after.body_source]).toEqual(['visual', before.body, before.body_source]);
  });
});
