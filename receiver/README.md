# Google Drive receiver

The Google Apps Script web app that saves backups to the owner's Drive.

- **To install it,** follow [Prepare Google Drive](../docs/setup/2-google-drive.md).
- **To understand it,** read [Architecture](../docs/technical/architecture.md#drive-receiver) and [Protocol](../docs/technical/protocol.md).

## Files

| File | Purpose |
|---|---|
| `src/Main.js` | What the owner runs, and the entry points for requests |
| `src/Access.js` | Decides which tablet may send backups |
| `src/Protocol.js` | Checks requests and builds answers |
| `src/Storage.js` | Places documents in Drive |
| `src/appsscript.json` | Permissions and web app settings |
| `test/` | Tests, with an in-memory version of the Google services |

## Test

Node.js 22 or later is enough. There is nothing to install.

```sh
npm test
```

To check a real deployment, run `setup` in Apps Script and then, within 30 minutes, run this and enter the URL and the code:

```sh
node scripts/check-deployment.js path/to/document.rmdoc
```

It uploads that file as "Deployment check" and replaces the connected tablet. Run `setup` and connect the tablet again afterwards.

## Update a deployment

After changing the code, use **Deploy > Manage deployments > Edit > New version** to keep the same URL.
