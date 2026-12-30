// Decides which tablet may send backups.
//
// The tablet creates its own key and sends it once, while pairing is open. Only
// a hash is kept here, so nobody has to see or copy the key.

const KEY_HASH_PROPERTY = 'keyHash';
const PAIRING_ENDS_PROPERTY = 'pairingEnds';
const PAIRING_MS = 30 * 60 * 1000;
const TABLET_KEY = /^[0-9a-f]{64}$/;

function openPairing_() {
  PropertiesService.getScriptProperties().setProperty(
    PAIRING_ENDS_PROPERTY,
    String(Date.now() + PAIRING_MS),
  );
}

/**
 * Accepts the first tablet that asks while pairing is open, then closes it.
 *
 * @param {unknown} key
 * @returns {object}
 */
function pair_(key) {
  const properties = PropertiesService.getScriptProperties();
  if (Date.now() >= Number(properties.getProperty(PAIRING_ENDS_PROPERTY))) {
    throw new RequestError('pairing_closed');
  }
  if (typeof key !== 'string' || !TABLET_KEY.test(key)) {
    throw new RequestError('invalid_request');
  }
  properties.setProperty(KEY_HASH_PROPERTY, sha256Hex_(key));
  properties.deleteProperty(PAIRING_ENDS_PROPERTY);
  return {};
}

function revokeKey_() {
  const properties = PropertiesService.getScriptProperties();
  properties.deleteProperty(KEY_HASH_PROPERTY);
  properties.deleteProperty(PAIRING_ENDS_PROPERTY);
}

/** @param {unknown} key */
function authenticate_(key) {
  const expected = PropertiesService.getScriptProperties().getProperty(KEY_HASH_PROPERTY);
  // Comparing hashes keeps response times from revealing parts of the key.
  if (!expected || typeof key !== 'string' || sha256Hex_(key) !== expected) {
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
