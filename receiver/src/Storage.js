// Places documents in Drive.
//
// Script properties link every tablet document and folder to its Drive ID, so a
// rename moves the same file instead of creating another one.

const ROOT_FOLDER_NAME = 'InkToCloud';
const EDITABLE_FOLDER_NAME = 'Editable';
const RETIRED_FOLDER_NAME = 'No longer on tablet';

const FOLDER_TYPE = 'application/vnd.google-apps.folder';
const ARCHIVE_TYPE = 'application/zip';
const FILE_FIELDS = 'id,name,parents,trashed,sha256Checksum,headRevisionId,appProperties';

// How often the version about to be replaced is kept for good. Google allows
// 200 of them per file, so keeping every version would use them up too soon.
const KEEP_VERSION_EVERY_MS = 24 * 60 * 60 * 1000;

/** @typedef {GoogleAppsScript.Drive_v3.Drive.V3.Schema.File} DriveFile */

/**
 * Creates or updates the backup of a document.
 *
 * @param {TabletDocument} document
 * @param {Archive} archive
 * @returns {object}
 */
function putDocument_(document, archive) {
  const bytes = decode_(archive);
  const existing = findDocument_(document.id);

  // The tablet asks again if it missed the answer. Nothing needs to be saved.
  if (existing && existing.sha256Checksum === archive.sha256) {
    place_(existing, document, editableFolder_(document.path));
    return receipt_(document, archive);
  }

  const folderId = editableFolder_(document.path);
  const name = fileName_(document, folderId, existing);
  const metadata = { name, ...(existing ? keepVersion_(existing) : {}) };
  const blob = Utilities.newBlob(bytes, ARCHIVE_TYPE, name);

  const saved = existing
    ? Drive.Files.update(metadata, existing.id, blob, {
        ...parentChange_(existing, folderId),
        fields: FILE_FIELDS,
      })
    : Drive.Files.create({ ...metadata, parents: [folderId] }, blob, { fields: FILE_FIELDS });

  remember_(documentProperty_(document.id), saved.id);
  // Drive calculates this from what it stored, so it reveals an incomplete file.
  if (saved.sha256Checksum !== archive.sha256) {
    throw new RequestError('drive_error', true);
  }
  return receipt_(document, archive);
}

/**
 * Asks Drive to never delete the current version of a file, at most once a day.
 * A damaged notebook or a stolen key can then replace a backup, but not erase
 * its history. Returns what must be saved with the next version.
 *
 * @param {DriveFile} file
 * @returns {{ appProperties?: { keptAt: string } }}
 */
function keepVersion_(file) {
  const keptAt = Number((file.appProperties && file.appProperties.keptAt) || 0);
  if (Date.now() - keptAt < KEEP_VERSION_EVERY_MS) {
    return {};
  }
  try {
    Drive.Revisions.update({ keepForever: true }, file.id, file.headRevisionId);
  } catch (error) {
    const code = errorCode_(error);
    if (code < 400 || code >= 500 || code === 429) {
      throw error;
    }
    // Drive refuses, for example because 200 versions are already kept. Those
    // stay, and new backups must not stop.
    console.error('An older version could not be kept: %s', code);
    return {};
  }
  return { appProperties: { keptAt: String(Date.now()) } };
}

/**
 * Applies a new name or folder without another upload.
 *
 * @param {TabletDocument} document
 * @returns {object}
 */
function moveDocument_(document) {
  place_(requireDocument_(document.id), document, editableFolder_(document.path));
  return { id: document.id };
}

/**
 * Sets aside the backup of a document that is no longer on the tablet.
 *
 * @param {TabletDocument} document
 * @returns {object}
 */
function retireDocument_(document) {
  const existing = requireDocument_(document.id);
  place_(existing, document, ensureFolder_([RETIRED_FOLDER_NAME]));
  return { id: document.id };
}

/**
 * @param {Archive} archive
 * @returns {number[]}
 */
function decode_(archive) {
  let bytes;
  try {
    bytes = Utilities.base64Decode(archive.data);
  } catch {
    throw new RequestError('invalid_archive', true);
  }
  if (bytes.length !== archive.size || sha256Hex_(bytes) !== archive.sha256) {
    throw new RequestError('invalid_archive', true);
  }
  return bytes;
}

/**
 * @param {TabletDocument} document
 * @param {Archive} archive
 */
function receipt_(document, archive) {
  return { id: document.id, size: archive.size, sha256: archive.sha256 };
}

/**
 * @param {DriveFile} file
 * @param {TabletDocument} document
 * @param {string} folderId
 */
function place_(file, document, folderId) {
  const name = fileName_(document, folderId, file);
  const parents = parentChange_(file, folderId);
  if (file.name === name && !parents.addParents) {
    return;
  }
  Drive.Files.update({ name }, file.id, null, { ...parents, fields: 'id' });
}

/**
 * @param {DriveFile} file
 * @param {string} folderId
 * @returns {{ addParents?: string, removeParents?: string }}
 */
function parentChange_(file, folderId) {
  const parents = file.parents || [];
  if (parents.length === 1 && parents[0] === folderId) {
    return {};
  }
  const removed = parents.filter((parent) => parent !== folderId).join(',');
  return removed ? { addParents: folderId, removeParents: removed } : { addParents: folderId };
}

/**
 * Returns the document's name, with part of its ID if another file in the
 * folder already uses it.
 *
 * @param {TabletDocument} document
 * @param {string} folderId
 * @param {DriveFile | null} current
 * @returns {string}
 */
function fileName_(document, folderId, current) {
  const name = `${document.name}.rmdoc`;
  const { files = [] } = Drive.Files.list({
    q: `name = '${escapeQuery_(name)}' and '${folderId}' in parents and trashed = false`,
    fields: 'files(id)',
    pageSize: 2,
  });
  const taken = files.some((file) => !current || file.id !== current.id);
  return taken ? `${document.name} (${document.id.slice(0, 8)}).rmdoc` : name;
}

/**
 * @param {string} text
 * @returns {string}
 */
function escapeQuery_(text) {
  return text.replace(/\\/g, '\\\\').replace(/'/g, "\\'");
}

/**
 * @param {string} id
 * @returns {DriveFile | null}
 */
function findDocument_(id) {
  return recall_(documentProperty_(id));
}

/**
 * @param {string} id
 * @returns {DriveFile}
 */
function requireDocument_(id) {
  const file = findDocument_(id);
  if (!file) {
    throw new RequestError('unknown_document');
  }
  return file;
}

/**
 * @param {string[]} path
 * @returns {string}
 */
function editableFolder_(path) {
  return ensureFolder_([EDITABLE_FOLDER_NAME, ...path]);
}

/**
 * Returns the folder at path inside the backup folder, creating what is missing.
 *
 * @param {string[]} path
 * @returns {string}
 */
function ensureFolder_(path) {
  return path.reduce(
    (parentId, name, index) =>
      ensureChild_(folderProperty_(path.slice(0, index + 1)), name, parentId),
    ensureRootFolder_(),
  );
}

/** @returns {string} */
function ensureRootFolder_() {
  return ensureChild_(folderProperty_([]), ROOT_FOLDER_NAME, null);
}

/**
 * @param {string} property
 * @param {string} name
 * @param {string | null} parentId
 * @returns {string}
 */
function ensureChild_(property, name, parentId) {
  const known = recall_(property);
  if (known) {
    return known.id;
  }
  const metadata = { name, mimeType: FOLDER_TYPE, ...(parentId ? { parents: [parentId] } : {}) };
  const folder = Drive.Files.create(metadata, null, { fields: 'id' });
  remember_(property, folder.id);
  return folder.id;
}

/**
 * @param {string} id
 * @returns {string}
 */
function documentProperty_(id) {
  return `document:${id}`;
}

/**
 * Hashes the path, because property names have a size limit.
 *
 * @param {string[]} path
 * @returns {string}
 */
function folderProperty_(path) {
  return `folder:${sha256Hex_(JSON.stringify(path)).slice(0, 32)}`;
}

/**
 * @param {string} property
 * @param {string} driveId
 */
function remember_(property, driveId) {
  PropertiesService.getScriptProperties().setProperty(property, driveId);
}

/**
 * Returns the Drive file linked to a property, or null if there is none or the
 * owner removed it.
 *
 * @param {string} property
 * @returns {DriveFile | null}
 */
function recall_(property) {
  const driveId = PropertiesService.getScriptProperties().getProperty(property);
  if (!driveId) {
    return null;
  }
  try {
    const file = Drive.Files.get(driveId, { fields: FILE_FIELDS });
    return file.trashed ? null : file;
  } catch (error) {
    if (errorCode_(error) === 404) {
      return null;
    }
    throw error;
  }
}

/**
 * @param {any} error
 * @returns {number} The HTTP status, or 0 if Drive did not give one.
 */
function errorCode_(error) {
  return Number((error && error.details && error.details.code) || 0);
}
