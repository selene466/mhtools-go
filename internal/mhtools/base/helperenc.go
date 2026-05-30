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
	"bytes"
	"io"
	"os"
)

type HelperEnc struct{}

func (h *HelperEnc) ReadString(file *os.File) (string, error) {
	var buf bytes.Buffer
	reader := bufio.NewReader(file)
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				return "", nil
			}
			return "", err
		}
		if b == '\n' {
			break
		}
		if b == '\r' {
			// check for \r\n
			next, err := reader.ReadByte()
			if err != nil || next != '\n' {
				// If not followed by \n, seek back
				if err == nil {
					_ = reader.UnreadByte()
				}
			}
			break
		}
		buf.WriteByte(b)
	}
	return buf.String(), nil
}

func (h *HelperEnc) CheckUnicodeBOM(file *os.File) error {
	var header [3]byte
	n, err := file.Read(header[:])
	if err != nil {
		return err
	}
	if n < 3 {
		file.Seek(0, io.SeekStart)
		return nil
	}
	// Check for UTF-8 BOM: EF BB BF
	if header[0] != 0xEF || header[1] != 0xBB || header[2] != 0xBF {
		file.Seek(0, io.SeekStart)
	}
	return nil
}
