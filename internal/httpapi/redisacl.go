package httpapi

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type aclAccount struct {
	Signature, Target, Right string
}

var aclBeforeExec func()

var aclAfterExec func()

func (m *module) aclFile(p profile, user string) string {
	return m.dir + "/acl-" + fingerprint([]string{p.ID, p.addr(), user})
}

func aclSignature(ctx context.Context, c *redis.Client, user string) (string, error) {
	_, sig, e := aclState(ctx, c, user)
	return sig, e
}
func aclState(ctx context.Context, c *redis.Client, user string) (string, string, error) {
	lines, e := c.Do(ctx, "ACL", "LIST").StringSlice()
	if e != nil {
		return "", "", e
	}
	return aclLine(lines, user), lineSignature(lines, user), nil
}
func aclLine(lines []string, user string) string {
	for _, line := range lines {
		if strings.HasPrefix(line, "user "+user+" ") {
			return line
		}
	}
	return ""
}
func lineSignature(lines []string, user string) string {
	if line := aclLine(lines, user); line != "" {
		return fingerprint(aclCanonical(aclTokenStrings(line)[2:]))
	}
	return ""
}
func aclTokenStrings(line string) []string {
	var tokens []string
	depth, start := 0, -1
	for i := 0; i <= len(line); i++ {
		if i < len(line) {
			switch line[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		if i == len(line) || line[i] == ' ' && depth == 0 {
			if start >= 0 {
				tokens = append(tokens, line[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	return tokens
}
func aclTokens(line string) []any {
	tokens := aclTokenStrings(line)
	if len(tokens) < 3 {
		return nil
	}
	args := make([]any, 0, len(tokens)-2)
	for _, token := range tokens[2:] {
		args = append(args, token)
	}
	return args
}
func aclCanonical(tokens []string) string {
	var flags, passwords, keys, channels, commands, selectors, unknown []string
	for _, token := range tokens {
		switch {
		case strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")"):
			selectors = append(selectors, "("+aclCanonical(aclTokenStrings(token[1:len(token)-1]))+")")
		case strings.HasPrefix(token, "#") || token == "nopass":
			passwords = append(passwords, token)
		case strings.HasPrefix(token, "~") || strings.HasPrefix(token, "%") || token == "allkeys":
			keys = append(keys, token)
		case strings.HasPrefix(token, "&") || token == "allchannels" || token == "resetchannels":
			channels = append(channels, token)
		case strings.HasPrefix(token, "+") || strings.HasPrefix(token, "-"):
			commands = append(commands, token)
		case token == "sanitize-payload":
		case token == "on" || token == "off" || token == "skip-sanitize-payload":
			flags = append(flags, token)
		default:
			unknown = append(unknown, token)
		}
	}
	sorted := func(group []string) string {
		sort.Strings(group)
		out := group[:0]
		for i, token := range group {
			if i == 0 || token != group[i-1] {
				out = append(out, token)
			}
		}
		return strings.Join(out, " ")
	}
	var ordered []string
	for i := 0; i < len(commands); {
		if len(commands[i]) > 1 && commands[i][1] == '@' {
			ordered = append(ordered, commands[i])
			i++
			continue
		}
		j := i
		for j < len(commands) && commands[j][0] == commands[i][0] && (len(commands[j]) < 2 || commands[j][1] != '@') {
			j++
		}
		run := commands[i:j]
		sort.Strings(run)
		for k, token := range run {
			if k == 0 || token != run[k-1] {
				ordered = append(ordered, token)
			}
		}
		i = j
	}
	groups := []string{sorted(flags), sorted(passwords), sorted(keys), sorted(channels), strings.Join(ordered, " "), sorted(selectors), strings.Join(unknown, " ")}
	return strings.Join(groups, "|")
}
func rollbackACL(ctx context.Context, c *redis.Client, user, beforeLine, afterSig string, saved bool) bool {
	lines, e := c.Do(ctx, "ACL", "LIST").StringSlice()
	if e != nil {
		return false
	}
	beforeSig := lineSignature([]string{beforeLine}, user)
	current := lineSignature(lines, user)
	if current != beforeSig && current != afterSig {
		return false
	}
	if current == afterSig && current != beforeSig {
		if beforeLine == "" {
			e = c.Do(ctx, "ACL", "DELUSER", user).Err()
		} else {
			args := append([]any{"ACL", "SETUSER", user, "reset"}, aclTokens(beforeLine)...)
			e = c.Do(ctx, args...).Err()
		}
		if e != nil {
			return false
		}
	}
	if e = c.Do(ctx, "ACL", "SAVE").Err(); saved && e != nil {
		return false
	}
	now, e := aclSignature(ctx, c, user)
	return e == nil && now == beforeSig
}
func restorePanelACL(file string, old []byte, exists bool) {
	if exists {
		atomicWrite(file, json.RawMessage(old))
	} else {
		os.Remove(file)
	}
}
func legacyACLMatch(line, user, stored string) bool {
	tokens := aclTokenStrings(line)
	if len(tokens) < 3 || len(tokens) > 11 {
		return false
	}
	body := tokens[2:]
	variants := [][]string{body}
	for i, token := range body {
		if token == "sanitize-payload" {
			variant := append([]string{}, body[:i]...)
			variants = append(variants, append(variant, body[i+1:]...))
		}
	}
	for _, variant := range variants {
		seen := map[string]bool{}
		duplicate := false
		for _, token := range variant {
			if seen[token] {
				duplicate = true
			}
			seen[token] = true
		}
		if duplicate || len(variant) == 0 {
			continue
		}
		var permute func(int) bool
		permute = func(start int) bool {
			if start == len(variant) {
				return fingerprint("user "+user+" "+strings.Join(variant, " ")) == stored
			}
			for i := start; i < len(variant); i++ {
				variant[start], variant[i] = variant[i], variant[start]
				if permute(start + 1) {
					return true
				}
				variant[start], variant[i] = variant[i], variant[start]
			}
			return false
		}
		if permute(0) {
			return true
		}
	}
	return false
}
func aclBodyTokens(line string) []string {
	tokens := aclTokenStrings(line)
	if len(tokens) < 3 {
		return nil
	}
	return tokens[2:]
}
func aclPasswordToken(token string) bool {
	return strings.HasPrefix(token, "#") || token == "nopass"
}
func aclMergeTokens(base, from, to []string) []string {
	contains := func(list []string, token string) bool {
		for _, item := range list {
			if item == token {
				return true
			}
		}
		return false
	}
	passwordChanged := false
	for _, token := range from {
		if aclPasswordToken(token) && !contains(to, token) {
			passwordChanged = true
		}
	}
	for _, token := range to {
		if aclPasswordToken(token) && !contains(from, token) {
			passwordChanged = true
		}
	}
	var out []string
	for _, token := range base {
		if aclPasswordToken(token) && passwordChanged {
			continue
		}
		if contains(from, token) && !contains(to, token) {
			continue
		}
		if !contains(out, token) {
			out = append(out, token)
		}
	}
	for _, token := range to {
		if contains(from, token) && !(aclPasswordToken(token) && passwordChanged) {
			continue
		}
		if !contains(out, token) {
			out = append(out, token)
		}
	}
	hasHash := false
	for _, token := range out {
		if strings.HasPrefix(token, "#") {
			hasHash = true
		}
	}
	if hasHash {
		kept := out[:0]
		for _, token := range out {
			if token != "nopass" {
				kept = append(kept, token)
			}
		}
		out = kept
	}
	return out
}
func applyACLState(ctx context.Context, c *redis.Client, user string, tokens []string) (string, string, bool, bool, bool) {
	args := []any{"ACL", "DELUSER", user}
	if len(tokens) > 0 {
		args = []any{"ACL", "SETUSER", user, "reset"}
		for _, token := range tokens {
			args = append(args, token)
		}
	}
	var pre, apply, post, save *redis.Cmd
	c.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pre = pipe.Do(ctx, "ACL", "LIST")
		apply = pipe.Do(ctx, args...)
		post = pipe.Do(ctx, "ACL", "LIST")
		save = pipe.Do(ctx, "ACL", "SAVE")
		return nil
	})
	preLines, preErr := pre.StringSlice()
	postLines, postErr := post.StringSlice()
	if preErr != nil || postErr != nil {
		return "", "", false, false, false
	}
	return aclLine(preLines, user), aclLine(postLines, user), true, apply.Err() == nil, save.Err() == nil
}
func reconcileACL(ctx context.Context, c *redis.Client, user, beforeLine, afterLine, currentLine string) bool {
	var desired []string
	if currentLine != "" {
		desired = aclMergeTokens(aclBodyTokens(beforeLine), aclBodyTokens(afterLine), aclBodyTokens(currentLine))
	}
	expected := currentLine
	delay := 10 * time.Millisecond
	for attempt := 0; attempt < 16; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
			}
			if delay < 100*time.Millisecond {
				delay *= 2
				if delay > 100*time.Millisecond {
					delay = 100 * time.Millisecond
				}
			}
		}
		if aclAfterExec != nil {
			aclAfterExec()
		}
		pre, post, known, applied, saved := applyACLState(ctx, c, user, desired)
		if !applied {
			if known {
				applyACLState(ctx, c, user, aclBodyTokens(pre))
			}
			return false
		}
		if !saved {
			if lineSignature([]string{pre}, user) != lineSignature([]string{expected}, user) {
				applyACLState(ctx, c, user, aclBodyTokens(pre))
			}
			return false
		}
		if lineSignature([]string{pre}, user) != lineSignature([]string{expected}, user) {
			switch {
			case pre == "":
				desired = nil
			case expected == "":
				desired = aclBodyTokens(pre)
			default:
				desired = aclMergeTokens(desired, aclBodyTokens(expected), aclBodyTokens(pre))
			}
			expected = post
			continue
		}
		now, _, e := aclState(ctx, c, user)
		if e != nil {
			return false
		}
		if lineSignature([]string{now}, user) == lineSignature([]string{post}, user) {
			return true
		}
		desired = aclBodyTokens(now)
		expected = now
	}
	desiredLine := ""
	if len(desired) > 0 {
		desiredLine = "user " + user + " " + strings.Join(desired, " ")
	}
	now, _, e := aclState(ctx, c, user)
	if e != nil || lineSignature([]string{now}, user) != lineSignature([]string{desiredLine}, user) {
		return false
	}
	if c.Do(ctx, "ACL", "SAVE").Err() != nil {
		return false
	}
	now, _, e = aclState(ctx, c, user)
	return e == nil && lineSignature([]string{now}, user) == lineSignature([]string{desiredLine}, user)
}

func aclConfigValue(ctx context.Context, c *redis.Client, name string) string {
	result, e := c.Do(ctx, "CONFIG", "GET", name).Result()
	if e != nil {
		return ""
	}
	switch values := result.(type) {
	case map[interface{}]interface{}:
		value, _ := values[name].(string)
		return value
	case map[string]interface{}:
		value, _ := values[name].(string)
		return value
	case []interface{}:
		for i := 0; i+1 < len(values); i += 2 {
			if key, _ := values[i].(string); key == name {
				value, _ := values[i+1].(string)
				return value
			}
		}
	}
	return ""
}

func aclFileCorrupt(ctx context.Context, c *redis.Client) bool {
	path := aclConfigValue(ctx, c, "aclfile")
	if path == "" {
		return false
	}
	if !filepath.IsAbs(path) {
		dir := aclConfigValue(ctx, c, "dir")
		if dir == "" {
			return false
		}
		path = filepath.Join(dir, path)
		if !filepath.IsAbs(path) {
			return false
		}
	}
	info, e := os.Stat(path)
	if e != nil {
		return false
	}
	if info.IsDir() {
		return true
	}
	if !info.Mode().IsRegular() {
		return false
	}
	file, e := os.Open(path)
	if e != nil {
		return false
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 16<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || line == "user" || strings.HasPrefix(line, "user ") || strings.HasPrefix(line, "user\t") {
			continue
		}
		return true
	}
	return false
}

func (m *module) changeACL(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, x dbInput) {
	if os.Getenv("HL_REDIS_ACL") != "1" || !p.local() || !m.fresh(r) {
		fail(w, 403, "Aktifkan ACL lokal dan verifikasi ulang administrator.")
		return
	}
	user := r.PathValue("userId")
	create := user == ""
	reset := strings.HasSuffix(r.URL.Path, "/password-reset")
	revoke := r.Method == "DELETE"
	if create {
		user = x.Username
	}
	if !managedName.MatchString(user) || user == p.Manager.Username || (!create && x.ConfirmName != user) {
		fail(w, 422, "Periksa nama akun dan konfirmasi.")
		return
	}
	c := p.redis()
	defer c.Close()
	file := m.aclFile(p, user)
	line, sig, e := aclState(ctx, c, user)
	if e != nil {
		fail(w, 503, "Tidak dapat memeriksa ACL Redis.")
		return
	}
	var a aclAccount
	if create {
		if _, err := os.Lstat(file); sig != "" || !os.IsNotExist(err) {
			fail(w, 409, "Akun sudah ada atau perlu diperiksa.")
			return
		}
	} else if sig == "" || !readJSON(file, &a) || sig != a.Signature && fingerprint(line) != a.Signature && !legacyACLMatch(line, user, a.Signature) {
		fail(w, 409, "ACL di luar pengelolaan panel atau telah berubah.")
		return
	}
	args := []any{"ACL", "SETUSER", user}
	if create || reset {
		pass := x.Password
		if reset {
			pass = x.NewPassword
		}
		if len(pass) < 12 || len(pass) > 512 {
			fail(w, 422, "Gunakan kata sandi 12 sampai 512 byte.")
			return
		}
		args = append(args, "resetpass", fmt.Sprintf("#%x", sha256.Sum256([]byte(pass))))
	}
	if !reset {
		target := r.PathValue("grantId")
		if create || r.Method == "POST" {
			if a.Target != "" {
				fail(w, 409, "Cabut izin sebelumnya dahulu.")
				return
			}
			target = x.TargetID
		} else if target != a.Target || x.TargetID != "" && target != x.TargetID {
			fail(w, 409, "Target izin berbeda.")
			return
		}
		if !managedName.MatchString(target) {
			fail(w, 422, "Pilih satu key hl_ yang valid.")
			return
		}
		args = append(args, "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping")
		if revoke {
			a.Target = ""
			a.Right = ""
			args = append(args, "off")
		} else {
			if len(x.Rights) != 1 || (x.Rights[0] != "read" && x.Rights[0] != "readWrite") {
				fail(w, 422, "Hak akses tidak valid.")
				return
			}
			a.Target = target
			a.Right = x.Rights[0]
			args = append(args, "on", "~"+target, "+get")
			if a.Right == "readWrite" {
				args = append(args, "+set")
			}
		}
	}
	if aclFileCorrupt(ctx, c) {
		fail(w, 503, "aclfile rusak. Perbaiki aclfile sebelum mengulang.")
		return
	}
	if c.Do(ctx, "ACL", "SAVE").Err() != nil {
		fail(w, 503, "ACL memerlukan aclfile yang dapat disimpan.")
		return
	}
	if now, err := aclSignature(ctx, c, user); err != nil || now != sig || !m.fresh(r) {
		w.WriteHeader(409)
		return
	}
	commit, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
	defer cancel()
	status := persistACLStatus(commit, c, user, sig, file, a, args, reset || revoke)
	if status == 409 {
		fail(w, 409, "ACL berubah oleh administrator lain. Periksa keadaan pengguna lalu coba lagi.")
		return
	}
	if status != 200 {
		fail(w, 503, "Perubahan ACL belum terkonfirmasi. Periksa pengguna aktif, koneksi dan aclfile sebelum mengulang.")
		return
	}
	if reset || revoke {
		w.WriteHeader(204)
		return
	}
	send(w, obj{"userId": user, "grantId": a.Target, "rights": []string{a.Right}})
}

func persistACL(ctx context.Context, c *redis.Client, user, sig, file string, a aclAccount, args []any, disconnect bool) bool {
	return persistACLStatus(ctx, c, user, sig, file, a, args, disconnect) == 200
}

func persistACLStatus(ctx context.Context, c *redis.Client, user, sig, file string, a aclAccount, args []any, disconnect bool) int {
	if aclFileCorrupt(ctx, c) {
		return 503
	}
	current, err := aclSignature(ctx, c, user)
	if err != nil {
		return 503
	}
	if current != sig {
		return 409
	}
	oldPanel, panelErr := os.ReadFile(file)
	if panelErr != nil && !os.IsNotExist(panelErr) {
		return 503
	}
	if disconnect && c.Do(ctx, "CLIENT", "KILL", "ADDR", "127.0.0.1:0").Err() != nil {
		return 503
	}
	if aclBeforeExec != nil {
		aclBeforeExec()
	}
	var before, after, save *redis.Cmd
	_, err = c.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		before = pipe.Do(ctx, "ACL", "LIST")
		pipe.Do(ctx, args...)
		after = pipe.Do(ctx, "ACL", "LIST")
		save = pipe.Do(ctx, "ACL", "SAVE")
		return nil
	})
	if aclAfterExec != nil {
		aclAfterExec()
	}
	first, e := before.StringSlice()
	if e != nil {
		return 503
	}
	last, e := after.StringSlice()
	if e != nil {
		return 503
	}
	beforeLine, afterLine := aclLine(first, user), aclLine(last, user)
	afterSig, saved := lineSignature(last, user), save.Err() == nil
	conflict := func() int {
		nowLine, nowSig, e := aclState(ctx, c, user)
		if e != nil {
			return 503
		}
		if nowSig == afterSig {
			return 0
		}
		if reconcileACL(ctx, c, user, beforeLine, afterLine, nowLine) {
			return 409
		}
		return 503
	}
	rollback := func() int {
		if rollbackACL(ctx, c, user, beforeLine, afterSig, saved) {
			return 0
		}
		if conflict() == 409 {
			return 409
		}
		return 503
	}
	if lineSignature(first, user) != sig {
		if status := conflict(); status != 0 {
			return status
		}
		if rollback() != 503 {
			return 409
		}
		return 503
	}
	if err != nil || !saved || afterSig == "" {
		if status := conflict(); status == 409 {
			return 409
		}
		rollback()
		return 503
	}
	if status := conflict(); status != 0 {
		return status
	}
	a.Signature = afterSig
	if atomicWrite(file, a) != nil {
		if status := conflict(); status == 409 {
			restorePanelACL(file, oldPanel, panelErr == nil)
			return 409
		}
		status := rollback()
		if status != 503 {
			restorePanelACL(file, oldPanel, panelErr == nil)
		}
		if status == 409 {
			return 409
		}
		return 503
	}
	if aclAfterExec != nil {
		aclAfterExec()
	}
	if status := conflict(); status != 0 {
		if status == 409 {
			restorePanelACL(file, oldPanel, panelErr == nil)
		}
		return status
	}
	if disconnect {
		if c.Do(ctx, "CLIENT", "KILL", "USER", user, "SKIPME", "YES").Err() != nil {
			if status := conflict(); status == 409 {
				restorePanelACL(file, oldPanel, panelErr == nil)
				return 409
			}
			status := rollback()
			if status != 503 {
				restorePanelACL(file, oldPanel, panelErr == nil)
			}
			if status == 409 {
				return 409
			}
			return 503
		}
		if aclAfterExec != nil {
			aclAfterExec()
		}
		if status := conflict(); status != 0 {
			if status == 409 {
				restorePanelACL(file, oldPanel, panelErr == nil)
			}
			return status
		}
	}
	return 200
}
