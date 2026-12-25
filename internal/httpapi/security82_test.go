package httpapi

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestTOTPClockSkew82(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"
	now := time.Unix(30*1000000+5, 0)
	for _, offset := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		code, err := totp.GenerateCode(secret, now.Add(offset))
		if err != nil {
			t.Fatal(err)
		}
		if !codeOK(secret, code, now) {
			t.Fatalf("kode offset %v ditolak", offset)
		}
	}
	for _, offset := range []time.Duration{-60 * time.Second, 60 * time.Second} {
		code, err := totp.GenerateCode(secret, now.Add(offset))
		if err != nil {
			t.Fatal(err)
		}
		current, _ := totp.GenerateCode(secret, now)
		if code != current && codeOK(secret, code, now) {
			t.Fatalf("kode offset %v diterima", offset)
		}
	}
	for _, offset := range []int64{-1, 0, 1} {
		code, err := totp.GenerateCode(secret, now.Add(time.Duration(offset)*30*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		counter, ok := codeCounter(secret, code, now)
		if !ok || counter != now.Unix()/30+offset {
			t.Fatalf("counter offset %d = %d,%v", offset, counter, ok)
		}
	}
	if codeOK(secret, "000000", now) {
		if current, _ := totp.GenerateCode(secret, now); current != "000000" {
			t.Fatal("kode salah diterima")
		}
	}
}
