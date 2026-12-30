# Changelog

## v1.2.0 (experimental)

- Fix SDL3 loading by embedding the official Windows x64 SDL3 3.4.22 DLL and installing it beside QEMU, with checksum verification and license.
- Retain v1.1 internal XZ/tar extraction, avoiding dependence on Windows tar's external xz executable.
- Retain firmware-specific persistent virtual devices, app selection and EPUB import.
- Public packaging excludes the original firmware image; no changes to the tested launcher executable or source.
- Add installation, troubleshooting, build, licensing and testing documentation.
