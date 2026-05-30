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
	"io"
	"os"
)

type HelperDec struct{}

// ReadString reads a null-terminated UTF-8 string from file
func (h *HelperDec) ReadString(file *os.File) (string, error) {
	buffer := make([]byte, 1024)
	var counter int
	for {
		data := make([]byte, 1)
		_, err := file.Read(data)
		if err != nil {
			if err == io.EOF {
				return "", nil
			}
			return "", err
		}
		if data[0] == 0 {
			break
		}
		buffer[counter] = data[0]
		counter++
		if counter >= len(buffer) {
			buffer = append(buffer, make([]byte, 1024)...)
		}
	}
	// skip trailing null bytes after the string
	for {
		var b [1]byte
		_, err := file.Read(b[:])
		if err != nil || b[0] != 0 {
			if err == nil {
				file.Seek(int64(-1), io.SeekCurrent)
			}
			break
		}
	}
	return string(buffer[:counter]), nil
}
