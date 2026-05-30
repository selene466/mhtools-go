/*  MHTools - MHP2G 0016/0017/475x.bin language table extractor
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

type ExtractPluginA struct {
	base.HelperDec
}

func (p *ExtractPluginA) Extract(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	tablesCount, err := base.ReadInt32LE(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// skip 4 bytes of unknown data
	f.Seek(4, io.SeekCurrent)

	tableOffset := make([]int32, tablesCount)
	for i := int32(0); i < tablesCount; i++ {
		tableOffset[i], err = base.ReadInt32LE(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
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

	for j := int32(0); j < tablesCount; j++ {
		if tableOffset[j] == -1 {
			fmt.Printf("Can't create %s/string_table_%d.txt (null table), skipping.\n", directory, j)
			os.Remove(filepath.Join(directory, fmt.Sprintf("string_table_%d.txt", j)))
			fmt.Fprintln(filelistBuf, fmt.Sprintf("string_table_%d.txt", j))
			continue
		}
		f.Seek(int64(tableOffset[j]), io.SeekStart)
		fmt.Printf("Creating %s/string_table_%d.txt\n", directory, j)
		stringoutPath := filepath.Join(directory, fmt.Sprintf("string_table_%d.txt", j))
		stringout, err := os.Create(stringoutPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		stringBuf := bufio.NewWriter(stringout)
		fmt.Fprintln(filelistBuf, fmt.Sprintf("string_table_%d.txt", j))

		offsetCounter := 0
		for {
			offset, err := base.ReadInt32LE(f)
			if err != nil || offset == -1 {
				break
			}
			offsetCounter++
		}

		stringCounter := 0
		for stringCounter < offsetCounter {
			str, err := p.ReadString(f)
			if err != nil {
				break
			}
			if len(str) == 0 {
				fmt.Fprintln(stringBuf, "<EMPTY STRING>")
			} else {
				// Remove null terminator (the string already doesn't include it)
				str = strings.ReplaceAll(str, "\n", "<NEWLINE>")
				fmt.Fprintln(stringBuf, str)
			}
			stringCounter++
		}
		f.Seek(1, io.SeekCurrent) // skip end-byte mark (the null byte)
		stringBuf.Flush()
		stringout.Close()
	}

	f.Seek(-1, io.SeekEnd)
	// calculate remaining padding data
	pos, _ := f.Seek(0, io.SeekCurrent)
	remainingSize := info.Size() - pos
	paddingData := make([]byte, remainingSize)
	f.ReadAt(paddingData, pos)

	enddataPath := filepath.Join(directory, "enddata.bin")
	fmt.Printf("Creating %s\n", enddataPath)
	end, err := os.Create(enddataPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	end.Write(paddingData)
	fmt.Fprintln(filelistBuf, "enddata.bin")

	filelistBuf.Flush()
	filelist.Close()
	end.Close()
	fmt.Println("Finished!")
}
