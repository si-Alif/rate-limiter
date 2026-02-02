package main

import (
	"sync"
	"time"
)

type Bucket struct{
	token_count float64
	last_refilled time.Time
}

type limiter struct{
	ip_list map[string]*Bucket

	refill_rate float64
	bucket_size float64
	mu sync.Mutex
}

// constructors are standalone functions in Go
func NewLimiter(_bucket_size,_refill_rate float64) *limiter{
	return &limiter{
		ip_list: make(map[string]*Bucket),
		refill_rate: _refill_rate,
		bucket_size: _bucket_size,
	}
}

func (lm *limiter) Add(ip string){
	lm.ip_list[ip] = &Bucket{
		token_count: lm.bucket_size,
		last_refilled: time.Now(),
	}
}

/**
Use defer to unlock the mutex instead of using mu.Unlock() in the iffy block

func (lm *limiter) Allow(ip string) bool {
	// map check up returns the value and a second value as bool if it's been found or not , remember
	lm.mu.Lock()
	bucket , ok := lm.ip_list[ip]
	if !ok {
		errors.New("No data could be found for the sub-sequent requests IP")
		return  false
	}

	elapsed := time.Since(bucket.last_refilled).Seconds()
	bucket.token_count += lm.refill_rate * elapsed
	bucket.last_refilled = time.Now()

	if bucket.token_count >= 1{
		if bucket.token_count > lm.bucket_size{
			bucket.token_count = lm.bucket_size
		}
		bucket.token_count--
		lm.mu.Unlock()
		return true
		}else{
			lm.mu.Unlock()
			return  false
		}
	}

	**/


func (lm *limiter) Allow(ip string) bool {
	// lock the the whole operation around map
	lm.mu.Lock()
	// defer the unlock so that mutex unlocks no matter what
	defer lm.mu.Unlock()

	bucket , ok := lm.ip_list[ip]

	if !ok{
		bucket = &Bucket{
			token_count: lm.bucket_size,
			last_refilled: time.Now(),
		}

		lm.ip_list[ip] = bucket
	}

	elapsed := time.Since(bucket.last_refilled).Seconds()

	bucket.token_count += elapsed * lm.refill_rate

	if bucket.token_count > lm.bucket_size{
		bucket.token_count = lm.bucket_size
	}

	bucket.last_refilled = time.Now()

	if bucket.token_count >= 1{
		bucket.token_count--
		return  true
	}

	return  false

}