import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { test } from 'node:test';

import { startReceiver } from './google.js';

const KEY = 'a'.repeat(64);
const OTHER_KEY = 'b'.repeat(64);
const ID = '3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90';
const OTHER_ID = '7c1b2d3e-5b7d-4e8a-9c21-7d4e5f6a8b91';
const MINUTE = 60 * 1000;

const failure = (code, retryable = false) => ({ ok: false, error: { code, retryable } });

function archiveOf(content) {
  const data = Buffer.from(content);
  return {
    size: data.length,
    sha256: createHash('sha256').update(data).digest('hex'),
    data: data.toString('base64'),
  };
}

const put = (document, content = 'ink') => ({
  version: 1,
  key: KEY,
  action: 'put',
  document: { id: ID, name: 'Emotions', path: [], ...document },
  archive: archiveOf(content),
});

const change = (action, document) => ({
  version: 1,
  key: KEY,
  action,
  document: { id: ID, name: 'Emotions', path: [], ...document },
});

const pair = (key, code) => ({ version: 1, key, action: 'pair', code });

function pairedReceiver() {
  const receiver = startReceiver();
  const code = receiver.setup();
  assert.equal(receiver.post(pair(KEY, code)).ok, true);
  return receiver;
}

test('pairing accepts one tablet and then closes', () => {
  const receiver = pairedReceiver();

  const second = receiver.post(pair(OTHER_KEY));

  assert.deepEqual(second, failure('pairing_closed'));
  assert.equal(receiver.post({ version: 1, key: KEY, action: 'ping' }).ok, true);
});

test('pairing is closed before setup and after 30 minutes', () => {
  const receiver = startReceiver();
  assert.deepEqual(receiver.post(pair(KEY)), failure('pairing_closed'));

  const code = receiver.setup();
  receiver.state.now += 30 * MINUTE;

  assert.deepEqual(receiver.post(pair(KEY, code)), failure('pairing_closed'));
});

test('a weak key is refused and pairing stays open', () => {
  const receiver = startReceiver();
  const code = receiver.setup();

  assert.deepEqual(receiver.post(pair('1234', code)), failure('invalid_request'));
  assert.equal(receiver.post(pair(KEY, code)).ok, true);
});

test('only someone who sees the code can connect', () => {
  const receiver = pairedReceiver();
  const code = receiver.setup();

  for (const wrong of [undefined, '', 'AAAA-AAAA', { length: 8 }, code.slice(1)]) {
    assert.deepEqual(receiver.post(pair(OTHER_KEY, wrong)), failure('wrong_code'));
  }

  const typed = ` ${code.toLowerCase().replace('-', ' ')} `;
  assert.equal(receiver.post(pair(OTHER_KEY, typed)).ok, true);
  assert.deepEqual(receiver.post(pair(KEY, code)), failure('pairing_closed'));
});

test('every setup gives a new code', () => {
  const receiver = startReceiver();
  const old = receiver.setup();
  const code = receiver.setup();

  assert.notEqual(old, code);
  assert.ok(![...receiver.properties.values()].join().includes(code.replace('-', '')));
  assert.deepEqual(receiver.post(pair(KEY, old)), failure('wrong_code'));
});

test('strangers do not keep the tablet waiting', () => {
  const receiver = pairedReceiver();
  receiver.state.locked = true;

  assert.deepEqual(receiver.post(pair(OTHER_KEY)), failure('pairing_closed'));
});

test('the key itself is never stored or logged', () => {
  const receiver = pairedReceiver();

  assert.ok(![...receiver.properties.values()].includes(KEY));
  assert.ok(!receiver.state.logs.join().includes(KEY));
});

test('requests with a wrong, missing or revoked key change nothing', () => {
  const receiver = pairedReceiver();
  for (const key of [OTHER_KEY, '', undefined, 7]) {
    assert.deepEqual(receiver.post({ ...put(), key }), failure('unauthorized'));
  }

  receiver.disconnectTablet();

  assert.deepEqual(receiver.post(put()), failure('unauthorized'));
  assert.deepEqual(receiver.drive.paths(), []);
});

test('a document is saved in the same folders as on the tablet', () => {
  const receiver = pairedReceiver();
  const request = put({ path: ['Psicología', 'Semester 1'] }, 'first version');

  const answer = receiver.post(request);

  const { size, sha256 } = request.archive;
  assert.deepEqual(answer, { ok: true, receipt: { id: ID, size, sha256 } });
  assert.deepEqual(receiver.drive.paths(), [
    'InkToCloud/Editable/Psicología/Semester 1/Emotions.rmdoc',
  ]);
});

test('a new version updates the same file', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'first version'));
  receiver.post(put({}, 'second version'));

  const [file] = [...receiver.drive.items.values()].filter((item) => item.content);
  assert.equal(receiver.drive.paths().length, 1);
  assert.equal(file.content.toString(), 'second version');
});

test('repeating a request does not upload again', () => {
  const receiver = pairedReceiver();
  const first = receiver.post(put());

  assert.deepEqual(receiver.post(put()), first);
  assert.equal(receiver.drive.uploads, 1);
});

test('renaming and moving keep the same file', () => {
  const receiver = pairedReceiver();
  receiver.post(put({ path: ['Old'] }));

  const answer = receiver.post(change('move', { name: "Feelings '26 \\ new", path: ['New'] }));

  assert.deepEqual(answer, { ok: true, receipt: { id: ID } });
  assert.deepEqual(receiver.drive.paths(), ["InkToCloud/Editable/New/Feelings '26 \\ new.rmdoc"]);
  assert.equal(receiver.drive.uploads, 1);
});

test('documents with the same name are both kept', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'one'));
  receiver.post(put({ id: OTHER_ID }, 'two'));
  receiver.post(put({}, 'one, edited'));

  assert.deepEqual(receiver.drive.paths(), [
    'InkToCloud/Editable/Emotions (7c1b2d3e).rmdoc',
    'InkToCloud/Editable/Emotions.rmdoc',
  ]);
});

test('a retired document is kept and can come back', () => {
  const receiver = pairedReceiver();
  receiver.post(put({ path: ['Work'] }));

  receiver.post(change('retire', { path: ['Work'] }));
  assert.deepEqual(receiver.drive.paths(), ['InkToCloud/No longer on tablet/Emotions.rmdoc']);

  receiver.post(put({ path: ['Work'] }));
  assert.deepEqual(receiver.drive.paths(), ['InkToCloud/Editable/Work/Emotions.rmdoc']);
});

test('moving or retiring an unknown document is reported', () => {
  const receiver = pairedReceiver();

  assert.deepEqual(receiver.post(change('move')), failure('unknown_document'));
  assert.deepEqual(receiver.post(change('retire')), failure('unknown_document'));
});

test('files and folders the owner removed are created again', () => {
  const receiver = pairedReceiver();
  receiver.post(put({ path: ['Work'] }));
  for (const item of receiver.drive.items.values()) {
    item.trashed = item.name === 'Work' || item.name === 'Emotions.rmdoc';
  }

  receiver.post(put({ path: ['Work'] }));

  assert.deepEqual(receiver.drive.paths(), ['InkToCloud/Editable/Work/Emotions.rmdoc']);
});

test('a damaged archive is refused before anything is saved', () => {
  const receiver = pairedReceiver();
  const good = put();
  const damaged = [
    { ...good.archive, data: Buffer.from('INK').toString('base64') },
    { ...good.archive, size: good.archive.size + 1 },
    { ...good.archive, data: '***' },
  ];

  for (const archive of damaged) {
    assert.deepEqual(receiver.post({ ...good, archive }), failure('invalid_archive', true));
  }
  assert.deepEqual(receiver.drive.paths(), []);
});

test('malformed requests are refused', () => {
  const receiver = pairedReceiver();
  const cases = [
    { ...put(), action: 'delete' },
    { ...put(), action: 'constructor' },
    { ...put(), document: undefined },
    { ...put(), archive: undefined },
    put({ id: '../../etc/passwd' }),
    put({ id: "x' or name != '" }),
    put({ name: '' }),
    put({ path: 'Work' }),
    put({ path: ['Work', 7] }),
  ];

  for (const request of cases) {
    assert.deepEqual(receiver.post(request), failure('invalid_request'), JSON.stringify(request));
  }
  for (const text of ['', 'not JSON', 'null', '[]"']) {
    assert.deepEqual(receiver.postRaw(text), failure('invalid_request'), text);
  }
  assert.deepEqual(receiver.post({ ...put(), version: 2 }), failure('unsupported_version'));
});

test('oversized archives are refused', () => {
  const receiver = pairedReceiver();
  const request = put();
  request.archive.size = 35 * 1024 * 1024 + 1;

  assert.deepEqual(receiver.post(request), failure('too_large'));
});

test('a request waits its turn', () => {
  const receiver = pairedReceiver();
  receiver.state.locked = true;

  assert.deepEqual(receiver.post(put()), failure('busy', true));
});

test('a Drive failure can be retried and reveals nothing private', () => {
  const receiver = pairedReceiver();
  receiver.drive.failure = new Error('Quota exceeded while saving Emotions.rmdoc');

  assert.deepEqual(receiver.post(put()), failure('drive_error', true));
  assert.ok(!receiver.state.logs.join().includes('Emotions'));

  receiver.drive.failure = null;
  assert.equal(receiver.post(put()).ok, true);
});

test('an incomplete file in Drive is reported and then replaced', () => {
  const receiver = pairedReceiver();
  receiver.drive.damage = true;
  assert.deepEqual(receiver.post(put()), failure('drive_error', true));
  assert.deepEqual(receiver.post(put()), failure('drive_error', true));

  receiver.drive.damage = false;
  assert.equal(receiver.post(put()).ok, true);

  const files = [...receiver.drive.items.values()].filter((item) => item.content);
  assert.deepEqual(
    files.map((file) => file.content.toString()),
    ['ink'],
  );
});

test('a backup the owner replaced by hand is saved again', () => {
  const receiver = pairedReceiver();
  receiver.post(put());
  const [file] = [...receiver.drive.items.values()].filter((item) => item.content);
  receiver.drive.Files.update({}, file.id, { bytes: Buffer.from('other') }, {});

  assert.equal(receiver.post(put()).ok, true);
  assert.equal(file.content.toString(), 'ink');
});

test('one replaced version a day is kept for good', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'monday'));
  receiver.post(put({}, 'monday, edited'));
  receiver.post(put({}, 'monday, edited again'));
  assert.deepEqual(receiver.drive.keptVersions(), ['monday']);

  receiver.state.now += 24 * 60 * MINUTE;
  receiver.post(put({}, 'tuesday'));
  assert.deepEqual(receiver.drive.keptVersions(), ['monday', 'monday, edited again']);
});

test('a stolen key cannot erase the last good version', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'good'));
  receiver.state.now += 24 * 60 * MINUTE;

  for (let i = 0; i < 150; i += 1) {
    receiver.post(put({}, `junk ${i}`));
  }

  assert.deepEqual(receiver.drive.keptVersions(), ['good']);
});

test('backups continue when Drive cannot keep more versions', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'first'));
  receiver.drive.revisionFailure = Object.assign(new Error('Limit'), { details: { code: 403 } });

  assert.equal(receiver.post(put({}, 'second')).ok, true);
  assert.ok(receiver.state.logs.join().includes('could not be kept'));
});

test('nothing is replaced if keeping the old version fails for a moment', () => {
  const receiver = pairedReceiver();
  receiver.post(put({}, 'first'));
  receiver.drive.revisionFailure = Object.assign(new Error('Busy'), { details: { code: 503 } });

  assert.deepEqual(receiver.post(put({}, 'second')), failure('drive_error', true));
  const [file] = [...receiver.drive.items.values()].filter((item) => item.content);
  assert.equal(file.content.toString(), 'first');
});
