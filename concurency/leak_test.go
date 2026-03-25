package concurency

import (
	"testing"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestLeakyFunc(t *testing.T) {
	leakyFunc()
}

func TestLeakyChannels(t *testing.T) {
	leakyChannles()
}
