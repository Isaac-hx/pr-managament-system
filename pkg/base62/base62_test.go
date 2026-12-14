package base62_test

import (
	"pr-management-system/pkg/base62"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		input    uint64
		expected string
	}{
		{input: 0, expected: "0"},
		{input: 1, expected: "1"},
		{input: 61, expected: "Z"},
		{input: 62, expected: "10"},
		{input: 1000, expected: "g8"},
	}

	for _, tt := range tests {
		result := base62.Encode(tt.input)
		assert.Equal(t, tt.expected, result)
	}
}

func TestGenerateRandom(t *testing.T) {
	lengths := []int{5, 7, 10}

	for _, l := range lengths {
		code, err := base62.GenerateRandom(l)
		assert.NoError(t, err)
		assert.Len(t, code, l)
	}

	// Pastikan 2 kali generate berurutan menghasilkan kode unik
	c1, _ := base62.GenerateRandom(7)
	c2, _ := base62.GenerateRandom(7)
	assert.NotEqual(t, c1, c2)
}
