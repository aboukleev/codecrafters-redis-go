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

type storedStreamItem struct {
	timestamp int64
	seq       int
	vals      []string
}

func init() {
	xadd.register()
	xrange.register()
	xread.register()
}

var xadd = command{
	name: "XADD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "XADD", "key", "id"); err != nil {
			return result{}, err
		}
		key := args[0]

		timestamp, seq, err := generateId(key, args[1])
		if err != nil {
			return result{}, err
		}

		item := storedStreamItem{timestamp, seq, args[2:]}
		storeStream(key, item)
		return result{msg{BULK_STRING_T, idToStr(item), 0}, true, nil}, nil
	}}

func storeStream(key string, v storedStreamItem) {
	i, ok := getFromStorage(key, "stream")
	if !ok {
		stream := make([]storedStreamItem, 1)
		stream[0] = v
		store(key, stream, "stream")
		wakeupBlocked(key)
	} else {
		stri, ok := i.([]storedStreamItem)
		if ok {
			store(key, append(stri, v), "stream")
		}
		wakeupBlocked(key)
	}
}

func generateId(key string, id string) (int64, int, error) {
	streamIdLock.Lock()
	defer streamIdLock.Unlock()

	lastTimestamp := int64(-1)
	lastSeq := -1
	el, ok := getFromStorage(key, "stream")
	if ok {
		l, ok := el.([]storedStreamItem)
		if !ok {
			return 0, 0, errors.New("ERR Element of bad type in stream")
		}
		if len(l) > 0 {
			lastEl := l[len(l)-1]
			lastTimestamp = lastEl.timestamp
			lastSeq = lastEl.seq
		}
	}

	timestamp, seq, err := parseIdParam(id)
	if err != nil {
		return 0, 0, err
	}
	if timestamp == 0 && seq == 0 {
		return 0, 0, errors.New("ERR The ID specified in XADD must be greater than 0-0")
	}
	if timestamp == -1 {
		timestamp = time.Now().UnixMilli()
	}
	if seq == -1 {
		if timestamp == lastTimestamp {
			seq = lastSeq + 1
		} else if timestamp == 0 {
			seq = 1
		} else {
			seq = 0
		}
	}

	if timestamp < lastTimestamp || (timestamp == lastTimestamp && seq <= lastSeq) {
		return 0, 0, errors.New("ERR The ID specified in XADD is equal or smaller than the target stream top item")
	}

	return timestamp, seq, nil
}

func parseIdParam(id string) (int64, int, error) {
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

var xrange = command{
	name: "XRANGE",
	handler: func(cl *client, m msg) (res result, err error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "XRANGE", "key", "start", "end"); err != nil {
			return result{}, err
		}

		key := args[0]

		startTimestamp, startSeq := int64(0), 0

		if args[1] != "-" {
			startTimestamp, startSeq, err = parseSearchIdParam(args[1])
			if err != nil {
				return result{}, err
			}
		}

		endTimestamp, endSeq := int64(math.MaxInt64), math.MaxInt

		if args[2] != "+" {
			endTimestamp, endSeq, err = parseSearchIdParam(args[2])
			if err != nil {
				return result{}, err
			}
		}

		s, ok := getFromStorage(key, "stream")
		if !ok {
			return result{msg{NIL_ARRAY_T, nil, 0}, false, nil}, nil
		}
		items, ok := s.([]storedStreamItem)
		if !ok {
			return result{}, errors.New("ERR Bad type in stream key")
		}
		if len(items) == 0 {
			return result{msg{ARR_STRING_T, []string{}, 0}, false, nil}, nil
		}

		start := 0

		for i := range items {
			ts := items[i].timestamp
			seq := items[i].seq
			if ts < startTimestamp {
				continue
			}
			if ts == startTimestamp && seq < startSeq {
				continue
			}
			start = i
			break
		}

		end := start

		for ; end < len(items); end++ {
			ts := items[end].timestamp
			seq := items[end].seq
			if ts < endTimestamp {
				continue
			}
			if ts == endTimestamp && seq < endSeq {
				continue
			}
			break
		}

		return result{msg{ARR_STREAM_T, items[start:min(end+1, len(items))], 0}, false, nil}, nil
	}}

var xread = command{
	name: "XREAD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		wr := cl.conn
		if len(args) == 0 {
			return result{}, errors.New("ERR XREAD requires at least 3 params")
		}
		isBlocking := (strings.ToUpper(args[0]) == "BLOCK")

		if isBlocking {
			return handleBlockingXread(args, wr)
		} else {
			if err := validateNumOfArgs(args, "XREAD", "STREAMS", "key1", "id1"); err != nil {
				return result{}, err
			}
			keys := args[1 : (len(args)-1)/2+1]
			ids := args[(len(args)-1)/2+1:]
			if _, err := marshalArray(len(keys), wr); err != nil {
				return result{}, err
			}

			for i := range keys {

				key := keys[i]
				id := ids[i]

				if _, err := marshalArray(2, wr); err != nil {
					return result{}, err
				}
				if _, err := marshalBulkString(key, wr); err != nil {
					return result{}, err
				}

				startTimestamp, startSeq, err := parseSearchIdParam(id)
				if err != nil {
					return result{}, err
				}
				s, ok := getFromStorage(key, "stream")
				if !ok {
					if _, err := marshalNilArray(wr); err != nil {
						return result{}, err
					}
				}
				items, ok := s.([]storedStreamItem)
				if !ok {
					return result{}, errors.New("ERR Bad type in stream key")
				}
				if len(items) == 0 {
					if _, err := marshalEmptyArray(wr); err != nil {
						return result{}, err
					}
				}

				start := len(items)

				for j := range items {
					ts := items[j].timestamp
					seq := items[j].seq
					if ts < startTimestamp {
						continue
					}
					if ts == startTimestamp && seq <= startSeq {
						continue
					}
					start = j
					break
				}

				if _, err := marshalArrayOfStreamItems(items[start:], wr); err != nil {
					return result{}, err
				}
			}

		}
		return result{msg{DO_NOT_MARSHAL_T, nil, 0}, false, nil}, nil
	}}

func handleBlockingXread(args []string, wr io.Writer) (result, error) {
	if err := validateNumOfArgs(args, "XREAD", "BLOCK", "msec", "STREAMS", "key1", "id1"); err != nil {
		return result{}, err
	}
	timeout, err := strconv.Atoi(args[1])
	if err != nil {
		return result{}, err
	}
	key := args[3]
	id := args[4]
	if id == "$" {
		s, ok := getFromStorage(key, "stream")
		if !ok {
			id = "0-0"
		} else {
			items, ok := s.([]storedStreamItem)
			if !ok {
				id = "0-0"
			} else if len(items) > 0 {
				id = idToStr(items[len(items)-1])
			} else {
				id = "0-0"
			}
		}
	}
	items, err := getItemsAfterBlocking(key, id, timeout)
	if err != nil {
		return result{}, err
	}
	if items == nil {
		return result{msg{NIL_ARRAY_T, nil, 0}, false, nil}, nil
	}
	if _, err := marshalArray(1, wr); err != nil {
		return result{}, err
	}
	if _, err := marshalArray(2, wr); err != nil {
		return result{}, err
	}
	if _, err := marshalBulkString(key, wr); err != nil {
		return result{}, err
	}
	return result{msg{ARR_STREAM_T, items, 0}, false, nil}, nil

}

func getItemsAfterBlocking(key string, id string, timeout int) ([]storedStreamItem, error) {
	expiryTime := time.Now().Add(time.Duration(timeout * int(time.Millisecond)))
	if timeout == 0 {
		expiryTime = time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC)
	}
	startTimestamp, startSeq, err := parseSearchIdParam(id)
	if err != nil {
		return nil, err
	}
	for {
		s, ok := getFromStorage(key, "stream")
		if !ok {
			wakedUp := blockOnKey(key).wait(expiryTime)
			if !wakedUp {
				println("Timeout")
				break
			}
			println("Waked up")
			s, ok = getFromStorage(key, "stream")
			if !ok {
				println("Not got key")
				continue
			}
		}
		items, ok := s.([]storedStreamItem)
		if !ok {
			return nil, errors.New("ERR Bad type in stream key")
		}
		found, err := getItemsAfter(items, startTimestamp, startSeq)
		if err != nil {
			return nil, err
		}
		if len(found) != 0 {
			return found, nil
		} else {
			wakedUp := blockOnKey(key).wait(expiryTime)
			if !wakedUp {
				println("Timeout")
				break
			}
		}
	}
	return nil, nil
}

func getItemsAfter(items []storedStreamItem, startTimestamp int64, startSeq int) ([]storedStreamItem, error) {
	start := len(items)

	for j := range items {
		ts := items[j].timestamp
		seq := items[j].seq
		if ts < startTimestamp {
			continue
		}
		if ts == startTimestamp && seq <= startSeq {
			continue
		}
		start = j
		break
	}
	return items[start:], nil
}

func parseSearchIdParam(idParam string) (int64, int, error) {
	parts := strings.Split(idParam, "-")

	timestamp, err := strconv.ParseInt(parts[0], 0, 64)
	if err != nil {
		return -1, -1, err
	}

	seq := -1
	if len(parts) > 1 {
		seq, err = strconv.Atoi(parts[1])
		if err != nil {
			return -1, -1, err
		}
	}

	return timestamp, seq, nil
}

func idToStr(item storedStreamItem) string {
	return fmt.Sprintf("%d-%d", item.timestamp, item.seq)
}
