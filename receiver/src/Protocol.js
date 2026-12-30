// Checks requests and turns results and failures into answers.
// The protocol is described in docs/technical/protocol.md.

const PROTOCOL_VERSION = 1;
const MAX_ARCHIVE_BYTES = 35 * 1024 * 1024;
const MAX_BODY_CHARS = Math.ceil(MAX_ARCHIVE_BYTES / 3) * 4 + 64 * 1024;
const LOCK_WAIT_MS = 30 * 1000;

const DOCUMENT_ID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/;
const SHA256_HEX = /^[0-9a-f]{64}$/;

/**
 * @typedef {{ id: string, name: string, path: string[] }} TabletDocument
 * @typedef {{ size: number, sha256: string, data: string }} Archive
 * @typedef {{ version: number, key: string, action: string, code?: string,
 *             document?: TabletDocument, archive?: Archive }} BackupRequest
 */

/** A failure the tablet can understand. */
class RequestError extends Error {
  /**
   * @param {string} code
   * @param {boolean} [retryable]
   */
  constructor(code, retryable = false) {
    super(code);
    this.code = code;
    this.retryable = retryable;
  }
}

/**
 * @param {string} body
 * @returns {object}
 */
function respond_(body) {
  try {
    return { ok: true, receipt: handle_(body) };
  } catch (error) {
    if (error instanceof RequestError) {
      return { ok: false, error: { code: error.code, retryable: error.retryable } };
    }
    // The message may quote private data, so only the type is logged.
    console.error('Unexpected failure: %s', error instanceof Error ? error.name : 'unknown');
    return { ok: false, error: { code: 'drive_error', retryable: true } };
  }
}

/**
 * @param {string} body
 * @returns {object}
 */
function handle_(body) {
  if (body.length > MAX_BODY_CHARS) {
    throw new RequestError('too_large');
  }
  const request = parse_(body);
  if (request.action === 'pair') {
    // Also checked before waiting for the lock, which anyone could keep busy.
    requirePairingOpen_();
    return withLock_(() => pair_(request.key, request.code));
  }
  authenticate_(request.key);

  switch (request.action) {
    case 'ping':
      return {};
    case 'put': {
      const document = checkDocument_(request.document);
      const archive = checkArchive_(request.archive);
      return withLock_(() => putDocument_(document, archive));
    }
    case 'move': {
      const document = checkDocument_(request.document);
      return withLock_(() => moveDocument_(document));
    }
    case 'retire': {
      const document = checkDocument_(request.document);
      return withLock_(() => retireDocument_(document));
    }
    default:
      throw new RequestError('invalid_request');
  }
}

/**
 * @param {string} body
 * @returns {BackupRequest}
 */
function parse_(body) {
  let request;
  try {
    request = JSON.parse(body);
  } catch {
    throw new RequestError('invalid_request');
  }
  if (typeof request !== 'object' || request === null) {
    throw new RequestError('invalid_request');
  }
  if (request.version !== PROTOCOL_VERSION) {
    throw new RequestError('unsupported_version');
  }
  return request;
}

/**
 * @param {unknown} value
 * @returns {TabletDocument}
 */
function checkDocument_(value) {
  const document = /** @type {TabletDocument} */ (value);
  const valid =
    typeof document === 'object' &&
    document !== null &&
    typeof document.id === 'string' &&
    DOCUMENT_ID.test(document.id) &&
    isName_(document.name) &&
    Array.isArray(document.path) &&
    document.path.length <= 50 &&
    document.path.every(isName_);
  if (!valid) {
    throw new RequestError('invalid_request');
  }
  return document;
}

/**
 * @param {unknown} value
 * @returns {boolean}
 */
function isName_(value) {
  return typeof value === 'string' && value.length > 0 && value.length <= 500;
}

/**
 * @param {unknown} value
 * @returns {Archive}
 */
function checkArchive_(value) {
  const archive = /** @type {Archive} */ (value);
  const valid =
    typeof archive === 'object' &&
    archive !== null &&
    Number.isInteger(archive.size) &&
    archive.size > 0 &&
    typeof archive.sha256 === 'string' &&
    SHA256_HEX.test(archive.sha256) &&
    typeof archive.data === 'string';
  if (!valid) {
    throw new RequestError('invalid_request');
  }
  if (archive.size > MAX_ARCHIVE_BYTES) {
    throw new RequestError('too_large');
  }
  return archive;
}

/**
 * Runs one change at a time, so two requests cannot create the same folder.
 *
 * @template T
 * @param {() => T} change
 * @returns {T}
 */
function withLock_(change) {
  const lock = LockService.getScriptLock();
  if (!lock.tryLock(LOCK_WAIT_MS)) {
    throw new RequestError('busy', true);
  }
  try {
    return change();
  } finally {
    lock.releaseLock();
  }
}
