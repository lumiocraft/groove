//go:build windows

// Package audio reads the loudness of whatever the PC is playing, through
// WASAPI loopback on the default output device. Samples are handed to a
// callback and never written anywhere.
package audio

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32            = windows.NewLazySystemDLL("ole32.dll")
	pCoInitializeEx  = ole32.NewProc("CoInitializeEx")
	pCoUninitialize  = ole32.NewProc("CoUninitialize")
	pCoCreateInst    = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree   = ole32.NewProc("CoTaskMemFree")
	clsidEnumerator  = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidEnumerator    = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidAudioClient   = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidCaptureClient = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
)

const (
	coinitMultithreaded = 0x0
	clsctxAll           = 23
	streamLoopback      = 0x00020000
	bufferSilent        = 0x2
)

type waveFormat struct {
	Tag           uint16
	Channels      uint16
	SamplesPerSec uint32
	AvgBytes      uint32
	BlockAlign    uint16
	Bits          uint16
	CbSize        uint16
}

// ptr turns an address handed out by COM into a pointer.
func ptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

// vcall calls method idx of a COM object.
func vcall(obj uintptr, idx int, args ...uintptr) uintptr {
	vt := *(*uintptr)(ptr(obj))
	fn := *(*uintptr)(ptr(vt + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func release(obj uintptr) {
	if obj != 0 {
		vcall(obj, 2)
	}
}

func hr(name string, r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("%s: HRESULT 0x%08X", name, uint32(r))
	}
	return nil
}

// Loopback is a running capture. Stop it with Stop.
type Loopback struct {
	stop atomic.Bool
	done chan struct{}
	// Err is set before Started closes if the device could not be opened.
	Err     error
	Started chan struct{}
}

// Start begins capturing the default output device. onSamples is called from
// the capture goroutine with mono float samples and the sample rate. It is
// also called with a short run of zeros when nothing is playing, so the caller
// can tell silence from a stalled stream.
func Start(onSamples func(mono []float32, sampleRate float64)) *Loopback {
	l := &Loopback{done: make(chan struct{}), Started: make(chan struct{})}
	go l.run(onSamples)
	return l
}

// Stop ends the capture and waits for it to finish.
func (l *Loopback) Stop() {
	l.stop.Store(true)
	<-l.done
}

func (l *Loopback) run(onSamples func([]float32, float64)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(l.done)
	started := false
	fail := func(err error) {
		if !started {
			l.Err = err
			close(l.Started)
			started = true
		}
	}

	pCoInitializeEx.Call(0, coinitMultithreaded)
	defer pCoUninitialize.Call()

	var enum uintptr
	r, _, _ := pCoCreateInst.Call(uintptr(unsafe.Pointer(&clsidEnumerator)), 0, clsctxAll, uintptr(unsafe.Pointer(&iidEnumerator)), uintptr(unsafe.Pointer(&enum)))
	if err := hr("CoCreateInstance(MMDeviceEnumerator)", r); err != nil {
		fail(err)
		return
	}
	defer release(enum)

	var dev uintptr
	// GetDefaultAudioEndpoint(eRender=0, eConsole=0)
	if err := hr("GetDefaultAudioEndpoint", vcall(enum, 4, 0, 0, uintptr(unsafe.Pointer(&dev)))); err != nil {
		fail(err)
		return
	}
	defer release(dev)

	var client uintptr
	if err := hr("Activate", vcall(dev, 3, uintptr(unsafe.Pointer(&iidAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&client)))); err != nil {
		fail(err)
		return
	}
	defer release(client)

	var wf *waveFormat
	if err := hr("GetMixFormat", vcall(client, 8, uintptr(unsafe.Pointer(&wf)))); err != nil {
		fail(err)
		return
	}
	format := *wf
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(wf)))
	if format.Channels == 0 || format.Bits == 0 {
		fail(fmt.Errorf("unusable mix format"))
		return
	}
	isFloat := format.Bits == 32 // the shared-mode mix format is float32 on Windows

	// Initialize(shared, loopback, 100 ms buffer, 0, format, nil)
	if err := hr("Initialize", vcall(client, 3, 0, streamLoopback, 1000000, 0, uintptr(unsafe.Pointer(wf)), 0)); err != nil {
		fail(err)
		return
	}
	var capture uintptr
	if err := hr("GetService", vcall(client, 14, uintptr(unsafe.Pointer(&iidCaptureClient)), uintptr(unsafe.Pointer(&capture)))); err != nil {
		fail(err)
		return
	}
	defer release(capture)
	if err := hr("Start", vcall(client, 10)); err != nil {
		fail(err)
		return
	}
	defer vcall(client, 11)
	fail(nil)

	sr := float64(format.SamplesPerSec)
	ch := int(format.Channels)
	zeros := make([]float32, int(sr*0.02))
	var mono []float32
	last := time.Now()
	for !l.stop.Load() {
		var n uint32
		if vcall(capture, 5, uintptr(unsafe.Pointer(&n))) != 0 {
			break
		}
		if n == 0 {
			if time.Since(last) > 40*time.Millisecond {
				onSamples(zeros, sr)
				last = time.Now()
			}
			time.Sleep(8 * time.Millisecond)
			continue
		}
		var data uintptr
		var frames, flags uint32
		if vcall(capture, 3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0) != 0 {
			break
		}
		if cap(mono) < int(frames) {
			mono = make([]float32, frames)
		}
		mono = mono[:frames]
		if flags&bufferSilent != 0 || data == 0 {
			for i := range mono {
				mono[i] = 0
			}
		} else if isFloat {
			s := unsafe.Slice((*float32)(ptr(data)), int(frames)*ch)
			for i := range mono {
				var sum float32
				for c := 0; c < ch; c++ {
					sum += s[i*ch+c]
				}
				mono[i] = sum / float32(ch)
			}
		} else {
			s := unsafe.Slice((*int16)(ptr(data)), int(frames)*ch)
			for i := range mono {
				var sum float32
				for c := 0; c < ch; c++ {
					sum += float32(s[i*ch+c]) / 32768
				}
				mono[i] = sum / float32(ch)
			}
		}
		vcall(capture, 4, uintptr(frames))
		onSamples(mono, sr)
		last = time.Now()
	}
}
