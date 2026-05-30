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
	"crypto/rand"
	"encoding/binary"
)

// KIRK constants
const (
	PSP_KIRK_NOT_ENABLED         = 0x1
	PSP_KIRK_INVALID_MODE        = 0x2
	PSP_KIRK_INVALID_HEADER_HASH = 0x3
	PSP_KIRK_INVALID_DATA_HASH   = 0x4
	PSP_KIRK_INVALID_SIG_CHECK   = 0x5
	PSP_KIRK_DATA_SIZE_IS_ZERO   = 0x10
	PSP_KIRK_NOT_INIT            = 0xC
	PSP_KIRK_INVALID_SIZE        = 0xF
	PSP_KIRK_INVALID_OPERATION   = 0xD

	PSP_KIRK_CMD_DECRYPT_PRIVATE = 0x1
	PSP_KIRK_CMD_ENCRYPT         = 0x4
	PSP_KIRK_CMD_ENCRYPT_FUSE    = 0x5
	PSP_KIRK_CMD_DECRYPT         = 0x7
	PSP_KIRK_CMD_DECRYPT_FUSE    = 0x8
	PSP_KIRK_CMD_PRIV_SIG_CHECK  = 0xA
	PSP_KIRK_CMD_SHA1_HASH       = 0xB
	PSP_KIRK_CMD_ECDSA_GEN_KEYS  = 0xC
	PSP_KIRK_CMD_ECDSA_MULTIPLY  = 0xD
	PSP_KIRK_CMD_PRNG            = 0xE
	PSP_KIRK_CMD_ECDSA_SIGN      = 0x10
	PSP_KIRK_CMD_ECDSA_VERIFY    = 0x11

	PSP_KIRK_CMD_MODE_CMD1       = 0x1
	PSP_KIRK_CMD_MODE_ENCRYPT_CBC = 0x4
	PSP_KIRK_CMD_MODE_DECRYPT_CBC = 0x5
)

// KIRK AES keys
var kirkAESKey0 = [16]byte{0x98, 0xC9, 0x40, 0x97, 0x5C, 0x1D, 0x10, 0xE8, 0x7F, 0xE6, 0x0E, 0xA3, 0xFD, 0x03, 0xA8, 0xBA}

var kirkAESKeys = map[int][16]byte{
	0x03: {0x98, 0x02, 0xC4, 0xE6, 0xEC, 0x9E, 0x9E, 0x2F, 0xFC, 0x63, 0x4C, 0xE4, 0x2F, 0xBB, 0x46, 0x68},
	0x04: {0x99, 0x24, 0x4C, 0xD2, 0x58, 0xF5, 0x1B, 0xCB, 0xB0, 0x61, 0x9C, 0xA7, 0x38, 0x30, 0x07, 0x5F},
	0x05: {0x02, 0x25, 0xD7, 0xBA, 0x63, 0xEC, 0xB9, 0x4A, 0x9D, 0x23, 0x76, 0x01, 0xB3, 0xF6, 0xAC, 0x17},
	0x0C: {0x84, 0x85, 0xC8, 0x48, 0x75, 0x08, 0x43, 0xBC, 0x9B, 0x9A, 0xEC, 0xA7, 0x9C, 0x7F, 0x60, 0x18},
	0x0D: {0xB5, 0xB1, 0x6E, 0xDE, 0x23, 0xA9, 0x7B, 0x0E, 0xA1, 0x7C, 0xDB, 0xA2, 0xDC, 0xDE, 0xC4, 0x6E},
	0x0E: {0xC8, 0x71, 0xFD, 0xB3, 0xBC, 0xC5, 0xD2, 0xF2, 0xE2, 0xD7, 0x72, 0x9D, 0xDF, 0x82, 0x68, 0x82},
	0x0F: {0x0A, 0xBB, 0x33, 0x6C, 0x96, 0xD4, 0xCD, 0xD8, 0xCB, 0x5F, 0x4B, 0xE0, 0xBA, 0xDB, 0x9E, 0x03},
	0x10: {0x32, 0x29, 0x5B, 0xD5, 0xEA, 0xF7, 0xA3, 0x42, 0x16, 0xC8, 0x8E, 0x48, 0xFF, 0x50, 0xD3, 0x71},
	0x38: {0x12, 0x46, 0x8D, 0x7E, 0x1C, 0x42, 0x20, 0x9B, 0xBA, 0x54, 0x26, 0x83, 0x5E, 0xB0, 0x33, 0x03},
	0x39: {0xC4, 0x3B, 0xB6, 0xD6, 0x53, 0xEE, 0x67, 0x49, 0x3E, 0xA9, 0x5F, 0xBC, 0x0C, 0xED, 0x6F, 0x8A},
	0x53: {0xAF, 0xFE, 0x8E, 0xB1, 0x3D, 0xD1, 0x7E, 0xD8, 0x0A, 0x61, 0x24, 0x1C, 0x95, 0x92, 0x56, 0xB6},
	0x57: {0x1C, 0x9B, 0xC4, 0x90, 0xE3, 0x06, 0x64, 0x81, 0xFA, 0x59, 0xFD, 0xB6, 0x00, 0xBB, 0x28, 0x70},
	0x63: {0x9C, 0x9B, 0x13, 0x72, 0xF8, 0xC6, 0x40, 0xCF, 0x1C, 0x62, 0xF5, 0xD5, 0x92, 0xDD, 0xB5, 0x82},
	0x64: {0x03, 0xB3, 0x02, 0xE8, 0x5F, 0xF3, 0x81, 0xB1, 0x3B, 0x8D, 0xAA, 0x2A, 0x90, 0xFF, 0x5E, 0x61},
}

// SD hash keys
var sdHashKey1 = [16]byte{0x40, 0xE6, 0x53, 0x3F, 0x05, 0x11, 0x3A, 0x4E, 0xA1, 0x4B, 0xDA, 0xD6, 0x72, 0x7C, 0x53, 0x4C}
var sdHashKey2 = [16]byte{0xFA, 0xAA, 0x50, 0xEC, 0x2F, 0xDE, 0x54, 0x93, 0xAD, 0x14, 0xB2, 0xCE, 0xA5, 0x30, 0x05, 0xDF}
var sdHashKey3 = [16]byte{0x36, 0xA5, 0x3E, 0xAC, 0xC5, 0x26, 0x9E, 0xA3, 0x83, 0xD9, 0xEC, 0x25, 0x6C, 0x48, 0x48, 0x72}
var sdHashKey4 = [16]byte{0xD8, 0xC0, 0xB0, 0xF3, 0x3E, 0x6B, 0x76, 0x85, 0xFD, 0xFB, 0x4D, 0x7D, 0x45, 0x1E, 0x92, 0x03}
var sdHashKey5 = [16]byte{0xCB, 0x15, 0xF4, 0x07, 0xF9, 0x6A, 0x52, 0x3C, 0x04, 0xB9, 0xB2, 0xEE, 0x5C, 0x53, 0xFA, 0x86}
var sdHashKey6 = [16]byte{0x70, 0x44, 0xA3, 0xAE, 0xEF, 0x5D, 0xA5, 0xF2, 0x85, 0x7F, 0xF2, 0xD6, 0x94, 0xF5, 0x36, 0x3B}
var sdHashKey7 = [16]byte{0xEC, 0x6D, 0x29, 0x59, 0x26, 0x35, 0xA5, 0x7F, 0x97, 0x2A, 0x0D, 0xBC, 0xA3, 0x26, 0x33, 0x00}

type CryptoEngine struct {
	isCryptoEngineInit bool
	fuseID            [16]byte
}

func NewCryptoEngine() *CryptoEngine {
	ce := &CryptoEngine{
		isCryptoEngineInit: true,
	}
	copy(ce.fuseID[:], []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F})
	return ce
}

func (ce *CryptoEngine) getAESKeyFromSeed(seed int) *[16]byte {
	if key, ok := kirkAESKeys[seed]; ok {
		return &key
	}
	return nil
}

// ScrambleSD prepares a buffer for KIRK operations
func (ce *CryptoEngine) ScrambleSD(buf []byte, size int, seed int, cbc int, kirk int) {
	// Set CBC mode
	binary.LittleEndian.PutUint32(buf[0:4], uint32(cbc))
	// Set unknown params to 0
	binary.LittleEndian.PutUint32(buf[4:8], 0)
	binary.LittleEndian.PutUint32(buf[8:12], 0)
	// Set key seed
	binary.LittleEndian.PutUint32(buf[12:16], uint32(seed))
	// Set data size
	binary.LittleEndian.PutUint32(buf[16:20], uint32(size))

	bBuf := bytes.NewBuffer(buf[:size+20])
	ce.hleUtilsBufferCopyWithRange(bBuf, size, bBuf, size, kirk)
}

func (ce *CryptoEngine) hleUtilsBufferCopyWithRange(out *bytes.Buffer, outSize int, in *bytes.Buffer, inSize int, cmd int) int {
	inData := in.Bytes()
	outData := out.Bytes()[:outSize]

	switch cmd {
	case PSP_KIRK_CMD_DECRYPT:
		return ce.executeKIRKCmd7(outData, inData, inSize)
	case PSP_KIRK_CMD_ENCRYPT:
		return ce.executeKIRKCmd4(outData, inData, inSize)
	case PSP_KIRK_CMD_ENCRYPT_FUSE:
		return ce.executeKIRKCmd5(outData, inData, inSize)
	case PSP_KIRK_CMD_DECRYPT_FUSE:
		return ce.executeKIRKCmd8(outData, inData, inSize)
	case PSP_KIRK_CMD_PRIV_SIG_CHECK:
		return ce.executeKIRKCmd10(inData, inSize)
	case PSP_KIRK_CMD_SHA1_HASH:
		return ce.executeKIRKCmd11(outData, inData, inSize)
	case PSP_KIRK_CMD_PRNG:
		return ce.executeKIRKCmd14(outData, inSize)
	case PSP_KIRK_CMD_ECDSA_GEN_KEYS:
		return ce.executeKIRKCmd12(outData, outSize)
	case PSP_KIRK_CMD_ECDSA_MULTIPLY:
		return ce.executeKIRKCmd13(outData, outSize, inData, inSize)
	default:
		return PSP_KIRK_INVALID_OPERATION
	}
}

func (ce *CryptoEngine) executeKIRKCmd4(out, in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if len(in) < 20 {
		return PSP_KIRK_INVALID_MODE
	}
	mode := int(binary.LittleEndian.Uint32(in[0:4]))
	if mode != PSP_KIRK_CMD_MODE_ENCRYPT_CBC {
		return PSP_KIRK_INVALID_MODE
	}
	dataSize := int(binary.LittleEndian.Uint32(in[16:20]))
	if dataSize == 0 {
		return PSP_KIRK_DATA_SIZE_IS_ZERO
	}
	keySeed := int(binary.LittleEndian.Uint32(in[12:16]))
	key := ce.getAESKeyFromSeed(keySeed)
	if key == nil {
		return PSP_KIRK_INVALID_SIZE
	}

	iv := make([]byte, 16)
	aes := NewAES128()
	result := aes.EncryptCBC(in[20:20+dataSize], key[:], iv)
	copy(out, result)
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd5(out, in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if len(in) < 20 {
		return PSP_KIRK_INVALID_MODE
	}
	mode := int(binary.LittleEndian.Uint32(in[0:4]))
	if mode != PSP_KIRK_CMD_MODE_ENCRYPT_CBC {
		return PSP_KIRK_INVALID_MODE
	}
	dataSize := int(binary.LittleEndian.Uint32(in[16:20]))
	if dataSize == 0 {
		return PSP_KIRK_DATA_SIZE_IS_ZERO
	}
	keySeed := int(binary.LittleEndian.Uint32(in[12:16]))
	if keySeed != 0x100 {
		return PSP_KIRK_INVALID_SIZE
	}

	iv := make([]byte, 16)
	aes := NewAES128()
	result := aes.EncryptCBC(in[20:20+dataSize], ce.fuseID[:], iv)
	copy(out, result)
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd7(out, in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if len(in) < 20 {
		return PSP_KIRK_INVALID_MODE
	}
	mode := int(binary.LittleEndian.Uint32(in[0:4]))
	if mode != PSP_KIRK_CMD_MODE_DECRYPT_CBC {
		return PSP_KIRK_INVALID_MODE
	}
	dataSize := int(binary.LittleEndian.Uint32(in[16:20]))
	if dataSize == 0 {
		return PSP_KIRK_DATA_SIZE_IS_ZERO
	}
	keySeed := int(binary.LittleEndian.Uint32(in[12:16]))
	key := ce.getAESKeyFromSeed(keySeed)
	if key == nil {
		return PSP_KIRK_INVALID_SIZE
	}

	iv := make([]byte, 16)
	aes := NewAES128()
	result := aes.DecryptCBC(in[20:20+dataSize], key[:], iv)
	copy(out, result)
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd8(out, in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if len(in) < 20 {
		return PSP_KIRK_INVALID_MODE
	}
	mode := int(binary.LittleEndian.Uint32(in[0:4]))
	if mode != PSP_KIRK_CMD_MODE_DECRYPT_CBC {
		return PSP_KIRK_INVALID_MODE
	}
	dataSize := int(binary.LittleEndian.Uint32(in[16:20]))
	if dataSize == 0 {
		return PSP_KIRK_DATA_SIZE_IS_ZERO
	}
	keySeed := int(binary.LittleEndian.Uint32(in[12:16]))
	if keySeed != 0x100 {
		return PSP_KIRK_INVALID_SIZE
	}

	iv := make([]byte, 16)
	aes := NewAES128()
	result := aes.DecryptCBC(in[20:20+dataSize], ce.fuseID[:], iv)
	copy(out, result)
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd10(in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	// Simplified CMAC signature check - return success
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd11(out, in []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if len(in) < 4 {
		return PSP_KIRK_INVALID_SIZE
	}
	dataSize := int(binary.LittleEndian.Uint32(in[0:4]))
	if dataSize > size {
		dataSize = size
	}
	data := in[4 : 4+dataSize]
	hash := DoSHA1(data, dataSize)
	copy(out, hash)
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd12(out []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if size != 0x3C {
		return PSP_KIRK_INVALID_SIZE
	}
	ecdsa := NewECDSA()
	priv, pub, _ := ecdsa.GenerateKeyPair()
	// Write private key (20 bytes) and public key (40 bytes)
	copy(out[0:20], priv)
	copy(out[20:60], pub[1:41]) // skip 0x04 prefix
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd13(out []byte, outSize int, in []byte, inSize int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if inSize != 0x3C || outSize != 0x28 {
		return PSP_KIRK_INVALID_SIZE
	}
	ecdsa := NewECDSA()
	result, _ := ecdsa.MultiplyPublicKey(
		append([]byte{0x04}, in[0x14:0x54]...),
		in[0:0x14],
	)
	copy(out, result[1:41]) // skip 0x04 prefix
	return 0
}

func (ce *CryptoEngine) executeKIRKCmd14(out []byte, size int) int {
	if !ce.isCryptoEngineInit {
		return PSP_KIRK_NOT_INIT
	}
	if size > 0 {
		rand.Read(out[:size])
	}
	return 0
}

// ========== SD Context ==========

type sdCtx1 struct {
	mode int
	unk  int
	buf  [16]byte
}

type sdCtx2 struct {
	mode      int
	result    [16]byte
	key       [16]byte
	keyLength int
}

func (ce *CryptoEngine) hleSdSetIndex(ctx *sdCtx2, encMode int) {
	ctx.mode = encMode
}

func (ce *CryptoEngine) hleSdCreateList(ctx *sdCtx1, encMode, genMode int, data, key []byte) {
	ctx.mode = encMode
	ctx.unk = 0x1

	if genMode == 0x1 {
		header := make([]byte, 0x10+0x14)
		random := make([]byte, 0x14)

		bRandom := bytes.NewBuffer(random)
		ce.hleUtilsBufferCopyWithRange(bRandom, 0x14, nil, 0, PSP_KIRK_CMD_PRNG)

		var newKey [16]byte
		for i := 0xF; i >= 0; i-- {
			newKey[0xF-i] = random[i]
		}
		copy(header[0x14:0x24], newKey[:])
		for i := 0; i < 4; i++ {
			header[0x20+i] = 0
		}

		if ctx.mode == 0x1 {
			ce.ScrambleSD(header, 0x10, 0x4, 0x4, PSP_KIRK_CMD_ENCRYPT)
			copy(ctx.buf[:], header[:16])
			copy(data, header[:16])
			if key != nil {
				for i := 0; i < 16; i++ {
					ctx.buf[i] ^= key[i]
				}
			}
		} else if ctx.mode == 0x2 {
			ce.ScrambleSD(header, 0x10, 0x100, 0x4, PSP_KIRK_CMD_ENCRYPT_FUSE)
			copy(ctx.buf[:], header[:16])
			copy(data, header[:16])
			if key != nil {
				for i := 0; i < 16; i++ {
					ctx.buf[i] ^= key[i]
				}
			}
		} else if ctx.mode == 0x3 {
			for i := 0; i < 0x10; i++ {
				header[0x14+i] ^= sdHashKey3[i]
			}
			ce.ScrambleSD(header, 0x10, 0xE, 0x4, PSP_KIRK_CMD_ENCRYPT)
			for i := 0; i < 0x10; i++ {
				header[i] ^= sdHashKey4[i]
			}
			copy(ctx.buf[:], header[:16])
			copy(data, header[:16])
			if key != nil {
				for i := 0; i < 16; i++ {
					ctx.buf[i] ^= key[i]
				}
			}
		} else if ctx.mode == 0x4 {
			for i := 0; i < 0x10; i++ {
				header[0x14+i] ^= sdHashKey3[i]
			}
			ce.ScrambleSD(header, 0x10, 0x100, 0x4, PSP_KIRK_CMD_ENCRYPT_FUSE)
			for i := 0; i < 0x10; i++ {
				header[i] ^= sdHashKey4[i]
			}
			copy(ctx.buf[:], header[:16])
			copy(data, header[:16])
			if key != nil {
				for i := 0; i < 16; i++ {
					ctx.buf[i] ^= key[i]
				}
			}
		} else {
			// mode 0x6 or default
			for i := 0; i < 0x10; i++ {
				header[0x14+i] ^= sdHashKey3[i]
			}
			ce.ScrambleSD(header, 0x10, 0x100, 0x4, PSP_KIRK_CMD_ENCRYPT_FUSE)
			for i := 0; i < 0x10; i++ {
				header[i] ^= sdHashKey4[i]
			}
			copy(ctx.buf[:], header[:16])
			copy(data, header[:16])
			if key != nil {
				for i := 0; i < 16; i++ {
					ctx.buf[i] ^= key[i]
				}
			}
		}
	} else if genMode == 0x2 {
		copy(ctx.buf[:], data[:16])
		if key != nil {
			for i := 0; i < 16; i++ {
				ctx.buf[i] ^= key[i]
			}
		}
	}
}

func (ce *CryptoEngine) hleSdRemoveValue(ctx *sdCtx2, data []byte, length int) int {
	if ctx.keyLength > 0x11 || length <= 0 {
		return -1
	}
	if ctx.keyLength+length < 0x11 {
		copy(ctx.key[ctx.keyLength:ctx.keyLength+length], data[:length])
		ctx.keyLength += length
		return 0
	}

	var seed int
	switch ctx.mode {
	case 0x6:
		seed = 0x11
	case 0x4:
		seed = 0xD
	case 0x2:
		seed = 0x5
	case 0x1:
		seed = 0x3
	case 0x3:
		seed = 0xC
	default:
		seed = 0x10
	}

	copy(ctx.key[:], data[length-0x10:length])

	dataBuf := make([]byte, length+0x14)
	copy(dataBuf[0x14:], data[:length])
	ce.ScrambleSD(dataBuf, length, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)

	copy(ctx.result[:], dataBuf[length+4:length+4+0x10])
	return 0
}

func (ce *CryptoEngine) hleSdGetLastIndex(ctx *sdCtx2, hash, key []byte) int {
	if ctx.keyLength > 0x11 {
		return -1
	}

	keyBuf := make([]byte, 0x10)
	scrambleKeyBuf := make([]byte, 0x10+0x14)
	scrambleResultBuf := make([]byte, 0x10+0x14)
	scrambleResultKeyBuf := make([]byte, 0x10+0x14)

	var seed int
	switch ctx.mode {
	case 0x6:
		seed = 0x11
	case 0x4:
		seed = 0xD
	case 0x2:
		seed = 0x5
	case 0x1:
		seed = 0x3
	case 0x3:
		seed = 0xC
	default:
		seed = 0x10
	}

	// Encrypt key with KIRK CMD4
	ce.ScrambleSD(key, 0x10, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)
	copy(keyBuf, key[:16])

	// Custom algorithm
	for i := 0xE; i >= 0; i-- {
		keyBuf[i] = (keyBuf[i+1] >> 7) | (keyBuf[i] << 1)
	}
	for i := 0; i < 0x10; i++ {
		ctx.key[i] ^= keyBuf[i]
	}
	copy(scrambleKeyBuf[0x14:], ctx.key[:])
	for i := 0; i < 0x10; i++ {
		scrambleKeyBuf[i] ^= ctx.result[i]
	}

	ce.ScrambleSD(scrambleKeyBuf, 0x10, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)
	copy(ctx.result[:], scrambleKeyBuf[ctx.keyLength:ctx.keyLength+0x10])

	if ctx.mode == 0x6 {
		for i := 0; i < 0x10; i++ {
			ctx.result[i] ^= sdHashKey5[i]
		}
	} else {
		for i := 0; i < 0x10; i++ {
			ctx.result[i] ^= sdHashKey2[i]
		}
	}

	if ctx.mode == 0x2 || ctx.mode == 0x4 || ctx.mode == 0x6 {
		copy(scrambleResultBuf[0x14:], ctx.result[:])
		ce.ScrambleSD(scrambleResultBuf, 0x10, 0x100, 0x4, PSP_KIRK_CMD_ENCRYPT_FUSE)
		ce.ScrambleSD(scrambleResultBuf, 0x10, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)
		copy(ctx.result[:], scrambleResultBuf[:16])
		for i := 0; i < 0x10; i++ {
			ctx.result[i] ^= key[i]
		}
		copy(scrambleResultKeyBuf[0x14:], ctx.result[:])
		ce.ScrambleSD(scrambleResultKeyBuf, 0x10, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)
		copy(ctx.result[:], scrambleResultKeyBuf[:16])
		copy(hash, ctx.result[:])
	} else {
		for i := 0; i < 0x10; i++ {
			ctx.result[i] ^= key[i]
		}
		copy(scrambleResultKeyBuf[0x14:], ctx.result[:])
		ce.ScrambleSD(scrambleResultKeyBuf, 0x10, seed, 0x4, PSP_KIRK_CMD_ENCRYPT)
		copy(ctx.result[:], scrambleResultKeyBuf[:16])
		copy(hash, ctx.result[:])
	}

	return 0
}

func (ce *CryptoEngine) hleSdSetMember(ctx *sdCtx1, data []byte, length int) int {
	if length <= 0 {
		return -1
	}

	var finalSeed int
	dataBuf := make([]byte, length+0x14)
	keyBuf := make([]byte, 0x20)
	hashBuf := make([]byte, 0x10)

	copy(dataBuf[0x14:], ctx.buf[:])

	if ctx.mode == 0x1 {
		ce.ScrambleSD(dataBuf, 0x10, 0x4, 5, PSP_KIRK_CMD_DECRYPT)
		finalSeed = 0x53
	} else if ctx.mode == 0x2 {
		ce.ScrambleSD(dataBuf, 0x10, 0x100, 5, PSP_KIRK_CMD_DECRYPT_FUSE)
		finalSeed = 0x53
	} else if ctx.mode == 0x3 {
		for i := 0; i < 0x10; i++ {
			dataBuf[0x14+i] ^= sdHashKey3[i]
		}
		ce.ScrambleSD(dataBuf, 0x10, 0xE, 5, PSP_KIRK_CMD_DECRYPT)
		for i := 0; i < 0x10; i++ {
			dataBuf[i] ^= sdHashKey4[i]
		}
		finalSeed = 0x57
	} else if ctx.mode == 0x4 {
		for i := 0; i < 0x10; i++ {
			dataBuf[0x14+i] ^= sdHashKey3[i]
		}
		ce.ScrambleSD(dataBuf, 0x10, 0x100, 5, PSP_KIRK_CMD_DECRYPT_FUSE)
		for i := 0; i < 0x10; i++ {
			dataBuf[i] ^= sdHashKey4[i]
		}
		finalSeed = 0x57
	} else if ctx.mode == 0x6 {
		for i := 0; i < 0x10; i++ {
			dataBuf[0x14+i] ^= sdHashKey7[i]
		}
		ce.ScrambleSD(dataBuf, 0x10, 0x100, 5, PSP_KIRK_CMD_DECRYPT_FUSE)
		for i := 0; i < 0x10; i++ {
			dataBuf[i] ^= sdHashKey6[i]
		}
		finalSeed = 0x64
	} else {
		for i := 0; i < 0x10; i++ {
			dataBuf[0x14+i] ^= sdHashKey7[i]
		}
		ce.ScrambleSD(dataBuf, 0x10, 0x12, 5, PSP_KIRK_CMD_DECRYPT)
		for i := 0; i < 0x10; i++ {
			dataBuf[i] ^= sdHashKey6[i]
		}
		finalSeed = 0x64
	}

	copy(keyBuf[0x10:], dataBuf[:16])

	if ctx.unk != 0x1 {
		copy(keyBuf[:0xC], keyBuf[0x10:0x1C])
		binary.LittleEndian.PutUint32(keyBuf[0xC:0x10], uint32(ctx.unk-1))
	}

	// Replicate key across data buffer
	for i := 0x14; i < length+0x14; i += 0x10 {
		copy(dataBuf[i:i+0xC], keyBuf[0x10:0x1C])
		binary.LittleEndian.PutUint32(dataBuf[i+0xC:i+0x10], uint32(ctx.unk))
		ctx.unk++
	}

	copy(hashBuf, dataBuf[length+4:length+4+0x10])

	ce.ScrambleSD(dataBuf, length, finalSeed, 5, PSP_KIRK_CMD_DECRYPT)

	for i := 0; i < 0x10; i++ {
		dataBuf[i] ^= keyBuf[i]
	}

	copy(keyBuf[:16], hashBuf)
	for i := 0; i < length; i++ {
		data[i] ^= dataBuf[i]
	}

	return 0
}

// ========== User Functions ==========

func (ce *CryptoEngine) DecryptSavedata(inbuf []byte, size int, key []byte, mode int) []byte {
	sdEncMode := 0
	sdGenMode := 2
	ctx1 := &sdCtx1{}
	ctx2 := &sdCtx2{}

	alignedSize := ((size + 0xF) >> 4) << 4
	outbuf := make([]byte, alignedSize-0x10)
	dataBuf := make([]byte, alignedSize)
	copy(dataBuf, inbuf)

	nullKey := make([]byte, 0x10)
	if len(key) == 0 || bytes.Equal(key, nullKey) {
		sdEncMode = 1
	} else if mode == 1 || mode == 2 {
		sdEncMode = 3
	}

	ce.hleSdSetIndex(ctx2, sdEncMode)
	ce.hleSdCreateList(ctx1, sdEncMode, sdGenMode, dataBuf, key)
	ce.hleSdRemoveValue(ctx2, dataBuf, 0x10)
	copy(outbuf, dataBuf[0x10:alignedSize-0x10])
	ce.hleSdRemoveValue(ctx2, outbuf, alignedSize-0x10)
	ce.hleSdSetMember(ctx1, outbuf, alignedSize-0x10)

	return outbuf
}

func (ce *CryptoEngine) EncryptSavedata(inbuf []byte, size int, key []byte, mode int) []byte {
	sdEncMode := 0
	sdGenMode := 1
	ctx1 := &sdCtx1{}
	ctx2 := &sdCtx2{}

	alignedSize := ((size + 0xF) >> 4) << 4
	outbuf := make([]byte, alignedSize+0x10)
	dataBuf := make([]byte, alignedSize)
	copy(dataBuf, inbuf)

	nullKey := make([]byte, 0x10)
	if len(key) == 0 || bytes.Equal(key, nullKey) {
		sdEncMode = 1
	} else if mode == 1 || mode == 2 {
		sdEncMode = 3
	}

	ce.hleSdSetIndex(ctx2, sdEncMode)
	ce.hleSdCreateList(ctx1, sdEncMode, sdGenMode, outbuf, key)
	ce.hleSdRemoveValue(ctx2, outbuf, 0x10)
	ce.hleSdRemoveValue(ctx2, dataBuf, alignedSize)
	ce.hleSdSetMember(ctx1, dataBuf, alignedSize)
	copy(outbuf[0x10:0x10+alignedSize], dataBuf)

	return outbuf
}

func (ce *CryptoEngine) UpdateSavedataHashes(data []byte, dataSize int, mode int) []byte {
	ctx2 := &sdCtx2{}
	hash := make([]byte, 0x10)
	key := make([]byte, 0x10+0x14)
	savedataParams := make([]byte, 0x80)
	alignedSize := ((dataSize + 0xF) >> 4) << 4
	encMode := 4

	if mode == 1 || mode == 2 {
		encMode = 2
	}

	copy(hash, data[0xD:0xD+0x10])

	ce.hleSdSetIndex(ctx2, encMode)
	ce.hleSdRemoveValue(ctx2, data, alignedSize-0x10)
	ce.hleSdGetLastIndex(ctx2, hash, key)

	copy(savedataParams[0x20:0x30], hash)
	savedataParams[0] |= 0x01

	if encMode == 4 {
		savedataParams[0] |= 0x20
		ce.hleSdSetIndex(ctx2, 3)
		ce.hleSdRemoveValue(ctx2, data, alignedSize-0x10)
		ce.hleSdGetLastIndex(ctx2, hash, key)
		copy(savedataParams[0x70:0x80], hash)
	}

	ce.hleSdSetIndex(ctx2, 1)
	ce.hleSdRemoveValue(ctx2, data, alignedSize-0x10)
	ce.hleSdGetLastIndex(ctx2, hash, key)
	copy(savedataParams[0x10:0x20], hash)

	return savedataParams
}
