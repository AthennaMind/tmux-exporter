package tmux

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// fieldSep separates format fields. tmux prints it as is when the client
// runs with -u. Free text fields, like names, go last in every format so a
// stray separator inside them can not shift the other fields.
const fieldSep = "\t"

// formatOf joins tmux format variables into one -F format string.
func formatOf(vars ...string) string {
	parts := make([]string, len(vars))
	for i, v := range vars {
		parts[i] = "#{" + v + "}"
	}
	return strings.Join(parts, fieldSep)
}

// lines splits tmux output into non empty lines.
func lines(out []byte) []string {
	var res []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if line != "" {
			res = append(res, line)
		}
	}
	return res
}

// splitFields splits one line into exactly n fields. The last field keeps
// any separator it contains.
func splitFields(line string, n int) ([]string, error) {
	fields := strings.SplitN(line, fieldSep, n)
	if len(fields) != n {
		return nil, fmt.Errorf("unexpected line %q: want %d tab separated fields, got %d", line, n, len(fields))
	}
	return fields, nil
}

func parseInt(name, s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse %s %q: %w", name, s, err)
	}
	return v, nil
}

// parseUnix parses a tmux time format variable. Empty means unset and
// returns the zero time.
func parseUnix(name, s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse %s %q: %w", name, s, err)
	}
	return time.Unix(v, 0), nil
}

// parseFlag parses a tmux 0/1 flag. Empty means unset and returns false.
func parseFlag(name, s string) (bool, error) {
	switch s {
	case "1":
		return true, nil
	case "0", "":
		return false, nil
	}
	return false, fmt.Errorf("parse %s %q: want 0 or 1", name, s)
}

// OptionalInt is an int that tmux may leave empty, for example the exit
// status of a pane that is still running.
type OptionalInt struct {
	Value int
	Valid bool
}

func parseOptionalInt(name, s string) (OptionalInt, error) {
	if s == "" {
		return OptionalInt{}, nil
	}
	v, err := parseInt(name, s)
	if err != nil {
		return OptionalInt{}, err
	}
	return OptionalInt{Value: v, Valid: true}, nil
}
