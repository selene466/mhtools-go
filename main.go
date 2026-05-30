/*  MHTools - MH Utilities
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

package main

import (
	"fmt"
	"os"
	"strconv"


	"mhtools/internal/mhtools/base"
	"mhtools/internal/mhtools/crypt"
	decodersPkg "mhtools/internal/mhtools/dec"
	encoders "mhtools/internal/mhtools/enc"
)

func main() {
	fmt.Println("mhtools v2.0 - MHP2G/MHFU/MHP3 utils")
	fmt.Println()

	args := os.Args[1:]
	if len(args) < 1 {
		printUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "--extract":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Decoder number missing. Aborting")
			os.Exit(1)
		}
		extract(args[1], args[2])
	case "--rebuild":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Encoder number missing. Aborting")
			os.Exit(1)
		}
		rebuild(args[1], args[2])
	case "--decrypt":
		crypt.NewDecrypter().Decrypt(args[1], args[1]+".dec")
	case "--encrypt":
		filename := base.GetFilename(args[1])
		crypt.NewEncrypter().Encrypt(args[1], filename+".enc")
	case "--dec-ext":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Decoder number missing. Aborting")
			os.Exit(1)
		}
		crypt.NewDecrypter().Decrypt(args[1], args[1]+".dec")
		os.Rename(args[1], args[1]+".tmp")
		os.Rename(args[1]+".dec", args[1])
		extract(args[1], args[2])
		os.Remove(args[1])
		os.Rename(args[1]+".tmp", args[1])
	case "--reb-enc":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Encoder number missing. Aborting")
			os.Exit(1)
		}
		rebuild(args[1], args[2])
		filename := base.GetFilename(args[1])
		crypt.NewEncrypter().Encrypt(filename+".bin.out", filename+".bin.enc")
		fmt.Println("Moving to " + filename + ".bin.enc")
		os.Remove(filename + ".bin.out")
	case "--gen-index":
		crypt.NewDecrypter().DecryptIndex(args[1], nil)
	case "--dec-all":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Output folder missing. Aborting")
			os.Exit(1)
		}
		crypt.NewDecrypter().DecryptWhole(args[1], args[2])
	case "--create-patch":
		pb := &base.PatchBuilder{}
		pb.Create(os.Args[1:])
	case "--encrypt-quest":
		qc := &crypt.QuestCypher{}
		qc.Encrypt(args[1])
	case "--decrypt-quest":
		qc := &crypt.QuestCypher{}
		qc.Decrypt(args[1])
	case "--extract-quests":
		qc := &crypt.QuestCypher{}
		qc.Extract(args[1])
	case "--update-sha1":
		qc := &crypt.QuestCypher{}
		qc.UpdateSHA1(args[1])
	case "--encrypt-save":
		crypt.NewSavedataCypher().Encrypt(args[1])
	case "--decrypt-save":
		crypt.NewSavedataCypher().Decrypt(args[1])
	case "--encrypt-kirk":
		kc := &crypt.KirkCypher{}
		kc.Encrypt(args[1])
	case "--decrypt-kirk":
		kc := &crypt.KirkCypher{}
		kc.Decrypt(args[1])
	default:
		fmt.Fprintf(os.Stderr, "Unknown parameter: %s\n", args[0])
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: mhtools --extract <path to xxxx.bin> <decoder number>")
	fmt.Fprintln(os.Stderr, "       mhtools --rebuild <path to project folder> <encoder number>")
	fmt.Fprintln(os.Stderr, "       mhtools --decrypt <path to xxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --encrypt <path to xxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --dec-ext <path to xxxx.bin> <decoder number>")
	fmt.Fprintln(os.Stderr, "       mhtools --reb-enc <path to project folder> <encoder number>")
	fmt.Fprintln(os.Stderr, "       mhtools --gen-index <data.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --dec-all <data.bin> <path to output folder>")
	fmt.Fprintln(os.Stderr, "       mhtools --create-patch <xxxx.bin.enc> [ ... <xxxx.bin.enc>] <output_file>")
	fmt.Fprintln(os.Stderr, "       mhtools --decrypt-quest <mxxxxx.mib>")
	fmt.Fprintln(os.Stderr, "       mhtools --encrypt-quest <mxxxxx.mib>")
	fmt.Fprintln(os.Stderr, "       mhtools --extract-quests <xxxxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --update-sha1 <mxxxxx.mib>")
	fmt.Fprintln(os.Stderr, "       mhtools --decrypt-save <xxxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --encrypt-save <xxxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --decrypt-kirk <xxxxx.bin>")
	fmt.Fprintln(os.Stderr, "       mhtools --encrypt-kirk <xxxxx.bin>")
}

func extract(filename, decoder string) {
	typ, err := strconv.Atoi(decoder)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid decoder number: %s\n", decoder)
		os.Exit(1)
	}
	var dcr base.Decoder
	switch typ {
	case 1:
		dcr = &decodersPkg.ExtractPluginA{}
	case 2:
		dcr = decodersPkg.NewExtractPluginB(0)
	case 4:
		dcr = decodersPkg.NewExtractPluginB(1)
	case 7:
		dcr = decodersPkg.NewExtractPluginB(2)
	case 3:
		dcr = &decodersPkg.ExtractPluginC{}
	case 5:
		dcr = &decodersPkg.ExtractPluginD{}
	case 6:
		dcr = &decodersPkg.ExtractPluginE{}
	default:
		fmt.Fprintf(os.Stderr, "Unknown decoder: %s\n", decoder)
		os.Exit(1)
	}
	dcr.Extract(filename)
}

func rebuild(filename, encoder string) {
	typ, err := strconv.Atoi(encoder)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid encoder number: %s\n", encoder)
		os.Exit(1)
	}
	if typ < 5 {
		str := checkFile(filename + "/filelist.txt")
		if str == "" {
			os.Exit(1)
		}
	}
	var enc base.Encoder
	switch typ {
	case 1:
		enc = &encoders.RebuildPluginA{}
	case 2:
		enc = encoders.NewRebuildPluginB(0)
	case 4, 7:
		enc = encoders.NewRebuildPluginB(typ)
	case 3:
		enc = &encoders.RebuildPluginC{}
	case 5:
		enc = &encoders.RebuildPluginD{}
	case 6:
		enc = &encoders.RebuildPluginE{}
	default:
		fmt.Fprintf(os.Stderr, "Unknown encoder: %s\n", encoder)
		os.Exit(1)
	}
	enc.Compile(filename)
}

func checkFile(filename string) string {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ""
	}
	defer f.Close()

	var firstLine string
	fmt.Fscanf(f, "%s", &firstLine)
	return firstLine
}
