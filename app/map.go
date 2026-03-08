package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

type item struct {
	val    string
	expiry int64
}

var vals = make(map[string]item)

func handleSet(args []string, wr io.Writer) error {
	if len(args) < 2 {
		return errors.New("Set requires argument")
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
	fmt.Fprintf(wr, "+OK\r\n")
	return nil
}

func handleGet(args []string, wr io.Writer) error {
	if len(args) < 1 {
		return errors.New("Get requieres argument")
	}
	item, ok := vals[args[0]]
	if !ok || item.expiry < time.Now().UnixMilli() {
		delete(vals, args[0])
		fmt.Fprintf(wr, "$-1\r\n")
	} else {
		fmt.Fprintf(wr, "$%d\r\n%s\r\n", len(item.val), item.val)
	}

	return nil
}

func parseExpiryTime(unit string, amtStr string) (int64, error) {
	var multiplier int64
	switch strings.ToUpper(unit) {
	case "EX":
		multiplier = 1000
	case "PX":
		multiplier = 1
	default:
		return 0, errors.New("Unsupported time unit")
	}

	amt, err := strconv.ParseInt(amtStr, 0, 0)
	if err != nil {
		return 0, err
	}
	return amt * multiplier, nil
}

func handleType(args []string, wr io.Writer) error {
	if len(args) == 0 {
		return errors.New("TYPE <name>")
	}
	_, ok := vals[args[0]]
	if ok {
		return marshalSimpleString("string", wr)
	} else {
		return marshalSimpleString("none", wr) 
	}
}

