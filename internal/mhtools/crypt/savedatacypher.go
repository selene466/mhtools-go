/*  MHTools - MH savedata decrypter/encrypter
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
	"fmt"
	"io"
	"os"

	"mhtools/internal/mhtools/keys"
)

type SavedataCypher struct {
	DecryptUtils
}

func NewSavedataCypher() *SavedataCypher {
	return &SavedataCypher{
		DecryptUtils: DecryptUtils{
			DecryptTable: keys.SavedataDecrypterTable[:],
			SeedKeyA:     keys.SavedataSeedA,
			SeedKeyB:     keys.SavedataSeedB,
			ModA:         keys.SavedataModA,
			ModB:         keys.SavedataModB,
		},
	}
}

func (s *SavedataCypher) Decrypt(file string) {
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

	fmt.Println("Decrypting savedata")
	s.decryptBuffer(byteBt)
	fd.Seek(0, io.SeekStart)
	fd.Write(byteBt)
	fmt.Println("Finished")
}

func (s *SavedataCypher) decryptBuffer(buffer []byte) {
	length := len(buffer) - 4
	seed := make([]byte, 4)
	copy(seed, buffer[length:length+4])
	GetTableValueBuf(s.DecryptTable, seed)
	GetTableValueBuf(s.DecryptTable, seed)
	alpha := GetTableValue(seed, 0)
	s.InitSeed(alpha)
	for i := 0; i < length; i += 4 {
		SetTableData(buffer, s.DecryptTable, i)
		alpha = GetTableValue(buffer, i)
		beta := s.GetBeta()
		gamma := alpha ^ beta
		SetTableValue(buffer, i, gamma)
		SetTableData(buffer, s.DecryptTable, i)
	}
	copy(buffer[length:length+4], seed)
}

func (s *SavedataCypher) Encrypt(file string) {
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

	fmt.Print("Updating ")
	s.updateSHA1(byteBt)
	fmt.Println("Encrypting savedata")
	s.encryptBuffer(byteBt)
	fd.Seek(0, io.SeekStart)
	fd.Write(byteBt)
	fmt.Println("Finished")
}

func (s *SavedataCypher) updateSHA1(buf []byte) {
	replace := make([]byte, 20)
	copy(replace, buf[len(buf)-36:len(buf)-16])
	copy(buf[len(buf)-36:len(buf)-16], []byte(keys.SavedataSHA1Key))
	length := len(buf) - 16
	buffer := make([]byte, length)
	copy(buffer, buf[:length])
	md := sha1.New()
	md.Write(buffer)
	digest := md.Sum(nil)
	copy(buf[len(buf)-36:len(buf)-16], replace)
	fmt.Printf("SHA-1: %s\n", GetHex(digest))
	copy(buf[len(buf)-24:len(buf)-4], digest)
}

func (s *SavedataCypher) encryptBuffer(buffer []byte) {
	encryptTable := make([]byte, 256)
	for i := 0; i < 256; i++ {
		encryptTable[s.DecryptTable[i]&0xFF] = byte(i)
	}
	length := len(buffer) - 4
	seed := make([]byte, 4)
	copy(seed, buffer[length:length+4])
	alpha := GetTableValue(seed, 0)
	s.InitSeed(alpha)
	for i := 0; i < length; i += 4 {
		SetTableData(buffer, encryptTable, i)
		gamma := GetTableValue(buffer, i)
		beta := s.GetBeta()
		alpha = beta ^ gamma
		SetTableValue(buffer, i, alpha)
		SetTableData(buffer, encryptTable, i)
	}
	GetTableValueBuf(encryptTable, seed)
	GetTableValueBuf(encryptTable, seed)
	copy(buffer[length:length+4], seed)
}
