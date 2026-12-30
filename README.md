# InkToCloud

Automatic, editable backups from your reMarkable tablet to your own cloud. Unofficial.

> [!WARNING]
> **In development. Do not install it yet.** There is no release. Every test on real hardware was made on **one Paper Pro with system version 3.29.1.0**, where a small notebook was restored and a library of 15 documents was uploaded. A trial of automatic backup has just started. See [what has been tested](docs/testing.md).

## What it will do

- Back up notebooks in their original `.rmdoc` format, so they can be restored and edited
- Send them from the tablet to your own Google Drive over Wi-Fi
- Keep the same folders you see on the tablet
- Never change your notes or delete a backup

It will use neither the reMarkable cloud nor a server run by this project.

## How it will work

1. A small program on the tablet finds the notebooks that changed.
2. It packages them and sends them to a receiver in your Google account.
3. The receiver checks each file and saves it to your Drive.

See the [technical specification](docs/SPECIFICATION.md) for the design, security model and roadmap.

## Supported tablets

None yet. The Paper Pro is the first target, and 3.29.1.0 is the only system version tried so far. The design covers the other models, and each will be enabled only after it passes tests on a real device.

## Disclaimer

InkToCloud is an independent project. It is not affiliated with or endorsed by reMarkable AS or Google.

It comes without warranty. You are responsible for your device, accounts and data. Newer tablets need developer mode, which reduces security and [erases the tablet](https://remarkable.guide/tech/developer-mode.html) when turned on. Do not use InkToCloud as your only copy of important information.

## License

[MIT](LICENSE)
