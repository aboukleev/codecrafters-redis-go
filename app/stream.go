package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

var streamIdLock sync.Mutex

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
	if err := validateNumOfArgs(args, "XADD", "key", "id"); err != nil {
		return err
	}
	key := args[0]

	id, err := generateId(key, args[1])
	if err != nil {
		return err
	}

	streamElVal := make(map[string]string)
	streamElVal["id"] = id
	for i := 2; i < len(args)-1; i += 2 {
		streamElVal[args[i]] = args[i+1]
	}

	storedStreamItem(streamElVal).store(key)
	return marshalBulkString(streamElVal["id"], wr)
}

func generateId(key string, id string) (string, error) {
	streamIdLock.Lock()
	defer streamIdLock.Unlock()

	lastIdP1 := int64(-1)
	lastIdP2 := -1
	var err error
	el, ok := getFromStorage(key, "stream")
	if ok {
		l, ok := el.([]map[string]string)
		if !ok {
			return "", errors.New("Element of bad type in stream")
		}
		if len(l) > 0 {
			lastEl := l[len(l)-1]
			lastIdP1, lastIdP2, err = parseId(lastEl["id"])
			if err != nil {
				return "", err
			}
		}
	}

	idP1, idP2, err := parseId(id)
	if err != nil {
		return "", err
	}
	if idP1 == 0 && idP2 == 0 {
		return "", errors.New("The ID specified in XADD must be greater than 0-0")
	}
	if idP1 == -1 {
		idP1 = time.Now().UnixMilli()
	}
	if idP2 == -1 {
		if idP1 == lastIdP1 {
			idP2 = lastIdP2 + 1
		} else if idP1 == 0 {
			idP2 = 1
		} else {
			idP2 = 0
		}
	}

	if idP1 < lastIdP1 || (idP1 == lastIdP1 && idP2 <= lastIdP2) {
		return "", errors.New("The ID specified in XADD is equal or smaller than the target stream top item")
	}

	return fmt.Sprintf("%d-%d", idP1, idP2), nil
}

func parseId(id string) (int64, int, error) {
	if id == "*" {
		return -1, -1, nil
	}

	parts := strings.Split(id, "-")
	if len(parts) != 2 {
		return -1, -1, errors.New("Bad id pattern")
	}

	p1, err := strconv.ParseInt(parts[0], 0, 64)
	if err != nil {
		return -1, -1, err
	}

	if parts[1] == "*" {
		return p1, -1, nil
	} else {
		p2, err := strconv.Atoi(parts[1])
		if err != nil {
			return -1, -1, err
		} else {
			return p1, p2, nil
		}
	}

}
