package main

import (
	"errors"
	"strconv"
	"time"
)

func init() {
	rpush.register()
	lpush.register()
	llen.register()
	lpop.register()
	blpop.register()
	lrange.register()
}

var rpush = command{
	name: "RPUSH",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "RPUSH", "list_name", "element1..."); err != nil {
			return result{}, err
		}
		key := args[0]
		value := args[1:]
		list, err := getListFromStorage(key)
		if err != nil {
			return result{}, err
		}
		list = append(list, value...)
		storeList(key, list)
		return result{msg{INT_T, len(list), 0}, true, nil}, nil
	},
}

var lpush = command{
	name: "LPUSH",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "LPUSH", "list_name", "element1..."); err != nil {
			return result{}, err
		}
		key := args[0]
		value := args[1:]
		list, err := getListFromStorage(key)
		if err != nil {
			return result{}, err
		}
		prepend := make([]string, len(value))
		for i := range value {
			prepend[len(value)-i-1] = value[i]
		}
		list = append(prepend, list...)
		storeList(key, list)
		return result{msg{INT_T, len(list), 0}, true, nil}, nil
	}}

var llen = command{
	name: "LLEN",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "LLEN", "list_name"); err != nil {
			return result{}, err
		}
		list, err := getListFromStorage(args[0])
		if err != nil {
			return result{}, err
		}
		return result{msg{INT_T, len(list), 0}, false, nil}, nil
	}}

var lpop = command{
	name: "LPOP",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "LPOP", "list_name"); err != nil {
			return result{}, err
		}
		key := args[0]
		list, err := getListFromStorage(key)
		if err != nil {
			return result{}, err
		}
		if len(list) == 0 {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, true, nil}, nil
		}

		if len(args) > 1 {
			end, err := strconv.Atoi(args[1])
			if err != nil {
				return result{}, err
			}
			end = min(len(list), end)
			end = max(0, end)
			storeList(key, list[end:])
			return result{msg{ARR_STRING_T, list[0:end], 0}, true, nil}, nil
		} else {
			storeList(key, list[1:])
			return result{msg{BULK_STRING_T, list[0], 0}, true, nil}, nil
		}

	}}

var blpop = command{
	name: "BLPOP",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "BLPOP", "list_name", "timeout_secs"); err != nil {
			return result{}, err
		}

		key := args[0]
		timeout, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return result{}, err
		}
		if timeout == 0 {
			timeout = 1000000
		}
		expiry := time.Now().Add(time.Duration(timeout * float64(time.Second)))
		for {
			list, err := getListFromStorage(key)
			if err != nil {
				return result{}, err
			}
			if len(list) == 0 {
				if blockOnKey(key).wait(expiry) {
					continue
				} else {
					return result{msg{NIL_ARRAY_T, nil, 0}, true, nil}, nil
				}
			}
			storeList(key, list[1:])
			return result{msg{ARR_STRING_T, []string{key, list[0]}, 0}, true, nil}, nil
		}

	}}

var lrange = command{
	name: "LRANGE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]

		if err := validateNumOfArgs(args, "LRANGE", "list_name", "start<0-based>", "stop<inclusive>"); err != nil {
			return result{}, err
		}

		start, err := strconv.Atoi(args[1])
		if err != nil {
			return result{}, err
		}
		end, err := strconv.Atoi(args[2])
		if err != nil {
			return result{}, err
		}

		key := args[0]
		list, err := getListFromStorage(key)
		if err != nil {
			return result{}, err
		}
		if start < 0 {
			start = max(0, len(list)+start)
		}
		if int(start) > len(list) {
			list = []string{}
			start = 0
		}

		if end < 0 {
			end = max(0, len(list)+end)
		}
		if int(end) > len(list) {
			end = len(list) - 1
		}

		return result{msg{ARR_STRING_T, list[start : end+1], 0}, false, nil}, nil
	}}

func getListFromStorage(key string) ([]string, error) {
	var list []string
	v, ok := getFromStorage(key, "list")
	if !ok {
		return make([]string, 0), nil
	}
	list, ok = v.([]string)
	if !ok {
		return nil, errors.New("ERR Not a list in key")
	}
	return list, nil
}

func storeList(key string, list []string) {
	store(key, list, "list")
}
