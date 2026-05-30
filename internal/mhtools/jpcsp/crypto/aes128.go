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
	"bytes"
	"crypto/aes"
	"crypto/cipher"
)

var constZero = [16]byte{}
var constRb = [16]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x87}

type AES128 struct {
	contentKey []byte
	buf        bytes.Buffer
}

func NewAES128() *AES128 {
	return &AES128{}
}

// encrypt performs AES-128-CBC with zero IV (used for CMAC internal operations)
func aesEncrypt(in, key []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil
	}
	iv := make([]byte, 16)
	out := make([]byte, len(in))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(out, in)
	return out
}

func (a *AES128) EncryptCBC(in, encKey, iv []byte) []byte {
	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}
	out := make([]byte, len(in))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(out, in)
	return out
}

func (a *AES128) DecryptCBC(in, decKey, iv []byte) []byte {
	block, err := aes.NewCipher(decKey)
	if err != nil {
		return nil
	}
	out := make([]byte, len(in))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(out, in)
	return out
}

func (a *AES128) DoInitCMAC(contentKey []byte) {
	a.contentKey = make([]byte, len(contentKey))
	copy(a.contentKey, contentKey)
	a.buf.Reset()
}

func (a *AES128) DoUpdateCMAC(input []byte, offset, length int) {
	a.buf.Write(input[offset : offset+length])
}

func (a *AES128) DoUpdateCMACFull(input []byte) {
	a.buf.Write(input)
}

func (a *AES128) DoFinalCMAC() []byte {
	k1, k2 := GenerateSubKey(a.contentKey)

	input := a.buf.Bytes()
	numberOfRounds := (len(input) + 15) / 16
	var lastBlockComplete bool

	if numberOfRounds == 0 {
		numberOfRounds = 1
		lastBlockComplete = false
	} else {
		lastBlockComplete = len(input)%16 == 0
	}

	var mLast []byte
	srcPos := 16 * (numberOfRounds - 1)

	if lastBlockComplete {
		partInput := make([]byte, 16)
		copy(partInput, input[srcPos:srcPos+16])
		mLast = xor128(partInput, k1)
	} else {
		remaining := len(input) % 16
		partInput := make([]byte, remaining)
		copy(partInput, input[srcPos:srcPos+remaining])
		padded := doPaddingCMAC(partInput)
		mLast = xor128(padded, k2)
	}

	x := make([]byte, 16)
	copy(x, constZero[:])
	partInput := make([]byte, 16)
	var y []byte

	for i := 0; i < numberOfRounds-1; i++ {
		srcPos = 16 * i
		copy(partInput, input[srcPos:srcPos+16])
		y = xor128(partInput, x)
		x = aesEncrypt(y, a.contentKey)
	}

	y = xor128(x, mLast)
	x = aesEncrypt(y, a.contentKey)
	return x
}

func (a *AES128) DoVerifyCMAC(verificationCMAC []byte) bool {
	cmac := a.DoFinalCMAC()
	if len(verificationCMAC) != len(cmac) {
		return false
	}
	for i := range cmac {
		if cmac[i] != verificationCMAC[i] {
			return false
		}
	}
	return true
}

func doPaddingCMAC(input []byte) []byte {
	padded := make([]byte, 16)
	copy(padded, input)
	if len(input) < 16 {
		padded[len(input)] = 0x80
	}
	return padded
}

func GenerateSubKey(key []byte) ([]byte, []byte) {
	l := aesEncrypt(constZero[:], key)

	var k1 []byte
	if l[0]&0x80 == 0 {
		k1 = doLeftShiftOneBit(l)
	} else {
		tmp := doLeftShiftOneBit(l)
		k1 = xor128(tmp, constRb[:])
	}

	var k2 []byte
	if k1[0]&0x80 == 0 {
		k2 = doLeftShiftOneBit(k1)
	} else {
		tmp := doLeftShiftOneBit(k1)
		k2 = xor128(tmp, constRb[:])
	}
	return k1, k2
}

func xor128(a, b []byte) []byte {
	out := make([]byte, len(a))
	for i := range a {
		out[i] = a[i] ^ b[i]
	}
	return out
}

func doLeftShiftOneBit(input []byte) []byte {
	out := make([]byte, len(input))
	var overflow byte
	for i := len(input) - 1; i >= 0; i-- {
		out[i] = input[i] << 1
		out[i] |= overflow
		if input[i]&0x80 != 0 {
			overflow = 1
		} else {
			overflow = 0
		}
	}
	return out
}
