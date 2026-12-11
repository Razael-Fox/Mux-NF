import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tokenizeShell } from './highlight.ts';

const kinds = (code: string) =>
  tokenizeShell(code)
    .filter((t) => t.kind !== 'plain' || /\S/.test(t.text))
    .map((t) => `${t.kind}:${t.text.trim()}`);

test('env assignments stay at command position, flags and comments colored', () => {
  const out = kinds(
    'CGO_ENABLED=0 GOOS=linux go build -trimpath -o mux-nf . # done'
  );
  assert.ok(out.includes('env:CGO_ENABLED'), out.join(' '));
  assert.ok(out.includes('number:0'), out.join(' '));
  assert.ok(out.includes('command:go'), out.join(' '));
  assert.ok(out.includes('flag:-trimpath'), out.join(' '));
  assert.ok(out.includes('comment:# done'), out.join(' '));
});

test('pipe resets command position; strings and variables colored', () => {
  const out = kinds('curl -fsSL "$URL/install" | bash');
  assert.ok(out.includes('command:curl'), out.join(' '));
  assert.ok(out.includes('flag:-fsSL'), out.join(' '));
  assert.ok(out.includes('string:"$URL/install"'), out.join(' '));
  assert.ok(out.includes('command:bash'), out.join(' '));
});
