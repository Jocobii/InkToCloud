// Checks a deployed receiver with one real .rmdoc file.
//
// Run setup in Apps Script first. The key created here is thrown away at the
// end, so run setup again before connecting a tablet.

import { createHash, randomBytes, randomUUID } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { stdin, stdout, exit, argv } from 'node:process';
import { createInterface } from 'node:readline/promises';

const DEPLOYMENT_URL = /^https:\/\/script\.google\.com\/macros\/s\/[\w-]+\/exec$/;

async function main() {
  const file = argv[2];
  if (!file) {
    throw new Error('Usage: node scripts/check-deployment.js path/to/document.rmdoc');
  }
  const content = await readFile(file);
  const { url, code } = await askOwner();

  const key = randomBytes(32).toString('hex');
  const document = { id: randomUUID(), name: 'Deployment check', path: ['Test folder'] };
  const archive = {
    size: content.length,
    sha256: createHash('sha256').update(content).digest('hex'),
    data: content.toString('base64'),
  };
  const send = (action, fields) => post(url, { version: 1, key, action, ...fields });

  await check('Pair', () => send('pair', { code }));
  await check('Refuse a wrong key', async () => {
    const answer = await post(url, { version: 1, key: 'wrong', action: 'ping' });
    if (answer.error?.code !== 'unauthorized') {
      throw new Error('a wrong key was not refused');
    }
    return { ok: true };
  });
  await check('Upload', () => send('put', { document, archive }));
  await check('Upload again', () => send('put', { document, archive }));
  await check('Rename and move', () =>
    send('move', { document: { ...document, name: 'Deployment check renamed', path: ['Moved'] } }),
  );
  console.log('\nAll good. In Drive, open InkToCloud > Editable > Moved.');
  console.log('There should be one file, "Deployment check renamed.rmdoc".');
}

async function askOwner() {
  const terminal = createInterface({ input: stdin, output: stdout });
  try {
    const url = (await terminal.question('Web app URL: ')).trim();
    if (!DEPLOYMENT_URL.test(url)) {
      throw new Error('that is not a web app URL; it must end in /exec');
    }
    const code = await terminal.question('Code shown by setup: ');
    return { url, code };
  } finally {
    terminal.close();
  }
}

async function check(name, action) {
  const start = Date.now();
  const answer = await action();
  if (!answer.ok) {
    throw new Error(`${name}: ${answer.error.code}`);
  }
  console.log(`ok  ${name} (${((Date.now() - start) / 1000).toFixed(1)} s)`);
}

async function post(url, request) {
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  });
  const text = await response.text();
  try {
    return JSON.parse(text);
  } catch {
    throw new Error(
      `Google returned a web page instead of an answer (HTTP ${response.status}). ` +
        'Check that access is set to "Anyone".',
    );
  }
}

main().catch((error) => {
  console.error(`\nFailed. ${error.message}`);
  exit(1);
});
