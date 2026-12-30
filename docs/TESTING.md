# Testing and limitations

- Original development: CrossInk 2.1.0 was exercised with the corresponding native Linux eink-qemu engine; the two screenshots were captured there. Windows build output was checked.
- Author-reported Windows use: the user reported the original application worked after fixing Windows tar.xz extraction and SDL3 loading errors. This is a user report, not a recorded Windows matrix of every feature.
- Packaging review: recovered the exact v1.2 ZIP and confirmed its ZIP integrity, Windows x64 PE format, source code, lock file, upstream runtime URLs and bundled DLL. Released executable and DLL hashes match the originals. No new Windows execution or fresh Go build in this packaging turn.
- CrossPoint, vendor stock and every version are not verified. Exact stock bootloader, encryption, partitions, peripherals, firmware-update mechanisms, host antivirus and Windows version can affect behavior.
- The launcher keeps each image's own virtual storage keyed by input SHA, but distinct firmware versions can have distinct storage. Do not run the same device concurrently.
- QEMU emulation is not equivalent to a hardware certification; performance, power, Wi-Fi, displays and actual flash behavior can differ.
