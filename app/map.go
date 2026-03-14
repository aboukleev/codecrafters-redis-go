package main

import (
	"io"
	"math"
	"time"
)

type item struct {
	waitingClients []chan string
	val            any
	expiry         int64
	valType        string
}

var vals = make(map[string]item)

func getFromStorage(key string, valType string) (any, bool) {
	item, ok := vals[key]
	if ok {
		if item.expiry < time.Now().UnixMilli() {
			delete(vals, key)
		} else if item.valType == valType {
			return item.val, true
		}
	}
	return nil, false
}

func getFromStorageBlocking(key string, valType string, timeout time.Time) (any, bool) {
	val, ok := getFromStorage(key, valType)
	if ok && val != nil {
		return val, true
	}
	waiting := make(chan string)
	if !ok {
		vals[key] = item{[]chan string{waiting}, nil, math.MaxInt32, valType}
	}
	vals[key] = item{append(vals[key].waitingClients, waiting), vals[key].val, vals[key].expiry, vals[key].valType}

	timer := time.NewTimer(time.Until(timeout))
	defer timer.Stop()
	select {
	case <-waiting:
		return getFromStorage(key, valType)
	case <-timer.C:
		return nil, false
	}
}

type stored interface {
	store(key string)
	storeWithExpiry(key string, expiry int64)
}

type storedString struct {
	val string
}

func (v storedString) store(key string) {
	go wakeupWaitingClients(vals[key].waitingClients)
	vals[key] = item{nil, v.val, math.MaxInt64, "string"}
}

func (v storedString) storeWithExpiry(key string, expiry int64) {
	go wakeupWaitingClients(vals[key].waitingClients)
	vals[key] = item{nil, v.val, time.Now().UnixMilli() + expiry, "string"}
}

func wakeupWaitingClients(clients []chan string) {
	for i := range clients {
		clients[i] <- "Key added"
	}
}

func handleSet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
		return err
	}
	s := storedString{args[1]}
	key := args[0]
	if len(args) == 2 {
		s.store(key)
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return err
		}
		s.storeWithExpiry(key, expiry)
	}
	return marshalSimpleString("OK", wr)
}

func handleGet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "GET", "key"); err != nil {
		return err
	}
	key := args[0]
	val, ok := getFromStorage(key, "string")
	if !ok {
		return marshalNilBulkString(wr)
	} else {
		return marshalBulkString(val.(string), wr)
	}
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
