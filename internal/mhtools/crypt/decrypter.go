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
	"bytes"
	"fmt"
	"io"
	"os"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/keys"
)

type Decrypter struct {
	DecryptUtils
}

func NewDecrypter() *Decrypter {
	return &Decrypter{
		DecryptUtils: DecryptUtils{
			DecryptTable: keys.DecrypterTable[:],
			SeedKeyA:     keys.DataSeedA,
			SeedKeyB:     keys.DataSeedB,
			ModA:         keys.DataModA,
			ModB:         keys.DataModB,
		},
	}
}

var (
	pngMagic  = []byte{0x89, 0x50, 0x4e, 0x47}
	gifMagic  = []byte{0x47, 0x49, 0x46, 0x38}
	tmhMagic  = []byte{0x2e, 0x54, 0x4d, 0x48}
	gimMagic  = []byte{0x4d, 0x49, 0x47, 0x2e}
	mwoMagic  = []byte{0x4d, 0x57, 0x6f, 0x33}
	headMagic = []byte{0x48, 0x65, 0x61, 0x64}
	dbstMagic = []byte{0x64, 0x62, 0x73, 0x54}
	wavMagic  = []byte{0x52, 0x49, 0x46, 0x46}
)

func (d *Decrypter) identifyFile(buffer []byte, size int) string {
	if size < 4 {
		return "bin"
	}
	switch {
	case bytes.Equal(buffer[:4], pngMagic):
		return "png"
	case bytes.Equal(buffer[:4], gifMagic):
		return "gif"
	case bytes.Equal(buffer[:4], tmhMagic):
		return "tmh"
	case bytes.Equal(buffer[:4], gimMagic):
		return "gim"
	case bytes.Equal(buffer[:4], mwoMagic):
		return "mwo"
	case bytes.Equal(buffer[:4], headMagic):
		return "head"
	case bytes.Equal(buffer[:4], dbstMagic):
		return "dbst"
	case bytes.Equal(buffer[:4], wavMagic):
		return "wav"
	}
	if size >= 8 {
		b0 := buffer[0]
		b4 := buffer[4]
		if (b0 == 0x03 && b4 == 0x00) ||
			(b0 == 0x03 && b4 == 0x20) ||
			(b0 == 0x04 && b4 == 0x30) ||
			(b0 == 0x06 && b4 == 0x40) ||
			(b0 == 0x07 && b4 == 0x40) ||
			(b0 == 0x08 && b4 == 0x50) ||
			(b0 == 0x0C && b4 == 0x70) ||
			(b0 == 0x0D && b4 == 0x70) ||
			(b0 == 0x0E && b4 == 0x80) ||
			(b0 == 0x0F && b4 == 0x80) ||
			(b0 == 0x10 && b4 == 0x90) ||
			(b0 == 0x28 && b4 == 0x50) {
			return "pak"
		}
	}
	return "bin"
}

func (d *Decrypter) decryptInternal(filein *os.File, pos int64, size int64, out string, single bool) {
	if !single {
		filein.Seek(pos<<11, io.SeekStart)
	}
	var fileout *os.File
	buffer := make([]byte, 1024)
	d.InitSeed(pos)
	createFile := true
	for size > 0 {
		read, err := filein.Read(buffer)
		if err != nil && read == 0 {
			break
		}
		if read > 0 {
			size -= int64(read)
			for i := 0; i < read; i += 4 {
				SetTableData(buffer, d.DecryptTable, i)
				alpha := GetTableValue(buffer, i)
				beta := d.GetBeta()
				gamma := alpha ^ beta
				SetTableValue(buffer, i, gamma)
			}
			if createFile {
				ext := d.identifyFile(buffer, read)
				fileout, err = os.Create(out + "." + ext)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error creating file: %v\n", err)
					return
				}
				createFile = false
			}
			fileout.Write(buffer[:read])
		}
	}
	if createFile {
		var err error
		fileout, err = os.Create(out + ".bin")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating file: %v\n", err)
			return
		}
		createFile = false
	}
	if fileout != nil {
		fileout.Close()
	}
	fmt.Println("Finished!")
}

func (d *Decrypter) Decrypt(in, out string) {
	filein, err := os.Open(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer filein.Close()

	info, err := filein.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	fileNum, err := base.ExtractNumber(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting number: %v\n", err)
		return
	}

	offset, err := base.GetOffset(fileNum)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting offset: %v\n", err)
		return
	}

	fmt.Printf("Decrypting %s ... ", out)
	d.decryptInternal(filein, int64(offset), info.Size(), out, true)
}

func (d *Decrypter) DecryptIndex(in string, indexBuffer *bytes.Buffer) {
	filein, err := os.Open(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer filein.Close()

	fileout, err := os.Create("index.bin")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating index.bin: %v\n", err)
		return
	}
	defer fileout.Close()

	buffer := make([]byte, 4)
	fmt.Println("Decrypting index...")
	d.InitSeed(0)
	tableEnd := false
	endFlag := false
	i := 0
	for !tableEnd {
		_, err := filein.Read(buffer)
		if err != nil {
			break
		}
		GetTableValueBuf(d.DecryptTable, buffer)
		beta := d.GetBeta()
		alpha := GetTableValue(buffer, 0)
		gamma := alpha ^ beta

		if gamma > 0xFF {
			endFlag = true
		} else if endFlag {
			tableEnd = true
			continue
		}
		SetTableValue(buffer, 0, gamma)
		fileout.Write(buffer)
		if indexBuffer != nil {
			indexBuffer.Write(buffer)
		}
		i += 4
	}
	fmt.Printf("Index size: %d bytes\n", i)
	fmt.Printf("File count: %d\n", i/4)
}

func (d *Decrypter) DecryptWhole(in, out string) {
	indexBuffer := &bytes.Buffer{}
	d.DecryptIndex(in, indexBuffer)
	filein, err := os.Open(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer filein.Close()

	indexTable := indexBuffer.Bytes()
	filesCount := len(indexTable) / 4
	os.Mkdir(out, 0755)
	createSubdirectory := true
	lastSubdirectory := 0
	var lastOffset int64 = 0
	for i := 0; i < filesCount; i++ {
		if createSubdirectory {
			lastSubdirectory = i / 1000
			os.Mkdir(fmt.Sprintf("%s/0%d", out, lastSubdirectory), 0755)
			createSubdirectory = false
		} else {
			if lastSubdirectory < i/1000 {
				createSubdirectory = true
			}
		}
		offset := lastOffset
		lastOffset = GetTableValue(indexTable, i*4)
		fileLength := (GetTableValue(indexTable, i*4) - offset) << 11
		fileout := fmt.Sprintf("%s/0%d/%04d", out, lastSubdirectory, i)
		fmt.Printf("Decrypting %s (%d bytes/offset: %d) ... ", fileout, fileLength, offset<<11)
		d.decryptInternal(filein, offset, fileLength, fileout, false)
	}
}
