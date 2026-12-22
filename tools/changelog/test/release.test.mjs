import { mock, test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { ChangelogError, compareVersions, main, release } from '../changelog.mjs';

const HEADER = '# Changelog\n\nTEST header.\n\n<!-- changelog:releases -->\n';

function repo(fragments, { changelog = HEADER, releases = { releases: [] } } = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'changelog-release-'));
  fs.mkdirSync(path.join(root, 'changelog.d'));
  fs.writeFileSync(path.join(root, 'changelog.d', 'README.md'), '# Rules\n');
  for (const [name, text] of Object.entries(fragments)) fs.writeFileSync(path.join(root, 'changelog.d', name), text);
  fs.writeFileSync(path.join(root, 'CHANGELOG.md'), changelog);
  fs.mkdirSync(path.join(root, 'frontend', 'src', 'lib', 'changelog'), { recursive: true });
  fs.writeFileSync(path.join(root, 'frontend', 'src', 'lib', 'changelog', 'releases.json'), JSON.stringify(releases));
  return root;
}

const read = (root, file) => fs.readFileSync(path.join(root, file), 'utf8');
const json = (root) => JSON.parse(read(root, 'frontend/src/lib/changelog/releases.json'));
const fragment = (headline, body = '- TEST body.') => `---\nheadline: ${headline}\n---\n${body}\n`;

function problemsOf(fn) {
  try {
    fn();
  } catch (e) {
    if (e instanceof ChangelogError) return e.problems.join('\n');
    throw e;
  }
  assert.fail('expected a ChangelogError');
}

test('writes both files and deletes the fragments', () => {
  const root = repo({ 'fixed-a.md': fragment('TEST fixed'), 'none-b.md': 'TEST' });
  release(root, '1.0.0', '1970-01-01');
  assert.match(read(root, 'CHANGELOG.md'), /## \[1\.0\.0\] - 1970-01-01\n\n### Fixed\n\n- \*\*TEST fixed\*\*\n {2}- TEST body\./);
  assert.deepEqual(json(root).releases[0].entries, [{ type: 'fixed', headline: 'TEST fixed', refs: [] }]);
  assert.deepEqual(fs.readdirSync(path.join(root, 'changelog.d')), ['README.md']);
});

test('orders sections Added, Changed, Deprecated, Removed, Fixed, Security, Internal', () => {
  const root = repo({
    'internal-a.md': '- TEST internal.\n',
    'security-b.md': fragment('TEST security'),
    'fixed-c.md': fragment('TEST fixed'),
    'removed-d.md': fragment('TEST removed'),
    'deprecated-e.md': fragment('TEST deprecated'),
    'changed-f.md': fragment('TEST changed'),
    'added-g.md': fragment('TEST added'),
  });
  release(root, '1.0.0', '1970-01-01');
  const headings = read(root, 'CHANGELOG.md').split('\n').filter((l) => l.startsWith('### '));
  assert.deepEqual(headings, ['### Added', '### Changed', '### Deprecated', '### Removed', '### Fixed', '### Security', '### Internal']);
  assert.deepEqual(json(root).releases[0].entries.map((e) => e.type), ['added', 'changed', 'deprecated', 'removed', 'fixed', 'security']);
});

test('a release of only none fragments reads No user-facing changes', () => {
  const root = repo({ 'none-a.md': 'TEST' });
  release(root, '1.0.0', '1970-01-01');
  assert.match(read(root, 'CHANGELOG.md'), /## \[1\.0\.0\] - 1970-01-01\n\n_No user-facing changes\._/);
  assert.deepEqual(json(root).releases[0].entries, []);
});

test('releases.json omits internal and none', () => {
  const root = repo({ 'internal-a.md': '- TEST internal.\n', 'none-b.md': 'TEST', 'added-c.md': fragment('TEST added') });
  release(root, '1.0.0', '1970-01-01');
  assert.deepEqual(json(root).releases[0].entries.map((e) => e.type), ['added']);
  assert.match(read(root, 'CHANGELOG.md'), /### Internal\n\n- TEST internal\./);
});

test('refs are kept in both files', () => {
  const root = repo({ 'fixed-a.md': '---\nheadline: TEST fixed\nrefs: artyomsv/marauder#1\n---\n' });
  release(root, '1.0.0', '1970-01-01');
  assert.match(read(root, 'CHANGELOG.md'), /- \*\*TEST fixed\*\* \(artyomsv\/marauder#1\)/);
  assert.deepEqual(json(root).releases[0].entries[0].refs, ['artyomsv/marauder#1']);
});

test('newest release first after two releases', () => {
  const root = repo({ 'added-a.md': fragment('TEST first') });
  release(root, '1.0.9', '1970-01-01');
  fs.writeFileSync(path.join(root, 'changelog.d', 'added-b.md'), fragment('TEST second'));
  release(root, '1.0.10', '1970-01-02');
  assert.deepEqual(json(root).releases.map((r) => r.version), ['1.0.10', '1.0.9']);
  const headings = read(root, 'CHANGELOG.md').split('\n').filter((l) => l.startsWith('## ['));
  assert.deepEqual(headings, ['## [1.0.10] - 1970-01-02', '## [1.0.9] - 1970-01-01']);
  assert.equal(read(root, 'CHANGELOG.md').startsWith(HEADER), true);
});

test('compares versions as numbers', () => {
  assert.ok(compareVersions('0.2.10', '0.2.9') > 0);
  assert.ok(compareVersions('1.0.0', '0.99.99') > 0);
  assert.equal(compareVersions('0.2.18', '0.2.18'), 0);
});

test('refuses 0.2.9 after 0.2.10', () => {
  const root = repo({}, { releases: { releases: [{ version: '0.2.10', date: '1970-01-01', entries: [] }] } });
  assert.match(problemsOf(() => release(root, '0.2.9', '1970-01-02')), /not greater than the newest recorded release, 0\.2\.10/);
});

test('refuses an already recorded version', () => {
  const root = repo({}, { releases: { releases: [{ version: '1.0.0', date: '1970-01-01', entries: [] }] } });
  assert.match(problemsOf(() => release(root, '1.0.0', '1970-01-02')), /already recorded\nIf .*git restore CHANGELOG\.md/);
});

test('refuses 0.2.18-rc1 with a message naming X.Y.Z', () => {
  assert.match(problemsOf(() => release(repo({}), '0.2.18-rc1', '1970-01-01')), /not X\.Y\.Z/);
});

test('writes nothing when a fragment is invalid', () => {
  const root = repo({ 'fixed-a.md': '- no headline\n', 'added-b.md': fragment('TEST added') });
  const before = read(root, 'CHANGELOG.md');
  assert.match(problemsOf(() => release(root, '1.0.0', '1970-01-01')), /fixed-a\.md/);
  assert.equal(read(root, 'CHANGELOG.md'), before);
  assert.deepEqual(json(root).releases, []);
  assert.equal(fs.existsSync(path.join(root, 'changelog.d', 'added-b.md')), true);
});

// Releases before the fragments have a CHANGELOG.md section and no releases.json entry.
const OLD = `${HEADER}\n## [1.36.0] - 1970-01-01\n\n- TEST old.\n`;

test('a new section goes above the releases from before the fragments', () => {
  const root = repo({ 'added-a.md': fragment('TEST added') }, { changelog: OLD });
  release(root, '1.37.0', '1970-01-02');
  const headings = read(root, 'CHANGELOG.md').split('\n').filter((l) => l.startsWith('## ['));
  assert.deepEqual(headings, ['## [1.37.0] - 1970-01-02', '## [1.36.0] - 1970-01-01']);
  assert.match(read(root, 'CHANGELOG.md'), /TEST body\.\n\n## \[1\.36\.0\]/);
  assert.deepEqual(json(root).releases.map((r) => r.version), ['1.37.0']);
});

test('refuses a version older than the newest CHANGELOG.md section', () => {
  assert.match(problemsOf(() => release(repo({}, { changelog: OLD }), '1.35.9', '1970-01-02')), /not greater than .* 1\.36\.0/);
});

test('with no fragment the title goes into CHANGELOG.md only', () => {
  const root = repo({});
  release(root, '1.0.0', '1970-01-01', 'fix: TEST title\n## [9.9.9]');
  assert.match(read(root, 'CHANGELOG.md'), /## \[1\.0\.0\] - 1970-01-01\n\n- fix: TEST title ## \[9\.9\.9\]\n/);
  assert.deepEqual(json(root).releases[0].entries, []);
});

test('with a fragment, a none fragment too, the title is not used', () => {
  for (const name of ['added-a.md', 'none-a.md']) {
    const root = repo({ [name]: fragment('TEST added') });
    release(root, '1.0.0', '1970-01-01', 'TEST title');
    assert.doesNotMatch(read(root, 'CHANGELOG.md'), /TEST title/);
  }
});

test('refuses a CHANGELOG.md with no marker line', () => {
  assert.match(problemsOf(() => release(repo({}, { changelog: '# Changelog\n' }), '1.0.0', '1970-01-01')), /has no <!--/);
});

test('the release command passes the date and the title on', () => {
  const root = repo({});
  assert.equal(main(['release', '1.0.0', '--date', '1970-01-01', '--fallback-title', 'TEST title'], root), 0);
  assert.match(read(root, 'CHANGELOG.md'), /## \[1\.0\.0\] - 1970-01-01\n\n- TEST title/);
  assert.equal(main(['release', '1.0.0'], root), 1);
  assert.equal(main(['release'], root), 2);
});

test('a version that a note mentions is not a recorded release', () => {
  const root = repo({ 'internal-a.md': '- TEST the heading `## [1.1.0]`.\n' });
  release(root, '1.0.0', '1970-01-01');
  release(root, '1.1.0', '1970-01-02');
  assert.deepEqual(json(root).releases.map((r) => r.version), ['1.1.0', '1.0.0']);
});

test('refuses a version part that the app cannot record', () => {
  assert.match(problemsOf(() => release(repo({}), '1.0.1000000', '1970-01-01')), /at most 6/);
});

test('refuses a leading zero, which the next version bump cannot read', () => {
  for (const v of ['1.37.08', '01.0.0', '1.00.0']) {
    assert.match(problemsOf(() => release(repo({}), v, '1970-01-01')), /no leading zero/, v);
  }
});

test('keeps an indented first line indented', () => {
  const root = repo({ 'internal-a.md': '\n    ## TEST code\n\n- TEST after.\n' });
  release(root, '1.0.0', '1970-01-01');
  assert.match(read(root, 'CHANGELOG.md'), /### Internal\n\n {4}## TEST code\n\n- TEST after\./);
});

test('refuses a changelog.d that is a link', () => {
  const root = repo({});
  const outside = repo({ 'added-a.md': fragment('TEST added') });
  fs.rmSync(path.join(root, 'changelog.d'), { recursive: true });
  fs.symlinkSync(path.join(outside, 'changelog.d'), path.join(root, 'changelog.d'), 'junction');
  assert.match(problemsOf(() => release(root, '1.0.0', '1970-01-01')), /changelog\.d is not a directory/);
  assert.equal(fs.existsSync(path.join(outside, 'changelog.d', 'added-a.md')), true);
});

test('puts every file back when a write or a delete fails, so it can run again', () => {
  for (const [method, target] of [['writeFileSync', 'CHANGELOG.md'], ['unlinkSync', 'fixed-b.md']]) {
    const root = repo({ 'added-a.md': fragment('TEST added'), 'fixed-b.md': fragment('TEST fixed') });
    const files = ['CHANGELOG.md', 'frontend/src/lib/changelog/releases.json', 'changelog.d/added-a.md', 'changelog.d/fixed-b.md'];
    const before = files.map((f) => read(root, f));
    const real = fs[method];
    const failing = mock.method(fs, method, (file, ...rest) => {
      if (path.basename(file) === target) throw new Error('TEST refused');
      return real(file, ...rest);
    });
    try {
      assert.throws(() => release(root, '1.0.0', '1970-01-01'), /TEST refused/);
    } finally {
      failing.mock.restore();
    }
    assert.deepEqual(files.map((f) => read(root, f)), before, method);
    release(root, '1.0.0', '1970-01-01');
    assert.equal(json(root).releases[0].entries.length, 2);
  }
});
