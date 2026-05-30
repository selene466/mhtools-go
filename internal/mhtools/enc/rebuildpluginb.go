/*  MHTools - MHP2G 53xx.bin language table rebuilder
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
	"strings"

	"mhtools/internal/mhtools/base"
)

type RebuildPluginB struct {
	base.HelperEnc
	skipBytes int
	seekSkip  int
}

func NewRebuildPluginB(typ int) *RebuildPluginB {
	p := &RebuildPluginB{}
	p.seekSkip = 0
	switch typ {
	case 7:
		p.seekSkip = 32
		fallthrough
	case 4:
		p.skipBytes = 4
	default:
		p.skipBytes = 0
	}
	return p
}

func (p *RebuildPluginB) Compile(filepathStr string) {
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

	var filenames []string
	for scanner.Scan() {
		filenames = append(filenames, scanner.Text())
	}

	copyFile(filepath.Join(filepathStr, filename), filename+".out")

	out, err := os.OpenFile(filename+".out", os.O_RDWR, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer out.Close()

	var tableOffset []int32
	if p.seekSkip != 0 {
		out.Seek(int64(p.seekSkip), io.SeekStart)
		val, err := base.ReadInt32LE(out)
		if err == nil {
			tableOffset = append(tableOffset, val)
		}
	} else {
		for {
			pointer, err := base.ReadInt32LE(out)
			if err != nil || pointer == 0 {
				break
			}
			tableOffset = append(tableOffset, pointer)
		}
	}

	for i := 0; i < len(tableOffset); i++ {
		p.patchStringTable(filepathStr, filenames[i], out, tableOffset[i])
	}
	fmt.Println("Finished!")
}

func (p *RebuildPluginB) patchStringTable(directory, in string, out *os.File, startingOffset int32) {
	filePath := filepath.Join(directory, in)
	fmt.Printf("Reading %s\n", filePath)
	f, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	p.CheckUnicodeBOM(f)

	var stringTable []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		str := scanner.Text()
		str = strings.ReplaceAll(str, "<NEWLINE>", "\n")
		str = strings.ReplaceAll(str, "<EMPTY STRING>", "\x00")
		stringTable = append(stringTable, str)
	}

	out.Seek(int64(startingOffset)+int64(p.seekSkip), io.SeekStart)
	out.Seek(int64(20+p.skipBytes), io.SeekCurrent)
	offsetTablePointer, _ := base.ReadInt32LE(out)

	out.Seek(int64(offsetTablePointer)+int64(p.seekSkip), io.SeekStart)
	stringTablePointers, _ := base.ReadInt32LE(out)

	out.Seek(int64(stringTablePointers)+int64(p.seekSkip), io.SeekStart)
	stringStart, _ := base.ReadInt32LE(out)

	total := calculateTotalSize(stringTable, 4)
	diff := int(stringTablePointers) - int(stringStart) - total

	if diff < 0 {
		fmt.Fprintf(os.Stderr, "%s is too big, please remove at least %d bytes. Skipped\n", in, -diff)
		return
	}

	out.Seek(int64(stringTablePointers)+int64(p.seekSkip), io.SeekStart)
	startingString, _ := base.ReadInt32LE(out)
	out.Seek(int64(startingString)+int64(p.seekSkip), io.SeekStart)
	origTablePointer := stringTablePointers

	for _, str := range stringTable {
		out.Write([]byte(str))
		out.Write([]byte{0, 0}) // null terminator + padding byte
		for {
			pos, _ := out.Seek(0, io.SeekCurrent)
			if pos%4 == 0 {
				break
			}
			out.Write([]byte{0})
		}
		tmp, _ := out.Seek(0, io.SeekCurrent)
		out.Seek(int64(stringTablePointers)+int64(p.seekSkip), io.SeekStart)
		base.WriteIntLE(out, startingString)
		stringTablePointers += 4
		startingString = int32(tmp - int64(p.seekSkip))
		out.Seek(tmp, io.SeekStart)
	}

	currentOffset := int64(stringTablePointers) + int64(p.seekSkip)
	for currentOffset < int64(origTablePointer) {
		out.Write([]byte{0})
		currentOffset++
	}
}

func calculateTotalSize(st []string, align int) int {
	total := 0
	for _, str := range st {
		length := len(str)
		if length == 1 && str[0] == '\x00' {
			total++
		} else {
			total += length + 1
		}
		if align != 0 {
			total += align - (total % align)
		}
	}
	return total
}

func copyFile(src, dst string) {
	in, err := os.Open(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error copying: %v\n", err)
		return
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error copying: %v\n", err)
		return
	}
	defer out.Close()

	io.Copy(out, in)
}
