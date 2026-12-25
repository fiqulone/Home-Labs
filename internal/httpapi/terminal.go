package httpapi

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var terminalPing = 30 * time.Second
var terminalPongWait = 90 * time.Second
var terminalGrace = 2 * time.Second
var terminalReconnectWait = 10 * time.Second
var terminalProbeWait = 2 * time.Second
var terminalInputWait = 15 * time.Second
var terminalWriteWait = time.Second

type terminalSlot struct {
	mu      sync.Mutex
	owner   string
	closeFn func()
	probeFn func()
	done    chan struct{}
	seen    time.Time
	preempt bool
}

func (s *terminalSlot) waitDone(done chan struct{}, deadline time.Time, ctx context.Context) bool {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return false
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
	}
}

func (s *terminalSlot) acquire(owner string, ownerValid func(string) bool, ctx context.Context) (func(), bool) {
	deadline := time.Now().Add(terminalReconnectWait)
	waited := false
	for {
		s.mu.Lock()
		if s.owner == "" {
			done := make(chan struct{})
			s.owner, s.closeFn, s.probeFn, s.done, s.seen, s.preempt = owner, nil, nil, done, time.Now(), false
			s.mu.Unlock()
			var once sync.Once
			return func() {
				once.Do(func() {
					s.mu.Lock()
					if s.done == done {
						s.owner, s.closeFn, s.probeFn, s.done, s.preempt = "", nil, nil, nil, false
						close(done)
					}
					s.mu.Unlock()
				})
			}, true
		}
		if waited {
			s.mu.Unlock()
			return nil, false
		}
		if s.owner != owner {
			if ownerValid(s.owner) {
				s.mu.Unlock()
				return nil, false
			}
			done := s.done
			s.mu.Unlock()
			waited = true
			if !s.waitDone(done, deadline, ctx) {
				return nil, false
			}
			continue
		}
		seen, probe, done := s.seen, s.probeFn, s.done
		s.mu.Unlock()
		waited = true
		if probe != nil {
			probe()
		}
		probeDeadline := time.Now().Add(terminalProbeWait)
		if probeDeadline.After(deadline) {
			probeDeadline = deadline
		}
		alive := false
		var closeFn func()
		for time.Now().Before(probeDeadline) {
			select {
			case <-done:
				goto released
			case <-ctx.Done():
				return nil, false
			case <-time.After(25 * time.Millisecond):
			}
			s.mu.Lock()
			alive = s.done == done && s.seen.After(seen)
			s.mu.Unlock()
			if alive {
				return nil, false
			}
		}
		s.mu.Lock()
		if s.done == done {
			s.preempt = true
			closeFn = s.closeFn
		}
		s.mu.Unlock()
		if closeFn != nil {
			closeFn()
		}
		if !s.waitDone(done, deadline, ctx) {
			return nil, false
		}
	released:
	}
}

func (s *terminalSlot) setHandlers(owner string, closeFn, probeFn func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owner != owner || s.done == nil {
		return false
	}
	s.closeFn, s.probeFn = closeFn, probeFn
	s.seen = time.Now()
	return !s.preempt
}

func (s *terminalSlot) touch(owner string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owner == owner && s.done != nil {
		s.seen = time.Now()
	}
}

func writePTY(f *os.File, data string, stop <-chan struct{}) bool {
	for len(data) > 0 {
		select {
		case <-stop:
			return false
		default:
		}
		f.SetWriteDeadline(time.Now().Add(terminalWriteWait))
		n, e := f.Write([]byte(data))
		data = data[n:]
		if e != nil {
			if errors.Is(e, os.ErrDeadlineExceeded) {
				continue
			}
			return false
		}
	}
	return true
}

type processTree struct {
	leader      int
	leaderStart uint64
	tty         string
	baseline    map[int]uint64
	mu          sync.Mutex
	seen        map[int]uint64
	uids        map[int]bool
	grace       time.Duration
}

type procInfo struct {
	pid, ppid, session, uid int
	start                   uint64
	state                   byte
}

func readProc(pid int) (procInfo, bool) {
	b, e := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if e != nil {
		return procInfo{}, false
	}
	text := string(b)
	end := strings.LastIndex(text, ")")
	if end < 0 || end+2 >= len(text) {
		return procInfo{}, false
	}
	fields := strings.Fields(text[end+2:])
	if len(fields) < 20 || len(fields[0]) != 1 {
		return procInfo{}, false
	}
	ppid, e1 := strconv.Atoi(fields[1])
	session, e2 := strconv.Atoi(fields[3])
	start, e3 := strconv.ParseUint(fields[19], 10, 64)
	if e1 != nil || e2 != nil || e3 != nil {
		return procInfo{}, false
	}
	info := procInfo{pid: pid, ppid: ppid, session: session, uid: -1, start: start, state: fields[0][0]}
	if st, e := os.Stat("/proc/" + strconv.Itoa(pid)); e == nil {
		if sys, ok := st.Sys().(*syscall.Stat_t); ok {
			info.uid = int(sys.Uid)
		}
	}
	return info, true
}

func procStat(pid int) (int, uint64, byte, bool) {
	info, ok := readProc(pid)
	return info.ppid, info.start, info.state, ok
}

func newProcessTree(cmd *exec.Cmd, uid int) *processTree {
	t := &processTree{leader: cmd.Process.Pid, baseline: map[int]uint64{}, seen: map[int]uint64{}, uids: map[int]bool{}, grace: terminalGrace}
	if uid > 0 && uid != os.Getuid() {
		t.uids[uid] = true
	}
	if tty, ok := cmd.Stdin.(*os.File); ok {
		t.tty = tty.Name()
	}
	if info, ok := readProc(t.leader); ok {
		t.leaderStart = info.start
	}
	if entries, e := os.ReadDir("/proc"); e == nil {
		for _, entry := range entries {
			if pid, e := strconv.Atoi(entry.Name()); e == nil {
				if info, ok := readProc(pid); ok {
					t.baseline[pid] = info.start
				}
			}
		}
	}
	t.snapshot()
	return t
}

func (t *processTree) holdsTTY(pid int) bool {
	if t.tty == "" {
		return false
	}
	fds, e := os.ReadDir("/proc/" + strconv.Itoa(pid) + "/fd")
	if e != nil {
		return false
	}
	for _, fd := range fds {
		if target, e := os.Readlink("/proc/" + strconv.Itoa(pid) + "/fd/" + fd.Name()); e == nil && target == t.tty {
			return true
		}
	}
	return false
}

func (t *processTree) snapshot() {
	entries, e := os.ReadDir("/proc")
	if e != nil {
		return
	}
	rows := map[int]procInfo{}
	children := map[int][]int{}
	for _, entry := range entries {
		pid, e := strconv.Atoi(entry.Name())
		if e != nil {
			continue
		}
		info, ok := readProc(pid)
		if !ok || info.state == 'Z' {
			continue
		}
		rows[pid] = info
		children[info.ppid] = append(children[info.ppid], pid)
	}
	found := map[int]uint64{}
	if t.leaderStart == 0 || processAlive(t.leader, t.leaderStart) {
		queue := append([]int{}, children[t.leader]...)
		for len(queue) > 0 {
			pid := queue[0]
			queue = queue[1:]
			if _, done := found[pid]; done {
				continue
			}
			found[pid] = rows[pid].start
			queue = append(queue, children[pid]...)
		}
		for pid, info := range rows {
			if pid != t.leader && info.session == t.leader {
				found[pid] = info.start
			}
		}
	}
	t.mu.Lock()
	uids := make(map[int]bool, len(t.uids))
	for uid := range t.uids {
		uids[uid] = true
	}
	t.mu.Unlock()
	for pid := range found {
		if uid := rows[pid].uid; uid >= 0 && uid != os.Getuid() {
			uids[uid] = true
		}
	}
	for pid, info := range rows {
		if pid == t.leader || pid == os.Getpid() {
			continue
		}
		if _, done := found[pid]; done {
			continue
		}
		if uids[info.uid] && t.baseline[pid] != info.start && info.start >= t.leaderStart {
			found[pid] = info.start
			continue
		}
		if (info.uid == os.Getuid() || os.Getuid() == 0) && t.holdsTTY(pid) {
			found[pid] = info.start
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for uid := range uids {
		t.uids[uid] = true
	}
	if len(t.seen) > 2048 {
		for pid, start := range t.seen {
			if !processAlive(pid, start) {
				delete(t.seen, pid)
			}
		}
	}
	for pid, start := range found {
		t.seen[pid] = start
	}
}

func processAlive(pid int, start uint64) bool {
	_, current, state, ok := procStat(pid)
	return ok && current == start && state != 'Z'
}

func signalProcess(pid int, start uint64, signal syscall.Signal) error {
	if !processAlive(pid, start) {
		return syscall.ESRCH
	}
	return syscall.Kill(pid, signal)
}

func (t *processTree) stop(pty *os.File, cmd *exec.Cmd) {
	t.snapshot()
	pty.Close()
	if t.leaderStart == 0 || processAlive(t.leader, t.leaderStart) {
		syscall.Kill(-t.leader, syscall.SIGHUP)
	}
	t.mu.Lock()
	targets := make(map[int]uint64, len(t.seen))
	for pid, start := range t.seen {
		targets[pid] = start
	}
	t.mu.Unlock()
	waiting := map[int]uint64{}
	for pid, start := range targets {
		if signalProcess(pid, start, syscall.SIGTERM) == nil {
			waiting[pid] = start
		}
	}
	leaderDone := make(chan struct{})
	go func() {
		cmd.Wait()
		close(leaderDone)
	}()
	leaderAlive := true
	deadline := time.Now().Add(t.grace)
	for time.Now().Before(deadline) {
		if leaderAlive {
			select {
			case <-leaderDone:
				leaderAlive = false
			default:
			}
		}
		alive := false
		for pid, start := range waiting {
			if processAlive(pid, start) {
				alive = true
				break
			}
		}
		if !leaderAlive && !alive {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	if leaderAlive && (t.leaderStart == 0 || processAlive(t.leader, t.leaderStart)) {
		syscall.Kill(-t.leader, syscall.SIGKILL)
	}
	for pid, start := range targets {
		signalProcess(pid, start, syscall.SIGKILL)
	}
	cmd.Process.Kill()
	<-leaderDone
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		alive := false
		for pid, start := range waiting {
			if processAlive(pid, start) {
				alive = true
				break
			}
		}
		if !alive {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
