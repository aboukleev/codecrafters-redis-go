package main

import (
	"errors"
	"io"
	"strconv"
	"time"
)

func handleSet(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
		return 0, err
	}
	key := args[0]
	val := args[1]
	if len(args) == 2 {
		store(key, val, "string")
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return 0, err
		}
		storeWithExpiry(key, val, "string", time.Now().Add(time.Duration(expiry*int(time.Millisecond))))
	}

	return marshalSimpleString("OK", wr)
}

func handleGet(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "GET", "key"); err != nil {
		return 0, err
	}
	key := args[0]
	val, ok := getFromStorage(key, "string")
	if !ok {
		return marshalNilBulkString(wr)
	} else {
		return marshalBulkString(val.(string), wr)
	}
}

func handleIncr(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "INC", "key"); err != nil {
		return 0, err
	}
	key := args[0]
	newVal, err := computeAndStore(key, increment)
	println("NEW VAL: ", newVal)
	if err != nil {
		return 0, err
	}
	return marshalStringAsInt(newVal, wr)
}

func increment(v item) (string, error) {
	println(v.valType, " ", v.val)
	//key absent
	if v.valType == "" {
		return "1", nil
	}
	if v.valType != "string" {
		return "0", errors.New("value is not an integer or out of range")
	}
	if iStr, ok := v.val.(string); ok {
		i, err := strconv.Atoi(iStr)
		if err != nil {
			return "0", errors.New("value is not an integer or out of range")
		} else {
			return strconv.FormatInt(int64(i+1), 10), nil
		}
	}
	return "0", errors.New("value is not an integer or out of range")
}
