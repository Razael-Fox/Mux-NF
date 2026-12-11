/**
 * Minimal shell tokenizer for code snippets, colored with the Tokyo Night
 * palette (same accents VSCode's Tokyo Night theme uses for shell):
 * command blue, flag/keyword purple, string green, variable/number/env
 * orange, operator cyan, comment muted italic.
 */
export type TokenKind =
  | 'plain'
  | 'command'
  | 'flag'
  | 'string'
  | 'comment'
  | 'variable'
  | 'number'
  | 'operator'
  | 'keyword'
  | 'env';

export interface Token {
  text: string;
  kind: TokenKind;
}

// Groups: 1 comment, 2 string, 3 variable, 4 flag, 5 number, 6 operator, 7 word.
const TOKEN_RE =
  /(#[^\n]*)|("(?:\\.|[^"\\\n])*"|'(?:[^'\n])*')|(\$\{[^}\n]+\}|\$[A-Za-z_][\w]*|\$.)|(--[A-Za-z][\w-]*|-[A-Za-z]+)|(\b\d[\w.]*\b)|(\|\||&&|>>?|<<<?|\||;|&|\(|\))|([A-Za-z0-9_./~@%+:=,-]+)/g;

const KEYWORDS = new Set([
  'if',
  'then',
  'elif',
  'else',
  'fi',
  'for',
  'while',
  'until',
  'do',
  'done',
  'case',
  'esac',
  'export',
  'local',
  'function',
  'in',
  'return',
]);

// Prefixes pass command position through to the word that follows them.
const PREFIX_COMMANDS = new Set([
  'sudo',
  'env',
  'xargs',
  'time',
  'nice',
  'nohup',
]);

export function tokenizeShell(code: string): Token[] {
  const tokens: Token[] = [];
  let last = 0;
  let atCommand = true;

  for (const m of code.matchAll(TOKEN_RE)) {
    const gap = code.slice(last, m.index);
    if (gap) {
      tokens.push({ text: gap, kind: 'plain' });
      if (gap.includes('\n')) atCommand = true;
    }
    const [, comment, string, variable, flag, number, operator, word] = m;
    const text = m[0];

    if (comment) {
      tokens.push({ text, kind: 'comment' });
    } else if (string) {
      tokens.push({ text, kind: 'string' });
    } else if (variable) {
      tokens.push({ text, kind: 'variable' });
    } else if (flag) {
      tokens.push({ text, kind: 'flag' });
    } else if (number) {
      tokens.push({ text, kind: 'number' });
    } else if (operator) {
      tokens.push({ text, kind: 'operator' });
      if (operator !== ')') atCommand = true;
    } else if (word) {
      const env = /^([A-Za-z_][\w]*)=(.*)$/.exec(word);
      if (env && atCommand) {
        tokens.push({ text: env[1], kind: 'env' });
        tokens.push({ text: '=', kind: 'plain' });
        if (env[2]) {
          tokens.push({
            text: env[2],
            kind: /^\d[\w.]*$/.test(env[2]) ? 'number' : 'plain',
          });
        }
        // still at command position: assignments precede the command
      } else if (KEYWORDS.has(word)) {
        tokens.push({ text, kind: 'keyword' });
      } else if (atCommand) {
        tokens.push({ text, kind: 'command' });
        atCommand = !PREFIX_COMMANDS.has(word);
      } else {
        tokens.push({ text, kind: 'plain' });
      }
    }
    last = m.index + text.length;
  }
  if (last < code.length)
    tokens.push({ text: code.slice(last), kind: 'plain' });
  return tokens;
}
