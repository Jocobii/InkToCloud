# 3. Prepare the tablet

[Home](../../README.md) · [1. Before you start](1-before-you-start.md) · [2. Google Drive](2-google-drive.md) · **3. Tablet** · [4. First backup](4-first-backup.md)

You will put the program on the tablet and connect it to your Google Drive.

**When you finish,** the tablet will have made its first backup.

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
3. Unzip it and run ./install.sh, which checks the SHA-256. The archive must contain
   install.sh, uninstall.sh, tablet.sh, inktocloud and SHA256SUMS.
Then move the steps below to docs/technical/development.md.
-->

> A ready-made download is planned. For now, you build the program on your computer. These commands are for Mac and Linux.

1. Install Go 1.27 or later from [go.dev/dl](https://go.dev/dl/).
2. On the [InkToCloud page](https://github.com/Jocobii/InkToCloud), select **Code > Download ZIP** and open the downloaded file.
3. Open the **Terminal** app. Type `cd` and a space, drag the InkToCloud folder onto the window, and press Enter.

## Install it

> [!NOTE]
> This also makes the first backup. It sends **all** your notebooks, PDFs and ebooks to your Drive, except what is in the trash. You cannot choose folders yet.

1. In Google Apps Script, run **setup** again. It shows a **code** such as `ABCD-EFGH`, which works once and only for the next **30 minutes**.
2. Connect the tablet with the USB cable and unlock it.
3. In the same Terminal window, run:

   ```sh
   ./scripts/update-tablet.sh
   ```

4. If it asks whether you want to continue connecting, type `yes`.
5. Type the tablet's password and press Enter. **Nothing appears while you type.** That is normal.
6. Read the notice. Type `yes` only if you accept the risk.
7. When it asks for the **Web app URL**, paste the address that ends in `/exec`.
8. When it asks for the **code**, type the one that **setup** shows now. An earlier code does not work.
9. Wait for the first backup, and choose whether to turn on automatic backups.

The script shows where InkToCloud was tested and which tablet you have. To continue you must type `yes`, because you install it at your own risk. If nobody has tested your model or system version, it also shows a warning, and automatic backups stay off.

**You should see:** "Done. You can unplug the cable."

To update InkToCloud later, download the new version and repeat steps 2 to 5. The connection to your Drive is kept.

If you see something else, look in [Something does not work](../help/troubleshooting.md).

---

Next: [4. Check your first backup](4-first-backup.md)
