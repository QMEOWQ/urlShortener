package randnum

import (
	"math/rand"

	"github.com/QMEOWQ/urlShortener/config"
)

type RandNum struct {
	length int
}

func NewRandNum(cfg config.RandNumConfig) *RandNum {
	return &RandNum{
		length: cfg.Length,
	}
}

const nums = "0123456789"

func (r *RandNum) Generate() string {
	res := make([]byte, r.length)

	length := len(nums)

	for i := range res {
		res[i] = nums[rand.Intn(length)]
	}

	return string(res)
}
