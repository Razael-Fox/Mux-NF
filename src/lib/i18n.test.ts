import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dict } from './i18n.ts';

test('en and id have identical keys', () => {
  assert.deepEqual(Object.keys(dict.id).sort(), Object.keys(dict.en).sort());
});
