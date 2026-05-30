/*
This file is part of jpcsp.

Jpcsp is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

Jpcsp is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with Jpcsp.  If not, see <http://www.gnu.org/licenses/>.
 */

package crypto

import (
	"crypto/sha1"
)

// SHA1 wraps Go's crypto/sha1 to match the Java interface
func DoSHA1(data []byte, length int) []byte {
	h := sha1.New()
	h.Write(data[:length])
	return h.Sum(nil)
}
