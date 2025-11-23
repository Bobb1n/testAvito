package service

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"math/rand"
	"sync"

	"testAvito/internal/domain/models"
)

var (
	globalRand *rand.Rand
	randMutex  sync.Mutex
)

func init() {
	globalRand = newRand()
}

func newRand() *rand.Rand {
	var b [8]byte
	_, _ = cryptorand.Read(b[:])
	u64 := binary.LittleEndian.Uint64(b[:])
	u64 = u64 & 0x7FFFFFFFFFFFFFFF
	seed := int64(u64)                    //nolint:gosec // value is masked to fit int64 range, overflow is safe
	return rand.New(rand.NewSource(seed)) //nolint:gosec // non-cryptographic randomness for user selection is acceptable
}

func GetRandomInt(n int) int {
	if n <= 0 {
		return 0
	}
	randMutex.Lock()
	defer randMutex.Unlock()
	return globalRand.Intn(n)
}

func ShuffleUsers(users []*models.User) {
	randMutex.Lock()
	defer randMutex.Unlock()
	globalRand.Shuffle(len(users), func(i, j int) {
		users[i], users[j] = users[j], users[i]
	})
}
