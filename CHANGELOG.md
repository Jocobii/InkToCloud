# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com), and versions will follow [Semantic Versioning](https://semver.org).

## Unreleased

### Added

- Back up documents from the tablet to Google Drive in their original, editable format
- Send only what changed, and keep the tablet's folders
- Follow renamed, moved and deleted documents without deleting any backup
- Automatic backups until the tablet restarts, with read-only access to the notes and limited memory
- Record battery, memory and processor use for comparison
- Export one document to a file
- Keep one replaced version of each document per day, so that a damaged notebook or a stolen key cannot erase the good ones
- Scripts that install, update and remove InkToCloud with one password. They say where InkToCloud was tested and need a `yes`, with a warning on any other tablet

### Changed

- Automatic backups follow the clock, so a run missed while the tablet slept starts when it wakes up
- Connecting a tablet needs the code that `setup` shows. Update the receiver and the program together
- Automatic runs have no access to storage devices, kernel settings or local sockets

### Fixed

- Stop packaging a document at 35 MB, so that a very large one cannot fill the tablet
- Try documents that fail after the others, so that they cannot block them
- Back up documents with an empty or very long name, or with a date in the future
- Ignore links, special files and oversized metadata in the notes folder
- Upload everything after connecting to a different receiver, instead of reporting that it is up to date
- Confirm a backup only if the checksum calculated by Drive matches, so that an incomplete file is noticed and replaced
