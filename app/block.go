package main

import (
	"sync"
	"time"
)

type block struct {
	b   chan string
	key string
}

var waitedKeys = make(map[string][]block)

var waitedKeysLock sync.Mutex

func blockOnKey(key string) block {
	waitedKeysLock.Lock()
	defer waitedKeysLock.Unlock()
	b := block{make(chan string), key}
	wc, ok := waitedKeys[key]
	if !ok {
		waitedKeys[key] = []block{b}
	} else {
		waitedKeys[key] = append(wc, b)
	}
	println("Added to wait queue ", key)
	return b
}

func wakeupBlocked(key string) {
	println("Unblocking wating")
	waitedKeysLock.Lock()
	defer waitedKeysLock.Unlock()
	bs, ok := waitedKeys[key]
	if ok {
		if len(bs) > 0 {
			bs[0].b <- "Unblock"
			bs = bs[1:]
		}
		if len(bs) == 0 {
			delete(waitedKeys, key)
		} else {
			waitedKeys[key] = bs
		}
	}
}

func (b block) wait(timeout time.Time) bool {
	timer := time.NewTimer(time.Until(timeout))
	defer timer.Stop()
	waked := false
	select {
	case <-b.b:
		println("Got unblock")
		waked = true
	case <-timer.C:
		println("Got timeout")
		waked = false
	}

	waitedKeysLock.Lock()
	defer waitedKeysLock.Unlock()
	bs, ok := waitedKeys[b.key]
	if ok {
		newWc := make([]block, 0)
		for _, i := range bs {
			if i != b {
				newWc = append(newWc, i)
			}
		}
		waitedKeys[b.key] = newWc
	}

	return waked
}
