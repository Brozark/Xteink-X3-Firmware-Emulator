# Xteink X3 Firmware Emulator v1.2 | Windows setup

The original v1.2 executable still displays **X3 / Pocket Reader**. This release keeps the tested launcher unchanged under its new project name.

1. Extract the entire release ZIP to a writable user folder (not Program Files). Allow around 2.1 GB per firmware plus downloaded runtime space. No physical reader is needed.
2. Download your compatible X3 application .bin from its official project. Copy it into Firmware. The public package intentionally omits firmware. This is not a flasher.
3. Double-click X3.exe. It is unsigned; only use it if you trust the project and verify its SHA256. If Windows blocks it, review the warning and your environment's security policy. Do not globally disable antivirus or security controls.
4. Select the firmware by number and approve first-run download. The launcher fetches two archives from the original eink-qemu 0.12.2 release, verifies the pinned SHA-256, and extracts internally. Network access to GitHub is required the first time. The SDL3 DLL is installed beside the engine automatically.
5. Press Enter to skip adding a book, or enter y and provide an EPUB path. The packaged Bangla-Test.epub and fonts are imported when a virtual card is created. No other personal books are included.
6. Focus the e-paper panel. Arrow keys navigate, Enter confirms, Esc or Backspace goes back and P is Power. If the mouse is captured, Ctrl+Alt+G releases it. Wait for boot.
7. Close the panel before selecting another firmware. Each different input SHA-256 has its own virtual device folder in Devices, preserving settings and SD contents. Never run two instances against the same folder.

### Updating, resetting and rollback

Close every emulator window first. Back up the Devices folder and your input Firmware files before replacing the launcher. v1.2 can reuse archives from earlier versions. Returning to an earlier launcher is an application rollback only; keep its original files and back up virtual storage. To reset a virtual device, rename its Devices subfolder while closed; launching that firmware again creates fresh flash and SD. Existing virtual card contents are not re-imported automatically if you merely edit the SD folder.

There is no physical flash step and no physical device rollback function.

### Troubleshooting

- Archive extraction error or missing SDL3: use v1.2. Close all instances. If a conflicting SDL3.dll already exists, back it up or rename it in qemu/bin and retry. The original launcher refuses to silently replace an unexpected DLL.
- Failed download or checksum mismatch: use a clean writable folder, check the original GitHub release is accessible, and do not bypass checksum checks.
- Empty list: copy a compatible .bin into Firmware. No firmware is shipped.
- Black display or boot loop: check Devices/…/boot.log; confirm the firmware targets the original X3 and is a compatible app or flash format. Some stock images need additional partition data or an emulator feature not available in this build.
- No book: the SD folder is imported only at virtual-card creation. Add EPUB through the launcher prompt or start a fresh virtual device after backing up.
- Bengali text: the plain original CrossInk firmware may show broken conjuncts with incompatible flash layouts. For the separately developed Bangla patch, generate the exact patched .bin and select AksharBengali in the reader settings. The software emulator defaults do not necessarily reproduce the actual device partition table.

Upstream engine documentation: https://github.com/serialx/eink-qemu
