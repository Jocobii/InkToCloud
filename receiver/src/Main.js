/**
 * InkToCloud receiver: saves backups sent by your reMarkable to your Drive.
 *
 * It runs in your own Google account and can only see files it created.
 * It never returns or deletes a backup.
 *
 * Functions ending in "_" are internal and do not appear in the Run menu.
 */

/**
 * Run this once before deploying, and again to connect a different tablet.
 * It asks for permission, creates the backup folder and allows one tablet to
 * connect during the next 30 minutes.
 */
function setup() {
  ensureRootFolder_();
  const code = openPairing_();
  console.log(
    'Ready. The "%s" folder is in your Drive. To connect your tablet, use this code ' +
      'within 30 minutes: %s',
    ROOT_FOLDER_NAME,
    code,
  );
}

/** Run this if the tablet is lost or stolen. Backups are kept. */
function disconnectTablet() {
  revokeKey_();
  console.log('Done. The tablet can no longer send backups. Your backups were kept.');
}

/** Lets the owner check in a browser that the web app is deployed. */
function doGet() {
  return ContentService.createTextOutput('InkToCloud receiver is running.');
}

/**
 * Receives every request from the tablet.
 *
 * @param {{ postData?: { contents: string } }} event
 */
function doPost(event) {
  const body = event.postData ? event.postData.contents : '';
  return ContentService.createTextOutput(JSON.stringify(respond_(body))).setMimeType(
    ContentService.MimeType.JSON,
  );
}
