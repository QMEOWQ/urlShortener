package shortcode

import (
	"math/rand"

	"github.com/QMEOWQ/urlShortener/config"
)

// GenerateShortCode() string

type ShortCode struct {
	length int
}

const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func NewShortCode(cfg config.ShortCodeConfig) *ShortCode {
	return &ShortCode{
		length: cfg.Length,
	}
}

func (s *ShortCode) GenerateShortCode() string {
	length := len(chars)
	result := make([]byte, s.length)

	for i := 0; i < s.length; i++ {
		result[i] = chars[rand.Intn(length)]
	}

	return string(result)
}
