# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com), and versions will follow [Semantic Versioning](https://semver.org).

## Unreleased

## 0.1.0-alpha.1 - 2026-12-30

The first public version, for testing. It includes the receiver for Google Apps Script.

### Added

- Back up documents from the tablet to Google Drive in their original, editable format, up to 35 MB each
- Send only what changed, and keep the tablet's folders
- Follow renamed, moved and deleted documents without deleting any backup
- Automatic backups every 15 minutes until the tablet restarts. If the tablet was asleep, they run when it wakes up
- During automatic backups, no write access to the notes, no access to storage devices, and limited memory
- Connect a tablet with a code that only the owner of the Google account can see
- Confirm a backup only if the checksum calculated by Drive matches
- Keep one replaced version of each document per day, so that a damaged notebook or a stolen key cannot erase the good ones
- Keep going when one document fails, and try it again later
- Scripts that install, update and remove InkToCloud with one password. They say where InkToCloud was tested and need a `yes`, with a warning on any other tablet
- Export one document to a file, and record battery, memory and processor use for comparison
