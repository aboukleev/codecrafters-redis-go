package main

import (
	"errors"
	"io"
	"strconv"
	"time"
)

func getListFromStorage(key string) ([]string, error) {
	var list []string
	v, ok := getFromStorage(key, "list")
	if !ok {
		return make([]string, 0), nil
	}
	list, ok = v.([]string)
	if !ok {
		return nil, errors.New("Not a list in key")
	}
	return list, nil
}

func storeList(key string, list []string) {
	store(key, list, "list")
}

func handleRpush(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "RPUSH", "list_name", "element1..."); err != nil {
		return 0, err
	}
	key := args[0]
	value := args[1:]
	list, err := getListFromStorage(key)
	if err != nil {
		return 0, err
	}
	list = append(list, value...)
	storeList(key, list)
	return marshalInt(len(list), wr)
}

func handleLpush(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "LPUSH", "list_name", "element1..."); err != nil {
		return 0, err
	}
	key := args[0]
	value := args[1:]
	list, err := getListFromStorage(key)
	if err != nil {
		return 0, err
	}
	prepend := make([]string, len(value))
	for i := range value {
		prepend[len(value)-i-1] = value[i]
	}
	list = append(prepend, list...)
	storeList(key, list)
	return marshalInt(len(list), wr)
}

func handlLlen(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "LLEN", "list_name"); err != nil {
		return 0, err
	}
	list, err := getListFromStorage(args[0])
	if err != nil {
		return 0, err
	}
	return marshalInt(len(list), wr)
}

func handlLpop(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "LPOP", "list_name"); err != nil {
		return 0, err
	}
	key := args[0]
	list, err := getListFromStorage(key)
	if err != nil {
		return 0, err
	}
	if len(list) == 0 {
		return marshalNilBulkString(wr)
	}

	if len(args) > 1 {
		end, err := strconv.Atoi(args[1])
		if err != nil {
			return 0, err
		}
		end = min(len(list), end)
		end = max(0, end)
		storeList(key, list[end:])
		return marshalArrayOfBulkStrings(list[0:end], wr)
	} else {
		storeList(key, list[1:])
		return marshalBulkString(list[0], wr)
	}

}

func handlBlpop(args []string, wr io.Writer) (int, error) {

	if err := validateNumOfArgs(args, "BLPOP", "list_name", "timeout_secs"); err != nil {
		return 0, err
	}

	key := args[0]
	timeout, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return 0, err
	}
	if timeout == 0 {
		timeout = 1000000
	}
	expiry := time.Now().Add(time.Duration(timeout * float64(time.Second)))
	for {
		list, err := getListFromStorage(key)
		if err != nil {
			return 0, err
		}
		if len(list) == 0 {
			if blockOnKey(key).wait(expiry) {
				continue
			} else {
				return marshalNilArray(wr)
			}
		}
		storeList(key, list[1:])
		return marshalArrayOfBulkStrings([]string{key, list[0]}, wr)
	}

}

func handlLrange(args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "LRANGE", "list_name", "start<0-based>", "stop<inclusive>"); err != nil {
		return 0, err
	}

	start, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, err
	}
	end, err := strconv.Atoi(args[2])
	if err != nil {
		return 0, err
	}

	key := args[0]
	list, err := getListFromStorage(key)
	if err != nil {
		return 0, err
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

	return marshalArrayOfBulkStrings(list[start:end+1], wr)
}
