package base62

import (
	"crypto/rand"
	"math/big"
	"strings"
)

// Base62 character set: [0-9a-zA-Z] (62 characters total).
// Dipilih Base62 karena aman untuk URL (URL-safe), tidak mengandung karakter ambigu
// seperti '+', '/', atau '=' layaknya Base64 standard, sehingga tidak memerlukan url-encoding.
const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(charset))

// Encode mengonversi bilangan bulat positif (uint64) menjadi string Base62.
// Digunakan jika ingin mengonversi auto-increment database ID ke short code.
func Encode(num uint64) string {
	if num == 0 {
		return string(charset[0])
	}

	var sb strings.Builder
	for num > 0 {
		remainder := num % base
		sb.WriteByte(charset[remainder])
		num = num / base
	}

	// Balik urutan karakter (karena sisa pembagian pertama adalah digit paling belakang)
	runes := []rune(sb.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// GenerateRandom menghasilkan string Base62 acak dengan panjang tertentu
// menggunakan crypto/rand (kriptografis aman).
// Pendekatan ini mencegah ID enumeration attack dibandingkan sequential auto-increment.
func GenerateRandom(length int) (string, error) {
	bytes := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		bytes[i] = charset[num.Int64()]
	}

	return string(bytes), nil
}
