/*  MHTools - MH quest decrypter/encrypter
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

package crypt

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/keys"
)

type QuestCypher struct {
	keyVarTable [4]int16
}

const (
	questSize    = 24592
	questLast    = 2496
)

func (q *QuestCypher) Decrypt(filein string) bool {
	fd, err := os.Open(filein)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer fd.Close()

	info, err := fd.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	byteBt := make([]byte, info.Size())
	_, err = io.ReadFull(fd, byteBt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	shortBt := make([]int16, len(byteBt)/2)
	for i := range shortBt {
		shortBt[i] = int16(binary.LittleEndian.Uint16(byteBt[i*2:]))
	}

	fmt.Println("Decrypting quest file")
	length := q.decryptQuest(shortBt)

	for i := range shortBt {
		binary.LittleEndian.PutUint16(byteBt[i*2:], uint16(shortBt[i]))
	}

	out, err := os.Create(filein + ".dec")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer out.Close()
	out.Write(byteBt[:length])
	fmt.Println("finished.")
	return true
}

func (q *QuestCypher) Encrypt(filein string) bool {
	fd, err := os.Open(filein)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer fd.Close()

	info, err := fd.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	byteBt := make([]byte, info.Size())
	_, err = io.ReadFull(fd, byteBt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	fmt.Println("Updating sha1 hash")
	q.updateSHA1Bytes(byteBt)

	shortBt := make([]int16, len(byteBt)/2)
	for i := range shortBt {
		shortBt[i] = int16(binary.LittleEndian.Uint16(byteBt[i*2:]))
	}

	fmt.Println("Encrypting quest file")
	q.encryptQuest(shortBt)

	for i := range shortBt {
		binary.LittleEndian.PutUint16(byteBt[i*2:], uint16(shortBt[i]))
	}

	out, err := os.Create(filein + ".enc")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer out.Close()
	out.Write(byteBt)
	fmt.Println("Finished")
	return true
}

func (q *QuestCypher) Extract(filein string) bool {
	fd, err := os.Open(filein)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer fd.Close()

	info, err := fd.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	if info.Size() != questSize*100+questLast {
		fmt.Fprintln(os.Stderr, "Invalid file size")
		return false
	}

	filename := base.GetFilename(filein)
	directory := base.StripExtension(filename)
	os.Mkdir(directory, 0755)

	byteBt := make([]byte, info.Size())
	_, err = io.ReadFull(fd, byteBt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}

	for i := 0; i < 100; i++ {
		mib := string(byteBt[(i+1)*questSize-16 : (i+1)*questSize])

		shortBt := make([]int16, questSize/2)
		for j := range shortBt {
			shortBt[j] = int16(binary.LittleEndian.Uint16(byteBt[i*questSize+j*2:]))
		}

		length := q.decryptQuest(shortBt)
		if length > 0 {
			fmt.Printf("Decrypted quest #%d: %s\n", i, mib)
			for j := range shortBt {
				binary.LittleEndian.PutUint16(byteBt[i*questSize+j*2:], uint16(shortBt[j]))
			}
			outname := fmt.Sprintf("%s/%s", directory, mib)
			out, err := os.Create(outname)
			if err == nil {
				out.Write(byteBt[i*questSize : i*questSize+length])
				out.Close()
			}
		} else {
			fmt.Printf("The quest #%d is empty\n", i)
		}
	}

	fmt.Println("Writting enddata.bin")
	outname := fmt.Sprintf("%s/enddata.bin", directory)
	out, err := os.Create(outname)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return false
	}
	defer out.Close()
	out.Write(byteBt[100*questSize : 100*questSize+questLast])
	return true
}

func (q *QuestCypher) decryptQuest(pData []int16) int {
	// check if empty
	allZero := true
	for i := 0; i < 8 && i < len(pData); i++ {
		if pData[i] != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		return 0
	}

	q.calcKey(pData)
	for i := 8; i < len(pData)*2; i += 2 {
		idx := i >> 1
		key := q.getXorKey(idx & 0x03)
		pData[idx] ^= int16(key & 0xFFFF)
	}
	return int(pData[4]) + (int(pData[5]) << 16) + 0x20
}

func (q *QuestCypher) encryptQuest(pData []int16) {
	q.decryptQuest(pData)
}

func (q *QuestCypher) calcKey(pData []int16) {
	for i := 0; i < 4 && i < len(pData); i++ {
		q.keyVarTable[i] = pData[i]
		if q.keyVarTable[i] == 0 {
			q.keyVarTable[i] = int16(keys.QuestSeed0[i] & 0xFFFF)
		}
	}
}

func (q *QuestCypher) getXorKey(pos int) int {
	key := int(int32(q.keyVarTable[pos])&0xFFFF) * int(keys.QuestSeed0[pos]&0xFFFF) % int(keys.QuestSeed1[pos]&0xFFFF)
	q.keyVarTable[pos] = int16(key & 0xFFFF)
	return key
}

func (q *QuestCypher) UpdateSHA1(file string) {
	fd, err := os.OpenFile(file, os.O_RDWR, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer fd.Close()

	info, err := fd.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	byteBt := make([]byte, info.Size())
	_, err = io.ReadFull(fd, byteBt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	fmt.Println("Updating sha1 hash")
	q.updateSHA1Bytes(byteBt)
	fd.Seek(0, io.SeekStart)
	fd.Write(byteBt)
	fmt.Println("Finished")
}

func (q *QuestCypher) updateSHA1Bytes(buf []byte) {
	length := (int(buf[8+3]) << 24) | (int(buf[8+2]) << 16) | (int(buf[8+1]) << 8) | int(buf[8+0])
	length += len(keys.QuestSHA1Key)
	buffer := make([]byte, length)
	copy(buffer, buf[0x20:0x20+length-len(keys.QuestSHA1Key)])
	copy(buffer[length-len(keys.QuestSHA1Key):], []byte(keys.QuestSHA1Key))
	md := sha1.New()
	md.Write(buffer)
	digest := md.Sum(nil)
	copy(buf[12:12+20], digest)
}
