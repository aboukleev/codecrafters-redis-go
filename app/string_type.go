package main

import (
	"io"
	"time"
)

func handleSet(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
		return err
	}
	key := args[0]
	val := args[1]
	if len(args) == 2 {
		store(key, val, "string")
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return err
		}
		storeWithExpiry(key, val, "string", time.Now().Add(time.Duration(expiry*int(time.Millisecond))))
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
