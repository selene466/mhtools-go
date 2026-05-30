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
	"crypto/rand"
	"math/big"
)

// PSP ECDSA curve parameters (secp160r1-like)
var (
	p160, _  = new(big.Int).SetString("FFFFFFFFFFFFFFFF00000001FFFFFFFFFFFFFFFF", 16)
	n160, _  = new(big.Int).SetString("00FFFFFFFFFFFFFFFEFFFFB5AE3C523E63944F2127", 16)
	a160, _  = new(big.Int).SetString("FFFFFFFFFFFFFFFEFFFFFFFFFFFFFFFFFFFFFFFC", 16) // a = p - 3
	b160, _  = new(big.Int).SetString("A68BEDC33418029C1D3CE33B9A321FCCBB9E0F0B", 16)
	gx160, _ = new(big.Int).SetString("128EC456487FD8FDF64E2437BC0A1F6D5AFDE2C5", 16)
	gy160, _ = new(big.Int).SetString("958557EB1DB001260425524DBC379D5AC5F4ADF", 16)
)

type ECDSA struct{}

func NewECDSA() *ECDSA {
	return &ECDSA{}
}

// pspPoint represents a point on the PSP curve
type pspPoint struct {
	X, Y *big.Int
}

func newPoint(x, y *big.Int) *pspPoint {
	return &pspPoint{X: new(big.Int).Set(x), Y: new(big.Int).Set(y)}
}

// isOnCurve checks if a point is on the curve y² = x³ + ax + b (mod p)
func isOnCurve(x, y *big.Int) bool {
	if x == nil || y == nil {
		return false
	}
	// y² mod p
	y2 := new(big.Int).Mul(y, y)
	y2.Mod(y2, p160)

	// x³ + ax + b mod p
	x3 := new(big.Int).Mul(x, x)
	x3.Mod(x3, p160)
	x3.Mul(x3, x)
	x3.Mod(x3, p160)

	ax := new(big.Int).Mul(a160, x)
	ax.Mod(ax, p160)

	rhs := new(big.Int).Add(x3, ax)
	rhs.Add(rhs, b160)
	rhs.Mod(rhs, p160)

	return y2.Cmp(rhs) == 0
}

// pointAdd adds two points on the curve
func pointAdd(p1, p2 *pspPoint) *pspPoint {
	if p1.X == nil {
		return p2
	}
	if p2.X == nil {
		return p1
	}
	if p1.X.Cmp(p2.X) == 0 && p1.Y.Cmp(p2.Y) == 0 {
		return pointDouble(p1)
	}

	// slope = (y2 - y1) / (x2 - x1) mod p
	dy := new(big.Int).Sub(p2.Y, p1.Y)
	dx := new(big.Int).Sub(p2.X, p1.X)
	dx.Mod(dx, p160)
	inv := new(big.Int).ModInverse(dx, p160)
	slope := new(big.Int).Mul(dy, inv)
	slope.Mod(slope, p160)

	// x3 = slope² - x1 - x2 mod p
	x3 := new(big.Int).Mul(slope, slope)
	x3.Mod(x3, p160)
	x3.Sub(x3, p1.X)
	x3.Sub(x3, p2.X)
	x3.Mod(x3, p160)

	// y3 = slope * (x1 - x3) - y1 mod p
	y3 := new(big.Int).Sub(p1.X, x3)
	y3.Mul(slope, y3)
	y3.Sub(y3, p1.Y)
	y3.Mod(y3, p160)

	return &pspPoint{X: x3, Y: y3}
}

// pointDouble doubles a point on the curve
func pointDouble(p *pspPoint) *pspPoint {
	if p.X == nil {
		return p
	}

	// slope = (3 * x1² + a) / (2 * y1) mod p
	x2 := new(big.Int).Mul(p.X, p.X)
	x2.Mod(x2, p160)
	num := new(big.Int).Mul(big.NewInt(3), x2)
	num.Add(num, a160)
	num.Mod(num, p160)

	den := new(big.Int).Mul(big.NewInt(2), p.Y)
	den.Mod(den, p160)
	inv := new(big.Int).ModInverse(den, p160)

	slope := new(big.Int).Mul(num, inv)
	slope.Mod(slope, p160)

	// x3 = slope² - 2*x1 mod p
	x3 := new(big.Int).Mul(slope, slope)
	x3.Mod(x3, p160)
	x3.Sub(x3, p.X)
	x3.Sub(x3, p.X)
	x3.Mod(x3, p160)

	// y3 = slope * (x1 - x3) - y1 mod p
	y3 := new(big.Int).Sub(p.X, x3)
	y3.Mul(slope, y3)
	y3.Sub(y3, p.Y)
	y3.Mod(y3, p160)

	return &pspPoint{X: x3, Y: y3}
}

// scalarMult performs k * P on the curve
func scalarMult(k *big.Int, p *pspPoint) *pspPoint {
	if p.X == nil || k.Sign() == 0 {
		return &pspPoint{X: nil, Y: nil}
	}
	result := &pspPoint{X: nil, Y: nil}
	kBytes := k.Bytes()
	for _, b := range kBytes {
		for bit := 7; bit >= 0; bit-- {
			result = pointDouble(result)
			if b&(1<<bit) != 0 {
				result = pointAdd(result, p)
			}
		}
	}
	return result
}

// scalarBaseMult performs k * G on the curve
func scalarBaseMult(k *big.Int) *pspPoint {
	g := &pspPoint{X: gx160, Y: gy160}
	return scalarMult(k, g)
}

// GenerateKeyPair generates a private/public key pair
func (e *ECDSA) GenerateKeyPair() ([]byte, []byte, error) {
	// Generate random private key
	k, err := rand.Int(rand.Reader, n160)
	if err != nil {
		return nil, nil, err
	}
	if k.Sign() == 0 {
		k.SetInt64(1)
	}

	privBytes := make([]byte, 20)
	k.FillBytes(privBytes)

	// Compute public key = k * G
	pubPoint := scalarBaseMult(k)
	pubBytes := make([]byte, 41)
	pubBytes[0] = 0x04
	pubPoint.X.FillBytes(pubBytes[1:21])
	pubPoint.Y.FillBytes(pubBytes[21:41])

	return privBytes, pubBytes, nil
}

// MultiplyPublicKey multiplies a public key by a private key scalar
func (e *ECDSA) MultiplyPublicKey(pub, priv []byte) ([]byte, error) {
	x := new(big.Int).SetBytes(pub[1:21])
	y := new(big.Int).SetBytes(pub[21:41])
	k := new(big.Int).SetBytes(priv)

	p := &pspPoint{X: x, Y: y}
	result := scalarMult(k, p)

	out := make([]byte, 41)
	out[0] = 0x04
	result.X.FillBytes(out[1:21])
	result.Y.FillBytes(out[21:41])
	return out, nil
}

// GetPrivateKey generates and returns a private key
func (e *ECDSA) GetPrivateKey() []byte {
	priv, _, _ := e.GenerateKeyPair()
	return priv
}

// GetPublicKey generates and returns a public key
func (e *ECDSA) GetPublicKey() []byte {
	_, pub, _ := e.GenerateKeyPair()
	return pub
}
