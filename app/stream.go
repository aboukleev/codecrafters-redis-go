package main

import (
	"io"
	"math"
	"strconv"
	"time"
)

type storedStreamItem map[string]string

func (v storedStreamItem) store(key string) {
	i, ok := getFromStorage(key, "stream")
	if !ok {
		stream := make([]map[string]string, 0)
		vals[key] = item{stream, math.MaxInt64, "stream"}
	}
	stri, ok := i.([]map[string]string)
	if ok {
		vals[key] = item{append(stri, v), math.MaxInt64, "stream"}
	}
}

func handleXadd(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "XADD", "key"); err != nil {
		return err
	}
	streamElVal := make(map[string]string)
	key := args[0]
	if len(args) > 1 {
		streamElVal["id"] = args[1]
	} else {
		streamElVal["id"] = strconv.FormatInt(time.Now().UnixNano(), 10);

	}
	
	for i := 2; i < len(args) - 1; i += 2 {
		streamElVal[args[i]] = args[i + 1]
	}
	storedStreamItem(streamElVal).store(key)
	return marshalBulkString(streamElVal["id"], wr)
}
