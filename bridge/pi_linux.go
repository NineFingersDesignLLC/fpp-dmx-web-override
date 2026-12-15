package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"syscall"
	"time"
	"unsafe"
)

// Linux termios2 on ARM, ARM64 and amd64. BOTHER selects exact DMX speed.
type term2 struct {
	in, out, control, local uint32
	line                    byte
	cc                      [19]byte
	rx, tx                  uint32
}

func ioctl(fd int, op, arg uintptr) error {
	for {
		_, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), op, arg)
		if e == 0 {
			return nil
		}
		if e != syscall.EINTR {
			return e
		}
	}
}
func uart(path string, rx bool) (*os.File, error) {
	fd, e := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	fail := func(e error) (*os.File, error) { syscall.Close(fd); return nil, fmt.Errorf("%s: %w", path, e) }
	if e = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return fail(e)
	}
	t := term2{control: 0x1000 | syscall.CS8 | syscall.CSTOPB | syscall.CLOCAL | syscall.CREAD, rx: 250000, tx: 250000}
	if rx {
		t.in = syscall.PARMRK | syscall.INPCK
	}
	t.cc[syscall.VMIN] = 1
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), 0x402c542b, uintptr(unsafe.Pointer(&t))); errno != 0 {
		return fail(errno)
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), 0x802c542a, uintptr(unsafe.Pointer(&t))); errno != 0 {
		return fail(errno)
	}
	if t.rx != 250000 || t.tx != 250000 || t.control&syscall.CSTOPB == 0 {
		return fail(errors.New("250000 8N2 unavailable"))
	}
	if e = ioctl(fd, 0x540b, 2); e != nil {
		return fail(e)
	}
	return os.NewFile(uintptr(fd), path), nil
}

type frame [513]byte
type decoder struct {
	data          frame
	n, mark, size int
	sync          bool
}

// PARMRK escapes FF as FF FF and BREAK as FF 00 00.
// A break finalizes a short frame. Full universes complete immediately.
func (d *decoder) feed(b byte) bool {
	switch d.mark {
	case 0:
		if b == 255 {
			d.mark = 1
			return false
		}
	case 1:
		if b == 0 {
			d.mark = 2
			return false
		}
		d.mark = 0
		if b != 255 {
			d.sync = false
			return false
		}
	case 2:
		d.mark = 0
		complete := b == 0 && d.sync && d.n > 1 && d.data[0] == 0
		d.size = d.n
		d.sync = b == 0
		d.n = 0
		return complete
	}
	if !d.sync {
		return false
	}
	d.data[d.n] = b
	d.n++
	if d.n == 513 {
		d.size = d.n
		d.sync = false
		return d.data[0] == 0
	}
	return false
}
func merge(f frame, q *cue, now time.Time) frame {
	if q != nil && now.Before(q.until) {
		for i := 1; i <= 512; i++ {
			if q.slots.mask.contains(i) {
				f[i] = q.slots.values[i-1]
			}
		}
	}
	return f
}
func send(out *os.File, f []byte) error {
	fd := int(out.Fd())
	if e := ioctl(fd, 0x5427, 0); e != nil {
		return e
	}
	time.Sleep(150 * time.Microsecond)
	if e := ioctl(fd, 0x5428, 0); e != nil {
		return e
	}
	time.Sleep(20 * time.Microsecond)
	n, e := out.Write(f[:])
	if e != nil {
		return e
	}
	if n != len(f) {
		return io.ErrShortWrite
	}
	return ioctl(fd, 0x5409, 1)
}
func run(ctx context.Context, path string, c settings) error {
	var in *os.File
	var e error
	if !c.IgnoreInput {
		in, e = uart(c.Input, true)
		if e != nil {
			return e
		}
		defer in.Close()
	}
	out, e := uart(c.Output, false)
	if e != nil {
		return e
	}
	defer out.Close()
	meter.Lock()
	meter.state = telemetry{IgnoreInput: c.IgnoreInput, Web: "Checking schedule"}
	meter.Unlock()
	log.Print("Sending on ", c.Output, " ignore XLR input=", c.IgnoreInput)
	session, cancel := context.WithCancel(ctx)
	finished := make(chan struct{})
	go func() { defer close(finished); gate(session, c) }()
	defer func() { cancel(); <-finished }()
	frames := make(chan packet, 1)
	failed := make(chan error, 1)
	if in != nil {
		stopped := make(chan struct{})
		defer func() { in.Close(); <-stopped }()
		go func() {
			defer close(stopped)
			var buf [2048]byte
			var d decoder
			for {
				n, e := in.Read(buf[:])
				if e != nil {
					failed <- e
					return
				}
				meter.Lock()
				meter.state.Bytes += uint64(n)
				meter.state.LastByte = time.Now().UnixMilli()
				meter.Unlock()
				for _, b := range buf[:n] {
					if d.feed(b) {
						meter.Lock()
						meter.state.Input = d.data
						meter.state.InputSlots = d.size - 1
						meter.state.RX++
						meter.state.LastRX = time.Now().UnixMilli()
						meter.Unlock()
						select {
						case <-frames:
						default:
						}
						frames <- packet{d.data, d.size, time.Now()}
					}
				}
			}
		}()
	}
	var src source
	defer func() {
		if err := src.finish(func(b []byte) error { return send(out, b) }); err != nil {
			log.Print("Clear output: ", err)
		}
	}()
	tick := time.NewTicker(standalonePeriod)
	defer tick.Stop()
	check := time.NewTicker(time.Second)
	defer check.Stop()
	for {
		var input *packet
		select {
		case <-ctx.Done():
			return nil
		case e := <-failed:
			return e
		case <-check.C:
			next, e := config(path)
			if e != nil || next != c {
				return e
			}
			continue
		case f := <-frames:
			input = &f
		case <-tick.C:
			select {
			case f := <-frames:
				input = &f
			default:
			}
		}
		result, sourceName := src.next(time.Now(), input, active.Load(), c.IgnoreInput)
		if result.size == 0 {
			continue
		}
		e = send(out, result.data[:result.size])
		meter.Lock()
		meter.state.Source = sourceName
		meter.state.OutputSlots = result.size - 1
		if e == nil {
			meter.state.Output = result.data
			meter.state.LastTX = time.Now().UnixMilli()
			meter.state.TX++
		} else {
			meter.state.Failures++
		}
		meter.Unlock()
		if e != nil {
			return e
		}
	}
}
