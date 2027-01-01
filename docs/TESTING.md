## Testing and recovery

CrossInk Bangla was exercised on the Linux test host with the same Go backend, Chromium interface and real X3 emulator. The Windows GUI executable was cross-compiled. Native Windows startup, runtime download and Windows monitor input remain unverified. Stock and CrossPoint are unverified. Expect a short display delay from periodic panel captures. Networking inside the virtual device is disabled.

If the panel stays blank, stop the reader and check engine.log and boot.log inside Devices. If setup fails, check disk space, file permissions and GitHub connectivity. Do not bypass Windows security controls. To revert, exit and reopen your previous v1.2 installation. Keep original backups before copying data between versions.

See [credits](../CREDITS.md), [licences](REDISTRIBUTION.md) and [build notes](BUILD.md).
