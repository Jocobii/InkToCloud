# 2. Prepare Google Drive

[Home](../../README.md) · [1. Before you start](1-before-you-start.md) · **2. Google Drive** · [3. Tablet](3-tablet.md) · [4. First backup](4-first-backup.md)

You will create the small helper that saves your notebooks. It lives in your own Google account, and only you control it.

**When you finish,** you will have an empty **InkToCloud** folder in your Drive and a web address for the tablet.

## Create the helper

<!--
TEMPLATE: when the shared Google project exists, replace this section with:
1. Open the InkToCloud project: LINK
2. On the Overview page, select "Make a copy".
3. Rename the copy to "InkToCloud".
Keep the manual steps in receiver/README.md.
-->

> A version that you can copy without pasting code is planned. For now, you paste five files.

1. Open [script.google.com](https://script.google.com) and sign in with the account you want to use.
2. Select **New project**. Click its title and name it `InkToCloud`.

   ![Selecting New project, clicking the title "Untitled project", typing InkToCloud and selecting Rename](../images/create-project.gif)

3. Open **Project Settings** (the gear) and turn on **Show "appsscript.json" manifest file in editor**.
4. Go back to the **Editor** (the `< >` icon). Now `appsscript.json` is in the list of files.

   ![Opening Project Settings, turning on the option to show appsscript.json, and going back to the Editor, where the file now appears](../images/show-manifest.gif)

5. Create and fill these files. Open each link, copy everything and paste it over what is there:

   | File in Google | Copy it from |
   |---|---|
   | `appsscript.json` (already there) | [appsscript.json](../../receiver/src/appsscript.json) |
   | `Code.gs` (already there; rename it to `Main`) | [Main.js](../../receiver/src/Main.js) |
   | `Access` (new) | [Access.js](../../receiver/src/Access.js) |
   | `Protocol` (new) | [Protocol.js](../../receiver/src/Protocol.js) |
   | `Storage` (new) | [Storage.js](../../receiver/src/Storage.js) |

   To fill a file, select it, select everything inside (**Cmd + A** on a Mac, **Ctrl + A** on other computers) and paste:

   ![Selecting appsscript.json, selecting all its text, pasting the new text and saving](../images/paste-file.gif)

   To add a new file, select **+ > Script** and type its name without `.gs`, because Google adds it:

   ![Selecting the plus sign and Script, typing Access, pasting the text over the example and saving](../images/add-file.gif)

6. Save with **Cmd + S** on a Mac, or **Ctrl + S** on other computers.

## Give permission

1. Select the file `Main`. At the top, choose the function **setup** and select **Run**.
2. Select **Review permissions**. If Google asks, choose your account.
3. Google may say that the app is not verified. This is expected, because it is your own private copy. Select **Advanced** and continue.
4. **Read the permission.** It should say "only the specific Google Drive files you use with this app". Then scroll down and select **Continue**.

![Running setup, selecting Review permissions, reading that the access is only to files used with this app, selecting Continue, and seeing Ready and a code in the execution log](../images/give-permission.gif)

> [!CAUTION]
> If it asks to see, edit or delete **all** of your Google Drive files, stop and cancel. Something was copied wrong.

**You should see:** the word "Ready" and a code at the bottom, and a new **InkToCloud** folder in your [Drive](https://drive.google.com).

## Get the address

1. Select **Deploy > New deployment**.
2. **Web app** should already be on the left. If it is not, select the gear and choose it.
3. Check that **Execute as** says **Me**.
4. Check that **Who has access** says **Anyone**, not "Anyone with Google account".
5. Select **Deploy** and wait.
6. Under **Web app**, select **Copy** below the **URL**, not below the Deployment ID. The address ends in `/exec`. Then select **Done**.

![Selecting Deploy and New deployment, checking Web app, Me and Anyone, selecting Deploy, and copying the web app URL](../images/deploy.gif)

"Anyone" sounds worrying. It means that your tablet can knock on the door without a Google password. Only the tablet that you connect in the next step can save anything, and nobody can use the address to read your notes.

Keep the address private, for example in a password manager. Do not show it in screenshots.

---

Next: [3. Prepare the tablet](3-tablet.md)
