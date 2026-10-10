package ids

import (
	"crypto/rand"
	"math/big"
	"strings"
	"fmt"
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

func Code() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}