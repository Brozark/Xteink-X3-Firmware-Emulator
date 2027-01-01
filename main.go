package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"github.com/ulikunitz/xz"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

//go:embed runtime/SDL3.dll
var sdl []byte

//go:embed runtime/LICENSE.txt
var notice []byte

func ensureSDL(dir string) {
	dst := filepath.Join(dir, "SDL3.dll")
	digest := fmt.Sprintf("%x", sha256.Sum256(sdl))
	if hashIf(dst) == digest {
		return
	}
	if exists(dst) {
		panic("An unexpected SDL3.dll already exists in qemu/bin. Close the reader and rename that file before trying again.")
	}
	writeEntry(filepath.Join(dir, "SDL3-LICENSE.txt"), bytes.NewReader(notice))
	writeEntry(dst, bytes.NewReader(sdl))
	if hash(dst) != digest {
		panic("SDL3 verification failed")
	}
	fmt.Println("Installed SDL3 3.4.22 for Windows x64.")
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}
func hash(file string) string {
	f, e := os.Open(file)
	check(e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	check(e)
	return fmt.Sprintf("%x", h.Sum(nil))
}
func fetch(name, digest string, files ...string) {
	if hashIf(name) != digest {
		fmt.Println("Downloading", name)
		client := http.Client{Timeout: 10 * time.Minute}
		r, e := client.Get("https://github.com/serialx/eink-qemu/releases/download/0.12.2/" + name)
		check(e)
		defer r.Body.Close()
		if r.StatusCode != 200 {
			panic(r.Status)
		}
		f, e := os.Create(name + ".part")
		check(e)
		_, e = io.Copy(f, io.LimitReader(r.Body, 50000000))
		ce := f.Close()
		check(e)
		check(ce)
		if hash(name+".part") != digest {
			panic("Download checksum mismatch. Stopped.")
		}
		check(os.Rename(name+".part", name))
	}
	fmt.Println("Verified. Extracting...")
	extract(name, files)
}
func extract(name string, dirs []string) {
	f, e := os.Open(name)
	check(e)
	defer f.Close()
	x, e := xz.NewReader(f)
	check(e)
	t := tar.NewReader(x)
	count := 0
	for {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		check(e)
		if h.Typeflag != tar.TypeReg {
			continue
		}
		ok := false
		for _, dir := range dirs {
			if path.Dir(h.Name) == dir {
				ok = true
				break
			}
		}
		if !ok {
			continue
		}
		dst := filepath.FromSlash(h.Name)
		if !filepath.IsLocal(dst) || path.Clean(h.Name) != h.Name || strings.ContainsAny(h.Name, "\\:") {
			panic("Invalid archive path")
		}
		check(os.MkdirAll(filepath.Dir(dst), 0755))
		writeEntry(dst, t)
		count++
	}
	_, e = io.Copy(io.Discard, x)
	check(e)
	if count == 0 {
		panic("No runtime files in archive")
	}
	fmt.Println("Installed", count, "files.")
}
func writeEntry(dst string, t io.Reader) {
	tmp, e := os.CreateTemp(filepath.Dir(dst), ".install-*")
	check(e)
	defer os.Remove(tmp.Name())
	_, e = io.Copy(tmp, t)
	ce := tmp.Close()
	check(e)
	check(ce)
	check(os.Rename(tmp.Name(), dst))
}
func hashIf(p string) string {
	if _, e := os.Stat(p); e != nil {
		return ""
	}
	return hash(p)
}
func exists(p string) bool { _, e := os.Stat(p); return e == nil }
func prepare(path string) string {
	path, e := filepath.Abs(path)
	check(e)
	if !strings.EqualFold(filepath.Ext(path), ".bin") {
		panic("Choose an X3 .bin file.")
	}
	key := hash(path)
	root, _ := os.Getwd()
	cli := filepath.Join(root, "qemu", "bin", "eink-qemu.exe")
	cpu := filepath.Join(root, "qemu", "bin", "qemu-system-riscv32.exe")
	if !exists(cli) || !exists(cpu) || !exists("qemu/installed") {
		fetch("eink-qemu-riscv32-softmmu-0.12.2-x86_64-w64-mingw32.tar.xz", "7a3282ab255d650121654ae8b93eb1a04e9363a222155819370b91a1e215eb3e", "qemu/bin", "qemu/share/qemu")
		fetch("eink-qemu-cli-0.12.2-x86_64-pc-windows-msvc.tar.xz", "d2a08dfb1a6ef85919d404aa99ded9fc4117a6677c9ea1a223f3a98919481078", "qemu/bin")
		if !exists(cpu) || !exists(cli) || !exists("qemu/share/qemu/esp32c3-rom.bin") {
			panic("Incomplete emulator installation")
		}
		check(os.WriteFile("qemu/installed", []byte("0.12.2"), 0644))
	}
	ensureSDL(filepath.Dir(cpu))
	d := filepath.Join(root, "Devices", key[:20])
	check(os.MkdirAll(d, 0755))
	fmt.Println("Virtual device:", d)
	if !exists(filepath.Join(d, "flash.bin")) {
		run(d, cli, "flash", "--machine", "x3", path, "new.bin")
		check(os.Rename(filepath.Join(d, "new.bin"), filepath.Join(d, "flash.bin")))
	}
	if !exists(filepath.Join(d, "card.img")) {
		fmt.Println("Preparing 2050 MiB virtual SD card...")
		tmp, e := os.MkdirTemp(d, "prepare")
		check(e)
		defer os.RemoveAll(tmp)
		run(tmp, cli, "sd", "new", "card.img")
		run(tmp, cli, "sd", "put", "card.img", filepath.Join(root, "SD", "books"), filepath.Join(root, "SD", "fonts"))
		check(os.Rename(filepath.Join(tmp, "card.img"), filepath.Join(d, "card.img")))
	}
	return d
}
