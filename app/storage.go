package main

import (
	"io"
	"sync"
	"time"
)

type item struct {
	val     any
	expiry  int64
	valType string
}

type block struct {
	b   chan string
	key string
}

var vals = make(map[string]item)

var waitedKeys = make(map[string][]block)

var waitedKeysLock sync.Mutex

func getFromStorage(key string, valType string) (any, bool) {
	item, ok := vals[key]
	if ok {
		if item.expiry < time.Now().UnixMilli() {
			println("Expired key ", key)
			delete(vals, key)
		} else if item.valType == valType {
			return item.val, true
		}
	}
	return nil, false
}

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

func handleType(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "TYPE", "key"); err != nil {
		return err
	}
	val, ok := vals[args[0]]
	if ok {
		return marshalSimpleString(val.valType, wr)
	} else {
		return marshalSimpleString("none", wr)
	}
}
