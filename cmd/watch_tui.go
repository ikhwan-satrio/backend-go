package cmd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fsnotify/fsnotify"
)

const (
	tuiReset       = "\x1b[0m"
	tuiBold        = "\x1b[1m"
	tuiDim         = "\x1b[2m"
	tuiInverse     = "\x1b[7m"
	tuiRed         = "\x1b[31m"
	tuiGreen       = "\x1b[32m"
	tuiYellow      = "\x1b[33m"
	tuiMagenta     = "\x1b[35m"
	tuiCyan        = "\x1b[36m"
	tuiMaxEntries  = 4000
	tuiRefresh     = 80 * time.Millisecond
	tuiFooter      = " [a]ll [s]DB✓ [e]DB✗ [w]DBslow [d]DB [g]gen [c]clear [q]quit "
	watchLineLimit = 1024 * 1024
)

type tuiLogKind int

const (
	tuiOther tuiLogKind = iota
	tuiDBSuccess
	tuiDBError
	tuiDBWarn
	tuiDBInfo
)

type tuiFilter int

const (
	filterAll tuiFilter = iota
	filterDBSuccess
	filterDBError
	filterDBWarn
	filterDBOnly
	filterGeneral
)

func (f tuiFilter) label() string {
	switch f {
	case filterDBSuccess:
		return "DB success"
	case filterDBError:
		return "DB error"
	case filterDBWarn:
		return "DB slow/warn"
	case filterDBOnly:
		return "DB only"
	case filterGeneral:
		return "general"
	default:
		return "all"
	}
}

func (f tuiFilter) matches(kind tuiLogKind) bool {
	switch f {
	case filterDBSuccess:
		return kind == tuiDBSuccess
	case filterDBError:
		return kind == tuiDBError
	case filterDBWarn:
		return kind == tuiDBWarn
	case filterDBOnly:
		return kind != tuiOther
	case filterGeneral:
		return kind == tuiOther
	default:
		return true
	}
}

type tuiEntry struct {
	raw  string
	kind tuiLogKind
}

type watchTUI struct {
	entries []tuiEntry
	filter  tuiFilter
	dirty   bool
}

func (ui *watchTUI) addLine(line string) {
	line = strings.TrimRight(line, "\r")
	ui.entries = append(ui.entries, tuiEntry{
		raw:  line,
		kind: classifyLogLine(line),
	})
	if len(ui.entries) > tuiMaxEntries {
		ui.entries = ui.entries[len(ui.entries)-tuiMaxEntries:]
	}
	ui.dirty = true
}

func (ui *watchTUI) clear() {
	ui.entries = nil
	ui.dirty = true
}

func (ui *watchTUI) filtered() []tuiEntry {
	items := make([]tuiEntry, 0, len(ui.entries))
	for _, entry := range ui.entries {
		if ui.filter.matches(entry.kind) {
			items = append(items, entry)
		}
	}
	return items
}

func (ui *watchTUI) render(out io.Writer) {
	width, height := terminalSize(os.Stdout.Fd())
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	if height < 5 {
		height = 5
	}

	maxLines := height - 3
	if maxLines < 1 {
		maxLines = 1
	}
	items := ui.filtered()
	start := len(items) - maxLines
	if start < 0 {
		start = 0
	}

	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")

	header := fmt.Sprintf(
		" backend-go serve --watch | filter: %s | showing %d/%d ",
		ui.filter.label(), len(items), len(ui.entries),
	)
	b.WriteString(tuiBold + tuiCyan + truncatePlain(header, width) + tuiReset + "\r\n")
	b.WriteString(tuiDim + strings.Repeat("-", width) + tuiReset + "\r\n")

	for _, entry := range items[start:] {
		line := strings.ReplaceAll(entry.raw, "\t", "    ")
		b.WriteString(truncateVisible(line, width))
		b.WriteString("\r\n")
	}

	footer := truncatePlain(tuiFooter, width)
	if pad := width - utf8.RuneCountInString(footer); pad > 0 {
		footer += strings.Repeat(" ", pad)
	}
	fmt.Fprintf(&b, "\x1b[%d;1H%s%s%s", height, tuiInverse, footer, tuiReset)
	_, _ = io.WriteString(out, b.String())
}

func runWithWatch(ctx context.Context, rootDir string, childArgs []string) error {
	if !isTerminal(os.Stdin.Fd()) || !isTerminal(os.Stdout.Fd()) {
		return runWithWatchPlain(ctx, rootDir, childArgs)
	}
	return runWithWatchTUI(ctx, rootDir, childArgs)
}

func runWithWatchTUI(ctx context.Context, rootDir string, childArgs []string) error {
	state, err := makeRaw(os.Stdin.Fd())
	if err != nil {
		return runWithWatchPlain(ctx, rootDir, childArgs)
	}
	defer restoreTerminal(os.Stdin.Fd(), state)

	out := os.Stdout
	_, _ = io.WriteString(out, "\x1b[?1049h\x1b[?25l")
	defer func() {
		_, _ = io.WriteString(out, tuiReset+"\x1b[?25h\x1b[?1049l")
	}()

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	if err := addWatchDirs(watcher, rootDir); err != nil {
		return err
	}

	binPath := filepath.Join(os.TempDir(), fmt.Sprintf("backend-go-watch-%d", os.Getpid()))
	runCtx, cancel := context.WithCancel(ctx)
	logCh := make(chan string, 256)
	keyCh := make(chan byte, 16)
	rebuildCh := make(chan string, 1)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	go readKeys(keyCh)

	ui := &watchTUI{filter: filterAll}
	var proc *exec.Cmd

	stopChild := func() {
		if proc != nil && proc.Process != nil {
			_ = proc.Process.Kill()
			_ = proc.Wait()
			proc = nil
		}
	}

	startChild := func() {
		stopChild()
		ui.addLine(tuiMagenta + "[watch]" + tuiReset + " building...")

		var buildOut bytes.Buffer
		build := exec.Command("go", "build", "-o", binPath, ".")
		build.Dir = rootDir
		build.Stdout = &buildOut
		build.Stderr = &buildOut
		if err := build.Run(); err != nil {
			ui.addLine(tuiRed + "[watch]" + tuiReset + " build failed")
			for _, line := range strings.Split(strings.TrimRight(buildOut.String(), "\r\n"), "\n") {
				if line != "" {
					ui.addLine(line)
				}
			}
			return
		}
		ui.addLine(tuiGreen + "[watch]" + tuiReset + " build succeeded")

		child := exec.Command(binPath, childArgs...)
		child.Dir = rootDir
		stdout, err := child.StdoutPipe()
		if err != nil {
			ui.addLine(tuiRed + "[watch]" + tuiReset + " stdout pipe: " + err.Error())
			return
		}
		stderr, err := child.StderrPipe()
		if err != nil {
			ui.addLine(tuiRed + "[watch]" + tuiReset + " stderr pipe: " + err.Error())
			return
		}
		if err := child.Start(); err != nil {
			ui.addLine(tuiRed + "[watch]" + tuiReset + " start failed: " + err.Error())
			return
		}
		proc = child
		ui.addLine(
			tuiMagenta + "[watch]" + tuiReset + " started: " +
				filepath.Base(binPath) + " " + strings.Join(childArgs, " "),
		)
		go readWatchPipe(stdout, logCh, runCtx)
		go readWatchPipe(stderr, logCh, runCtx)
	}

	defer func() {
		cancel()
		stopChild()
		_ = os.Remove(binPath)
	}()

	var debounce *time.Timer
	defer func() {
		if debounce != nil {
			debounce.Stop()
		}
	}()

	scheduleRebuild := func(name string) {
		if debounce != nil {
			debounce.Stop()
		}
		debounce = time.AfterFunc(200*time.Millisecond, func() {
			select {
			case rebuildCh <- name:
			case <-runCtx.Done():
			}
		})
	}

	startChild()
	ui.render(out)
	ui.dirty = false

	ticker := time.NewTicker(tuiRefresh)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-sigCh:
			return nil
		case line := <-logCh:
			ui.addLine(line)
		case key, ok := <-keyCh:
			if !ok {
				return nil
			}
			if key == 'q' || key == 3 {
				return nil
			}
			ui.handleKey(key)
		case name := <-rebuildCh:
			ui.addLine(tuiMagenta + "[watch]" + tuiReset + " change detected (" + name + "), restarting...")
			startChild()
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op&fsnotify.Create != 0 {
				if info, statErr := os.Stat(event.Name); statErr == nil && info.IsDir() {
					_ = watcher.Add(event.Name)
				}
			}
			if !(strings.HasSuffix(event.Name, ".go") ||
				strings.HasSuffix(event.Name, ".sql") ||
				strings.HasSuffix(event.Name, ".env")) {
				continue
			}
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			scheduleRebuild(event.Name)
		case watchErr, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			ui.addLine(tuiRed + "[watch]" + tuiReset + " error: " + watchErr.Error())
		case <-ticker.C:
			if ui.dirty {
				ui.render(out)
				ui.dirty = false
			}
		}
	}
}

func (ui *watchTUI) handleKey(key byte) {
	switch key {
	case 'a':
		ui.filter = filterAll
	case 's':
		ui.filter = filterDBSuccess
	case 'e':
		ui.filter = filterDBError
	case 'w':
		ui.filter = filterDBWarn
	case 'd':
		ui.filter = filterDBOnly
	case 'g':
		ui.filter = filterGeneral
	case 'c':
		ui.clear()
	default:
		return
	}
	ui.dirty = true
}

func addWatchDirs(watcher *fsnotify.Watcher, rootDir string) error {
	return filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != rootDir && (strings.HasPrefix(name, ".") || name == "vendor" || name == "tmp") {
				return filepath.SkipDir
			}
			return watcher.Add(path)
		}
		return nil
	})
}

func readWatchPipe(reader io.Reader, lines chan<- string, ctx context.Context) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), watchLineLimit)
	for scanner.Scan() {
		select {
		case lines <- scanner.Text():
		case <-ctx.Done():
			return
		}
	}
}

func readKeys(keys chan<- byte) {
	buffer := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(buffer)
		if n > 0 {
			select {
			case keys <- buffer[0]:
			default:
			}
		}
		if err != nil {
			close(keys)
			return
		}
	}
}

func classifyLogLine(line string) tuiLogKind {
	plain := stripANSI(line)
	if !strings.Contains(plain, "[DB]") {
		return tuiOther
	}
	switch {
	case strings.Contains(plain, "✗"):
		return tuiDBError
	case strings.Contains(plain, "| slow"):
		return tuiDBWarn
	case strings.Contains(plain, "[DB] !"):
		return tuiDBWarn
	case strings.Contains(plain, "✓"):
		return tuiDBSuccess
	default:
		return tuiDBInfo
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			i = ansiSequenceEnd(s, i)
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func ansiSequenceEnd(s string, start int) int {
	if start+1 < len(s) && s[start+1] == '[' {
		for i := start + 2; i < len(s); i++ {
			if s[i] >= '@' && s[i] <= '~' {
				return i + 1
			}
		}
		return len(s)
	}
	return start + 1
}

func truncatePlain(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxWidth {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxWidth])
}

func truncateVisible(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	var b strings.Builder
	width := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			end := ansiSequenceEnd(s, i)
			b.WriteString(s[i:end])
			i = end
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if width+1 > maxWidth {
			break
		}
		b.WriteRune(r)
		width++
		i += size
	}
	b.WriteString(tuiReset)
	return b.String()
}
