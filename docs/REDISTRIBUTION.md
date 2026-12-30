# Redistribution audit

This public version repackages the user's exact v1.2 launcher executable and original Go source. It removes the previously bundled original CrossInk full firmware binary. Users obtain trusted firmware directly from upstream. The original runtime is downloaded by the launcher from upstream after confirmation; no QEMU package, bootloader or vendor ROM image is re-hosted in this ZIP. The public release contains no real-device dump or personal storage.

| Component | Licensing and handling |
|---|---|
| New Go launcher | MIT terms in ../LICENSE. Project source and module locks included. |
| Go standard library/runtime | BSD-style Go notice in ../Go-License.txt, source https://go.dev/src/ |
| github.com/ulikunitz/xz v0.5.15 | BSD-style license in ../XZ-License.txt, https://github.com/ulikunitz/xz/tree/v0.5.15 |
| SDL3 3.4.22 x64 | zlib license, original DLL, notice, upstream README and build hash in ../runtime. The executable embeds the same DLL. https://github.com/libsdl-org/SDL/releases/tag/release-3.4.22 |
| Noto-derived Akshar fonts | SIL OFL 1.1 under derived Akshar names; Debian Noto notice in ../SD/Noto-License.txt and upstream font notices in ../licenses/upstream-font-notices.txt; see ../SD/README.txt for conversion details. |
| eink-qemu 0.12.2 | QEMU GPL-2.0 and related component licenses; preserved available CLI GPL notice in ../licenses/eink-qemu-GPL-2.0.txt. Engine is not shipped. Source https://github.com/serialx/eink-qemu/tree/0.12.2 and runtime release https://github.com/serialx/eink-qemu/releases/tag/0.12.2. Full runtime redistribution would require separate source/ROM/third-party audit. |
| CrossInk | upstream MIT notice in ../licenses/CrossInk-MIT.txt. Only emulator panel captures/tutorial reference are included. Firmware distribution may entail linked GPL/LGPL and other obligations; no complete app shipped. |

The program does not modify the downloaded QEMU engine. Original dependency notices are retained. The project has not independently audited every nested component of the upstream archives or any vendor firmware. Do not redistribute those separately from upstream download sources without checking their specific terms. This is a practical review rather than a legal opinion.
