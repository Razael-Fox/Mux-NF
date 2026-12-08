import { test } from 'node:test';
import assert from 'node:assert/strict';
import { langFromCountry } from './geo.ts';

test('Indonesia maps to id', () => {
  assert.equal(langFromCountry('ID'), 'id');
  assert.equal(langFromCountry('id'), 'id');
});

test('anything else maps to en', () => {
  assert.equal(langFromCountry('US'), 'en');
  assert.equal(langFromCountry('SG'), 'en');
  assert.equal(langFromCountry(null), 'en');
  assert.equal(langFromCountry(undefined), 'en');
});
