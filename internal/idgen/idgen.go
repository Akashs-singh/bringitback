// Package idgen generates the public-facing tag IDs printed on physical
// QR tags. These are deliberately NOT sequential database IDs — see
// ../../SECURITY.md — because a predictable ID would let someone enumerate
// every tag in the system by walking /tag/1, /tag/2, /tag/3...
package idgen

import (
	"crypto/rand"
	"math/big"
)

// alphabet excludes visually ambiguous characters (0/O, 1/I/l) since tag
// IDs may be read off a physical tag or typed in by hand as a fallback
// when a QR code won't scan.
const alphabet = "23456789abcdefghjkmnpqrstuvwxyz"

// Length gives ~ 32^14 possible IDs (well over 2^70), making brute-force
// enumeration infeasible even at high request volume, especially combined
// with rate limiting on the public tag endpoints.
const Length = 14

// NewTagID returns a new cryptographically random, URL-safe tag ID.
func NewTagID() (string, error) {
	b := make([]byte, Length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}
