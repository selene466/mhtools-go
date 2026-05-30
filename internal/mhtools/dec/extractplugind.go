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
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/img"
)

type ExtractPluginD struct{}

func (p *ExtractPluginD) Extract(filename string) {
	directory := strings.TrimSuffix(filename, filepath.Ext(filename))
	os.Mkdir(directory, 0755)

	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer f.Close()

	p.extractFrom(f, directory)
}

func (p *ExtractPluginD) extractFrom(r io.Reader, directory string) {
	headerID := make([]byte, 8)
	_, err := io.ReadFull(r, headerID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	headerGimCount, err := base.ReadIntLE(r)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// skip 4 bytes of padding
	var pad [4]byte
	io.ReadFull(r, pad[:])

	for i := int32(0); i < headerGimCount; i++ {
		gim := &img.Gim{}
		count, err := gim.Load(r)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading GIM: %v\n", err)
			return
		}

		var format string
		switch gim.GetDataType() {
		case img.INDEX_8:
			format = "palette"
		case img.INDEX_4:
			format = "pixels"
		case img.GIM_UNKNOWN:
			format = "none"
		default:
			format = "image"
		}

		var palette string
		if gim.GetDataType() != img.GIM_UNKNOWN {
			if gim.GetPaletteType() == img.RGBA8888 {
				palette = "RGBA8888"
			} else {
				palette = "RGBA5551"
			}
		}

		if count > 1 {
			fmt.Printf("Multiple palette detected: %d\n", count)
		}

		if gim.IsSupported() {
			for j := int32(0); j < count; j++ {
				imgData := gim.ToImage(int(j))
				var fileout string
				if count > 1 {
					subdir := fmt.Sprintf("%s/%03d_%s_%s", directory, i, format, palette)
					os.Mkdir(subdir, 0755)
					fileout = fmt.Sprintf("%s/%03d_image.png", subdir, j)
				} else {
					fileout = fmt.Sprintf("%s/%03d_%s_%s.png", directory, i, format, palette)
				}
				fmt.Printf("Extracting %s\n", fileout)
				out, err := os.Create(fileout)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					return
				}
				enc := &png.Encoder{CompressionLevel: png.BestCompression}
				enc.Encode(out, imgData)
				out.Close()
			}
		} else {
			var fileout string
			if palette != "" {
				fileout = fmt.Sprintf("%s/%03d_%s_%s.gim", directory, i, format, palette)
			} else {
				fileout = fmt.Sprintf("%s/%03d_%s.gim", directory, i, format)
			}
			fmt.Printf("Extracting %s\n", fileout)
			out, err := os.Create(fileout)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return
			}
			gim.Write(out)
			out.Close()
		}
	}
}
