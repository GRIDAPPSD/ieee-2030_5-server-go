package logsafe

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestStr_EscapesEachClass(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, in, want string
	}{
		{"plain text unchanged", "GET /api/x?a=b c", "GET /api/x?a=b c"},
		{"non-ASCII text unchanged", "caf\u00e9 \u4e16\u754c", "caf\u00e9 \u4e16\u754c"},
		{"empty", "", ""},
		{"LF", "a\nb", `a\nb`},
		{"CR", "a\rb", `a\rb`},
		{"CRLF", "a\r\nb", `a\r\nb`},
		{"tab", "a\tb", `a\tb`},
		{"ESC", "a\x1bb", `a\x1bb`},
		{"NUL", "a\x00b", `a\x00b`},
		{"DEL", "a\x7fb", `a\x7fb`},
		{"C1 control NEL", "a\u0085b", `a\u0085b`},
		{"line separator", "a\u2028b", `a\u2028b`},
		{"paragraph separator", "a\u2029b", `a\u2029b`},
		{"bidi override", "a\u202eb", `a\u202eb`},
		{"bidi isolate", "a\u2066b", `a\u2066b`},
		{"left-to-right mark", "a\u200eb", `a\u200eb`},
		{"zero width space", "a\u200bb", `a\u200bb`},
		{"zero width joiner", "a\u200db", `a\u200db`},
		{"byte order mark", "a\ufeffb", `a\ufeffb`},
		{"soft hyphen", "a\u00adb", `a\u00adb`},
		{"word joiner", "a\u2060b", `a\u2060b`},
		{"invisible operator", "a\u2064b", `a\u2064b`},
		{"deprecated format", "a\u206fb", `a\u206fb`},
		{"mongolian vowel separator", "a\u180eb", `a\u180eb`},
		{"interlinear annotation", "a\ufffab", `a\ufffab`},
		{"tag block", "a\U000e0041b", `a\U000e0041b`},
		{"backslash", `a\b`, `a\\b`},
		{"typed backslash-n differs from a real LF", `a\nb`, `a\\nb`},
		{"invalid UTF-8", "a\xffb", `a\xffb`},
		{"forged log line", "x\n2026/10/21 00:00:00 admin: FORGED", `x\n2026/10/21 00:00:00 admin: FORGED`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Str(tc.in); got != tc.want {
				t.Errorf("Str(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestStr_OutputHasNoControlBytes(t *testing.T) {
	t.Parallel()
	var in strings.Builder
	for r := rune(0); r < 0x100; r++ {
		in.WriteRune(r)
	}
	in.WriteString("\u2028\u2029\u202a\u202e\u2066\u2069\xff")
	got := Str(in.String())
	if !utf8.ValidString(got) {
		t.Errorf("output is not valid UTF-8: %q", got)
	}
	for i := 0; i < len(got); i++ {
		if got[i] < 0x20 || got[i] == 0x7f {
			t.Fatalf("output holds raw control byte %#x at %d: %q", got[i], i, got)
		}
	}
	if strings.ContainsAny(got, "\u0085\u2028\u2029\u202e") {
		t.Errorf("output holds a raw unicode control: %q", got)
	}
}

func TestStr_Cap(t *testing.T) {
	t.Parallel()
	t.Run("at the cap is unchanged", func(t *testing.T) {
		t.Parallel()
		in := strings.Repeat("a", MaxBytes)
		if got := Str(in); got != in {
			t.Errorf("a %d byte value changed: len %d", MaxBytes, len(got))
		}
	})
	t.Run("over the cap is cut with a count", func(t *testing.T) {
		t.Parallel()
		in := strings.Repeat("a", MaxBytes+88)
		want := strings.Repeat("a", MaxBytes) + "...[+88 bytes]"
		if got := Str(in); got != want {
			t.Errorf("got len %d tail %q, want tail ...[+88 bytes]", len(got), got[len(got)-14:])
		}
	})
	t.Run("cut falls on a rune boundary", func(t *testing.T) {
		t.Parallel()
		in := strings.Repeat("\u4e16", 300) // 900 bytes
		got := Str(in)
		if !utf8.ValidString(got) {
			t.Fatalf("cut split a rune: %q", got[len(got)-20:])
		}
		body := got[:strings.Index(got, "...[+")]
		if len(body) != 510 {
			t.Errorf("body is %d bytes, want 510 (170 whole runes)", len(body))
		}
		if !strings.HasSuffix(got, "...[+390 bytes]") {
			t.Errorf("tail = %q, want ...[+390 bytes]", got[len(got)-15:])
		}
	})
	t.Run("an escape is not split by the cap", func(t *testing.T) {
		t.Parallel()
		in := strings.Repeat("a", MaxBytes-1) + "\n"
		got := Str(in)
		if !strings.HasSuffix(got, "...[+1 bytes]") || strings.Contains(got, `\`) {
			t.Errorf("escape at the cap was split or kept: tail %q", got[len(got)-14:])
		}
	})
}

type nilErr struct{ msg string }

func (e *nilErr) Error() string { return e.msg }

func TestErr(t *testing.T) {
	t.Parallel()
	var typedNil *nilErr
	if got := Err(typedNil); got != "<nil>" {
		t.Errorf("Err(typed nil) = %q, want <nil>", got)
	}
	if got := Err(nil); got != "<nil>" {
		t.Errorf("Err(nil) = %q, want <nil>", got)
	}
	if got := Err(errors.New("bad\nvalue")); got != `bad\nvalue` {
		t.Errorf("Err = %q, want bad\\nvalue", got)
	}
}

func TestTruncateOctetsCutsAtACharacterBoundary(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"abc", 3, "abc"},
		{"abc", 2, "ab"},
		{"e\xc3\xa9x", 2, "e"},
		{"e\xc3\xa9x", 3, "e\xc3\xa9"},
		{"abc", 0, ""},
	}
	for _, c := range cases {
		if got := TruncateOctets(c.in, c.n); got != c.want {
			t.Errorf("TruncateOctets(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}

func TestQuote(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"plain", "abc", `"abc"`},
		{"quote closes nothing", `a" field="forged`, `"a\" field=\"forged"`},
		{"backslash then quote", `a\"b`, `"a\\\"b"`},
		{"line break", "a\nb", `"a\nb"`},
		{"empty", "", `""`},
	}
	for _, c := range cases {
		if got := Quote(c.in); got != c.want {
			t.Errorf("%s: Quote(%q) = %s, want %s", c.name, c.in, got, c.want)
		}
	}
}

type stringerVal struct{ s string }

func (v stringerVal) String() string { return v.s }

type textKind string

func TestAny(t *testing.T) {
	if got := Any("a\nb"); got != `a\nb` {
		t.Errorf("string: got %v", got)
	}
	if got := Any(errors.New("e\r\nx")); got != `e\r\nx` {
		t.Errorf("error: got %v", got)
	}
	got, ok := Any([]string{"ok", "a\nb"}).([]string)
	if !ok || len(got) != 2 || got[0] != "ok" || got[1] != `a\nb` {
		t.Errorf("[]string: got %#v", got)
	}
	if got := Any(stringerVal{"s\nt"}); got != `s\nt` {
		t.Errorf("Stringer: got %v", got)
	}
	if got := Any(int64(7)); got != int64(7) {
		t.Errorf("int64: got %#v", got)
	}
	if got := Any(true); got != true {
		t.Errorf("bool: got %#v", got)
	}
	if got := Any(struct{ A string }{"x\ny"}); got != (struct{ A string }{"x\ny"}) {
		t.Errorf("struct: got %#v, want it unchanged", got)
	}
	if got, ok := Any([]float64{1, 2.5}).([]float64); !ok || len(got) != 2 || got[1] != 2.5 {
		t.Errorf("[]float64: got %#v, want the slice unchanged", got)
	}
	if got := Any(2 * time.Second); got != 2*time.Second {
		t.Errorf("Duration: got %#v, want a Duration, not the text 2s", got)
	}
	if got := Any(textKind("a\nb")); got != `a\nb` {
		t.Errorf("named string type: got %#v", got)
	}
	if got := Any(nil); got != nil {
		t.Errorf("nil: got %#v", got)
	}
}
