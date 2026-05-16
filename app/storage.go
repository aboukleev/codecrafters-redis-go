package main

import (
	"sync"
	"time"
)

var MAX_TIME time.Time = time.Unix(1<<63-62135596801, 999999999)

type item struct {
	val        any
	expiry     time.Time
	valType    string
	updateTime time.Time
}

type block struct {
	b   chan string
	key string
}

func init() {
	typeCmd.register()
}

var vals = make(map[string]item)

var storageLock sync.Mutex

var waitedKeys = make(map[string][]block)

var waitedKeysLock sync.Mutex

func getFromStorage(key string, valType string) (any, bool) {
	item, ok := vals[key]
	if ok {
		if item.expiry.Before(time.Now()) {
			storageLock.Lock()
			defer storageLock.Unlock()
			delete(vals, key)
		} else if item.valType == valType {
			return item.val, true
		}
	}
	return nil, false
}

func store(key string, val any, typpe string) {
	storageLock.Lock()
	defer storageLock.Unlock()
	vals[key] = item{val, MAX_TIME, typpe, time.Now()}
	go wakeupBlocked(key)
}

func computeAndStore(key string, f func(item) (string, error)) (string, error) {
	storageLock.Lock()
	defer storageLock.Unlock()
	newVal, err := f(vals[key])
	if err != nil {
		return "", err
	}
	vals[key] = item{newVal, MAX_TIME, "string", time.Now()}
	go wakeupBlocked(key)
	return newVal, nil
}

func storeWithExpiry(key string, val any, typpe string, expiry time.Time) {
	storageLock.Lock()
	defer storageLock.Unlock()
	vals[key] = item{val, expiry, typpe, time.Now()}
	go wakeupBlocked(key)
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

func getStoredKeys() []string {
	keys := make([]string, len(vals))
	i := 0
	for k := range vals {
		keys[i] = k
		i += 1
	}
	return keys
}

func isChangedSince(key string, since time.Time) bool {
	if v, ok := vals[key]; ok {
		return v.updateTime.After(since)
	} else {
		return false
	}
}

var typeCmd = command{
	name: "TYPE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "TYPE", "key"); err != nil {
			return result{}, err
		}
		val, ok := vals[args[0]]
		if ok {
			return result{msg{STRING_T, val.valType, 0}, false, nil}, nil
		} else {
			return result{msg{STRING_T, "none", 0}, false, nil}, nil
		}
	},
}
