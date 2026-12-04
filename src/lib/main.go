package lib

import (
	"crypto/rand"
	"errors"
	"math/big"
)

const (
	// Alphabet is the Base62 character set used for short codes.
	Alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// ShortCodeLength is the default length of a generated short code.
	ShortCodeLength = 7
)

var (
	base        = big.NewInt(int64(len(Alphabet)))
	alphabetLen = len(Alphabet)
)

// EncodeBase62 encodes a non-negative integer into a Base62 string using Alphabet.
func EncodeBase62(n uint64) string {
	if n == 0 {
		return string(Alphabet[0])
	}
	buf := make([]byte, 0, 11)
	for n > 0 {
		buf = append(buf, Alphabet[n%uint64(alphabetLen)])
		n /= uint64(alphabetLen)
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}

// DecodeBase62 decodes a Base62 string back into an integer.
func DecodeBase62(s string) (uint64, error) {
	if s == "" {
		return 0, errors.New("lib: empty base62 string")
	}
	var n uint64
	for _, c := range s {
		idx := indexOf(byte(c))
		if idx < 0 {
			return 0, errors.New("lib: invalid base62 character")
		}
		n = n*uint64(alphabetLen) + uint64(idx)
	}
	return n, nil
}

// GenerateShortCode returns a cryptographically secure random short code
// of the default length.
func GenerateShortCode() (string, error) {
	return GenerateShortCodeN(ShortCodeLength)
}

// GenerateShortCodeN returns a cryptographically secure random short code
// of the given length using the Base62 alphabet.
func GenerateShortCodeN(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("lib: short code length must be positive")
	}
	buf := make([]byte, length)
	for i := range buf {
		idx, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", err
		}
		buf[i] = Alphabet[idx.Int64()]
	}
	return string(buf), nil
}

func indexOf(c byte) int {
	for i := 0; i < alphabetLen; i++ {
		if Alphabet[i] == c {
			return i
		}
	}
	return -1
}
