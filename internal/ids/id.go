package ids

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"


func New(prefix string) (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(alphabet))) 

	for i := 0; i < 6; i++ {
		n, err := rand.Int(rand.Reader, max) 
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()]) 
	}

	return prefix + "-" + b.String(), nil
}