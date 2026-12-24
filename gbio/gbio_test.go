//line gbio.gw:583
package gbio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIO(t *testing.T) {
	f, err := Open("../data/test.dat")
	if err != nil {
		t.Fatalf("Can't open test.dat: %v", err)
	}

//line gbio.gw:608
	if v := f.Number(10); v != 123456789 {
		t.Fatalf("decimal number not working (%d)", v)
	}
	if v := f.Digit(16); v != 10 {
		t.Fatalf("we missed the A following the decimal number (%d)", v)
	}
	f.Backup()
	f.Backup() // get set to read `\.{9A}' again
	if v := f.Number(16); v != 0x9ABCDEF {
		t.Fatalf("hexadecimal number not working (%#x)", v)
	}

//line gbio.gw:623
	f.NextLine() // now we should be scanning a blank line
	if f.Char() != '\n' {
		t.Fatal("newline not inserted at end")
	}
	if f.Char() != '\n' {
		t.Fatal("newline not implied after end")
	}
	if f.Number(60) != 0 {
		t.Fatal("number should stop at end of line")
	}
	if s := f.String('\n'); s != "" {
		t.Fatalf("string should be null after end of line (%q)", s)
	}
	f.NextLine()
	if s := f.String(':'); s != "Oops" {
		t.Fatalf("string not read properly (%q)", s)
	}

//line gbio.gw:642
	if f.Digit(10) != -1 {
		t.Fatal("Digit error not detected")
	}
	if f.Char() != ':' {
		t.Fatal("lost synch after String and Digit")
	}
	if f.EOF() {
		t.Fatal("premature end-of-file indication")
	}
	f.NextLine()
	if !f.EOF() {
		t.Fatal("postmature end-of-file indication")
	}

//line gbio.gw:597
	if err := f.Close(); err != nil {
		t.Fatalf("Bad checksum, or difficulty closing the file: %v", err)
	}
}

//line gbio.gw:662
func TestOpenChecksHeader(t *testing.T) {
	good, err := os.ReadFile("../data/test.dat")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		line int
		want IOErrors
	}{
		{"first line", 0, BadFirstLine},
		{"second line", 1, BadSecondLine},
		{"third line", 2, BadThirdLine},
		{"fourth line", 3, BadFourthLine},
	}
	for _, c := range cases /*line gbio.gw:685*/ {
//line gbio.gw:686
		lines := splitLines(good)
		lines[c.line] = "x"
		dir := t.TempDir()
		path := filepath.Join(dir, "test.dat")
		if err := os.WriteFile(path, joinLines(lines), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Open(path)
		ioe, ok := err.(IOErrors)
		if !ok || ioe&c.want == 0 {
			t.Errorf("The %s was spoiled, but the error is %v", c.name, err)
		}
	} /*line gbio.gw:677*/
//line gbio.gw:678

//line gbio.gw:704
	if _, err := Open(filepath.Join(t.TempDir(), "missing.dat")); err == nil {
		t.Error("No error was reported when opening a missing file")
	}
	lines := splitLines(good)
	lines[4] = "1" + lines[4][1:] // change the first character of data from 0 to 1
	dir := t.TempDir()
	path := filepath.Join(dir, "test.dat")
	if err := os.WriteFile(path, joinLines(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Open(path)
	if err != nil {
		t.Fatalf("Can't open a file whose first four lines are good: %v", err)
	}
	for !f.EOF() {
		f.NextLine()
	}
	if err := f.Close(); err == nil {
		t.Error("The checksum is wrong, but Close didn't notice")
	}

//line gbio.gw:679
}

//line gbio.gw:730
func splitLines(b []byte) []string {
	var out []string
	start := 0
	for i, c := range b {
		if c == '\n' {
			out = append(out, string(b[start:i]))
			start = i + 1
		}
	}
	return out
}

func joinLines(lines []string) []byte {
	var out []byte
	for _, l := range lines {
		out = append(out, l...)
		out = append(out, '\n')
	}
	return out
}
