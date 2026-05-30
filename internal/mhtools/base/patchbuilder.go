/*  MHTools - MH Utilities
    Copyright (C) 2011 Codestation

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

package base

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type PatchBuilder struct{}

func (p *PatchBuilder) Create(args []string) {
	list := make([]string, len(args)-1)
	copy(list, args[1:])
	outfile := list[len(list)-1]
	list = list[:len(list)-1]

	out, err := os.Create(outfile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer out.Close()

	tableSize := (len(list) + 1) * 4 * 2
	fmt.Printf("Table size: %d bytes\n", tableSize)
	if tableSize%16 > 0 {
		tableSize += 16 - (tableSize % 16)
		fmt.Printf("Table size (padded): %d bytes\n", tableSize)
	}
	out.Truncate(int64(tableSize))

	WriteIntLE(out, int32(len(list)))
	for _, file := range list {
		fileNum, err := ExtractNumber(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting number: %v\n", err)
			return
		}
		offset, err := GetOffset(fileNum)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting offset: %v\n", err)
			return
		}
		offsetVal := int64(offset) << 11
		WriteIntLE(out, int32(offsetVal))

		info, err := os.Stat(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		length := int(info.Size())
		nextOffset, err := GetOffset(fileNum + 1)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		filler := int((int64(nextOffset)<<11)-offsetVal) - length
		WriteIntLE(out, int32(length+filler))
		fmt.Printf("%s, offset: %d, size: %d\n", file, offsetVal, length+filler)
		if filler > 0 {
			fmt.Printf("> Adding %d bytes of filler\n", filler)
		}

		current, _ := out.Seek(0, io.SeekCurrent)
		out.Seek(0, io.SeekEnd)
		in, err := os.Open(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		buffer := make([]byte, 1024)
		for {
			n, err := in.Read(buffer)
			if n > 0 {
				out.Write(buffer[:n])
			}
			if err != nil {
				break
			}
		}
		in.Close()
		fillerArr := make([]byte, filler)
		out.Write(fillerArr)
		out.Seek(current, io.SeekStart)
	}
	WriteIntLE(out, 0)
	p.installTables(out, list)
}

func (p *PatchBuilder) installTables(out *os.File, list []string) {
	fmt.Println("Trying to add data_install tables...")
	f, err := os.Open("data_install.txt")
	if err != nil {
		fmt.Println("data_install.txt not found")
		return
	}
	defer f.Close()

	out.Seek(0, io.SeekEnd)
	scanner := bufio.NewScanner(f)

	var patchFiles []int
	var installFiles []string
	var offsetsList []string

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		tokens := strings.Split(line, ",")
		if len(tokens) < 3 {
			continue
		}
		pf, _ := strconv.Atoi(tokens[0])
		patchFiles = append(patchFiles, pf)
		installFiles = append(installFiles, tokens[1])
		offsetsList = append(offsetsList, tokens[2])
	}

	installUniq := removeDuplicates(installFiles)
	// filter out "NONE"
	var filtered []string
	for _, s := range installUniq {
		if s != "NONE" {
			filtered = append(filtered, s)
		}
	}
	installUniq = filtered

	WriteIntLE(out, int32(len(installUniq)))
	installCount := 0
	match := installFiles[0]
	out.Write([]byte(match))
	WriteIntLE(out, int32(installCount))

	for _, file := range installFiles {
		if file != "NONE" && match != file {
			out.Write([]byte(file))
			match = file
			WriteIntLE(out, int32(installCount))
		}
		installCount++
	}

	for _, transFile := range list {
		fileNum, _ := ExtractNumber(transFile)
		index := -1
		for i, pf := range patchFiles {
			if pf == fileNum {
				index = i
				break
			}
		}
		offset := int32(-1)
		if index != -1 {
			val, _ := strconv.ParseInt(offsetsList[index], 16, 64)
			offset = int32(val)
		} else {
			fmt.Printf("Install info not found for %s\n", transFile)
		}
		WriteIntLE(out, offset)
	}

	fileLen, _ := out.Seek(0, io.SeekEnd)
	if fileLen%16 > 0 {
		fileLen += 16 - (fileLen % 16)
		out.Truncate(fileLen)
	}
	fmt.Println("Finished")
}

func removeDuplicates(s []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
