#!/usr/bin/env node
// Changelog fragments. The rules for authors: changelog.d/README.md.
// The design: docs/superpowers/specs/2026-12-22-changelog-fragments-design.md.
//
// One file per change:  changelog.d/<type>-<slug>.md
//
// The grammar lives HERE and only here. The pull request gate (ci.yml) and the release step
// (auto-release.yml) both call this file, so the gate can never disagree with the release it guards.
// Ported from artyomsv/code-spire: keep the fragment format the same in both.
//
// Commands (run from the repository root):
//   validate                         every file in changelog.d/ is a well-formed fragment
//   gate --base <sha> --head <sha>   a pull request that changes shipped code adds a fragment
//   new <type> <slug> --headline "…" [--refs owner/repo#N,…]
//                                    write a fragment
//   release <X.Y.Z> [--date YYYY-MM-DD] [--fallback-title "…"]
//                                    write CHANGELOG.md and releases.json, delete the fragments
//
// No dependencies. Exit 0 on success, 1 when the input is refused, 2 on a usage error.

import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

export const FRAGMENT_DIR = 'changelog.d';
export const USER_TYPES = ['added', 'changed', 'deprecated', 'removed', 'fixed', 'security'];
export const TYPES = [...USER_TYPES, 'internal', 'none'];
export const HEADLINE_MAX_BYTES = 100;

// Paths whose change needs no fragment: they ship nothing a user of Marauder runs. One list, here.
// site/ is the marketing site: it deploys on its own and is in no release.
export const UNCOUNTED = [
  /^docs\//,
  /^techdebt\//,
  /^tools\//,
  /^site\//,
  /^\.[^/]+(\/|$)/, // .github/, .claude/, .codespire.d/ and the root dotfiles
  /^codecov\.yml$/,
  /^changelog\.d\//,
  /\.md$/,
  /_test\.go$/,
  /(^|\/)testdata\//,
  /^backend\/internal\/plugins\/e2etest\//,
  /^backend\/internal\/torrentmeta\/torrentmetatest\//,
  /^frontend\/src\/.*\.(test|spec)\.[^/]+$/,
  /^frontend\/src\/test\//,
  /^frontend\/src\/lib\/changelog\/releases\.json$/,
  /^deploy\/acceptance\//,
  /^deploy\/docker-compose\.test-clients\.yml$/,
];

const SLUG = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;
const REF = /^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+#[0-9]+$/;
const HEADING = /^ {0,3}#{1,6}(\s|$)/;
// C0 controls and DEL; a tab is a control character in a one-line headline too.
const CONTROL = /[\u0000-\u001f\u007f]/;

export class ChangelogError extends Error {
  constructor(problems) {
    super(problems.join('\n'));
    this.problems = problems;
  }
}

/** The type and slug of a fragment file name, or null when the name is not a fragment's. */
export function fragmentName(fileName) {
  if (!fileName.endsWith('.md')) return null;
  const stem = fileName.slice(0, -3);
  for (const type of TYPES) {
    if (stem.startsWith(type + '-')) {
      const slug = stem.slice(type.length + 1);
      return SLUG.test(slug) ? { type, slug } : null;
    }
  }
  return null;
}

/**
 * Parses one fragment. Throws a ChangelogError whose every problem names the file.
 *
 * @returns {{type: string, slug: string, headline: string|null, refs: string[], body: string}}
 */
export function parseFragment(fileName, text) {
  const problems = [];
  const fail = (message) => problems.push(`${FRAGMENT_DIR}/${fileName}: ${message}`);
  const name = fragmentName(fileName);
  if (!name) {
    fail(`not a fragment name: use <type>-<slug>.md with a type of ${TYPES.join(', ')}`);
    throw new ChangelogError(problems);
  }
  const { type, slug } = name;
  const normalised = text.replace(/\r\n/g, '\n');
  if (normalised.trim() === '') {
    fail('the file is empty');
    throw new ChangelogError(problems);
  }
  if (type === 'none') {
    return { type, slug, headline: null, refs: [], body: '' };
  }

  const lines = normalised.split('\n');
  const fields = {};
  let bodyLines = lines;
  if (lines[0] === '---') {
    const end = lines.indexOf('---', 1);
    if (end < 0) {
      fail('the front matter has no closing --- line');
      throw new ChangelogError(problems);
    }
    for (const line of lines.slice(1, end)) {
      if (line.trim() === '') continue;
      const colon = line.indexOf(':');
      if (colon < 1) {
        fail(`front matter line is not "key: value": ${line}`);
        continue;
      }
      const key = line.slice(0, colon).trim();
      const value = line.slice(colon + 1).trim();
      if (key !== 'headline' && key !== 'refs') fail(`unknown key "${key}": only headline and refs are allowed`);
      else if (key in fields) fail(`the key "${key}" appears twice`);
      else fields[key] = value;
    }
    bodyLines = lines.slice(end + 1);
  }

  if (type === 'internal' && lines[0] === '---') {
    fail('an internal fragment has no front matter: write only the body');
  }

  let headline = null;
  if (USER_TYPES.includes(type)) {
    headline = fields.headline ?? '';
    if (headline === '') fail(`a ${type} fragment needs a headline: in its front matter`);
    else if (CONTROL.test(headline)) fail('the headline holds a control character');
    else if (Buffer.byteLength(headline, 'utf8') > HEADLINE_MAX_BYTES) {
      fail(`the headline is ${Buffer.byteLength(headline, 'utf8')} bytes; at most ${HEADLINE_MAX_BYTES}`);
    }
  }

  const refs = [];
  if (fields.refs !== undefined) {
    for (const ref of fields.refs.split(',').map((r) => r.trim()).filter((r) => r !== '')) {
      if (/^#[0-9]+$/.test(ref)) fail(`the ref "${ref}" is a bare number: write owner/repo${ref}`);
      else if (!REF.test(ref)) fail(`the ref "${ref}" is not owner/repo#N`);
      else refs.push(ref);
    }
  }

  for (const line of bodyLines) {
    if (HEADING.test(line)) fail(`the body holds a heading: ${line.trim()}`);
  }
  // Only blank lines go: the indentation of the first line can be what keeps it from being a heading.
  const body = bodyLines.join('\n').replace(/^(?:[ \t]*\n)+/, '').trimEnd();
  if (type === 'internal' && body === '') fail('an internal fragment needs a body');

  if (problems.length) throw new ChangelogError(problems);
  return { type, slug, headline, refs, body };
}

/** Every fragment in `<root>/changelog.d`, sorted by file name. Throws a ChangelogError listing every problem. */
export function readFragments(root) {
  const dir = path.join(root, FRAGMENT_DIR);
  const own = fs.lstatSync(dir, { throwIfNoEntry: false });
  if (!own) return [];
  // A symlink here would let the release delete files outside the repository.
  if (!own.isDirectory()) throw new ChangelogError([`${FRAGMENT_DIR} is not a directory`]);
  const problems = [];
  const fragments = [];
  const found = fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => (a.name < b.name ? -1 : 1));
  for (const item of found) {
    const fileName = item.name;
    if (fileName === 'README.md') continue;
    const full = path.join(dir, fileName);
    if (item.isSymbolicLink()) {
      problems.push(`${FRAGMENT_DIR}/${fileName}: a symlink is not a fragment`);
      continue;
    }
    if (!item.isFile()) {
      problems.push(`${FRAGMENT_DIR}/${fileName}: only fragment files belong here`);
      continue;
    }
    try {
      fragments.push({ ...parseFragment(fileName, fs.readFileSync(full, 'utf8')), file: fileName });
    } catch (e) {
      if (!(e instanceof ChangelogError)) throw e;
      problems.push(...e.problems);
    }
  }
  if (problems.length) throw new ChangelogError(problems);
  return fragments;
}

/** Whether a change to this repository-relative path, as git writes it, needs a fragment. */
export function isCounted(filePath) {
  return !UNCOUNTED.some((pattern) => pattern.test(filePath));
}

function isFragmentPath(filePath) {
  if (!filePath.startsWith(FRAGMENT_DIR + '/')) return false;
  const rest = filePath.slice(FRAGMENT_DIR.length + 1);
  return !rest.includes('/') && fragmentName(rest) !== null;
}

/**
 * The pull request gate. A pull request whose diff holds a counted file must ADD a fragment; a
 * fragment that was only modified, renamed or deleted does not count.
 *
 * @param {{status: string, path: string, from?: string}[]} changes from parseNameStatus
 * @returns {{ok: boolean, reason: string}}
 */
export function gate(changes) {
  const counted = changes.flatMap((c) => (c.from ? [c.from, c.path] : [c.path])).filter(isCounted);
  if (counted.length === 0) return { ok: true, reason: 'no changed file needs a fragment' };
  const added = changes.filter((c) => isFragmentPath(c.path)
    && (c.status === 'A' || (c.status === 'R' && !isFragmentPath(c.from))));
  if (added.length > 0) return { ok: true, reason: `adds ${added.map((c) => c.path).join(', ')}` };
  const shown = counted.slice(0, 10).map((p) => `  ${p}`).join('\n');
  const more = counted.length > 10 ? `\n  and ${counted.length - 10} more` : '';
  return {
    ok: false,
    reason: `these changes need a changelog fragment, and none was added:\n${shown}${more}\n`
      + 'Add one under changelog.d/ (see changelog.d/README.md); for a change no user would notice, '
      + 'add changelog.d/none-<slug>.md.',
  };
}

/** Writes a fragment and returns its path. Validates it before it touches the disk. */
export function newFragment(root, type, slug, headline, refs) {
  const fileName = `${type}-${slug}.md`;
  if (type !== 'none' && !headline) throw new ChangelogError([`${FRAGMENT_DIR}/${fileName}: --headline is required`]);
  let text;
  if (type === 'none') text = 'No user-facing change.\n';
  else if (type === 'internal') text = `- ${headline ?? ''}\n`;
  else text = `---\nheadline: ${headline ?? ''}\n${refs ? `refs: ${refs}\n` : ''}---\n`;
  parseFragment(fileName, text);
  const full = path.join(root, FRAGMENT_DIR, fileName);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  try {
    fs.writeFileSync(full, text, { flag: 'wx' });
  } catch (e) {
    if (e.code !== 'EEXIST') throw e;
    throw new ChangelogError([`${FRAGMENT_DIR}/${fileName}: already exists`]);
  }
  return full;
}

// --- Release ------------------------------------------------------------------------------------

export const CHANGELOG_FILE = 'CHANGELOG.md';
export const RELEASES_FILE = 'frontend/src/lib/changelog/releases.json';
export const RELEASES_MARKER = '<!-- changelog:releases -->';
const SECTION_TITLES = {
  added: 'Added',
  changed: 'Changed',
  deprecated: 'Deprecated',
  removed: 'Removed',
  fixed: 'Fixed',
  security: 'Security',
  internal: 'Internal',
};
// At most 6 digits, as in the marker API and migration 0028: the app must be able to record every release.
// No leading zero: release-helpers.sh calculates the next version, and Bash reads 08 as a bad octal number.
const VERSION = /^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$/;
const DATE = /^[0-9]{4}-[0-9]{2}-[0-9]{2}$/;

/** The three numbers of an `X.Y.Z` version, or null. */
export function parseVersion(version) {
  const m = VERSION.exec(version ?? '');
  return m ? m.slice(1, 4).map(Number) : null;
}

/** Negative, zero or positive, comparing two parsed versions part by part as numbers. */
export function compareVersions(a, b) {
  const x = parseVersion(a);
  const y = parseVersion(b);
  if (!x || !y) throw new ChangelogError([`cannot compare "${a}" and "${b}": a version is X.Y.Z`]);
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] - y[i];
  return 0;
}

function readReleases(root) {
  const full = path.join(root, RELEASES_FILE);
  if (!fs.existsSync(full)) return [];
  return JSON.parse(fs.readFileSync(full, 'utf8')).releases;
}

function readChangelog(root) {
  const full = path.join(root, CHANGELOG_FILE);
  const text = fs.existsSync(full) ? fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n') : '';
  if (!text.includes(RELEASES_MARKER)) {
    throw new ChangelogError([`${CHANGELOG_FILE} has no ${RELEASES_MARKER} line`]);
  }
  return text;
}

/** The newest version that has a section in CHANGELOG.md, or undefined. */
function newestSection(changelog) {
  return /^## \[([0-9]+\.[0-9]+\.[0-9]+)\]/m.exec(changelog)?.[1];
}

/** Whether CHANGELOG.md has a section of this version. A version that a note only mentions is not one. */
function hasSection(changelog, version) {
  return changelog.split('\n').some((line) => line.startsWith(`## [${version}]`));
}

/** A pull request title as one safe line. The title is text that anyone can write. */
function oneLine(title) {
  return title.replace(/[\u0000-\u001f\u007f]+/g, ' ').trim();
}

function renderSection(version, date, fragments, fallbackTitle) {
  const lines = [`## [${version}] - ${date}`, ''];
  let any = false;
  for (const type of Object.keys(SECTION_TITLES)) {
    const ofType = fragments.filter((f) => f.type === type);
    if (ofType.length === 0) continue;
    any = true;
    lines.push(`### ${SECTION_TITLES[type]}`, '');
    for (const f of ofType) {
      const refs = f.refs.length ? ` (${f.refs.join(', ')})` : '';
      if (f.headline) lines.push(`- **${f.headline}**${refs}`);
      if (f.body) lines.push(...f.body.split('\n').map((l) => (f.headline ? `  ${l}` : l)));
      else if (!f.headline) lines.push('- (no text)');
    }
    lines.push('');
  }
  if (!any) lines.push(fallbackTitle ? `- ${fallbackTitle}` : '_No user-facing changes._', '');
  return lines.join('\n');
}

/**
 * Writes the release of `version` into CHANGELOG.md and releases.json and deletes the fragments.
 * Validates everything before it writes anything, and puts every file back when a write fails, so the
 * same command can run again.
 *
 * `fallbackTitle` is the merged pull request's title. It is used only when there is no fragment at all,
 * which the gate prevents for shipped code: a merge that needed none (a `fix:` that touches only CI), or
 * one an admin merged past the gate. The release must still say something, so the title goes into
 * CHANGELOG.md. It does not go into releases.json: it is written for reviewers, not for users.
 */
export function release(root, version, date, fallbackTitle = '') {
  if (!parseVersion(version)) throw new ChangelogError([`the version "${version}" is not X.Y.Z (digits only, at most 6 each, no leading zero)`]);
  if (!DATE.test(date)) throw new ChangelogError([`the date "${date}" is not YYYY-MM-DD`]);
  const fragments = readFragments(root);
  const releases = readReleases(root);
  const changelog = readChangelog(root);
  // Releases before the fragments are in CHANGELOG.md only, so both files say what is recorded.
  if (releases.some((r) => r.version === version) || hasSection(changelog, version)) {
    throw new ChangelogError([
      `${version} is already recorded`,
      `If an earlier run was interrupted: git restore ${CHANGELOG_FILE} ${RELEASES_FILE} ${FRAGMENT_DIR}, then run this again`,
    ]);
  }
  for (const newest of [releases[0]?.version, newestSection(changelog)]) {
    if (newest && compareVersions(version, newest) <= 0) {
      throw new ChangelogError([`${version} is not greater than the newest recorded release, ${newest}`]);
    }
  }

  const entries = fragments
    .filter((f) => USER_TYPES.includes(f.type))
    .sort((a, b) => USER_TYPES.indexOf(a.type) - USER_TYPES.indexOf(b.type))
    .map((f) => ({ type: f.type, headline: f.headline, refs: f.refs }));
  const nextReleases = [{ version, date, entries }, ...releases];
  const at = changelog.indexOf(RELEASES_MARKER) + RELEASES_MARKER.length;
  const section = renderSection(version, date, fragments, fragments.length === 0 ? oneLine(fallbackTitle) : '');
  const nextChangelog = `${changelog.slice(0, at)}\n\n${section}${changelog.slice(at).replace(/^\n+/, '\n')}`;

  fs.mkdirSync(path.dirname(path.join(root, RELEASES_FILE)), { recursive: true });
  const fragmentFiles = fragments.map((f) => path.join(root, FRAGMENT_DIR, f.file));
  const releasesFile = path.join(root, RELEASES_FILE);
  const changelogFile = path.join(root, CHANGELOG_FILE);
  const before = [releasesFile, changelogFile, ...fragmentFiles].map((file) => ({ file, content: readIfThere(file) }));
  try {
    fs.writeFileSync(releasesFile, `${JSON.stringify({ releases: nextReleases }, null, 2)}\n`);
    fs.writeFileSync(changelogFile, nextChangelog.replace(/\n+$/, '\n'));
    for (const file of fragmentFiles) fs.unlinkSync(file);
  } catch (e) {
    restore(before, e);
    throw e;
  }
}

function readIfThere(file) {
  try {
    return fs.readFileSync(file, 'utf8');
  } catch (e) {
    if (e.code === 'ENOENT') return null;
    throw e;
  }
}

/** Puts files back after `cause`. Throws a ChangelogError that names the ones it could not put back. */
function restore(before, cause) {
  const problems = [];
  for (const { file, content } of before) {
    try {
      // A file that still has its content is left alone: it can be the one that refuses a write.
      if (readIfThere(file) === content) continue;
      if (content === null) fs.unlinkSync(file);
      else fs.writeFileSync(file, content);
    } catch (e) {
      problems.push(`could not put ${file} back (${e.message}): use git restore`);
    }
  }
  if (problems.length) throw new ChangelogError([`the release failed: ${cause.message}`, ...problems]);
}

class UsageError extends Error {}

function option(args, name) {
  const i = args.indexOf(name);
  if (i < 0) return undefined;
  if (i + 1 >= args.length) throw new UsageError(`${name} needs a value`);
  return args[i + 1];
}

function required(args, name) {
  const value = option(args, name);
  if (value === undefined || value === '') throw new UsageError(`${name} is required`);
  return value;
}

/**
 * The changes in `git diff --name-status --find-renames -z` output: a status and its path, each ended by a
 * NUL; a rename has the old path before the new one. Without -z git quotes and escapes a path that is
 * not ASCII, and no path rule would match it.
 */
export function parseNameStatus(out) {
  const fields = out.split('\0');
  const changes = [];
  for (let i = 0; i + 1 < fields.length;) {
    const status = fields[i++].charAt(0);
    if (status === 'R') changes.push({ status, from: fields[i++], path: fields[i++] });
    else changes.push({ status, path: fields[i++] });
  }
  return changes;
}

function diffChanges(base, head) {
  const out = execFileSync('git', ['diff', '--name-status', '--find-renames', '-z', `${base}...${head}`], { encoding: 'utf8' });
  return parseNameStatus(out);
}

export function main(argv, root = process.cwd()) {
  const [command, ...args] = argv;
  try {
    switch (command) {
      case 'validate': {
        const fragments = readFragments(root);
        console.log(`${fragments.length} fragment(s) valid`);
        return 0;
      }
      case 'gate': {
        const result = gate(diffChanges(required(args, '--base'), required(args, '--head')));
        (result.ok ? console.log : console.error)(result.reason);
        return result.ok ? 0 : 1;
      }
      case 'new': {
        const [type, slug] = args;
        if (!TYPES.includes(type) || !slug) throw new UsageError(`usage: new <${TYPES.join('|')}> <slug> --headline "…" [--refs …]`);
        console.log(newFragment(root, type, slug, option(args, '--headline'), option(args, '--refs')));
        return 0;
      }
      case 'release': {
        const [version] = args;
        if (!version) throw new UsageError('usage: release <X.Y.Z> [--date YYYY-MM-DD] [--fallback-title "…"]');
        release(root, version, option(args, '--date') ?? new Date().toISOString().slice(0, 10),
          option(args, '--fallback-title'));
        console.log(`released ${version}`);
        return 0;
      }
      default:
        throw new UsageError('usage: changelog.mjs validate | gate --base <sha> --head <sha> | new <type> <slug> --headline "…"'
          + ' | release <X.Y.Z> [--date YYYY-MM-DD] [--fallback-title "…"]');
    }
  } catch (e) {
    if (e instanceof ChangelogError) {
      console.error(e.problems.join('\n'));
      return 1;
    }
    if (e instanceof UsageError) {
      console.error(e.message);
      return 2;
    }
    throw e;
  }
}

if (process.argv[1] && fileURLToPath(import.meta.url) === path.resolve(process.argv[1])) {
  process.exitCode = main(process.argv.slice(2));
}
