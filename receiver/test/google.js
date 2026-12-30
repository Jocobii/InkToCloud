// Loads the receiver with an in-memory version of the Google services it uses.

import { createHash, randomUUID } from 'node:crypto';
import { readFileSync, readdirSync } from 'node:fs';
import vm from 'node:vm';

const SOURCE = new URL('../src/', import.meta.url);

/** Mimics the parts of the Drive API that the receiver calls. */
class FakeDrive {
  constructor() {
    this.items = new Map();
    this.uploads = 0;
    this.failure = null;
    /** Stores incomplete files, as a fault in Drive would. */
    this.damage = false;
    this.revisions = new Map();
    this.revisionFailure = null;
    this.Revisions = {
      update: (metadata, fileId, revisionId) => {
        if (this.revisionFailure) {
          throw this.revisionFailure;
        }
        const revision = this.revisions.get(revisionId);
        if (revision?.fileId !== fileId) {
          throw Object.assign(new Error('Revision not found'), { details: { code: 404 } });
        }
        Object.assign(revision, metadata);
      },
    };
    this.Files = {
      create: (metadata, blob, options) => this.#create(metadata, blob, options),
      update: (metadata, id, blob, options) => this.#update(metadata, id, blob, options),
      get: (id) => ({ ...this.#find(id) }),
      list: ({ q }) => ({ files: this.#search(q) }),
    };
  }

  /** The content of every version that Drive must never delete. */
  keptVersions() {
    return [...this.revisions.values()]
      .filter((revision) => revision.keepForever)
      .map((revision) => revision.content.toString());
  }

  /** Every visible file as "Folder/Subfolder/file". */
  paths() {
    const pathOf = (item) => {
      const parent = item.parents && this.items.get(item.parents[0]);
      return parent ? `${pathOf(parent)}/${item.name}` : item.name;
    };
    return [...this.items.values()]
      .filter((item) => !item.mimeType && !item.trashed)
      .map(pathOf)
      .sort();
  }

  #create(metadata, blob) {
    this.#maybeFail();
    const item = { id: `drive-${this.items.size + 1}`, ...metadata };
    this.items.set(item.id, item);
    this.#upload(item, blob);
    return { ...item };
  }

  #update(metadata, id, blob, options) {
    this.#maybeFail();
    const item = this.#find(id);
    const appProperties = { ...item.appProperties, ...metadata.appProperties };
    Object.assign(item, metadata, { appProperties });
    if (options.addParents) {
      const removed = (options.removeParents ?? '').split(',');
      item.parents = [...item.parents.filter((p) => !removed.includes(p)), options.addParents];
    }
    this.#upload(item, blob);
    return { ...item };
  }

  #upload(item, blob) {
    if (blob) {
      this.uploads += 1;
      item.content = this.damage ? blob.bytes.subarray(1) : blob.bytes;
      item.headRevisionId = `revision-${this.revisions.size + 1}`;
      this.revisions.set(item.headRevisionId, { fileId: item.id, content: item.content });
      item.sha256Checksum = createHash('sha256').update(item.content).digest('hex');
    }
  }

  #find(id) {
    const item = this.items.get(id);
    if (!item) {
      throw Object.assign(new Error('File not found'), { details: { code: 404 } });
    }
    return item;
  }

  #search(query) {
    const match = /^name = '(.*)' and '(.*)' in parents and trashed = false$/s.exec(query);
    if (!match) {
      throw new Error(`Unsupported query: ${query}`);
    }
    const name = match[1].replace(/\\(.)/gs, '$1');
    return [...this.items.values()].filter(
      (item) => item.name === name && item.parents?.includes(match[2]) && !item.trashed,
    );
  }

  #maybeFail() {
    if (this.failure) {
      throw this.failure;
    }
  }
}

const signed = (buffer) => [...buffer].map((byte) => (byte > 127 ? byte - 256 : byte));

/** Returns a fresh receiver and the fake services behind it. */
export function startReceiver() {
  const properties = new Map();
  const drive = new FakeDrive();
  const state = { now: Date.parse('2026-12-30T08:00:00Z'), locked: false, logs: [] };
  const log = (...args) => state.logs.push(args.join(' '));

  const context = vm.createContext({
    console: { log, error: log },
    Date: { now: () => state.now },
    Drive: drive,
    PropertiesService: {
      getScriptProperties: () => ({
        getProperty: (name) => properties.get(name) ?? null,
        setProperty: (name, value) => properties.set(name, value),
        setProperties: (values) =>
          Object.entries(values).forEach(([name, value]) => properties.set(name, value)),
        deleteProperty: (name) => properties.delete(name),
      }),
    },
    LockService: {
      getScriptLock: () => ({
        tryLock: () => !state.locked && (state.locked = true),
        releaseLock: () => (state.locked = false),
      }),
    },
    ContentService: {
      MimeType: { JSON: 'json' },
      createTextOutput: (text) => ({ text, setMimeType: () => ({ text }) }),
    },
    Utilities: {
      DigestAlgorithm: { SHA_256: 'sha256' },
      Charset: { UTF_8: 'utf8' },
      computeDigest: (algorithm, value) => {
        const data = typeof value === 'string' ? value : Buffer.from(value);
        return signed(createHash(algorithm).update(data).digest());
      },
      getUuid: () => randomUUID(),
      base64Decode: (text) => {
        if (!/^[A-Za-z0-9+/]*={0,2}$/.test(text)) {
          throw new Error('Could not decode string.');
        }
        return signed(Buffer.from(text, 'base64'));
      },
      newBlob: (bytes, type, name) => ({ bytes: Buffer.from(bytes), type, name }),
    },
  });

  for (const file of readdirSync(SOURCE).filter((name) => name.endsWith('.js'))) {
    vm.runInContext(readFileSync(new URL(file, SOURCE), 'utf8'), context, { filename: file });
  }

  return {
    drive,
    properties,
    state,
    /** Returns the code that setup shows to the owner. */
    setup: () => {
      context.setup();
      return state.logs.at(-1).match(/[A-Z0-9]{4}-[A-Z0-9]{4}$/)[0];
    },
    disconnectTablet: () => context.disconnectTablet(),
    postRaw: (contents) => JSON.parse(context.doPost({ postData: { contents } }).text),
    post(request) {
      return this.postRaw(JSON.stringify(request));
    },
  };
}
