# Build v2.0 beta

From this folder with Go 1.24.4, run the following in Windows PowerShell.

    go mod verify
    go build -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o X3.exe .

For a Linux cross-build set GOOS=windows GOARCH=amd64 CGO_ENABLED=0. The UI and SDL support files are embedded. Keep the SD and Firmware directories alongside the program. The Linux host adapter is for internal tests with an already installed matching Linux engine staged under the .exe names.
