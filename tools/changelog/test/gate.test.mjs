import { test } from 'node:test';
import assert from 'node:assert/strict';
import { gate, isCounted, parseNameStatus } from '../changelog.mjs';

const change = (status, path) => ({ status, path });

test('passes when only uncounted files change', () => {
  const result = gate([
    change('M', 'docs/HISTORY.md'),
    change('M', 'backend/internal/x/x_test.go'),
    change('A', 'frontend/src/lib/changelog/whats-new.test.ts'),
    change('M', '.github/workflows/ci.yml'),
  ]);
  assert.equal(result.ok, true);
});

test('fails when a counted file changes with no new fragment', () => {
  const result = gate([change('M', 'backend/internal/x/x.go')]);
  assert.equal(result.ok, false);
  assert.match(result.reason, /backend\/internal\/x\/x\.go/);
});

test('passes when a counted file changes with an added fragment', () => {
  const result = gate([
    change('M', 'frontend/src/App.tsx'),
    change('A', 'changelog.d/added-test.md'),
  ]);
  assert.equal(result.ok, true);
});

test('a modified fragment is not a new one', () => {
  const result = gate([
    change('M', 'frontend/src/App.tsx'),
    change('M', 'changelog.d/fixed-test.md'),
  ]);
  assert.equal(result.ok, false);
});

test('an added README or stray file is not a fragment', () => {
  assert.equal(gate([change('M', 'frontend/src/App.tsx'), change('A', 'changelog.d/README.md')]).ok, false);
  assert.equal(gate([change('M', 'frontend/src/App.tsx'), change('A', 'changelog.d/notes.txt')]).ok, false);
});

test('a deleted counted file needs a fragment too', () => {
  assert.equal(gate([change('D', 'backend/internal/x/y.go')]).ok, false);
});

test('a release commit needs no fragment', () => {
  const result = gate([
    change('M', 'CHANGELOG.md'),
    change('M', 'frontend/src/lib/changelog/releases.json'),
    change('D', 'changelog.d/fixed-test.md'),
  ]);
  assert.equal(result.ok, true);
});

test('shipped files count, everything else does not', () => {
  for (const p of [
    'backend/internal/sonarr/poller.go',
    'backend/internal/db/migrations/0028_x.sql',
    'backend/go.mod',
    'frontend/src/App.tsx',
    'frontend/package.json',
    'frontend/Dockerfile',
    'deploy/docker-compose.ghcr.yml',
    'deploy/helm/marauder/values.yaml',
    'deploy/.env.example',
  ]) assert.equal(isCounted(p), true, p);
  for (const p of [
    'backend/internal/sonarr/poller_test.go',
    'backend/internal/plugins/e2etest/runner.go',
    'frontend/src/pages/Topics.test.tsx',
    'frontend/src/test/setup.ts',
    'deploy/acceptance/lib.sh',
    'site/src/data/seo.ts',
    'tools/changelog/changelog.mjs',
    '.gitattributes',
    '.codespire',
    '.codespire.d/deploy.md',
    'CLAUDE.md',
  ]) assert.equal(isCounted(p), false, p);
});

test('reads a path that is not ASCII as it is', () => {
  const changes = parseNameStatus('M\0docs/руководство.md\0A\0frontend/src/a b.ts\0');
  assert.deepEqual(changes, [change('M', 'docs/руководство.md'), change('A', 'frontend/src/a b.ts')]);
  assert.equal(isCounted(changes[0].path), false);
  assert.deepEqual(parseNameStatus(''), []);
});

test('a renamed fragment is not a new one', () => {
  const changes = parseNameStatus('M\0backend/a.go\0R100\0changelog.d/fixed-a.md\0changelog.d/fixed-b.md\0');
  assert.deepEqual(changes[1], { status: 'R', from: 'changelog.d/fixed-a.md', path: 'changelog.d/fixed-b.md' });
  assert.equal(gate(changes).ok, false);
  // A file from elsewhere that becomes a fragment is a new fragment.
  assert.equal(gate(parseNameStatus('M\0backend/a.go\0R090\0docs/a.md\0changelog.d/fixed-b.md\0')).ok, true);
});

test('a rename counts when either side ships', () => {
  assert.equal(gate(parseNameStatus('R100\0backend/a.go\0docs/a.txt\0')).ok, false);
  assert.equal(gate(parseNameStatus('R100\0docs/a.txt\0backend/a.go\0')).ok, false);
  assert.equal(gate(parseNameStatus('R100\0docs/a.txt\0docs/b.txt\0')).ok, true);
});

test('a backslash is part of a file name, not a separator', () => {
  assert.equal(isCounted('docs\\a.txt'), true);
  assert.equal(gate([change('M', 'frontend/src/App.tsx'), change('A', 'changelog.d\\fixed-a.md')]).ok, false);
});
