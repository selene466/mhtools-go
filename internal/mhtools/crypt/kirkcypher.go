/*  MHTools - KIRK savedata decrypter/encrypter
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
	"fmt"
	"io"
	"os"

	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/jpcsp/crypto"
	"mhtools/internal/mhtools/keys"
)

type KirkCypher struct{}

func (k *KirkCypher) Decrypt(file string) {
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

	fmt.Printf("Decrypting savedata (KIRK engine): %d bytes\n", len(byteBt))
	fmt.Printf("Gamekey: %s\n", base.GetHex(keys.GameKey[:]))

	ce := crypto.NewCryptoEngine()
	out := ce.DecryptSavedata(byteBt, len(byteBt), keys.GameKey[:], 0)
	fd.Seek(0, io.SeekStart)
	fd.Write(out)
	fd.Truncate(int64(len(out)))
	fmt.Printf("Finished (%d bytes)\n", len(out))
}

func (k *KirkCypher) Encrypt(file string) {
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

	fmt.Printf("Encrypting savedata (KIRK engine): %d bytes\n", len(byteBt))
	fmt.Printf("Gamekey: %s\n", base.GetHex(keys.GameKey[:]))

	ce := crypto.NewCryptoEngine()
	out := ce.EncryptSavedata(byteBt, len(byteBt), keys.GameKey[:], 0)
	fd.Seek(0, io.SeekStart)
	fd.Write(out)
	fd.Truncate(int64(len(out)))
	fmt.Printf("Finished (%d bytes)\n", len(out))

	hash := ce.UpdateSavedataHashes(out, len(out), 0)
	hashfd, err := os.Create("hash.bin")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	defer hashfd.Close()
	hashfd.Write(hash)
	fmt.Println("Hash saved to hash.bin")
}
