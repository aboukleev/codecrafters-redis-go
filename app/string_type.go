package main

import (
	"errors"
	"strconv"
	"time"
)

func init() {
	set.register()
	get.register()
	incr.register()
	keys.register()
}

var set = command{
	name: "SET",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "SET", "key", "value"); err != nil {
			return result{}, err
		}
		key := args[0]
		val := args[1]
		if len(args) == 2 {
			store(key, val, "string")
		}
		if len(args) == 4 {
			expiry, err := parseExpiryTime(args[2], args[3])
			if err != nil {
				return result{}, err
			}
			storeWithExpiry(key, val, "string", time.Now().Add(time.Duration(expiry*int(time.Millisecond))))
		}

		return result{msg{STRING_T, "OK", 0}, true, nil}, nil
	}}

var get = command{
	name: "GET",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "GET", "key"); err != nil {
			return result{}, err
		}
		key := args[0]
		val, ok := getFromStorage(key, "string")
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		} else {
			return result{msg{BULK_STRING_T, val.(string), 0}, false, nil}, nil
		}
	}}

var incr = command{
	name: "INCR",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "INCR", "key"); err != nil {
			return result{}, err
		}
		key := args[0]
		newVal, err := computeAndStore(key, increment)
		if err != nil {
			return result{}, err
		}
		i, _ := strconv.Atoi(newVal)
		return result{msg{INT_T, i, 0}, true, nil}, nil
	}}

var keys = command{
	name: "KEYS",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "KEYS", "*"); err != nil {
			return result{}, err
		}
		return result{msg{ARR_STRING_T, getStoredKeys(), 0}, true, nil}, nil
	}}

func increment(v item) (string, error) {
	//key absent
	if v.valType == "" {
		return "1", nil
	}
	if v.valType != "string" {
		return "0", errors.New("ERR Value is not an integer or out of range")
	}
	if iStr, ok := v.val.(string); ok {
		i, err := strconv.Atoi(iStr)
		if err != nil {
			return "0", errors.New("ERR Value is not an integer or out of range")
		} else {
			return strconv.FormatInt(int64(i+1), 10), nil
		}
	}
	return "0", errors.New("ERR Value is not an integer or out of range")
}
