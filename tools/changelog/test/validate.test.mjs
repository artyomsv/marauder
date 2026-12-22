import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { ChangelogError, newFragment, parseFragment, readFragments } from '../changelog.mjs';

function repo(files) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'changelog-validate-'));
  fs.mkdirSync(path.join(root, 'changelog.d'));
  for (const [name, text] of Object.entries(files)) fs.writeFileSync(path.join(root, 'changelog.d', name), text);
  return root;
}

function problemsOf(fn) {
  try {
    fn();
  } catch (e) {
    if (e instanceof ChangelogError) return e.problems.join('\n');
    throw e;
  }
  assert.fail('expected a ChangelogError');
}

const FIXED = '---\nheadline: TEST headline\nrefs: artyomsv/marauder#1\n---\n- TEST body.\n';

test('accepts a fixed fragment with headline and refs', () => {
  const f = parseFragment('fixed-test.md', FIXED);
  assert.deepEqual(
    { type: f.type, slug: f.slug, headline: f.headline, refs: f.refs, body: f.body },
    { type: 'fixed', slug: 'test', headline: 'TEST headline', refs: ['artyomsv/marauder#1'], body: '- TEST body.' },
  );
});

test('accepts CRLF line endings', () => {
  assert.equal(parseFragment('fixed-test.md', FIXED.replace(/\n/g, '\r\n')).headline, 'TEST headline');
});

test('refuses fixed without headline', () => {
  assert.match(problemsOf(() => parseFragment('fixed-test.md', '- TEST body.\n')), /needs a headline/);
});

test('refuses internal with a headline', () => {
  assert.match(
    problemsOf(() => parseFragment('internal-test.md', '---\nheadline: TEST\n---\n- TEST body.\n')),
    /internal fragment has no front matter/,
  );
});

test('an internal fragment needs a body', () => {
  assert.match(problemsOf(() => parseFragment('internal-test.md', '\n\n ')), /empty/);
});

test('refuses a bare #N in refs', () => {
  assert.match(
    problemsOf(() => parseFragment('fixed-test.md', '---\nheadline: TEST\nrefs: #568\n---\n')),
    /bare number: write owner\/repo#568/,
  );
});

test('refuses a ref that is not owner/repo#N', () => {
  assert.match(problemsOf(() => parseFragment('fixed-test.md', '---\nheadline: TEST\nrefs: marauder#5\n---\n')), /not owner\/repo#N/);
});

test('refuses an unknown key', () => {
  assert.match(problemsOf(() => parseFragment('added-test.md', '---\nheadline: TEST\naudience: internal\n---\n')), /unknown key "audience"/);
});

test('refuses a headline over 100 bytes', () => {
  assert.match(problemsOf(() => parseFragment('added-test.md', `---\nheadline: ${'x'.repeat(101)}\n---\n`)), /101 bytes/);
  assert.equal(parseFragment('added-test.md', `---\nheadline: ${'x'.repeat(100)}\n---\n`).headline.length, 100);
});

test('refuses a heading in the body', () => {
  assert.match(problemsOf(() => parseFragment('added-test.md', '---\nheadline: TEST\n---\n## Details\n- TEST\n')), /heading/);
});

test('refuses a name with no known type', () => {
  assert.match(problemsOf(() => parseFragment('feature-test.md', FIXED)), /not a fragment name/);
});

test('accepts none with any content', () => {
  assert.equal(parseFragment('none-test.md', 'anything at all\n# even a heading\n').type, 'none');
});

test('refuses a symlink', (t) => {
  const root = repo({ 'fixed-real.md': FIXED });
  try {
    fs.symlinkSync(path.join(root, 'changelog.d', 'fixed-real.md'), path.join(root, 'changelog.d', 'fixed-link.md'));
  } catch {
    t.skip('this host cannot create a symlink');
    return;
  }
  assert.match(problemsOf(() => readFragments(root)), /fixed-link\.md: a symlink/);
});

test('refuses an empty file', () => {
  assert.match(problemsOf(() => readFragments(repo({ 'fixed-empty.md': '' }))), /fixed-empty\.md: the file is empty/);
});

test('refuses a stray file', () => {
  assert.match(problemsOf(() => readFragments(repo({ 'notes.txt': 'TEST' }))), /notes\.txt: not a fragment name/);
});

test('ignores README.md and reads every fragment', () => {
  const fragments = readFragments(repo({ 'README.md': '# Rules', 'fixed-a.md': FIXED, 'none-b.md': 'TEST' }));
  assert.deepEqual(fragments.map((f) => f.file), ['fixed-a.md', 'none-b.md']);
});

test('lists the problems of every bad file at once', () => {
  const problems = problemsOf(() => readFragments(repo({ 'fixed-a.md': '- no headline\n', 'notes.txt': 'TEST' })));
  assert.match(problems, /fixed-a\.md/);
  assert.match(problems, /notes\.txt/);
});

test('new writes a fragment that validates, and refuses to overwrite', () => {
  const root = repo({});
  newFragment(root, 'fixed', 'test', 'TEST headline', 'artyomsv/marauder#1');
  assert.equal(readFragments(root)[0].headline, 'TEST headline');
  assert.match(problemsOf(() => newFragment(root, 'fixed', 'test', 'TEST headline')), /already exists/);
});
