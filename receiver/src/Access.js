// Decides which tablet may send backups.
//
// The tablet creates its own key and sends it once, while pairing is open, with
// the code that only the owner can see. Only a hash of the key is kept here.

const KEY_HASH_PROPERTY = 'keyHash';
const PAIRING_ENDS_PROPERTY = 'pairingEnds';
const PAIRING_CODE_PROPERTY = 'pairingCode';
const PAIRING_MS = 30 * 60 * 1000;
const TABLET_KEY = /^[0-9a-f]{64}$/;

// Without characters that are easy to confuse, such as 1, I, 0 and O. Eight of
// them give more than 150,000 million codes, too many to guess in 30 minutes.
const CODE_CHARACTERS = 'ACDEFGHJKMNPQRTUVWXY34679';
const CODE_LENGTH = 8;

/** @returns {string} The code that the owner must type on the tablet. */
function openPairing_() {
  const code = newCode_();
  PropertiesService.getScriptProperties().setProperties({
    [PAIRING_ENDS_PROPERTY]: String(Date.now() + PAIRING_MS),
    [PAIRING_CODE_PROPERTY]: sha256Hex_(code),
  });
  return `${code.slice(0, CODE_LENGTH / 2)}-${code.slice(CODE_LENGTH / 2)}`;
}

/** @returns {string} */
function newCode_() {
  const random = sha256Hex_(Utilities.getUuid());
  let code = '';
  for (let i = 0; i < CODE_LENGTH; i += 1) {
    const number = parseInt(random.slice(i * 4, i * 4 + 4), 16);
    code += CODE_CHARACTERS[number % CODE_CHARACTERS.length];
  }
  return code;
}

/** Fails unless the owner opened pairing during the last 30 minutes. */
function requirePairingOpen_() {
  const ends = PropertiesService.getScriptProperties().getProperty(PAIRING_ENDS_PROPERTY);
  if (!(Date.now() < Number(ends))) {
    throw new RequestError('pairing_closed');
  }
}

/**
 * Accepts the first tablet that sends the owner's code, then closes pairing.
 *
 * @param {unknown} key
 * @param {unknown} code
 * @returns {object}
 */
function pair_(key, code) {
  requirePairingOpen_();
  if (typeof key !== 'string' || !TABLET_KEY.test(key)) {
    throw new RequestError('invalid_request');
  }
  const properties = PropertiesService.getScriptProperties();
  const typed = typeof code === 'string' ? code.slice(0, 50).toUpperCase() : '';
  const expected = properties.getProperty(PAIRING_CODE_PROPERTY);
  if (!expected || sha256Hex_(typed.replace(/[^A-Z0-9]/g, '')) !== expected) {
    throw new RequestError('wrong_code');
  }
  properties.setProperty(KEY_HASH_PROPERTY, sha256Hex_(key));
  closePairing_();
  return {};
}

function closePairing_() {
  const properties = PropertiesService.getScriptProperties();
  properties.deleteProperty(PAIRING_ENDS_PROPERTY);
  properties.deleteProperty(PAIRING_CODE_PROPERTY);
}

function revokeKey_() {
  PropertiesService.getScriptProperties().deleteProperty(KEY_HASH_PROPERTY);
  closePairing_();
}

/** @param {unknown} key */
function authenticate_(key) {
  // Checked first, so that junk does not use up the owner's Google quota.
  if (typeof key !== 'string' || !TABLET_KEY.test(key)) {
    throw new RequestError('unauthorized');
  }
  const expected = PropertiesService.getScriptProperties().getProperty(KEY_HASH_PROPERTY);
  // Comparing hashes keeps response times from revealing parts of the key.
  if (!expected || sha256Hex_(key) !== expected) {
    throw new RequestError('unauthorized');
  }
}

/**
 * @param {string | number[]} value
 * @returns {string}
 */
function sha256Hex_(value) {
  const algorithm = Utilities.DigestAlgorithm.SHA_256;
  const digest =
    typeof value === 'string'
      ? Utilities.computeDigest(algorithm, value, Utilities.Charset.UTF_8)
      : Utilities.computeDigest(algorithm, value);
  // Apps Script bytes go from -128 to 127.
  return digest.map((byte) => (byte & 0xff).toString(16).padStart(2, '0')).join('');
}
