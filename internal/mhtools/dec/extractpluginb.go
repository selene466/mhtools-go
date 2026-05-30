/*  MHTools - MHP2G 53xx.bin language table extractor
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

type ExtractPluginB struct {
	base.HelperDec
	mhp3SkipBytes int
	mhp3SeekSkip  int
}

func NewExtractPluginB(newdec int) *ExtractPluginB {
	p := &ExtractPluginB{}
	p.mhp3SeekSkip = 0
	switch newdec {
	case 2:
		p.mhp3SeekSkip = 32
		fallthrough
	case 1:
		p.mhp3SkipBytes = 4
	default:
		p.mhp3SkipBytes = 0
	}
	return p
}

func (p *ExtractPluginB) Extract(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	var tableOffset []int32

	if p.mhp3SeekSkip != 0 {
		f.Seek(int64(p.mhp3SeekSkip), io.SeekStart)
		val, err := base.ReadInt32LE(f)
		if err == nil {
			tableOffset = append(tableOffset, val)
		}
	} else {
		for {
			pointer, err := base.ReadInt32LE(f)
			if err != nil || pointer == 0 {
				break
			}
			tableOffset = append(tableOffset, pointer)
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

	for j := 0; j < len(tableOffset); j++ {
		f.Seek(int64(tableOffset[j]+int32(p.mhp3SeekSkip)), io.SeekStart)
		fmt.Printf("Creating %s/string_table_%d.txt\n", directory, j)

		stringoutPath := filepath.Join(directory, fmt.Sprintf("string_table_%d.txt", j))
		stringout, err := os.Create(stringoutPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		stringBuf := bufio.NewWriter(stringout)
		fmt.Fprintln(filelistBuf, fmt.Sprintf("string_table_%d.txt", j))

		f.Seek(20+int64(p.mhp3SkipBytes), io.SeekCurrent)
		offsetTablePointer, err := base.ReadInt32LE(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		f.Seek(int64(offsetTablePointer+int32(p.mhp3SeekSkip)), io.SeekStart)
		stringTablePointers, err := base.ReadInt32LE(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		for i := int64(stringTablePointers); i < int64(offsetTablePointer); i += 4 {
			f.Seek(i+int64(p.mhp3SeekSkip), io.SeekStart)
			currentString, err := base.ReadInt32LE(f)
			if err != nil {
				break
			}
			f.Seek(int64(currentString+int32(p.mhp3SeekSkip)), io.SeekStart)
			str, err := p.ReadString(f)
			if err != nil {
				break
			}
			if len(str) == 0 {
				fmt.Fprintln(stringBuf, "<EMPTY STRING>")
			} else {
				str = strings.ReplaceAll(str, "\n", "<NEWLINE>")
				fmt.Fprintln(stringBuf, str)
			}
		}
		stringBuf.Flush()
		stringout.Close()

		f.Seek(int64((offsetTablePointer+7*4)+int32(p.mhp3SeekSkip)), io.SeekStart)
	}

	if p.mhp3SeekSkip == 0 {
		pos, _ := f.Seek(0, io.SeekCurrent)
		remainingSize := info.Size() - pos
		unknownData := make([]byte, remainingSize)
		f.ReadAt(unknownData, pos)

		enddataPath := filepath.Join(directory, "enddata.bin")
		fmt.Printf("Creating %s\n", enddataPath)
		end, err := os.Create(enddataPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		end.Write(unknownData)
		fmt.Fprintln(filelistBuf, "enddata.bin")
		end.Close()
	}

	filelistBuf.Flush()
	filelist.Close()

	srcPath := filename
	dstPath := filepath.Join(directory, filenameBase)
	fmt.Printf("Copying %s to %s (needed for rebuild)\n", filenameBase, dstPath)
	copyFile(srcPath, dstPath)
	fmt.Println("Finished!")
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
