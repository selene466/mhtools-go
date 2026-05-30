/*  MHTools - MHP2G 537x.bin language table rebuilder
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

type RebuildPluginC struct {
	base.HelperEnc
}

func (p *RebuildPluginC) Compile(filepathStr string) {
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
	var unknown []int32
	for scanner.Scan() {
		line := scanner.Text()
		if line == "enddata.bin" {
			filenames = append(filenames, line)
		} else {
			lineParts := strings.Split(line, ",")
			val, _ := strconv.ParseInt(lineParts[0], 10, 32)
			unknown = append(unknown, int32(val))
			filenames = append(filenames, lineParts[1])
		}
	}

	out, err := os.Create(filename + ".out")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer out.Close()

	base.WriteIntLE(out, unknown[0])
	base.WriteIntLE(out, int32((len(unknown)+1)*8))
	for i := 1; i < len(unknown); i++ {
		base.WriteIntLE(out, unknown[i])
		base.WriteIntLE(out, 0)
	}
	base.WriteIntLE(out, -1)
	base.WriteIntLE(out, -1)

	tableOffset := int32(12)
	for i := 0; i < len(filenames)-1; i++ {
		p.createStringTable(filepathStr, filenames[i], out)
		out.Write([]byte{0})

		if i < len(filenames)-2 {
			current, _ := out.Seek(0, io.SeekCurrent)
			out.Seek(int64(tableOffset), io.SeekStart)
			base.WriteIntLE(out, int32(current))
			out.Seek(current, io.SeekStart)
			tableOffset += 8
		}
	}
	out.Write([]byte{0})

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

func (p *RebuildPluginC) createStringTable(directory, in string, out *os.File) error {
	filePath := filepath.Join(directory, in)
	fmt.Printf("Reading %s\n", filePath)
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	p.CheckUnicodeBOM(f)

	var stringTable []string
	var unknownTable []int32
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ",", 2)
		val, _ := strconv.ParseInt(parts[0], 10, 32)
		unknownTable = append(unknownTable, int32(val))
		str := parts[1]
		str = strings.ReplaceAll(str, "<NEWLINE>", "\n")
		str = strings.ReplaceAll(str, "<EMPTY STRING>", "\x00")
		stringTable = append(stringTable, str)
	}

	offset := int32(len(stringTable) * 8)
	for i := 0; i < len(stringTable); i++ {
		base.WriteIntLE(out, unknownTable[i])
		base.WriteIntLE(out, offset)
		if len(stringTable[i]) == 1 && stringTable[i][0] == '\x00' {
			offset++
		} else {
			offset += int32(len(stringTable[i]) + 1)
		}
	}

	for _, str := range stringTable {
		if str == "\x00" {
			out.Write([]byte{0})
		} else {
			out.Write([]byte(str))
			out.Write([]byte{0})
		}
	}
	return nil
}
