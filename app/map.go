package main

import (
	"io"
	"math"
	"time"
)

type item struct {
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



func handleSet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
		return err
	}
	key := args[0]
	val := args[1]
	if len(args) == 2 {
		vals[key] = item{val, math.MaxInt64, "string"}
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return err
		}
		vals[key] = item{val, time.Now().UnixMilli() + expiry, "string"}
	}
	wakeupBlocked(key)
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
