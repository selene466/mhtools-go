/*  MHTools - MH decrypter utilities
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

import "fmt"

type DecryptUtils struct {
	DecryptTable []byte
	SeedKeyA     int64
	SeedKeyB     int64
	ModA         int64
	ModB         int64

	lowerOffset int64
	upperOffset int64
}

func (d *DecryptUtils) InitSeed(seed int64) {
	d.lowerOffset = seed & 0xFFFF
	d.upperOffset = (seed >> 16) & 0xFFFF
	if d.lowerOffset == 0 {
		d.lowerOffset = d.SeedKeyA
	}
	if d.upperOffset == 0 {
		d.upperOffset = d.SeedKeyB
	}
}

func (d *DecryptUtils) GetBeta() int64 {
	d.lowerOffset = (d.lowerOffset * d.SeedKeyA) % d.ModA
	d.upperOffset = (d.upperOffset * d.SeedKeyB) % d.ModB
	return d.lowerOffset + (d.upperOffset << 16)
}

func SetTableValue(table []byte, pos int, value int64) {
	table[pos] = byte(value)
	table[pos+1] = byte(value >> 8)
	table[pos+2] = byte(value >> 16)
	table[pos+3] = byte(value >> 24)
}

func GetTableValue(table []byte, pos int) int64 {
	return int64(table[pos]&0xFF) +
		int64(table[pos+1]&0xFF)<<8 +
		int64(table[pos+2]&0xFF)<<16 +
		int64(table[pos+3]&0xFF)<<24
}

func GetTableValueBuf(table []byte, buffer []byte) {
	buffer[0] = table[buffer[0]&0xFF]
	buffer[1] = table[buffer[1]&0xFF]
	buffer[2] = table[buffer[2]&0xFF]
	buffer[3] = table[buffer[3]&0xFF]
}

func SetTableData(table []byte, baseTable []byte, i int) {
	table[i] = baseTable[table[i]&0xFF]
	table[i+1] = baseTable[table[i+1]&0xFF]
	table[i+2] = baseTable[table[i+2]&0xFF]
	table[i+3] = baseTable[table[i+3]&0xFF]
}

var HexChars = "0123456789ABCDEF"

func GetHex(raw []byte) string {
	if raw == nil {
		return ""
	}
	var s string
	for _, b := range raw {
		s += string(HexChars[(b>>4)&0x0F]) + string(HexChars[b&0x0F]) + " "
	}
	return s
}

func (d *DecryptUtils) GetDecryptTable() []byte { return d.DecryptTable }

// Ensure these methods exist for interface compatibility
func (d *DecryptUtils) SetLowerOffset(v int64) { d.lowerOffset = v }
func (d *DecryptUtils) SetUpperOffset(v int64) { d.upperOffset = v }

func (d *DecryptUtils) PrintHex(raw []byte) {
	fmt.Println(GetHex(raw))
}
