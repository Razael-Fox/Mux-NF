import { test } from 'node:test';
import assert from 'node:assert/strict';
import { t } from './i18n.ts';

test('site copy is a single English dict', () => {
  assert.match(t.heroTitleB, /Terminal/);
  assert.equal(t.footerC, 'Mux-NF © 2026. MIT licensed.');
});
