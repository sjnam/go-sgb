//line gbio.gw:30
package gbio

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

//line gbio.gw:64
type IOErrors int64

const (
	CantOpenFile         IOErrors = 1 << iota // bit set if |os.Open| fails
	CantCloseFile                             // bit set if closing the file fails
	BadFirstLine                              // bit set if the data file's first line isn't legit
	BadSecondLine                             // bit set if the second line doesn't pass muster
	BadThirdLine                              // bit set if the third line is awry
	BadFourthLine                             // guess when this bit is set
	FileEndedPrematurely                      // bit set if there's nothing left to read
	MissingNewline                            // bit set if line is too long or |'\n'| is missing
	WrongNumberOfLines                        // bit set if the line count is wrong
	WrongChecksum                             // bit set if the checksum is wrong
	NoFileOpen                                // bit set if user tries to close an unopened file
	BadLastLine                               // bit set if final line has incorrect form
)

//line gbio.gw:95
type File struct {

//line gbio.gw:100
	errors IOErrors // record of anomalies noted by {\sc GB\_\,IO} routines

//line gbio.gw:109
	buffer []byte        // the current line of input
	pos    int           // index in |buffer| of the current character of interest
	file   *os.File      // the file itself, or |nil| if it has been closed
	rd     *bufio.Reader // buffered input from |file|

//line gbio.gw:178
	magic      int64 // current checksum value
	lineNo     int64 // current line number in file
	finalMagic int64 // desired final magic number
	totLines   int64 // total number of data lines
	moreData   bool  // is there data still waiting to be read?

//line gbio.gw:443
	name string // name of the data file, without a prefix

//line gbio.gw:97
}

//line gbio.gw:191
const checksumPrime = 1<<30 - 83 // large prime such that $2p+|unexpectedChar|$ won't overflow

//line gbio.gw:213
const unexpectedChar = 127 // default |icode| value

const imap = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
	"abcdefghijklmnopqrstuvwxyz" +
	"_^~&@,;.:?!%#$+-*/|\\<=>()[]{}`'\" \n"

//line gbio.gw:224
var icode = func() (t [256]byte) { // mapping of characters to internal codes
	for i := range t {
		t[i] = unexpectedChar
	}
	for k, c := range []byte(imap) {
		t[c] = byte(k)
	}
	return
}()

//line gbio.gw:82
func (e IOErrors) Error() string {
	return fmt.Sprintf("gbio: error code %#x", int64(e))
}

//line gbio.gw:127
func (f *File) fillBuf() {
	f.buffer = f.buffer[:0]
	for len(f.buffer) < 80 {
		c, err := f.rd.ReadByte()
		if err != nil {
			if len(f.buffer) == 0 {
				f.errors |= FileEndedPrematurely
				f.moreData = false
			}
			break
		}
		f.buffer = append(f.buffer, c)
		if c == '\n' {
			break
		}
	}

//line gbio.gw:148
	if k := bytes.IndexByte(f.buffer, 0); k >= 0 {
		f.buffer = f.buffer[:k] // a null character cuts the line short
	}
	if n := len(f.buffer); n == 0 || f.buffer[n-1] != '\n' {
		f.errors |= MissingNewline
	} else {
		f.buffer = f.buffer[:n-1]
	}
	for len(f.buffer) > 0 && f.buffer[len(f.buffer)-1] == ' ' {
		f.buffer = f.buffer[:len(f.buffer)-1] // move back over trailing blanks
	}
	f.buffer = append(f.buffer, '\n') // newline is always present at end of line

//line gbio.gw:144
	f.pos = 0 // get ready to read |buffer[0]|
}

//line gbio.gw:239
func ImapChr(d int64) byte {
	if d < 0 || d >= int64(len(imap)) {
		return 0
	}
	return imap[d]
}

func ImapOrd(c byte) int64 {
	return int64(icode[c])
}

//line gbio.gw:258
func NewChecksum(s string, old int64) int64 { // compute change in magic number
	a := old
	for i := range len(s) {
		a = (a + a + ImapOrd(s[i])) % checksumPrime
	}
	return a
}

//line gbio.gw:269
func (f *File) NextLine() { // advance to next line of the data file
	f.lineNo++
	if f.lineNo > f.totLines {
		f.moreData = false
	}
	if f.moreData {
		f.fillBuf()
		if f.buffer[0] != '*' {
			f.magic = NewChecksum(string(f.buffer), f.magic)
		}
	}
}

//line gbio.gw:286
func (f *File) EOF() bool { // has the data all been read?
	return !f.moreData
}

//line gbio.gw:301
func (f *File) Char() byte { // get next character of current line, or |'\n'|
	if f.pos < len(f.buffer) {
		c := f.buffer[f.pos]
		f.pos++
		return c
	}
	return '\n'
}

func (f *File) Backup() { // move back ready to scan a character again
	if f.pos > 0 {
		f.pos--
	}
}

//line gbio.gw:341
func (f *File) Digit(d int64) int64 { // |f.Digit(d)| reads a digit between 0 and |d-1|
	if f.pos == len(f.buffer) {
		return -1
	}
	v := ImapOrd(f.buffer[f.pos])
	if v >= d {
		return -1
	}
	f.pos++
	return v
}

func (f *File) Number(d int64) int64 { // |f.Number(d)| reads a radix-|d| number
	var a int64
	for f.pos < len(f.buffer) {
		v := ImapOrd(f.buffer[f.pos])
		if v >= d {
			break
		}
		a = a*d + v
		f.pos++
	}
	return a
}

//line gbio.gw:384
func (f *File) String(c byte) string { // |f.String(c)| reads a string delimited by |c|
	start := f.pos
	for f.pos < len(f.buffer) && f.buffer[f.pos] != c {
		f.pos++
	}
	return string(f.buffer[start:f.pos])
}

//line gbio.gw:408
func RawOpen(name string) (*File, error) { // open a file for GraphBase input

//line gbio.gw:430
	baseName := filepath.Base(name)
	file, err := os.Open(name)
	if err != nil {
		file, err = os.Open(filepath.Join("/usr/local/sgb/data", baseName))
		if err != nil {
			return nil, CantOpenFile
		}
	}

//line gbio.gw:410
	f := &File{
		file:     file,
		rd:       bufio.NewReader(file),
		name:     baseName,
		moreData: true,
		totLines: 0x7fffffff, // allow ``infinitely many'' lines
	}
	f.fillBuf()
	return f, nil
}

//line gbio.gw:454
func Open(name string) (*File, error) { // open a GraphBase data file
	f, err := RawOpen(name)
	if err != nil {
		return nil, err
	}
	bad := func(bit IOErrors) (*File, error) {
		f.file.Close()
		f.errors |= bit
		return nil, f.errors
	}

//line gbio.gw:493
	if !bytes.HasPrefix(f.buffer, []byte("* File \""+f.name+"\"")) {
		return bad(BadFirstLine)
	}

//line gbio.gw:465

//line gbio.gw:498
	f.fillBuf()
	if f.buffer[0] != '*' {
		return bad(BadSecondLine)
	}

//line gbio.gw:466

//line gbio.gw:504
	f.fillBuf()
	if f.buffer[0] != '*' {
		return bad(BadThirdLine)
	}

//line gbio.gw:467

//line gbio.gw:510
	f.fillBuf()
	if !bytes.HasPrefix(f.buffer, []byte("* (Checksum parameters ")) {
		return bad(BadFourthLine)
	}
	f.pos = 23
	f.totLines = f.Number(10)
	if f.Char() != ',' {
		return bad(BadFourthLine)
	}
	f.finalMagic = f.Number(10)
	if f.Char() != ')' {
		return bad(BadFourthLine)
	}

//line gbio.gw:468
	f.NextLine() // the first line of real data is now in the buffer
	return f, nil
}

//line gbio.gw:530
func (f *File) Close() error { // close a GraphBase data file; return |nil| if OK
	if f.file == nil {
		f.errors |= NoFileOpen
		return f.errors
	}
	f.fillBuf()
	if !bytes.HasPrefix(f.buffer, []byte("* End of file \""+f.name+"\"")) {
		f.errors |= BadLastLine
	}
	f.buffer = f.buffer[:0]
	f.pos = 0
	f.moreData = false // now the {\sc GB\_\,IO} routines are effectively shut down
	err := f.file.Close()
	f.file = nil

//line gbio.gw:548
	if err != nil {
		f.errors |= CantCloseFile
	} else if f.lineNo != f.totLines+1 {
		f.errors |= WrongNumberOfLines
	} else if f.magic != f.finalMagic {
		f.errors |= WrongChecksum
	}
	if f.errors != 0 {
		return f.errors
	}
	return nil

//line gbio.gw:545
}

//line gbio.gw:569
func (f *File) RawClose() int64 { // close file and return the checksum
	if f.file != nil {
		f.file.Close()
		f.buffer = f.buffer[:0]
		f.pos = 0
		f.moreData = false
		f.file = nil
	}
	return f.magic
}
