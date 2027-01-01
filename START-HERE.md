# Xteink X3 Firmware Emulator 2.0 beta 2 • Windows x64

Try compatible X3 application firmware in a compact, resizable reader with clickable buttons and a visual FAT32 card browser. Powered by [eink-qemu](https://github.com/serialx/eink-qemu) 0.12.2. Made by Brozark (Supriyo Paul) and contributors. Unofficial community project.

**[Get the Windows x64 build from Releases](https://github.com/Brozark/Xteink-X3-Firmware-Emulator/releases)** · Select **Xteink-X3-v2.0-beta2-Windows-x64.zip** under Assets. GitHub's automatic source archives require a build.

## What's new since v1.2

Select a firmware in a graphical library, switch between black and white X3 frames, and use the mouse or keyboard to turn pages. Each firmware keeps its own virtual SD card. Drag in books, inspect folders and export files while the reader is stopped.

![Live reader](screenshots/reader.png)

## Quick start

1. Extract **all** files into a new writable folder on Windows x64. Use a separate folder from v1.2. Leave 2.1 GB free per virtual device plus space for the runtime. Edge or Chrome is recommended.
2. Launch **X3.exe**. This unsigned beta opens a private loopback interface in an app window or your default browser. No Ubuntu, WSL or developer tools required. Keep the local session URL private. Only run trusted firmware.
3. Import a compatible original X3 application .bin or drag it into the library. Use a unique filename. Firmware is not included. The [CrossInk Bangla project](https://github.com/Brozark/CrossInk-Bangla-Edition) is one option.
4. Choose Start reader or SD card. Approve the verified upstream runtime download on first use. Allow time for setup and boot. No physical reader is connected or flashed.
5. Click the virtual buttons or press the arrow keys, Enter, Esc, Backspace or P. The left and right screen halves send Up and Down. This is a control shortcut, not touchscreen emulation. Use +, − and Fit for scaling. Save PNG captures the virtual panel.
6. Stop the reader before switching firmware or editing storage. Use **Exit app** when finished. Closing only the window leaves the service running for up to about 150 seconds after its last request. The same folder cannot run two v2 copies at once.

## Device finish and controls

Switch between Black and White in the sidebar during a session. The frame uses the [X3 body dimensions](https://www.xteink.com/products/xteink-x3) as a guide. Button locations are approximate and the click targets extend beyond the visible edges. Hover for labels. The top key sends Power, the left and right edges send Up and Down, and the lower pairs send Back / Confirm and Left / Right. Firmware settings can change what these inputs do.

![White finish](screenshots/white.png)

## Virtual SD card

![SD browser](screenshots/card.png)

Select a firmware and open SD card. Click a folder to enter it, Up to navigate back or a filename to download it. Use New folder or Add files, or drop individual files into the file list. Import limit is 256 MiB per file. Use unique names. Folder deletion is recursive and permanent. Avoid changing hidden settings folders. Back up Devices before making changes. Initial cards contain the supplied sample EPUB and fonts. Later edits to the seed SD folder do not update existing cards.

Each firmware hash has its own Devices subfolder. Keep the same .bin to revisit saved data. Never open the same image from another program while in use. Stop and restart are emulator shutdowns, so avoid using them during firmware updates or writes.

## Testing and recovery

CrossInk Bangla was exercised on the Linux test host with the same Go backend, Chromium interface and real X3 emulator. The Windows GUI executable was cross-compiled. The project author reported a successful Beta 2 trial. Independent testing of native Windows startup, runtime installation and input is pending. Stock and CrossPoint are unverified. Expect a short display delay from periodic panel captures. Networking inside the virtual device is disabled.

If the panel stays blank, stop the reader and check engine.log and boot.log inside Devices. If setup fails, check disk space, file permissions and GitHub connectivity. Do not bypass Windows security controls. To revert, exit and reopen your previous v1.2 installation. Keep original backups before copying data between versions.

See [credits](CREDITS.md), [licences](docs/REDISTRIBUTION.md) and [build notes](docs/BUILD.md).
