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
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func ReadIntLE(r io.Reader) (int32, error) {
	var v int32
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}

func ReadInt32LE(r io.ReadSeeker) (int32, error) {
	var v int32
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}

func ReadShortLE(r io.Reader) (int16, error) {
	var v int16
	err := binary.Read(r, binary.LittleEndian, &v)
	return v, err
}

func WriteShortLE(w io.Writer, value int) error {
	return binary.Write(w, binary.LittleEndian, int16(value))
}

func WriteIntLE(w io.Writer, value int32) error {
	return binary.Write(w, binary.LittleEndian, value)
}

func WriteIntLESeek(w io.WriteSeeker, value int32) error {
	return binary.Write(w, binary.LittleEndian, value)
}

func ExtractNumber(filename string) (int, error) {
	dotIdx := strings.Index(filename, ".")
	if dotIdx < 4 {
		return 0, fmt.Errorf("cannot extract number from filename %q", filename)
	}
	numStr := filename[dotIdx-4 : dotIdx]
	return strconv.Atoi(numStr)
}

func GetOffset(value int) (int32, error) {
	if value == 0 {
		return 0, nil
	}
	f, err := os.Open("index.bin")
	if err != nil {
		return 0, err
	}
	defer f.Close()
	_, err = f.Seek(int64(value*4-4), io.SeekStart)
	if err != nil {
		return 0, err
	}
	return ReadInt32LE(f)
}

func GetFilename(path string) string {
	return filepath.Base(path)
}

func StripExtension(filename string) string {
	if idx := strings.LastIndex(filename, "."); idx >= 0 {
		return filename[:idx]
	}
	return filename
}

const HEXES = "0123456789ABCDEF"

func GetHex(raw []byte) string {
	if raw == nil {
		return ""
	}
	var sb strings.Builder
	sb.Grow(3 * len(raw))
	for _, b := range raw {
		sb.WriteByte(HEXES[(b>>4)&0x0F])
		sb.WriteByte(HEXES[b&0x0F])
		sb.WriteByte(' ')
	}
	return sb.String()
}
