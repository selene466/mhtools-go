/*  MHTools - TMH image rebuilder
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
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/img"
)

type RebuildPluginD struct{}

var tmhID = []byte{0x2e, 0x54, 0x4d, 0x48, 0x30, 0x2e, 0x31, 0x34}

func (p *RebuildPluginD) Compile(filepathStr string) {
	dir, err := os.Open(filepathStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Isn't a directory: %s\n", filepathStr)
		return
	}
	defer dir.Close()

	files, err := dir.Readdir(-1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading directory: %v\n", err)
		return
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	if len(files) > 0 {
		outName := filepath.Base(filepathStr) + ".tmh"
		out, err := os.Create(outName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		defer out.Close()

		out.Write(tmhID)
		base.WriteIntLE(out, int32(len(files)))
		base.WriteIntLE(out, 0)

		for _, file := range files {
			fmt.Printf("Processing %s\n", file.Name())
			if file.IsDir() {
				subDir, _ := os.Open(filepath.Join(filepathStr, file.Name()))
				subFiles, _ := subDir.Readdir(-1)
				sort.Slice(subFiles, func(i, j int) bool {
					return subFiles[i].Name() < subFiles[j].Name()
				})
				subDir.Close()

				if len(subFiles) > 0 {
					gim := &img.Gim{}
					counter := 0
					fmt.Println("> Processing multi palette image")
					for _, subfile := range subFiles {
						fmt.Printf("> Processing %s\n", subfile.Name())
						sf, err := os.Open(filepath.Join(filepathStr, file.Name(), subfile.Name()))
						if err != nil {
							continue
						}
						pngImg, err := png.Decode(sf)
						sf.Close()
						if err != nil {
							continue
						}
						bounds := pngImg.Bounds()
						rgbArray := make([]int32, bounds.Dx()*bounds.Dy())
						for y := 0; y < bounds.Dy(); y++ {
							for x := 0; x < bounds.Dx(); x++ {
								r, g, b, a := pngImg.At(x, y).RGBA()
								rgbArray[y*bounds.Dx()+x] = int32(a>>8)<<24 | int32(r>>8)<<16 | int32(g>>8)<<8 | int32(b>>8)
							}
						}
						typ := int32(img.INDEX_8)
						if strings.Contains(file.Name(), "pixels") {
							typ = int32(img.INDEX_4)
						}
						depth := int32(img.RGBA8888)
						if strings.Contains(file.Name(), "RGBA5551") {
							depth = int32(img.RGBA5551)
						}
						if !gim.SetRGBarray(int32(bounds.Dx()), int32(bounds.Dy()), rgbArray, typ, depth, counter) {
							fmt.Fprintln(os.Stderr, "Create RGB array failed")
						}
						counter++
					}
					gim.Write(out)
				}
				continue
			}

			gim := &img.Gim{}
			if strings.HasSuffix(file.Name(), ".gim") {
				sf, err := os.Open(filepath.Join(filepathStr, file.Name()))
				if err != nil {
					continue
				}
				gim.Load(sf)
				sf.Close()
			} else {
				sf, err := os.Open(filepath.Join(filepathStr, file.Name()))
				if err != nil {
					continue
				}
				pngImg, err := png.Decode(sf)
				sf.Close()
				if err != nil {
					continue
				}
				bounds := pngImg.Bounds()
				rgbArray := make([]int32, bounds.Dx()*bounds.Dy())
				for y := 0; y < bounds.Dy(); y++ {
					for x := 0; x < bounds.Dx(); x++ {
						r, g, b, a := pngImg.At(x, y).RGBA()
						rgbArray[y*bounds.Dx()+x] = int32(a>>8)<<24 | int32(r>>8)<<16 | int32(g>>8)<<8 | int32(b>>8)
					}
				}
				typ := int32(img.INDEX_8)
				if strings.Contains(file.Name(), "pixels") {
					typ = int32(img.INDEX_4)
				}
				depth := int32(img.RGBA8888)
				if strings.Contains(file.Name(), "RGBA5551") {
					depth = int32(img.RGBA5551)
				}
				if !gim.SetRGBarray(int32(bounds.Dx()), int32(bounds.Dy()), rgbArray, typ, depth, 0) {
					fmt.Fprintln(os.Stderr, "Create RGB array failed")
				}
			}
			gim.Write(out)
		}
		fmt.Println("Finished!")
	} else {
		fmt.Fprintln(os.Stderr, "Empty directory")
	}
}
