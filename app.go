package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte
var mu sync.Mutex
var proc *exec.Cmd
var input io.WriteCloser
var done chan struct{}
var active, dir, cli, cpu, root string
var last = time.Now()

func cmd(d, f string, a ...string) *exec.Cmd {
	c := exec.Command(f, a...)
	c.Dir = d
	hide(c)
	return c
}
func out(d, f string, a ...string) []byte {
	b, e := cmd(d, f, a...).CombinedOutput()
	if e != nil {
		panic(fmt.Sprintf("%v %s", e, b))
	}
	return b
}
func run(d, f string, a ...string) { out(d, f, a...) }
func stop() {
	if proc != nil {
		fmt.Fprintln(input, "quit")
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			proc.Process.Kill()
			<-done
		}
		input.Close()
		proc = nil
	}
}
func boot() {
	stop()
	os.Remove(filepath.Join(dir, "screen.png"))
	c := cmd(dir, cpu, "-L", filepath.Join(root, "qemu/share/qemu"), "-machine", "x3", "-drive", "file=flash.bin,if=mtd,format=raw", "-drive", "file=card.img,if=sd,format=raw", "-chardev", "file,id=cdc,path=boot.log", "-serial", "null", "-global", "driver=misc.esp32s3.usb_serial_jtag,property=chardev,value=cdc", "-monitor", "stdio", "-display", "none", "-nic", "none", "-icount", "shift=0,sleep=on")
	log, e := os.Create(filepath.Join(dir, "engine.log"))
	check(e)
	defer log.Close()
	c.Stderr = log
	p, e := c.StdinPipe()
	check(e)
	check(c.Start())
	input = p
	proc = c
	ch := make(chan struct{})
	done = ch
	go func() { c.Wait(); close(ch) }()
}
func valid(s string) string {
	if s == "" || !filepath.IsLocal(s) || s == "." || strings.ContainsAny(s, "/\\:*?\"<>|\r\n") || strings.TrimRight(s, ". ") != s {
		panic("Choose a simple filename")
	}
	return s
}
func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	check(json.NewEncoder(w).Encode(v))
}
func api(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	defer func() {
		if x := recover(); x != nil {
			http.Error(w, fmt.Sprint(x), 400)
		}
	}()
	last = time.Now()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-X3") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	if proc != nil {
		select {
		case <-done:
			input.Close()
			proc = nil
		default:
		}
	}
	q := r.URL.Query()
	a := q.Get("a")
	n := q.Get("n")
	switch a {
	case "ping":
		return
	case "exit":
		stop()
		go func() { time.Sleep(time.Second); os.Exit(0) }()
		return
	case "state":
		fs, e := os.ReadDir("Firmware")
		check(e)
		names := []string{}
		for _, f := range fs {
			if f.Type().IsRegular() && strings.EqualFold(filepath.Ext(f.Name()), ".bin") {
				names = append(names, f.Name())
			}
		}
		send(w, map[string]any{"names": names, "active": active, "live": proc != nil, "ready": exists("qemu/installed") && exists(cli) && exists(cpu)})
		return
	case "stop":
		stop()
		return
	case "frame", "key":
		if proc == nil {
			panic("Reader stopped. See engine.log and boot.log in Devices.")
		}
		if a == "key" {
			switch n {
			case "up", "down", "left", "right", "confirm", "back", "power":
			default:
				panic("Unknown key")
			}
			k := "qom-set /machine/x3-keys " + n + " "
			fmt.Fprintln(input, k+"true")
			time.Sleep(170 * time.Millisecond)
			fmt.Fprintln(input, k+"false")
			return
		}
		b, _ := os.ReadFile(filepath.Join(dir, "screen.png"))
		fmt.Fprintln(input, "screendump screen.png -f png panel")
		if len(b) > 12 && bytes.Equal(b[len(b)-8:len(b)-4], []byte("IEND")) {
			w.Header().Set("Content-Type", "image/png")
			w.Write(b)
		} else {
			w.WriteHeader(204)
		}
		return
	}
	if proc != nil {
		panic("Stop the reader first")
	}
	if a == "start" || a == "prepare" {
		d := prepare(filepath.Join("Firmware", valid(n)))
		active = n
		dir = d
		if a == "start" {
			boot()
		}
		return
	}
	if a == "import" || a == "put" {
		valid(n)
		d := "Firmware"
		if a == "import" {
			if !strings.EqualFold(filepath.Ext(n), ".bin") {
				panic("Select a .bin file")
			}
		} else {
			if dir == "" {
				panic("Open a card first")
			}
			tmp, e := os.MkdirTemp(dir, "upload")
			check(e)
			defer os.RemoveAll(tmp)
			d = tmp
		}
		f := filepath.Join(d, n)
		if exists(f) {
			panic("That filename already exists")
		}
		writeEntry(f, http.MaxBytesReader(w, r.Body, 256<<20))
		if a == "import" {
			return
		}
		n = f
	}
	if dir == "" {
		panic("Select a firmware first")
	}
	folder := path.Clean("/" + q.Get("folder"))
	sd := func(action string, args ...string) []byte {
		return out(dir, cli, append([]string{"sd", action, "card.img"}, args...)...)
	}
	switch a {
	case "ls":
		w.Header().Set("Content-Type", "application/json")
		w.Write(sd("ls", folder))
	case "put":
		sd("put", n, "--to", folder)
	case "mkdir", "rm", "get":
		file := path.Join(folder, valid(n))
		if a != "get" {
			sd(a, file)
			return
		}
		tmp, e := os.MkdirTemp(dir, "export")
		check(e)
		defer os.RemoveAll(tmp)
		dst := filepath.Join(tmp, "export.dat")
		sd("get", file, dst)
		b, e := os.ReadFile(dst)
		check(e)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
	default:
		panic("Unsupported command")
	}
}
func main() {
	exe, e := os.Executable()
	check(e)
	root = filepath.Dir(exe)
	check(os.Chdir(root))
	guard()
	check(os.MkdirAll("Firmware", 0755))
	cli = filepath.Join(root, "qemu/bin/eink-qemu.exe")
	cpu = filepath.Join(root, "qemu/bin/qemu-system-riscv32.exe")
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	check(e)
	url := "http://" + l.Addr().String() + "/" + rand.Text() + "/"
	prefix := strings.TrimPrefix(url, "http://"+l.Addr().String())
	h := http.StripPrefix(strings.TrimSuffix(prefix, "/"), http.HandlerFunc(api))
	go func() {
		for range time.Tick(10 * time.Second) {
			mu.Lock()
			if time.Since(last) > 150*time.Second {
				stop()
				os.Exit(0)
			}
			mu.Unlock()
		}
	}()
	launch(url)
	check(http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() || r.URL.Path != prefix {
			http.NotFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})))
}
