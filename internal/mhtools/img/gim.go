/*  MHTools - MH image utilities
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

package img

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io"
)

const (
	RGBA5650    = 0
	RGBA5551    = 1
	RGBA4444    = 2
	RGBA8888    = 3
	INDEX_4     = 4
	INDEX_8     = 5
	INDEX_16    = 6
	INDEX_32    = 7
	GIM_UNKNOWN = 8
)

const (
	HEADER_SIZE  = 16
	WIDTH_BLOCK  = 16
	HEIGHT_BLOCK = 8
)

type Gim struct {
	size       int32
	flags      [3]int32
	dataSize   int32
	dataFlags  int32
	dataType   int32
	width      int32
	height     int32
	imageData  []byte

	paletteSize   int32
	paletteFlags  int32
	paletteType   int32
	paletteCount  int32
	paletteData   [][]byte

	maxColors     int64
	paletteNumber int32
}

func (g *Gim) Load(r io.Reader) (int32, error) {
	var err error
	g.size, err = readInt32(r)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 3; i++ {
		g.flags[i], err = readInt32(r)
		if err != nil {
			return 0, err
		}
	}

	g.dataSize, err = readInt32(r)
	if err != nil {
		return 0, err
	}
	g.dataFlags, err = readInt32(r)
	if err != nil {
		return 0, err
	}
	g.dataType, err = readInt32(r)
	if err != nil {
		return 0, err
	}
	g.width, err = readInt16(r)
	if err != nil {
		return 0, err
	}
	g.height, err = readInt16(r)
	if err != nil {
		return 0, err
	}

	dataLen := g.dataSize - 16
	if dataLen > 0 {
		g.imageData = make([]byte, dataLen)
		_, err = io.ReadFull(r, g.imageData)
		if err != nil {
			return 0, err
		}
	}

	if g.dataType != GIM_UNKNOWN {
		g.paletteSize, err = readInt32(r)
		if err != nil {
			return 0, err
		}
		g.paletteFlags, err = readInt32(r)
		if err != nil {
			return 0, err
		}
		g.paletteType, err = readInt32(r)
		if err != nil {
			return 0, err
		}
		g.paletteCount, err = readInt32(r)
		if err != nil {
			return 0, err
		}

		var colorSize int32
		switch g.paletteType {
		case RGBA5650, RGBA5551, RGBA4444:
			colorSize = 2
		case RGBA8888:
			colorSize = 4
		default:
			return -1, fmt.Errorf("palette type unknown")
		}

		switch g.dataType {
		case INDEX_4:
			g.maxColors = 1 << 4
		case INDEX_8:
			g.maxColors = 1 << 8
		case INDEX_16:
			g.maxColors = 1 << 16
		case INDEX_32:
			g.maxColors = 4294967296
		}

		g.paletteNumber = int32(int64(g.paletteCount) / g.maxColors)
		for i := int32(0); i < g.paletteNumber; i++ {
			palData := make([]byte, (g.paletteCount*colorSize)/g.paletteNumber)
			_, err = io.ReadFull(r, palData)
			if err != nil {
				return 0, err
			}
			g.paletteData = append(g.paletteData, palData)
		}
	} else {
		g.paletteNumber = 0
	}

	return g.paletteNumber, nil
}

func (g *Gim) Write(w io.Writer) error {
	writeInt32(w, g.size)
	for i := 0; i < 3; i++ {
		writeInt32(w, g.flags[i])
	}
	writeInt32(w, g.dataSize)
	writeInt32(w, g.dataFlags)
	writeInt32(w, g.dataType)
	writeInt16(w, g.width)
	writeInt16(w, g.height)
	if g.imageData != nil {
		w.Write(g.imageData)
	}

	if g.dataType != GIM_UNKNOWN {
		writeInt32(w, g.paletteSize)
		writeInt32(w, g.paletteFlags)
		writeInt32(w, g.paletteType)
		writeInt32(w, g.paletteCount)
		for _, p := range g.paletteData {
			w.Write(p)
		}
	}
	return nil
}

func (g *Gim) SetRGBarray(width, height int32, rgb []int32, dataType, paletteType int32, palette int) bool {
	if palette == 0 {
		g.flags = [3]int32{0, 1, 1}
		g.dataFlags = 1
		g.width = width
		g.height = height
		g.paletteSize = HEADER_SIZE
		g.paletteType = paletteType
		g.paletteFlags = 2
		g.dataType = dataType
		g.paletteData = nil
		g.paletteCount = 0
	}

	var colorSize int32
	switch paletteType {
	case RGBA5650, RGBA5551, RGBA4444:
		colorSize = 2
	case RGBA8888:
		colorSize = 4
	default:
		fmt.Fprintln(io.Discard, "error: palette type unknown")
		return false
	}

	var colorCount int32
	switch dataType {
	case INDEX_4:
		colorCount = 1 << 4
		g.dataSize = HEADER_SIZE + (width/2)*height
	case INDEX_8:
		colorCount = 1 << 8
		g.dataSize = HEADER_SIZE + width*height
	default:
		fmt.Fprintln(io.Discard, "Error, unknown data type")
		return false
	}

	g.paletteData = append(g.paletteData, make([]byte, colorCount*colorSize))
	if palette == 0 {
		g.imageData = make([]byte, g.dataSize-HEADER_SIZE)
		g.paletteSize = HEADER_SIZE
		g.size = (HEADER_SIZE * 2) + g.dataSize
	}

	if g.fillPalette(rgb) < 0 {
		fmt.Fprintln(io.Discard, "error, couldn't fill palette")
		return false
	}
	g.paletteCount += colorCount
	g.paletteSize += colorCount * colorSize
	g.size += colorCount * colorSize
	return true
}

func (g *Gim) GetRGBarray(palette int) []int32 {
	width := int(g.width)
	height := int(g.height)
	bitmapBuffer := make([]int32, width*height)

	palData := g.paletteData[palette]

	var modifier int
	switch g.dataType {
	case INDEX_4:
		modifier = 2
	default:
		modifier = 1
	}

	var palettedataShort []int16
	var palettedataInt []int32

	switch g.paletteType {
	case RGBA5650, RGBA5551, RGBA4444:
		palettedataShort = make([]int16, len(palData)/2)
		for i := range palettedataShort {
			palettedataShort[i] = int16(binary.BigEndian.Uint16(palData[i*2:]))
		}
	case RGBA8888:
		palettedataInt = make([]int32, len(palData)/4)
		for i := range palettedataInt {
			palettedataInt[i] = int32(binary.BigEndian.Uint32(palData[i*4:]))
		}
	}

	counter := 0
	for sy := 0; sy < height/HEIGHT_BLOCK; sy++ {
		for sx := 0; sx < width/(WIDTH_BLOCK*modifier); sx++ {
			for y := 0; y < HEIGHT_BLOCK; y++ {
				for x := 0; x < (WIDTH_BLOCK * modifier); x++ {
					offset := ((sy*HEIGHT_BLOCK)+y)*width + ((sx * (WIDTH_BLOCK * modifier)) + x)
					pos := int(g.imageData[counter] & 0xFF)

					switch g.dataType {
					case INDEX_4:
						if x%2 == 0 {
							pos = pos & 0xF
						} else {
							pos = pos >> 4
							counter++
						}
					case INDEX_8:
						counter++
					}

					var color int32
					switch g.paletteType {
					case RGBA5650, RGBA5551, RGBA4444:
						color = color5551to8888(palettedataShort[pos])
					case RGBA8888:
						color = changeEndianess(palettedataInt[pos])
					}
					bitmapBuffer[offset] = color
				}
			}
		}
	}
	return bitmapBuffer
}

func (g *Gim) fillPalette(rgb []int32) int {
	width := int(g.width)
	height := int(g.height)

	var modifier int
	var colorCount int
	switch g.dataType {
	case INDEX_4:
		modifier = 2
		colorCount = 1 << 4
	default:
		modifier = 1
		colorCount = 1 << 8
	}

	var palettedataInt []int32
	var palettedataShort []int16

	switch g.paletteType {
	case RGBA5650, RGBA5551, RGBA4444:
		palettedataShort = make([]int16, colorCount)
	case RGBA8888:
		palettedataInt = make([]int32, colorCount)
	}

	counter := 0
	indexOffset := 0

	for sy := 0; sy < height/HEIGHT_BLOCK; sy++ {
		for sx := 0; sx < width/(WIDTH_BLOCK*modifier); sx++ {
			for y := 0; y < HEIGHT_BLOCK; y++ {
				for x := 0; x < (WIDTH_BLOCK * modifier); x++ {
					offset := ((sy*HEIGHT_BLOCK)+y)*width + ((sx * (WIDTH_BLOCK * modifier)) + x)
					color := rgb[offset]

					var pos int
					switch g.paletteType {
					case RGBA8888:
						color = swapColor(color)
						if counter > 0 {
							pos = -1
							for i := 0; i < counter; i++ {
								if palettedataInt[i] == color {
									pos = i
									break
								}
							}
						} else {
							pos = 0
							palettedataInt[counter] = color
							counter++
						}
						if pos < 0 {
							pos = counter
							palettedataInt[counter] = color
							counter++
						}

					case RGBA5650, RGBA5551, RGBA4444:
						color16 := color8888to5551(color)
						if counter > 0 {
							pos = -1
							for i := 0; i < counter; i++ {
								if palettedataShort[i] == color16 {
									pos = i
									break
								}
							}
						} else {
							pos = 0
							palettedataShort[counter] = color16
							counter++
						}
						if pos < 0 {
							pos = counter
							palettedataShort[counter] = color16
							counter++
						}
					}

					switch g.dataType {
					case INDEX_4:
						if x%2 == 0 {
							g.imageData[indexOffset] |= byte(pos & 0xF)
						} else {
							g.imageData[indexOffset] |= byte(pos << 4)
							indexOffset++
						}
					case INDEX_8:
						g.imageData[indexOffset] = byte(pos & 0xFF)
						indexOffset++
					}
				}
			}
		}
	}

	palData := g.paletteData[len(g.paletteData)-1]
	switch g.paletteType {
	case RGBA8888:
		for i := 0; i < counter && i < len(palettedataInt); i++ {
			binary.BigEndian.PutUint32(palData[i*4:], uint32(palettedataInt[i]))
		}
	case RGBA5650, RGBA5551, RGBA4444:
		for i := 0; i < counter && i < len(palettedataShort); i++ {
			binary.BigEndian.PutUint16(palData[i*2:], uint16(palettedataShort[i]))
		}
	}
	return counter
}

func (g *Gim) ToImage(palette int) *image.RGBA {
	rgb := g.GetRGBarray(palette)
	img := image.NewRGBA(image.Rect(0, 0, int(g.width), int(g.height)))
	for y := 0; y < int(g.height); y++ {
		for x := 0; x < int(g.width); x++ {
			c := rgb[y*int(g.width)+x]
			a := uint8((c >> 24) & 0xFF)
			r := uint8((c >> 16) & 0xFF)
			gg := uint8((c >> 8) & 0xFF)
			b := uint8(c & 0xFF)
			// Pre-multiply alpha (RGBA needs premultiplied; alpha is 0 or 255 so exact)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(uint32(r) * uint32(a) / 255),
				G: uint8(uint32(gg) * uint32(a) / 255),
				B: uint8(uint32(b) * uint32(a) / 255),
				A: a,
			})
		}
	}
	return img
}

func color5551to8888(color int16) int32 {
	c := int32(((color & 0xFF) << 8) | ((color >> 8) & 0xFF))
	R := c & 0x1F
	G := (c >> 5) & 0x1F
	B := (c >> 10) & 0x1F
	A := (c >> 15) & 0x1
	R = (R << 3) | (R >> 2)
	G = (G << 3) | (G >> 2)
	B = (B << 3) | (B >> 2)
	A2 := int32(0)
	if A != 0 {
		A2 = 255
	}
	return (A2 << 24) | (R << 16) | (G << 8) | B
}

func color8888to5551(color int32) int16 {
	A := int16((color >> 24) & 0xFF)
	R := int16((color >> 16) & 0xFF)
	G := int16((color >> 8) & 0xFF)
	B := int16(color & 0xFF)
	if A == 0 {
		A = 0
	} else {
		A = 1
	}
	R >>= 3
	G >>= 3
	B >>= 3
	c := (A << 15) | (B << 10) | (G << 5) | R
	return int16(((c & 0xFF) << 8) | ((c >> 8) & 0xFF))
}

func changeEndianess(color int32) int32 {
	A := color & 0xFF
	R := (color >> 24) & 0xFF
	G := (color >> 16) & 0xFF
	B := (color >> 8) & 0xFF
	return (A << 24) | (R << 16) | (G << 8) | B
}

func swapColor(color int32) int32 {
	A := (color >> 24) & 0xFF
	R := (color >> 16) & 0xFF
	G := (color >> 8) & 0xFF
	B := color & 0xFF
	return (R << 24) | (G << 16) | (B << 8) | A
}

func (g *Gim) GetWidth() int32     { return g.width }
func (g *Gim) GetHeight() int32    { return g.height }
func (g *Gim) GetDataType() int32   { return g.dataType }
func (g *Gim) GetPaletteType() int32 { return g.paletteType }
func (g *Gim) GetPaletteCount() int32 { return g.paletteCount }

func (g *Gim) IsSupported() bool {
	return (g.dataType != GIM_UNKNOWN) ||
		(g.dataType == INDEX_4 && g.paletteCount <= 16) ||
		(g.dataType == INDEX_8 && g.paletteCount <= 256)
}

func readInt32(r io.Reader) (int32, error) {
	var v int32
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}

func readInt16(r io.Reader) (int32, error) {
	var v int16
	err := binary.Read(r, binary.LittleEndian, &v)
	return int32(v), err
}

func writeInt32(w io.Writer, v int32) error {
	return binary.Write(w, binary.LittleEndian, v)
}

func writeInt16(w io.Writer, v int32) error {
	return binary.Write(w, binary.LittleEndian, int16(v))
}
