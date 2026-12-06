# No Asteroids Save Editor

A Go desktop companion for **[No Asteroids](https://store.steampowered.com/app/5527800/No_Asteroids/)**. Run the Windows executable and edit your campaign in your browser. No installation, account, or separate web server is needed.

No Asteroids is made and published by **[Unruled Games](https://store.steampowered.com/search/?developer=Unruled%20Games)**. Thank you for making it. This is an independent, unofficial community project; it is not endorsed by the game developer. Please support the original game.

## Download and start

1. Open this repository's **Releases → Latest** page. Download `no-asteroids-editor-windows-amd64.zip` for most Windows PCs, or `windows-arm64.zip` for Windows on ARM.
2. Extract the ZIP, then double-click `no-asteroids-editor.exe`. Use a current version of Edge, Chrome, or Firefox. The browser opens automatically; keep the small console window open while editing.
3. Close No Asteroids and wait for Steam Cloud to finish syncing. Select the correct save slot and account in the editor.
4. Adjust the values, choose **Review changes**, and check the before/after values. Confirm the game is closed, then choose **Back up & save**.
5. Start the game and verify your campaign. Keep the backup until the game has loaded and saved successfully. Use **Quit editor** or close the console when finished.

The executable is unsigned. Only obtain it from a source you trust. `SHA256SUMS.txt` accompanies every release; in PowerShell, `Get-FileHash .\no-asteroids-editor-windows-amd64.zip -Algorithm SHA256` prints the download's checksum. A checksum detects damaged or mismatched downloads; it is not a code signature.

## What you can edit

- Campaign name and credits.
- Completed postgame asteroid types: select individual types, mark all 18 complete, or clear known completions.
- Stored rock and all 14 built-in minerals, including Bismuth, Uranium, Diamond, and fractional quantities.
- Suit, tool, drone, ship, and charge upgrades with bounded sliders; 0/1 upgrades use switches.
- Tool ownership and active tool, drone ownership and individual switches, charge and gear counts, stored modules, and unlocked ship mounts.
- Solar panels, individual gun switches and firing modes, three-state auto-refill, and per-charge Overcharge upgrades.

Search by a friendly name or the saved ID. Turn on **Show technical details** to see raw save paths and asteroid IDs. Controls follow the selected save’s supported fields. Missing Overcharge levels within an existing upgrade object and missing gun-mode lists use the game’s defaults. The editor keeps unknown fields, mod IDs, achievements, and unrelated progression data.

Sliders show the selected value and documented limit, and the write API enforces the same range. Use the arrow keys for single steps, **Home** for the minimum, and **End** for the maximum. Existing out-of-range values are shown exactly and kept until you explicitly choose **Set to …**; loading a save never clamps it. Charge-count sliders follow the selected Stock level and saved co-op sharing context. Their hints show the capacity being used; existing higher quantities remain intact. Credits, fractional resources, and stored-module quantities retain number inputs because no fixed game maximum has been established for them. See [limits and sources](docs/SAVE_FORMAT.md#editable-limits) for the current bounds and version caveats.

Use **Reset** beside a changed field to undo just that edit. **Changed fields only** gathers pending edits from every section, and section badges show where changes remain. The active-tool list follows proposed ownership and excludes away tools. Hop requires Landing navigator; prerequisite warnings link back to the field that needs attention.

Use **Asteroids** to edit `save.post.cleared`, then **Review changes → Back up & save**. The list must already exist in the save; the editor does not create postgame state. Unknown saved asteroid IDs are retained, including when clearing the known completions. These controls change completion markers only; they do not destroy the current asteroid, complete an active contract, award credits, or change previous-year history. The [asteroid ID reference](docs/SAVE_FORMAT.md#completed-asteroid-types) lists all 18 options and their research sources.

In **Ship**, empty mounts can be filled or cleared; locked mounts must first be unlocked in the game. Replacing a module resets that mount’s firing settings. Save the module, then choose its mode. When separate co-op gear is enabled, these controls edit the host’s build and retain other players’ builds.

World metadata is available under **Save and world**. World contents, story progression, day/year transitions, collection unlocks, and platform achievements are not edited. These can depend on several other fields and on the asteroid itself. See the [save format and ID reference](docs/SAVE_FORMAT.md) for what is known and what remains uncertain.

## A look around

These screenshots show the running editor with fictional sample campaigns. Your save names, balances, and available fields will differ.

**Choose a save and edit.** Save slots are on the left, editing sections are in the middle, and **Review changes** is at the bottom.

![Campaign screen with two save slots, section navigation, and fields for campaign name and credits](docs/screenshots/campaign.png)

**Adjust upgrades within their limits.** Sliders show each selected level and its maximum; switches handle upgrades that are either off or on.

![Suit screen showing bounded level sliders and a switch for the Hop upgrade](docs/screenshots/upgrades.png)

**Set completed asteroids.** Each checkbox shows the game name; **Show technical details** reveals its saved ID. Use the bulk buttons to select or clear all known types.

![Asteroids screen with 18 named completion checkboxes and mark-all and clear buttons](docs/screenshots/asteroids.png)

**Review before saving.** Check the before/after values and confirm that the game is closed and Steam has finished syncing. **Back up & save** creates the recovery backup before writing.

![Review dialog showing a credits change from 42000 to 250000 and the game-closed confirmation](docs/screenshots/review.png)

**Manage your drones.** Choose ownership, then switch individual drones on or off. Their master switch is under **Ship**.

![Drone screen with ownership checkboxes, individual switches, and bounded upgrade sliders](docs/screenshots/drones.png)

**Configure ship guns.** Choose an unlocked mount, then its firing mode and individual switch. Search can bring all mount controls into one view.

![Ship mount controls showing installed modules, empty and locked mounts, individual gun switches, and firing modes](docs/screenshots/mounts.png)

**Tune each charge type.** Overcharge has a separate 0–3 level for each supported charge.

![Five Overcharge sliders with bounded levels for mining, heavy, shaped, shaker, and singularity charges](docs/screenshots/overcharge.png)

**Preview a recovery.** Backup cards identify the campaign, day, year, and credits. Restore previews show changed values and whether the paired world will change.

![Restore preview showing campaign details, changed credits and resources, and unchanged world status](docs/screenshots/restore.png)

## Finding saves

The editor checks Windows Steam registry locations and standard Program Files folders. It searches all account directories for slots 1–5:

```text
C:\Program Files (x86)\Steam\userdata\<account>\5527800\remote\
  save.json       world.b64
  save-2.json     world-2.b64
  save-3.json     world-3.b64
  save-4.json     world-4.b64
  save-5.json     world-5.b64
```

Saves are listed newest first, with last-modified times. On Windows, **Choose folder…** opens a native folder dialog. **Find a different folder** lets you paste a path instead; an explicit path searches only that location. Clear the path and rescan to return to automatic discovery. It accepts a Steam root, userdata folder, account folder, `5527800` folder, remote folder, or an individual `save*.json` path. Installing the game in another Steam library does not necessarily move Steam's userdata folder.

The game also keeps local browser databases under `%APPDATA%\No Asteroids`. This editor reads the **Steam JSON copy**, not LevelDB or IndexedDB. If none exists, launch the game with Steam Cloud enabled, exit normally, and allow syncing to finish. Do not rename a database file to `save.json`.

## Backups and recovery

Before writing, the editor creates a ZIP in `.no-asteroids-editor-backups` beside the save files. It includes the original save, its world file when present, and a manifest with SHA-256 checksums. It will not write if the backup fails. Backups are never automatically deleted.

Use **Backups → Restore** with the game closed. Review the archived campaign summary, before/after values, and world-change notice before confirming. Previews compare the whole save, including fields outside the editor; long values and lists of more than 100 differences are abbreviated. Older backups without summary metadata remain restorable, and their details appear in the preview. Cancelling keeps your pending edits. Restoration backs up the current pair, restores the selected pair, and gives the save a timestamp newer than both copies. A mismatched or missing required world blocks ordinary edits. Changes to either file while you edit cause a conflict instead of an overwrite; reload the slot and review again.

If the editor cannot open a damaged save, manually extract a matching save/world pair from a backup to the same slot. Do not mix worlds from different backups. Reopen that restored save in the editor and make a deliberate edit if its older timestamp prevents the game from accepting it. Steam or the game's local database can supersede external edits; resolve any cloud conflict in favor of the intended local files and verify in the game. Do not change files while the game or Steam is writing them.

Each individual file is replaced atomically. A two-file restore cannot be atomic as a pair: the editor rolls the world back if replacing the save fails, but a power loss between the replacements requires manual recovery from the backup. If a crash leaves `.no-asteroids-editor.lock`, close all editor instances before removing that lock file.

## Compatibility and privacy

Editing supports Steam wrapper version `1`, save version `1`, revision `7`. Upgrade limits and item mappings correspond to No Asteroids **1.0.15**, build `1.0.15-df47111e8`; later game versions and mods may differ. Other save revisions open read-only. Mismatched world seeds and unfinished inline cloud transfers also block ordinary edits. File checks cannot guarantee that the game will accept every edit, so verify your campaign in the game before deleting backups.

The app binds only to `127.0.0.1` on a randomly selected port. It uses a per-launch session token and same-origin checks. There are no remote assets, analytics, uploads, or separately installed runtimes. The optional Windows folder picker uses the built-in Windows PowerShell and WinForms; pasting a path works if those are unavailable. Game and developer links open only when clicked. Do not share the full launch address while the editor is running; it contains the session key. Do not run as administrator. Backups contain your save data and should stay private. Agree with your co-op group before using edited campaigns together.

## Command-line options

Optional flags: `--folder "path"`, `--no-browser`, `--port 43121`, `--version`. Providing `--folder` limits initial discovery to that path instead of searching default Steam locations. The port always binds to loopback.

## Help and license

When reporting a problem, include the editor version, save revision, and error text. Do not post unredacted saves, world files, account IDs, or launch tokens.

The editor's code and original icons are [MIT licensed](LICENSE); game names and item identifiers remain associated with their respective owners.
