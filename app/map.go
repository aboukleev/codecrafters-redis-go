package main

import (
	"io"
	"math"
	"time"
)

type item struct {
	val    string
	expiry int64
}

var vals = make(map[string]item)

func handleSet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
		return err
	}

	if len(args) == 2 {
		vals[args[0]] = item{args[1], math.MaxInt64}
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return err
		}
		vals[args[0]] = item{args[1], time.Now().UnixMilli() + int64(expiry)}
	}
	return marshalSimpleString("OK", wr)
}

func handleGet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "GET", "key"); err != nil {
		return err
	}
	item, ok := vals[args[0]]
	if !ok || item.expiry < time.Now().UnixMilli() {
		delete(vals, args[0])
		return marshalNilBulkString(wr)
	} else {
		return marshalBulkString(item.val, wr)
	}
}

func handleType(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "TYPE", "key"); err != nil {
		return err
	}
	_, ok := vals[args[0]]
	if ok {
		return marshalSimpleString("string", wr)
	} else {
		return marshalSimpleString("none", wr)
	}
}
