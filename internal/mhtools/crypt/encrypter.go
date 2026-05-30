/*  MHTools - MH data.bin/xxxx.bin decrypter
    Copyright (C) 2008-2011 Codestation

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
	"fmt"
	"os"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/keys"
)

type Encrypter struct {
	DecryptUtils
	EncryptTable []byte
}

func NewEncrypter() *Encrypter {
	e := &Encrypter{
		DecryptUtils: DecryptUtils{
			DecryptTable: keys.DecrypterTable[:],
			SeedKeyA:     keys.DataSeedA,
			SeedKeyB:     keys.DataSeedB,
			ModA:         keys.DataModA,
			ModB:         keys.DataModB,
		},
	}
	e.EncryptTable = make([]byte, 256)
	for i := 0; i < 256; i++ {
		e.EncryptTable[e.DecryptTable[i]&0xFF] = byte(i)
	}
	return e
}

func (e *Encrypter) Encrypt(in, out string) {
	filein, err := os.Open(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer filein.Close()

	fileout, err := os.Create(out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer fileout.Close()

	fileNumber, err := base.ExtractNumber(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting number: %v\n", err)
		return
	}

	info, err := filein.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	fileLen := info.Size()
	if fileLen%4 > 0 {
		fileLen += 4 - (fileLen % 4)
		fmt.Printf("The file isn't 4-byte aligned, using %d bytes as file size\n", fileLen)
	}

	offset1, err := base.GetOffset(fileNumber + 1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting offset: %v\n", err)
		return
	}
	offset0, err := base.GetOffset(fileNumber)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting offset: %v\n", err)
		return
	}

	tableLen := (int64(offset1) << 11) - (int64(offset0) << 11)
	filler := int(tableLen - fileLen)
	if fileLen < tableLen {
		fmt.Printf("Adding %d bytes of filler at the end\n", filler)
	} else if fileLen > tableLen {
		fmt.Fprintf(os.Stderr, "%s filesize is greater than the stored table by %d bytes, aborting\n",
			in, fileLen-tableLen)
		os.Exit(1)
	}

	e.InitSeed(int64(offset0))
	buffer := make([]byte, 4)
	fmt.Printf("Encrypting %s\n", in)
	for {
		_, err := filein.Read(buffer)
		if err != nil {
			break
		}
		gamma := GetTableValue(buffer, 0)
		beta := e.GetBeta()
		alpha := beta ^ gamma
		SetTableValue(buffer, 0, alpha)
		GetTableValueBuf(e.EncryptTable, buffer)
		fileout.Write(buffer)
	}

	if filler > 0 {
		fillerArr := make([]byte, filler)
		fileout.Write(fillerArr)
	}
	fmt.Println("Finished!")
}
