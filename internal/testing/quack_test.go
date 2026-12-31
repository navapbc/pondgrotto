package testing

import (
	"testing"
	"time"

	"github.com/navapbc/pondgrotto/pkg/quack"
	"go.uber.org/goleak"
)

func TestQuack(t *testing.T) {
	defer goleak.VerifyNone(t)
	cfg := quack.Config{
		Host:       "localhost",
		Token:      "token-must-pass-minimum-length-requirements-alwayts",
		Port:       9494,
		DisableSSL: true,
		Serve:      false,
	}
	for range 1 {
		q, err := quack.Open(cfg)
		if err != nil {
			t.Error(err)
			return
		}
		time.Sleep(100 * time.Millisecond)
		q.Close()
	}
}

func TestOpenClose(t *testing.T) {
	defer goleak.VerifyNone(t)
	cfg := quack.Config{
		Host:       "localhost",
		Token:      "token-must-pass-minimum-length-requirements-alwayts",
		Port:       9494,
		DisableSSL: true,
		Serve:      false,
	}
	for range 10 {
		q, err := quack.Open(cfg)
		if err != nil {
			t.Error(err)
			return
		}
		time.Sleep(100 * time.Millisecond)
		q.Close()
	}
}

func TestFastOpenClose(t *testing.T) {
	defer goleak.VerifyNone(t)
	cfg := quack.Config{
		Host:       "localhost",
		Token:      "token-must-pass-minimum-length-requirements-alwayts",
		Port:       9494,
		DisableSSL: true,
		Serve:      false,
	}
	for range 10 {
		q, err := quack.Open(cfg)
		if err != nil {
			t.Error(err)
			return
		}
		time.Sleep(1 * time.Millisecond)
		q.Close()
	}
}
