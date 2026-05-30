/*  MHTools - MHP 0016/475x/0017.bin language table rebuilder
    Copyright (C) 2008-2011 Codestation

    This program is free software: you can redistribute it and/or modify
    it under the terms of the GNU General Public License as published by
    the Free Software Foundation, either version 3 of the License, or
    (at your option) any later version.

    This program is distributed in the hope that it will be useful,
    but WITHOUT ANY WARRANTY; without even the implied warranty of
    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
    GNU General Public License for more details.

    You should have received a copy of the GNU General Public License
    along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

package enc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mhtools/internal/mhtools/base"
)

type RebuildPluginA struct {
	base.HelperEnc
}

func (p *RebuildPluginA) Compile(filepathStr string) {
	filesPath := filepath.Join(filepathStr, "filelist.txt")
	f, err := os.Open(filesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		fmt.Fprintln(os.Stderr, "Empty filelist")
		return
	}
	firstLine := scanner.Text()
	parts := strings.Split(firstLine, " ")
	filename := parts[0]
	size, _ := strconv.ParseInt(parts[1], 10, 64)

	var filenames []string
	for scanner.Scan() {
		filenames = append(filenames, scanner.Text())
	}

	out, err := os.Create(filename + ".out")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer out.Close()

	// write first value (number of tables)
	base.WriteIntLE(out, int32(len(filenames)-1))

	var offset int32 = 8
	// write second value (unknown)
	base.WriteIntLE(out, offset)
	offset += int32((len(filenames) - 1) * 4)
	// write first table offset
	base.WriteIntLE(out, offset)

	tableOffset, _ := out.Seek(0, io.SeekCurrent)
	// write empty offset values
	for i := 1; i < len(filenames)-1; i++ {
		base.WriteIntLE(out, 0)
	}

	for i := 0; i < len(filenames)-1; i++ {
		err := p.createStringTable(filepathStr, filenames[i], out)
		if err != nil {
			fmt.Printf("%s not found, assuming null table pointer.\n", filenames[i])
			if i < len(filenames)-2 {
				current, _ := out.Seek(0, io.SeekCurrent)
				out.Seek(tableOffset-4, io.SeekStart)
				lastOffset, _ := base.ReadInt32LE(out)
				out.Seek(tableOffset-4, io.SeekStart)
				base.WriteIntLE(out, -1)
				out.Seek(tableOffset, io.SeekStart)
				base.WriteIntLE(out, lastOffset)
				out.Seek(current, io.SeekStart)
				tableOffset += 4
			}
			continue
		}
		// write end-table mark
		out.Write([]byte{0})

		if i < len(filenames)-2 {
			current, _ := out.Seek(0, io.SeekCurrent)
			out.Seek(tableOffset, io.SeekStart)
			base.WriteIntLE(out, int32(current))
			out.Seek(current, io.SeekStart)
			tableOffset += 4
		}
	}

	fmt.Printf("Reading %s\n", filenames[len(filenames)-1])
	enddata, err := os.Open(filepath.Join(filepathStr, filenames[len(filenames)-1]))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer enddata.Close()

	endInfo, _ := enddata.Stat()
	enddataSize := endInfo.Size()

	curPos, _ := out.Seek(0, io.SeekCurrent)
	if curPos > size-enddataSize {
		fmt.Printf("File too big (by %d bytes), please reduce some strings :(\n", curPos-(size-enddataSize))
	} else if curPos < size-enddataSize {
		fmt.Printf("File too small (by %d bytes), filling with 0x00 (this is OK) :D\n", (size-enddataSize)-curPos)
		for curPos < size-enddataSize {
			out.Write([]byte{0})
			curPos++
		}
	} else {
		fmt.Println("Perfect size of file :O")
	}

	io.Copy(out, enddata)

	curPos, _ = out.Seek(0, io.SeekCurrent)
	out.Truncate(curPos)
	fmt.Println("Finished!")
}

func (p *RebuildPluginA) createStringTable(directory, in string, out *os.File) error {
	filePath := filepath.Join(directory, in)
	fmt.Printf("Reading %s\n", filePath)
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, _ := f.Stat()
	if info.Size() == 0 {
		base.WriteIntLE(out, -1)
		return nil
	}

	p.CheckUnicodeBOM(f)

	var stringsTable []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		str := scanner.Text()
		str = strings.ReplaceAll(str, "<NEWLINE>", "\n")
		str = strings.ReplaceAll(str, "<EMPTY STRING>", "\x00")
		stringsTable = append(stringsTable, str)
	}

	offset := int32(len(stringsTable)*4 + 4)
	for _, str := range stringsTable {
		base.WriteIntLE(out, offset)
		if len(str) == 1 && str[0] == '\x00' {
			offset++
		} else {
			offset += int32(len(str) + 1)
		}
	}
	// end of offset table mark
	base.WriteIntLE(out, -1)

	// write strings
	for _, str := range stringsTable {
		if str == "\x00" {
			out.Write([]byte{0})
		} else {
			out.Write([]byte(str))
			out.Write([]byte{0})
		}
	}
	return nil
}
