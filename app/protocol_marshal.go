package main

import (
	"errors"
	"fmt"
	"io"
)

func marshal(m msg, wr io.Writer) (int, error) {
	switch m.msgType {
	case ARR_STRING_T:
		return marshalArrayOfBulkStrings(m.val.([]string), wr)
	case STRING_T:
		return marshalSimpleString(m.val.(string), wr)
	case BULK_STRING_T:
		return marshalBulkString(m.val.(string), wr)
	case NIL_BULK_STRING_T:
		return marshalNilBulkString(wr)
	case ERROR_T:
		return marshalError(m.val.(error), wr)
	case INT_T:
		return marshalInt(m.val.(int), wr)
	case NIL_ARRAY_T:
		return marshalNilArray(wr)
	case ARR_STREAM_T:
		return marshalArrayOfStreamItems(m.val.([]storedStreamItem), wr)
	case DO_NOT_MARSHAL_T:
		return 0, nil
	case ARRAY_OF_MSG_T:
		return marshalArrayOfMsgs(m.val.([]msg), wr)
	default:
		return 0, errors.New("ERR Cannot marshal this type of message")
	}
}

func marshalArrayOfBulkStrings(arr []string, wr io.Writer) (int, error) {
	n, err := marshalArray(len(arr), wr)
	if err != nil {
		return 0, err
	}
	for i := range arr {
		n1, err := marshalBulkString(arr[i], wr)
		if err != nil {
			return 0, err
		}
		n += n1
	}
	return n, nil
}

func marshalArrayOfMsgs(arr []msg, wr io.Writer) (int, error) {
	n, err := marshalArray(len(arr), wr)
	if err != nil {
		return 0, err
	}
	for i := range arr {
		n1, err := marshal(arr[i], wr)
		if err != nil {
			return 0, err
		}
		n += n1
	}
	return n, nil
}

func marshalArray(size int, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "*%d\r\n", size))
}

func marshalNilArray(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("*-1\r\n"))
}

func marshalEmptyArray(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("*0\r\n"))
}

func marshalInt(i int, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, ":%d\r\n", i))
}

func marshalNilBulkString(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("$-1\r\n"))
}

func marshalBulkString(str string, wr io.Writer) (int, error) {
	n, err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(str)))
	if err != nil {
		return 0, err
	}
	n1, err := writeFully(wr, fmt.Appendf(nil, "%v\r\n", str))
	if err != nil {
		return 0, err
	}
	return n + n1, err
}

func marshalSimpleString(str string, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "+%s\r\n", str))
}

func marshalError(err error, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "-%v\r\n", err))
}

func marshalRdb(rdb []byte, wr io.Writer) (int, error) {
	n, err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(rdb)))
	if err != nil {
		return 0, err
	}
	n1, err := writeFully(wr, rdb)
	if err != nil {
		return 0, err
	}
	return n + n1, err
}

func marshalArrayOfStreamItems(items []storedStreamItem, wr io.Writer) (int, error) {
	if _, err := marshalArray(len(items), wr); err != nil {
		return 0, err
	}
	for i := range items {
		_, err := marshalArray(2, wr)
		if err != nil {
			return 0, err
		}
		_, err = marshalBulkString(idToStr(items[i]), wr)
		if err != nil {
			return 0, err
		}
		_, err = marshalArrayOfBulkStrings(items[i].vals, wr)
		if err != nil {
			return 0, err
		}
	}
	return 0, nil
}

// ensures full write
func writeFully(wr io.Writer, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := wr.Write(buf[total:])
		if err != nil {
			return 0, err
		}
		total += n
	}
	return len(buf), nil
}
