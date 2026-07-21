package block

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var Difficulty = 4

type MiningResult struct {
	Block    Block
	Attempts int
	Duration time.Duration
}

func MineBlock(blk Block) MiningResult {
	return MineBlockWithDifficulty(blk, Difficulty)
}

func MineBlockWithDifficulty(blk Block, difficulty int) MiningResult {
	start := time.Now()
	blk.Difficulty = difficulty

	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}

	type found struct {
		nonce int
		hash  string
	}

	resultCh := make(chan found, 1)
	stop := make(chan struct{})
	var once sync.Once
	var attempts int64
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(startNonce int) {
			defer wg.Done()
			candidate := blk
			nonce := startNonce

			for {
				select {
				case <-stop:
					return
				default:
				}

				candidate.Nonce = nonce
				hash := CalculateHash(candidate)
				atomic.AddInt64(&attempts, 1)

				if IsValidHashAtDifficulty(hash, difficulty) {
					once.Do(func() {
						resultCh <- found{nonce: nonce, hash: hash}
						close(stop)
					})
					return
				}

				nonce += numWorkers
			}
		}(w)
	}

	r := <-resultCh
	wg.Wait()

	blk.Nonce = r.nonce
	blk.Hash = r.hash

	return MiningResult{
		Block:    blk,
		Attempts: int(atomic.LoadInt64(&attempts)),
		Duration: time.Since(start),
	}
}

func IsValidHash(hash string) bool {
	return IsValidHashAtDifficulty(hash, Difficulty)
}

func IsValidHashAtDifficulty(hash string, difficulty int) bool {
	if difficulty <= 0 {
		return true
	}
	if len(hash) < difficulty {
		return false
	}
	for i := 0; i < difficulty; i++ {
		if hash[i] != '0' {
			return false
		}
	}
	return true
}
