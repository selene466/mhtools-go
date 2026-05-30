/*  MHTools - MHP2G 537x.bin language table extractor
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

package dec

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mhtools/internal/mhtools/base"
)

type ExtractPluginC struct {
	base.HelperDec
}

func (p *ExtractPluginC) Extract(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	var unknownValues []int32
	var offsetTables []int32

	for {
		unknown, err := base.ReadInt32LE(f)
		if err != nil {
			break
		}
		offset, err := base.ReadInt32LE(f)
		if err != nil {
			break
		}
		if unknown == -1 && offset == -1 {
			break
		}
		unknownValues = append(unknownValues, unknown)
		offsetTables = append(offsetTables, offset)
	}

	filenameBase := filepath.Base(filename)
	directory := strings.TrimSuffix(filenameBase, filepath.Ext(filenameBase))
	os.Mkdir(directory, 0755)

	filelistPath := filepath.Join(directory, "filelist.txt")
	filelist, err := os.Create(filelistPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	filelistBuf := bufio.NewWriter(filelist)

	info, _ := f.Stat()
	fmt.Fprintf(filelistBuf, "%s %d\n", filenameBase, info.Size())

	var stringTableEnd int64 = 0

	for j := 0; j < len(offsetTables); j++ {
		f.Seek(int64(offsetTables[j]), io.SeekStart)
		fmt.Printf("Creating %s/string_table_%d.txt\n", directory, j)

		stringoutPath := filepath.Join(directory, fmt.Sprintf("string_table_%d.txt", j))
		stringout, err := os.Create(stringoutPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		stringBuf := bufio.NewWriter(stringout)
		fmt.Fprintf(filelistBuf, "%d,string_table_%d.txt\n", unknownValues[j], j)

		offsetTableStart, _ := f.Seek(0, io.SeekCurrent)
		var stringTableStart int64 = 0
		first := false

		for {
			unknown, err := base.ReadInt32LE(f)
			if err != nil {
				break
			}
			offset, err := base.ReadInt32LE(f)
			if err != nil {
				break
			}
			if !first {
				first = true
				stringTableStart = int64(offset) + offsetTableStart
			}
			actualOffset, _ := f.Seek(0, io.SeekCurrent)
			f.Seek(int64(offset)+offsetTableStart, io.SeekStart)
			str, err := p.ReadString(f)
			if err != nil {
				break
			}
			stringTableEnd, _ = f.Seek(0, io.SeekCurrent)
			f.Seek(actualOffset, io.SeekStart)

			if len(str) == 0 {
				fmt.Fprintf(stringBuf, "%d,<EMPTY STRING>\n", unknown)
			} else {
				str = strings.ReplaceAll(str, "\n", "<NEWLINE>")
				fmt.Fprintf(stringBuf, "%d,%s\n", unknown, str)
			}

			pos, _ := f.Seek(0, io.SeekCurrent)
			if pos >= stringTableStart {
				break
			}
		}
		stringBuf.Flush()
		stringout.Close()
	}

	f.Seek(stringTableEnd, io.SeekStart)
	remainingSize := info.Size() - stringTableEnd
	unknownData := make([]byte, remainingSize)
	f.ReadAt(unknownData, stringTableEnd)

	enddataPath := filepath.Join(directory, "enddata.bin")
	fmt.Printf("Creating %s\n", enddataPath)
	end, err := os.Create(enddataPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	end.Write(unknownData)
	fmt.Fprintln(filelistBuf, "enddata.bin")

	filelistBuf.Flush()
	filelist.Close()
	end.Close()
	fmt.Println("Finished!")
}
