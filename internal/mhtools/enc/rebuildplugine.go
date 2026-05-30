/*  MHTools - PAK rebuilder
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

package enc

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mhtools/internal/mhtools/base"
)

type RebuildPluginE struct{}

func (p *RebuildPluginE) Compile(filepathStr string) {
	dir, err := os.Open(filepathStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Isn't a directory: %s\n", filepathStr)
		return
	}
	defer dir.Close()

	entries, err := dir.Readdir(-1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var cleanFiles []os.FileInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			cleanFiles = append(cleanFiles, entry)
		}
	}

	if len(cleanFiles) > 0 {
		outName := filepath.Base(filepathStr) + ".pak"
		out, err := os.Create(outName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		defer out.Close()

		tableSize := 4 + len(cleanFiles)*8
		if tableSize%16 > 0 {
			tableSize += 16 - (tableSize % 16)
			fmt.Printf("Table size (padded): %d bytes\n", tableSize)
		}

		base.WriteIntLE(out, int32(len(cleanFiles)))
		tableStart, _ := out.Seek(0, io.SeekCurrent)
		pad := make([]byte, tableSize-4)
		out.Write(pad)
		dataStart, _ := out.Seek(0, io.SeekCurrent)

		for _, file := range cleanFiles {
			if strings.HasSuffix(file.Name(), ".tmh") {
				tmhDirName := strings.TrimSuffix(file.Name(), ".tmh")
				tmhDir := filepath.Join(filepathStr, tmhDirName)
				if _, err := os.Stat(tmhDir); err == nil {
					os.Remove(filepath.Join(filepathStr, file.Name()))
					enc := &RebuildPluginD{}
					fmt.Printf("Processing directory %s\n", tmhDirName)
					enc.Compile(tmhDirName)
					// Rename the .tmh output to the correct location
					if _, err := os.Stat(tmhDirName + ".tmh"); err == nil {
						os.Rename(tmhDirName+".tmh", filepath.Join(filepathStr, file.Name()))
					}
				}
			}
			fmt.Printf("Processing %s\n", file.Name())

			out.Seek(tableStart, io.SeekStart)
			if file.Size() == 0 {
				base.WriteIntLE(out, 0)
				base.WriteIntLE(out, 0)
			} else {
				base.WriteIntLE(out, int32(dataStart))
				base.WriteIntLE(out, int32(file.Size()))
			}
			tableStart, _ = out.Seek(0, io.SeekCurrent)

			if file.Size() > 0 {
				in, err := os.Open(filepath.Join(filepathStr, file.Name()))
				if err != nil {
					continue
				}
				buffer := make([]byte, file.Size())
				io.ReadFull(in, buffer)
				in.Close()

				out.Seek(dataStart, io.SeekStart)
				out.Write(buffer)
				currPos, _ := out.Seek(0, io.SeekCurrent)
				dataStart = currPos
				if dataStart%16 > 0 {
					dataStart += 16 - (dataStart % 16)
				}
				for currPos < dataStart {
					out.Write([]byte{0})
					currPos++
				}
			}
		}
		out.Truncate(dataStart)
		fmt.Println("Finished!")
	} else {
		fmt.Fprintln(os.Stderr, "Empty directory")
	}
}
