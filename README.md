# Xteink X3 Firmware Emulator v1.2 for Windows

The original v1.2 executable still displays **X3 / Pocket Reader**. This release keeps the tested launcher unchanged under its new project name.

**Xteink X3 firmware emulator launcher for Windows 10/11 x64 • CrossInk • CrossPoint • compatible stock images**

A small portable launcher built around [serialx/eink-qemu](https://github.com/serialx/eink-qemu). Run compatible ESP32-C3 X3 firmware binaries on your PC with a virtual e-ink panel and a persistent virtual microSD card, without repeatedly flashing the physical reader.

| Linux-engine test capture | Home screen |
|---|---|
| ![CrossInk boot](screenshots/CrossInk-Boot.png) | ![CrossInk home](screenshots/CrossInk-Home.png) |

The captures were taken on the corresponding native Linux engine. The project author reported the Windows application worked in his setup after the extraction and SDL3 fixes. Other Windows versions and firmware combinations have not been independently tested.

## Download and use

1. Get the Windows 1.2 public ZIP from this repository's Releases and extract it into a writable folder.
2. Download a compatible original X3 firmware app from its own official provider. For CrossInk 2.1.0 use [this release](https://github.com/uxjulia/CrossInk/releases/tag/v2.1.0). The public launcher does not bundle firmware images.
3. Copy your .bin into the Firmware folder and double-click X3.exe.
4. Pick its number. Approve the one-time download of eink-qemu 0.12.2 from upstream. The launcher verifies SHA-256 and extracts tar.xz internally.
5. Add an EPUB if desired. Focus the panel and use arrows, Enter, Esc/Backspace and P. Close the panel before choosing another firmware.

Read [START-HERE.md](START-HERE.md) for setup, key bindings and troubleshooting.

## Features and boundaries

- Runs compatible actual firmware images through the existing QEMU hardware emulation engine.
- Windows x64 launcher with console file selection and drag-and-drop.
- Separate flash and 2,050 MiB virtual SD card per firmware SHA-256.
- Imports EPUBs and packaged Akshar font families into a virtual card; can add EPUBs before later boots.
- SDL3 3.4.22 included inside the launcher, with its license.
- No WSL, Python or compiler required for normal usage.
- Intended as a way to try compatible CrossInk, CrossPoint and stock X3 images. **Only specific CrossInk use is confirmed**. Encrypted/update-container firmware, partition dependencies, full device dumps, X4 Pro and other targets may fail. No universal stock support is claimed.
- No NIC in the configured emulator, no USB flashing, no guarantee of physical device behavior.

## Developer information

Original Go source and dependency locks are included. See [build instructions](docs/BUILD.md), [testing and troubleshooting](docs/TESTING.md), and [redistribution audit](docs/REDISTRIBUTION.md). The public release uses the recovered X3.exe bytes unchanged; it omits the original bundled CrossInk image. The project does not redistribute QEMU archives, which the launcher retrieves from the original upstream release.

## Credits and license

Thanks to serialx and all eink-qemu/QEMU contributors, the CrossInk and CrossPoint teams, SDL, Go, ulikunitz/xz and Noto. Supriyo Paul directed this AI-assisted launcher project and tested it on Windows. [Credits](CREDITS.md) and [license notices](licenses/) explain ownership. The launcher is offered under [MIT](LICENSE); dependencies retain their own licenses. This is an independent project with no endorsement by Xteink or upstream developers.
