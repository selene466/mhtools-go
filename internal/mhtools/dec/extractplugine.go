/*  MHTools - MH TMH image extractor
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

package dec

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mhtools/internal/mhtools/base"
)

type ExtractPluginE struct{}

var (
	pmoMagic = []byte{0x70, 0x6d, 0x6f, 0x00}
	tmhMagic = []byte{0x2E, 0x54, 0x4D, 0x48}
)

func (p *ExtractPluginE) Extract(filename string) {
	directory := strings.TrimSuffix(filename, filepath.Ext(filename))
	os.Mkdir(directory, 0755)

	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	count, err := base.ReadIntLE(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	var current int64 = 4
	for i := int32(0); i < count; i++ {
		f.Seek(current, io.SeekStart)
		fileOffset, err := base.ReadIntLE(f)
		if err != nil {
			break
		}
		fileSize, err := base.ReadIntLE(f)
		if err != nil {
			break
		}
		current, _ = f.Seek(0, io.SeekCurrent)

		if fileOffset == 0 {
			emptyPath := fmt.Sprintf("%s/%03d_empty.bin", directory, i)
			fmt.Printf("Creating %s\n", emptyPath)
			os.WriteFile(emptyPath, []byte{}, 0644)
			continue
		}

		f.Seek(int64(fileOffset), io.SeekStart)
		buffer := make([]byte, fileSize)
		_, err = io.ReadFull(f, buffer)
		if err != nil {
			break
		}

		var fileout string
		if bytes.Equal(buffer[:4], pmoMagic) {
			fileout = fmt.Sprintf("%s/%03d_data.pmo", directory, i)
		} else if bytes.Equal(buffer[:4], tmhMagic) {
			fileout = fmt.Sprintf("%s/%03d_image.tmh", directory, i)
		} else {
			fileout = fmt.Sprintf("%s/%03d_data.bin", directory, i)
		}
		fmt.Printf("Extracting %s\n", fileout)
		os.WriteFile(fileout, buffer, 0644)

		if strings.HasSuffix(fileout, ".tmh") {
			extD := &ExtractPluginD{}
			extD.Extract(fileout)
		}
	}
}
