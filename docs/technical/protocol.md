# Protocol

[Technical documentation](README.md)

How the tablet talks to the receiver.

Every request is an HTTPS `POST` with a JSON body. The key travels in the body, because URLs may be logged and Apps Script does not expose request headers to scripts.

```json
{
  "version": 1,
  "key": "<secret>",
  "action": "put",
  "document": {
    "id": "3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90",
    "name": "Emotions",
    "path": ["Psychology", "Semester 1"]
  },
  "archive": {
    "size": 48211,
    "sha256": "<hex>",
    "data": "<base64>"
  }
}
```

| Action | Purpose | Archive |
|---|---|---|
| `pair` | Connect a tablet while pairing is open. It also sends `code` | No |
| `ping` | Check the connection | No |
| `put` | Create or update a document | Yes |
| `move` | Rename or move without uploading again | No |
| `retire` | Move to "No longer on tablet" | No |

```json
{ "ok": true, "receipt": { "id": "3f2a9c1e-…", "size": 48211, "sha256": "<hex>" } }
```

```json
{ "ok": false, "error": { "code": "invalid_archive", "retryable": false } }
```

| Code | Meaning | Retry |
|---|---|---|
| `unauthorized` | Wrong or revoked key | No; stop the run |
| `pairing_closed` | Pairing was not opened, expired or was already used | No; ask the owner to run `setup` |
| `wrong_code` | The code is not the one that `setup` showed | No; ask the owner to check it |
| `unknown_document` | Nothing to move or retire | No; send a `put` if the document exists |
| `unsupported_version` | Agent and receiver do not match | No; ask the owner to update |
| `invalid_request` | Missing or malformed field | No; the agent does not send that version again |
| `invalid_archive` | Size or hash does not match | Once |
| `too_large` | Over the size limit | No |
| `busy` | Another request holds the lock | Yes |
| `drive_error` | Drive failed or is out of space | Yes, next run |

## Pairing

The owner never sees or copies a key.

1. The owner deploys the receiver.
2. The owner runs `setup`, which opens pairing for 30 minutes and shows a code of 8 characters.
3. The owner types the receiver's URL and the code on the tablet. Capital letters, spaces and dashes do not matter.
4. The tablet creates a random 256-bit key, written as 64 hexadecimal characters, and sends it with the code in `pair`.
5. The receiver checks the code, stores a hash of the key and closes pairing.

There are about 150,000 million codes and each one lasts 30 minutes at most, so guessing is not practical. Wrong codes do not close pairing, because that would let a stranger stop the owner from connecting.

Pairing again with a new code replaces the earlier key.

## Transport

Apps Script answers through a redirect and may return an HTML error page. The agent must follow redirects only to Google hosts over HTTPS, and must treat a non-JSON answer as a failure.
