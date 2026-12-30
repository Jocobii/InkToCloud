# 3. Prepare the tablet

[Home](../../README.md) · [1. Before you start](1-before-you-start.md) · [2. Google Drive](2-google-drive.md) · **3. Tablet** · [4. First backup](4-first-backup.md)

You will put the program on the tablet and connect it to your Google Drive.

**When you finish,** the tablet will say "Connected".

## Find the tablet's password

1. On the tablet, open **Settings > General > Help**. If you do not see it there, look under **About**.
2. Open **Copyrights and licenses** and find **GPLv3 Compliance**.
3. Write down the password that appears next to the user `root`.

Some characters look almost the same: `l` (lowercase L), `1` (one) and `I` (uppercase i), or `0` (zero) and `O`. If the password does not work, try the other one.

## Get the program

<!--
RELEASE: when the first release exists, put the download first:
1. Open the latest release: https://github.com/Jocobii/InkToCloud/releases/latest
2. Download the file for your tablet: FILE NAME
3. Check the SHA-256: shasum -a 256 ~/Downloads/FILE
Then move the steps below to docs/technical/development.md.
-->

> A ready-made download is planned. For now, you build the program on your computer. These commands are for Mac and Linux.

1. Install Go 1.27 or later from [go.dev/dl](https://go.dev/dl/).
2. On the [InkToCloud page](https://github.com/Jocobii/InkToCloud), select **Code > Download ZIP** and open the downloaded file.
3. Open the **Terminal** app. Type `cd` and a space, drag the InkToCloud folder onto the window, and press Enter.
4. Copy this line, paste it and press Enter:

   ```sh
   CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/inktocloud ./cmd/inktocloud
   ```

**You should see:** nothing. No message means that it worked.

## Copy it to the tablet

1. Connect the tablet with the USB cable and unlock it.
2. In the same Terminal window, run:

   ```sh
   ssh root@10.11.99.1 'cat > /home/root/inktocloud && chmod 700 /home/root/inktocloud' < dist/inktocloud
   ```

3. If it asks whether you want to continue connecting, type `yes`.
4. Type the tablet's password and press Enter. **Nothing appears while you type.** That is normal.

**You should see:** no message, and Terminal waiting for the next line.

## Connect it to your Drive

1. In Google Apps Script, run **setup** again. It shows a **code** such as `ABCD-EFGH`, which works once and only for the next **30 minutes**.
2. In Terminal, run:

   ```sh
   ssh -t root@10.11.99.1 /home/root/inktocloud connect
   ```

3. Type the tablet's password.
4. When it asks for the **Web app URL**, paste the address that ends in `/exec`.
5. When it asks for the **code**, type the one that **setup** shows now. An earlier code does not work.

**You should see:** "Connected. This tablet can now send backups to your Drive."

If you see something else, look in [Something does not work](../help/troubleshooting.md).

---

Next: [4. Make your first backup](4-first-backup.md)
