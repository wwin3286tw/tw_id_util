package cli

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

func TestUnifiedCommands(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"count", "--id", "*1****6789"}, "26000\n"},
		{[]string{"check", "--id", "A123456789", "--show_status=false"}, "A123456789\n"},
		{[]string{"mask", "--id", "A123456789"}, "********89\n"},
		{[]string{"generate", "--count", "0"}, ""},
	} {
		var out, stderr bytes.Buffer
		if err := Run(tc.args, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want || stderr.Len() != 0 {
			t.Fatal(out.String(), stderr.String())
		}
	}
	var out, stderr bytes.Buffer
	if err := Run([]string{"generate", "--count", "3"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	ids := strings.Fields(out.String())
	if len(ids) != 3 {
		t.Fatal(out.String())
	}
	for _, id := range ids {
		if !identity.Valid(id) {
			t.Fatal(id)
		}
	}
}

func TestRoutingAndHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"identity"}, {"--help"}, {"identity", "--help"}, {"help"}, {"help", "identity"}, {"help", "identity", "count"}} {
		var out, stderr bytes.Buffer
		err := Run(args, &out, &stderr)
		if ExitCode(err, &stderr) != 0 || !strings.Contains(out.String()+stderr.String(), "id-utils") {
			t.Fatal(args, err)
		}
	}
	for _, command := range []string{"generate", "check", "count", "mask"} {
		var out, stderr bytes.Buffer
		err := Run([]string{"identity", command, "--help"}, &out, &stderr)
		if !errors.Is(err, flag.ErrHelp) || !strings.Contains(stderr.String(), "identity "+command) {
			t.Fatal(command, err, stderr.String())
		}
		if command == "count" && (strings.Contains(stderr.String(), "-only_success") || strings.Contains(stderr.String(), "-count_only")) {
			t.Fatal("count advertised check-only options")
		}
	}
	for _, args := range [][]string{{"unknown"}, {"identity", "unknown"}, {"--help", "extra"}, {"identity", "--help", "extra"}, {"identity", "mask"}, {"identity", "count", "--id", "**********", "--only_success"}} {
		var out, stderr bytes.Buffer
		err := Run(args, &out, &stderr)
		if err == nil || ExitCode(err, &stderr) != 1 {
			t.Fatal(args, err)
		}
	}
	var out, stderr bytes.Buffer
	err := Run([]string{"identity", "A123456789"}, &out, &stderr)
	ExitCode(err, &stderr)
	if strings.Contains(stderr.String(), "A123456789") {
		t.Fatal("unknown command echoed raw input")
	}
	if ExitCode(io.ErrClosedPipe, io.Discard) != 1 {
		t.Fatal("wrong error status")
	}
}

func TestUnifiedCountFilesAndMaskPipeline(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.zip")
	masked := filepath.Join(dir, "masked.zip")
	if err := idfile.Write(input, nil, func(w io.Writer) error { _, e := io.WriteString(w, "A123456789\nB120863514\n"); return e }); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := Run([]string{"mask", "--id_file", input, "--output", masked}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"count", "--id_file", masked, "--summary"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if out.String() != "5200000\n5200000\n" || !strings.Contains(stderr.String(), "[摘要] 完成") {
		t.Fatal(out.String(), stderr.String())
	}
	// Malformed patterns fail with a line number after earlier count rows.
	path := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(path, []byte("**********\nA3********\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	stderr.Reset()
	err := Run([]string{"count", "--id_file", path}, &out, &stderr)
	if err == nil || !strings.Contains(err.Error(), "第 2 行") || out.String() != "520000000\n" {
		t.Fatal(err, out.String())
	}
}

func TestActualInvocationHelp(t *testing.T) {
	for _, program := range []string{"./bin/idu", "idu", "/tmp/my tools/idu", "/tmp/tool's/idu"} {
		display := commandName(program)
		for _, args := range [][]string{nil, {"--help"}, {"help", "count"}, {"generate", "--help"}, {"check", "--help"}, {"mask", "--help"}} {
			var out, stderr bytes.Buffer
			err := RunAs(program, args, &out, &stderr)
			if ExitCode(err, &stderr) != 0 {
				t.Fatal(err)
			}
			text := out.String() + stderr.String()
			if program == "idu" && strings.Contains(text, "make install") {
				t.Fatal("already installed invocation suggested repo-only commands")
			}
			if !strings.Contains(text, display+" ") {
				t.Fatalf("missing invocation %q in %q", display, text)
			}
			if program == "./bin/idu" && strings.Contains(text, "使用 id-utils ") {
				t.Fatal("suggested an uninstalled name")
			}
		}
	}
	for _, duplicate := range []string{"id-utils", "idu", "id-util", "./bin/idu"} {
		var out, stderr bytes.Buffer
		err := RunAs("./bin/idu", []string{duplicate, "identity", "--help"}, &out, &stderr)
		if err == nil || !strings.Contains(err.Error(), "不需要再輸入執行檔名稱") || !strings.Contains(err.Error(), "./bin/idu --help") {
			t.Fatal(err)
		}
	}
}

func TestCommandQuoting(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"./bin/idu", "./bin/idu"}, {"", "id-utils"}, {"/tmp/my tools/idu", "'/tmp/my tools/idu'"}, {"/tmp/tool's/idu", "'/tmp/tool'\\''s/idu'"},
	} {
		if got := commandName(tc.in); got != tc.want {
			t.Fatalf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestLegacyIdentityAlias(t *testing.T) {
	for _, args := range [][]string{{"count", "--id", "*1****6789"}, {"check", "--id", "A123456789"}, {"mask", "--id", "A123456789"}, {"generate", "--count", "0"}} {
		var flat, flatErr, legacy, legacyErr bytes.Buffer
		if err := Run(args, &flat, &flatErr); err != nil {
			t.Fatal(err)
		}
		if err := Run(append([]string{"identity"}, args...), &legacy, &legacyErr); err != nil {
			t.Fatal(err)
		}
		if flat.String() != legacy.String() || flatErr.String() != legacyErr.String() {
			t.Fatal("legacy alias changed results")
		}
	}
	var out, stderr bytes.Buffer
	if err := Run(nil, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "identity count") {
		t.Fatal("root help promoted legacy nesting")
	}
}
