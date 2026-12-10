// fsyncwrap: a simulated disk per node. Node data lives on tmpfs, where fsync costs nothing;
// the wrapper makes each sync call of a node's processes wait for a simulated device flush.
//
//	dqbench fsyncwrap [-delay 100us] [-log] -- prog args...
//
// It installs a seccomp filter whose sync calls (fsync, fdatasync, sync_file_range with
// SYNC_FILE_RANGE_WAIT_AFTER, sync, syncfs, msync with MS_SYNC) go to user-space notification,
// then runs prog. The filter is inherited by prog and everything it starts, so the whole
// process tree shares one simulated disk. The disk flushes one batch at a time: a flush takes
// -delay and covers every sync that arrived before it started; syncs that arrive during a
// flush wait for the next one, as on a device whose cache flush covers all earlier writes.
// The calling thread waits; the call itself then runs (SECCOMP_USER_NOTIF_FLAG_CONTINUE).
//
// -log also reports, on stderr, the first of each kind of sync call per program, and every
// open with O_DSYNC/O_SYNC and io_uring_setup (writes those make durable don't go through a
// sync call, so the model would miss them). Linux only.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// syscall numbers per architecture (the syscall package doesn't name all of them)
type sysnums struct {
	audit                                               uint32
	seccomp, sync, fsync, fdatasync, syncFileRange      uint32
	syncfs, msync, openat, open, ioUringSetup, pwritev2 uint32
	ioSetup, pwrite64, pwritev, ioSubmit                uint32
}

var sysTable = map[string]sysnums{
	"arm64": {audit: 0xC00000B7, seccomp: 277, sync: 81, fsync: 82, fdatasync: 83, syncFileRange: 84,
		syncfs: 267, msync: 227, openat: 56, open: 0, ioUringSetup: 425, pwritev2: 287, ioSetup: 0, pwrite64: 68, pwritev: 70, ioSubmit: 2},
	"amd64": {audit: 0xC000003E, seccomp: 317, sync: 162, fsync: 74, fdatasync: 75, syncFileRange: 277,
		syncfs: 306, msync: 26, openat: 257, open: 2, ioUringSetup: 425, pwritev2: 328, ioSetup: 206, pwrite64: 18, pwritev: 296, ioSubmit: 209},
}

const (
	oDSYNC              = 0x1000 // O_SYNC includes it
	msSYNC              = 4
	syncFileRangeWait   = 4 // SYNC_FILE_RANGE_WAIT_AFTER
	rwfDSYNC            = 2 // pwritev2 flags RWF_DSYNC | RWF_SYNC (4)
	retAllow            = 0x7fff0000
	retErrno            = 0x00050000
	errENOSYS           = 38
	retUserNotif        = 0x7fc00000
	filterNewListener   = 1 << 3
	notifFlagContinue   = 1
	ioctlNotifRecv      = 0xC0502100 // _IOWR('!', 0, struct seccomp_notif)
	ioctlNotifSend      = 0xC0182101 // _IOWR('!', 1, struct seccomp_notif_resp)
	prSetNoNewPrivs     = 38
	prSetTimerSlack     = 29
	bpfLdWAbs           = 0x20
	bpfJeqK             = 0x15
	bpfJsetK            = 0x45
	bpfRetK             = 0x06
	seccompDataArgsOff  = 16
	seccompDataArchOff  = 4
	seccompSetModeFiltr = 1
)

type sockFilter struct {
	code uint16
	jt   uint8
	jf   uint8
	k    uint32
}

type sockFprog struct {
	n      uint16
	filter *sockFilter
}

type seccompNotif struct {
	id    uint64
	pid   uint32
	flags uint32
	nr    int32
	arch  uint32
	ip    uint64
	args  [6]uint64
}

type seccompNotifResp struct {
	id    uint64
	val   int64
	err   int32
	flags uint32
}

// bpf assembles a program with symbolic jump targets.
type bpf struct {
	ins    []sockFilter
	labels map[string]int
	fixups []struct {
		at     int
		jt, jf string
	}
}

func (b *bpf) label(l string) { b.labels[l] = len(b.ins) }
func (b *bpf) ld(off uint32)  { b.ins = append(b.ins, sockFilter{code: bpfLdWAbs, k: off}) }
func (b *bpf) ret(k uint32)   { b.ins = append(b.ins, sockFilter{code: bpfRetK, k: k}) }

// jmp: if cond(A, k) goto jt else goto jf ("" = next instruction)
func (b *bpf) jmp(code uint16, k uint32, jt, jf string) {
	b.fixups = append(b.fixups, struct {
		at     int
		jt, jf string
	}{len(b.ins), jt, jf})
	b.ins = append(b.ins, sockFilter{code: code, k: k})
}

func (b *bpf) build() []sockFilter {
	rel := func(at int, l string) uint8 {
		if l == "" {
			return 0
		}
		t, ok := b.labels[l]
		if !ok || t <= at || t-at-1 > 255 {
			log.Fatalf("fsyncwrap: bad bpf label %q", l)
		}
		return uint8(t - at - 1)
	}
	for _, f := range b.fixups {
		b.ins[f.at].jt, b.ins[f.at].jf = rel(f.at, f.jt), rel(f.at, f.jf)
	}
	return b.ins
}

func argOff(i int) uint32 { return seccompDataArgsOff + 8*uint32(i) } // low 32 bits (little-endian)

// syncFilter: with dsync, every positional write (pwrite64, pwritev, pwritev2) and Linux AIO
// submission (io_submit) also goes to user space, which delays it like a sync if it writes to a
// file opened O_DSYNC or asks for RWF_DSYNC. libraft, in dqlite, makes its log durable that
// way (io_submit to an O_DSYNC segment file) rather than with fsync.
func syncFilter(s sysnums, logMode, dsync bool, extra []uint32) []sockFilter {
	b := &bpf{labels: map[string]int{}}
	b.ld(seccompDataArchOff)
	b.jmp(bpfJeqK, s.audit, "", "allow")
	b.ld(0)
	for _, nr := range []uint32{s.fsync, s.fdatasync, s.sync, s.syncfs} {
		b.jmp(bpfJeqK, nr, "notif", "")
	}
	b.jmp(bpfJeqK, s.syncFileRange, "sfr", "")
	b.jmp(bpfJeqK, s.msync, "msync", "")
	for _, nr := range extra {
		b.jmp(bpfJeqK, nr, "notif", "")
	}
	if dsync {
		for _, nr := range []uint32{s.pwrite64, s.pwritev, s.pwritev2, s.ioSubmit} {
			b.jmp(bpfJeqK, nr, "notif", "")
		}
	}
	if logMode {
		b.jmp(bpfJeqK, s.openat, "openat", "")
		if s.open != 0 {
			b.jmp(bpfJeqK, s.open, "open", "")
		}
		b.jmp(bpfJeqK, s.ioUringSetup, "notif", "") // refused in user space, after logging
		b.jmp(bpfJeqK, s.ioSetup, "notif", "")
		b.jmp(bpfJeqK, s.pwritev2, "pwritev2", "")
	} else {
		// io_uring can sync without a sync syscall: refuse it, so programs (libuv in dqlite)
		// fall back to plain system calls
		b.jmp(bpfJeqK, s.ioUringSetup, "enosys", "")
	}
	b.ret(retAllow)
	b.label("sfr") // only a range sync that waits for the writes to finish
	b.ld(argOff(3))
	b.jmp(bpfJsetK, syncFileRangeWait, "notif", "allow")
	b.label("msync")
	b.ld(argOff(2))
	b.jmp(bpfJsetK, msSYNC, "notif", "allow")
	if logMode {
		b.label("openat")
		b.ld(argOff(2))
		b.jmp(bpfJsetK, oDSYNC, "notif", "allow")
		if s.open != 0 {
			b.label("open")
			b.ld(argOff(1))
			b.jmp(bpfJsetK, oDSYNC, "notif", "allow")
		}
		b.label("pwritev2")
		b.ld(argOff(4))
		b.jmp(bpfJsetK, rwfDSYNC|4, "notif", "allow")
	}
	b.label("notif")
	b.ret(retUserNotif)
	if !logMode {
		b.label("enosys")
		b.ret(retErrno | errENOSYS)
	}
	b.label("allow")
	b.ret(retAllow)
	return b.build()
}

// installSyncFilter applies the filter to the calling OS thread (which must stay locked) and
// returns the notification fd. Children forked from this thread inherit the filter.
func installSyncFilter(s sysnums, logMode, dsync bool, extra []uint32) int {
	// Without CAP_SYS_ADMIN a filter needs no_new_privs, which would also stop setuid helpers
	// such as fusermount (LiteFS); run as root with -uid to avoid that.
	if os.Geteuid() != 0 {
		if _, _, e := syscall.RawSyscall(syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0); e != 0 {
			log.Fatalf("fsyncwrap: no_new_privs: %v", e)
		}
	}
	prog := syncFilter(s, logMode, dsync, extra)
	fp := sockFprog{n: uint16(len(prog)), filter: &prog[0]}
	fd, _, e := syscall.RawSyscall(uintptr(s.seccomp), seccompSetModeFiltr, filterNewListener, uintptr(unsafe.Pointer(&fp)))
	runtime.KeepAlive(prog)
	if e != 0 {
		log.Fatalf("fsyncwrap: seccomp: %v", e)
	}
	syscall.CloseOnExec(int(fd))
	return int(fd)
}

func runFsyncWrap(args []string) {
	fs := flag.NewFlagSet("fsyncwrap", flag.ExitOnError)
	delay := fs.Duration("delay", 100*time.Microsecond, "time one simulated device flush takes")
	logMode := fs.Bool("log", false, "report the kinds of sync calls made, and O_DSYNC opens/writes and io_uring")
	uid := fs.Int("uid", 0, "run prog as this uid and gid")
	dsync := fs.Bool("dsync", false, "also delay writes to files opened O_DSYNC")
	lognr := fs.String("lognr", "", "with -log, also log these syscall numbers (debugging)")
	fs.Parse(args)
	argv := fs.Args()
	if len(argv) == 0 {
		log.Fatal("usage: dqbench fsyncwrap [-delay D] [-log] -- prog args...")
	}
	s, ok := sysTable[runtime.GOARCH]
	if !ok {
		log.Fatalf("fsyncwrap: unsupported arch %s", runtime.GOARCH)
	}

	started := make(chan int)
	exited := make(chan int)
	var cmd *exec.Cmd
	go func() {
		// The filter goes on this thread only, and the child is forked from it. Pdeathsig is
		// tied to the forking thread, so the goroutine keeps the thread until the child exits.
		runtime.LockOSThread()
		var extra []uint32
		if *lognr != "" {
			for _, v := range strings.Split(*lognr, ",") {
				extra = append(extra, uint32(atoi(v)))
			}
		}
		fd := installSyncFilter(s, *logMode, *dsync, extra)
		cmd = exec.Command(argv[0], argv[1:]...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		if *uid > 0 {
			cmd.SysProcAttr.Credential = &syscall.Credential{Uid: uint32(*uid), Gid: uint32(*uid)}
		}
		if err := cmd.Start(); err != nil {
			log.Fatalf("fsyncwrap: %v", err)
		}
		started <- fd
		code := 0
		if err := cmd.Wait(); err != nil {
			code = 1
			if ee, ok := err.(*exec.ExitError); ok {
				if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
					code = 128 + int(ws.Signal())
				} else {
					code = ee.ExitCode()
				}
			}
		}
		exited <- code
	}()
	fd := <-started

	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGUSR1, syscall.SIGUSR2)
	go func() {
		for sig := range sigs {
			cmd.Process.Signal(sig)
		}
	}()

	d := newSimDisk(fd, *delay)
	var lg *syncLog
	if *logMode {
		lg = &syncLog{seen: map[string]int{}, s: s}
		go lg.report()
	}
	isWrite := func(nr uint32) bool {
		return *dsync && (nr == s.pwrite64 || nr == s.pwritev || nr == s.pwritev2 || nr == s.ioSubmit)
	}
	go func() {
		for {
			var n seccompNotif
			if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), ioctlNotifRecv, uintptr(unsafe.Pointer(&n))); e != 0 {
				if e == syscall.EINTR || e == syscall.ENOENT {
					continue
				}
				log.Printf("fsyncwrap: notif recv: %v", e)
				return
			}
			if isWrite(uint32(n.nr)) {
				var dsyncFile bool
				switch uint32(n.nr) {
				case s.ioSubmit:
					dsyncFile = aioDsync(n.pid, int(n.args[1]), n.args[2])
				case s.pwritev2:
					dsyncFile = n.args[5]&(rwfDSYNC|4) != 0 || fdDsync(n.pid, int(int32(n.args[0])))
				default:
					dsyncFile = fdDsync(n.pid, int(int32(n.args[0])))
				}
				if lg != nil && dsyncFile {
					lg.count(fmt.Sprintf("%d", n.pid), "write to O_DSYNC file")
				}
				if !dsyncFile {
					respondContinue(fd, n.id)
					continue
				}
				d.reqs <- n.id
				continue
			}
			if lg != nil {
				switch lg.note(&n) {
				case logPass: // an O_DSYNC open, Linux AIO, ...: let it run now
					respondContinue(fd, n.id)
					continue
				case logDeny:
					r := seccompNotifResp{id: n.id, err: -errENOSYS}
					syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), ioctlNotifSend, uintptr(unsafe.Pointer(&r)))
					continue
				}
			}
			d.reqs <- n.id
		}
	}()
	os.Exit(<-exited)
}

func respondContinue(fd int, id uint64) {
	r := seccompNotifResp{id: id, flags: notifFlagContinue}
	// ENOENT: the caller died or was interrupted by a signal meanwhile; nothing to do
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), ioctlNotifSend, uintptr(unsafe.Pointer(&r)))
}

// simDisk flushes in batches: each flush takes delay and releases every sync queued when it began.
type simDisk struct {
	reqs chan uint64
}

func newSimDisk(fd int, delay time.Duration) *simDisk {
	d := &simDisk{reqs: make(chan uint64, 4096)}
	go func() {
		// Go's timers round short sleeps up to ~1 ms on some kernels; nanosleep on a thread
		// of our own, with 1 ns timer slack, wakes within a few µs.
		runtime.LockOSThread()
		syscall.RawSyscall(syscall.SYS_PRCTL, prSetTimerSlack, 1, 0)
		var batch []uint64
		var over time.Duration
		for {
			batch = append(batch[:0], <-d.reqs)
		drain:
			for {
				select {
				case id := <-d.reqs:
					batch = append(batch, id)
				default:
					break drain
				}
			}
			if delay > 0 {
				// Sleeps overshoot by tens to hundreds of µs, depending on the host; ask for
				// delay minus the recent average overshoot so flushes average delay.
				t0 := time.Now()
				ts := syscall.NsecToTimespec(int64(max(delay-over, 0)))
				for syscall.Nanosleep(&ts, &ts) == syscall.EINTR {
				}
				over += (time.Since(t0) - delay) / 8
				over = min(max(over, 0), delay)
			}
			for _, id := range batch {
				respondContinue(fd, id)
			}
		}
	}()
	return d
}

type syncLog struct {
	mu   sync.Mutex
	seen map[string]int
	n    int
	s    sysnums
}

const (
	logSync = iota // delay it like any sync
	logPass        // let it run now
	logDeny        // fail it with ENOSYS
)

// note records a notification and says what to do with it.
func (l *syncLog) note(n *seccompNotif) int {
	comm, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", n.pid))
	name, isSync := "", logSync
	switch uint32(n.nr) {
	case l.s.fsync:
		name = "fsync"
	case l.s.fdatasync:
		name = "fdatasync"
	case l.s.sync:
		name = "sync"
	case l.s.syncfs:
		name = "syncfs"
	case l.s.syncFileRange:
		name = "sync_file_range(WAIT_AFTER)"
	case l.s.msync:
		name = "msync(MS_SYNC)"
	case l.s.openat, l.s.open:
		name, isSync = "open(O_DSYNC)", logPass
	case l.s.ioUringSetup:
		name, isSync = "io_uring_setup (refused)", logDeny
	case l.s.ioSetup:
		name, isSync = "io_setup (Linux AIO)", logPass
	case l.s.pwritev2:
		name, isSync = "pwritev2(RWF_DSYNC)", logPass
	default:
		name, isSync = fmt.Sprintf("syscall %d", n.nr), logPass
	}
	l.add(strings.TrimSpace(string(comm)) + " " + name)
	return isSync
}

func (l *syncLog) count(pid, what string) {
	comm, _ := os.ReadFile("/proc/" + pid + "/comm")
	l.add(strings.TrimSpace(string(comm)) + " " + what)
}

func (l *syncLog) add(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen[key]++
	l.n++
	if l.seen[key] == 1 {
		log.Printf("fsyncwrap: first %s", key)
	}
}

// report prints the running counts every second while they change.
func (l *syncLog) report() {
	last := 0
	for range time.Tick(time.Second) {
		l.mu.Lock()
		if l.n != last {
			last = l.n
			var ks []string
			for k, c := range l.seen {
				ks = append(ks, fmt.Sprintf("%s=%d", k, c))
			}
			sort.Strings(ks)
			log.Printf("fsyncwrap: counts %s", strings.Join(ks, ", "))
		}
		l.mu.Unlock()
	}
}

// aioDsync reports whether an io_submit(ctx, nr, iocbpp) call holds a write that is durable
// on completion: to an O_DSYNC file, or with RWF_DSYNC/RWF_SYNC. It reads the iocbs from the
// task's memory.
func aioDsync(tid uint32, nr int, iocbpp uint64) bool {
	mem, err := os.Open(fmt.Sprintf("/proc/%d/mem", tid))
	if err != nil {
		return false
	}
	defer mem.Close()
	nr = min(nr, 64)
	ptrs := make([]byte, 8*nr)
	if _, err := mem.ReadAt(ptrs, int64(iocbpp)); err != nil {
		return false
	}
	for i := 0; i < nr; i++ {
		// struct iocb: aio_data u64, aio_key u32, aio_rw_flags i32, aio_lio_opcode u16,
		// aio_reqprio i16, aio_fildes u32, ...
		var cb [24]byte
		if _, err := mem.ReadAt(cb[:], int64(binary.LittleEndian.Uint64(ptrs[8*i:]))); err != nil {
			continue
		}
		op := binary.LittleEndian.Uint16(cb[16:])
		if op != 1 && op != 8 { // IOCB_CMD_PWRITE, IOCB_CMD_PWRITEV
			if op == 2 || op == 3 { // IOCB_CMD_FSYNC, IOCB_CMD_FDSYNC
				return true
			}
			continue
		}
		if binary.LittleEndian.Uint32(cb[12:])&(rwfDSYNC|4) != 0 || fdDsync(tid, int(binary.LittleEndian.Uint32(cb[20:]))) {
			return true
		}
	}
	return false
}

// fdDsync reports whether a task's file descriptor was opened with O_DSYNC (or O_SYNC).
func fdDsync(tid uint32, fd int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/fdinfo/%d", tid, fd))
	if err != nil {
		return false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "flags:"); ok {
			f, _ := strconv.ParseUint(strings.TrimSpace(v), 8, 64)
			return f&oDSYNC != 0
		}
	}
	return false
}

// ---------------------------------------------------------------- probe

// runFsyncProbe times sync calls on a file: dqbench fsyncprobe [-n 500] [-threads 1] [-file F]
func runFsyncProbe(args []string) {
	fs := flag.NewFlagSet("fsyncprobe", flag.ExitOnError)
	n := fs.Int("n", 500, "syncs per thread")
	threads := fs.Int("threads", 1, "threads syncing their own file at once")
	file := fs.String("file", "/tmp/dqbench/fsyncprobe", "file prefix")
	fs.Parse(args)
	var mu sync.Mutex
	var lat []time.Duration
	var wg sync.WaitGroup
	t0 := time.Now()
	for t := 0; t < *threads; t++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			f, err := os.Create(fmt.Sprintf("%s.%d", *file, t))
			if err != nil {
				log.Fatal(err)
			}
			defer os.Remove(f.Name())
			var mine []time.Duration
			for i := 0; i < *n; i++ {
				f.Write([]byte("x"))
				s := time.Now()
				f.Sync()
				mine = append(mine, time.Since(s))
			}
			f.Close()
			mu.Lock()
			lat = append(lat, mine...)
			mu.Unlock()
		}(t)
	}
	wg.Wait()
	el := time.Since(t0)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	q := func(p float64) time.Duration { return lat[int(p*float64(len(lat)-1))] }
	fmt.Printf("syncs=%d threads=%d  p50=%v p90=%v p99=%v max=%v  syncs/s=%.0f\n", len(lat), *threads,
		q(0.5), q(0.9), q(0.99), lat[len(lat)-1], float64(len(lat))/el.Seconds())
}
