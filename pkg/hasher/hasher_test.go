package hasher

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	tests := []string{"abc", "sdfasd", "213asdas", "csdaca", "0342342"}

	myhasher := NewPasswordHash()

	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			hash, err := myhasher.HashPassword(tt)
			if err != nil {
				t.Error(err)
			}

			if !myhasher.ComparePassword(hash, tt) {
				t.Error("Passwords do not match, must return true")
			}
		})
	}
}
