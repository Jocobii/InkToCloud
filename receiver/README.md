# Google Drive receiver

A Google Apps Script web app that saves backups to your own Drive. You run your own copy, in your own account.

It can only see files it created. It has no action that returns or deletes a backup.

> [!WARNING]
> In development. Use it only for testing.

## Install by hand

Use a Google account you are comfortable testing with.

1. Open [script.google.com](https://script.google.com) and create a **New project**. Name it `InkToCloud`.
2. Open **Project Settings** and turn on **Show "appsscript.json" manifest file in editor**.
3. Go back to the **Editor**. Replace the content of `appsscript.json` with [`src/appsscript.json`](src/appsscript.json).
4. Replace the content of `Code.gs` with [`src/Main.js`](src/Main.js), and rename the file to `Main`.
5. Add three script files called `Access`, `Protocol` and `Storage`, with the content of the files of the same name in [`src`](src).
6. Save. Choose the `setup` function and select **Run**.
7. Review the permission. It should only mention files used with this app. Google may warn that the app is not verified, because this is your own private copy.
8. Select **Deploy > New deployment > Web app**. Execute as **Me**. Who has access: **Anyone**.
9. Copy the web app URL, which ends in `/exec`.

"Anyone" lets your tablet reach the address without a Google password. Only the tablet that paired can save anything.

Do not publish the URL. After changing the code, use **Deploy > Manage deployments > Edit > New version** to keep the same URL.

## Check it

Within 30 minutes of running `setup`, with any `.rmdoc` file:

```sh
node scripts/check-deployment.js path/to/document.rmdoc
```

Then run `setup` again before connecting a tablet.

## If the tablet is lost

Run `disconnectTablet` in the editor. The tablet can no longer send anything, and your backups are kept.

## Develop

Node.js 22 or later is enough. There is nothing to install.

```sh
npm test
```
