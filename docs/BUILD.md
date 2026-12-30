# Build the Windows launcher

The exact recovered v1.2 source is at the repository root: main.go, go.mod and go.sum. The SDL3 x64 DLL and original license are in runtime/ because Go embeds both. No synthetic replacement implementation was produced.

Install Go 1.24.4 or a compatible newer version from https://go.dev/dl/. In a Windows development shell, open the extracted repository and use:

    go mod verify
    go build -o X3.exe .

On a Go-capable Linux host, a Windows cross build can be attempted with GOOS=windows GOARCH=amd64 CGO_ENABLED=0 and go build. The recovered project was originally cross-compiled; exact compiler flags and the complete Go toolchain were not captured in the release. A byte-identical independent rebuild has not been established. The released X3.exe is the exact recovered Windows executable.

For runtime dependencies, see main.go's pinned download names and hashes. The runtime download takes place only on the user's PC after confirmation. It does not compile QEMU.
