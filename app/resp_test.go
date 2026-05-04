package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func TestReadString(t *testing.T) {
	str, err := readString(bufio.NewReader(strings.NewReader("abvg\r\n")))
	if str != "abvg" || err != nil {
		fmt.Printf("Actual: %v Expected: %v\n", str, "abvg")
		t.FailNow()
	}
}

func TestEmptyBulkString(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$0\r\n\r\n")))
	assert(msg.val.(string), "", err, t)
	assertEq(msg.lenBytes, 6, t)
}

func TestHelloString(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader(("$5\r\nhello\r\n"))))
	assert(msg.val.(string), "hello", err, t)
	assertEq(msg.lenBytes, 11, t)
}

func TestHelloStringWithRemainder(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$5\r\nhello\r\nabc")))
	assert(msg.val.(string), "hello", err, t)
	assertEq(msg.lenBytes, 11, t)
}

func TestHelloWithCrLf(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$8\r\nhel\r\nl\no\r\nabc\r\n")))
	assert(msg.val.(string), "hel\r\nl\no", err, t)
	assertEq(msg.lenBytes, 14, t)
}

func TestStartString(t *testing.T) {
	msg, _ := parseMsg(bufio.NewReader(strings.NewReader("-21\r\nhello\r\nabc")))
	assertError("", msg.val.(error), t)
	assertEq(msg.lenBytes, 0, t)
}

func TestBadLengthFormat(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$badlength\r\nhello\r\nabc")))
	assertError(msg.val.(string), err, t)
	assertEq(msg.lenBytes, 0, t)
}

func TestIncorrectLength(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$5\r\nhe")))
	assertError(msg.val.(string), err, t)
	assertEq(msg.lenBytes, 0, t)
}

func TestBadLengthDelimiter(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$2\r\nhe")))
	assertError(msg.val.(string), err, t)
	assertEq(msg.lenBytes, 0, t)
}

func TestNilString(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$-1\r\n")))
	assert(msg.val.(string), "", err, t)
	assertEq(msg.lenBytes, 5, t)
}

func TestNilStringWithRemainder(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("$-1\r\nabc")))
	assert(msg.val.(string), "", err, t)
	assertEq(msg.lenBytes, 5, t)
}

//ARRAYS

func TestNilArray(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("*-1\r\n")))
	assertArr(msg.val.([]string), err, nil, "", t)
	assertEq(msg.lenBytes, 4, t)
}

func TestEmptyArray(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("*0\r\n")))
	assertArr(msg.val.([]string), err, []string{}, "", t)
	assertEq(msg.lenBytes, 4, t)
}

func TestHelloWorldArray(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("*2\r\n$5\r\nhello\r\n$5\r\nworld\r\n")))
	assertArr(msg.val.([]string), err, []string{"hello", "world"}, "", t)
	assertEq(msg.lenBytes, 26, t)
}

func TestReplconfArray(t *testing.T) {

	msg, err := parseMsg(bufio.NewReader(strings.NewReader("*3\r\n$8\r\nREPLCONF\r\n$6\r\nGETACK\r\n$1\r\n*\r\n")))
	assertArr(msg.val.([]string), err, []string{"REPLCONF", "GETACK", "*"}, "", t)
	assertEq(msg.lenBytes, 37, t)
}

func TestMultipleCommandsInOneFragment(t *testing.T) {
	str := "*3\r\n$8\r\nREPLCONF\r\n$6\r\nGETACK\r\n$1\r\n*\r\n"
	rdr := bufio.NewReader(strings.NewReader(str + str + str))
	for i := 0; i < 3; i++ {
		msg, err := parseMsg(rdr)
		assertArr(msg.val.([]string), err, []string{"REPLCONF", "GETACK", "*"}, "", t)
		assertEq(msg.lenBytes, 37, t)
	}
}

func TestEchoArray(t *testing.T) {
	msg, err := parseMsg(bufio.NewReader(strings.NewReader("*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n")))
	assertArr(msg.val.([]string), err, []string{"ECHO", "hey"}, "", t)
	assertEq(msg.lenBytes, 23, t)
}

//UTILS

func assert(str string, expectedStr string, err error, t *testing.T) {
	if str != expectedStr || err != nil {
		println("Str: ", str)
		fmt.Printf("Err: %v", err)
		t.FailNow()
	}
}

func assertError(str string, err error, t *testing.T) {
	if str != "" || err == nil {
		t.FailNow()
	}
	fmt.Printf("Err: %v\n", err)
}

func assertArr(arr []string, err error,
	expectedArr []string, expectedRem string, t *testing.T) {
	if !equals(arr, expectedArr) || err != nil {
		fmt.Printf("Arr1: %v\n", arr)
		fmt.Printf("Err: %v\n", err)
		t.FailNow()
	}
}

func assertArrError(arr []string, err error, t *testing.T) {
	if arr != nil || err == nil {
		t.FailNow()
	}
	fmt.Printf("Err: %v\n", err)
}

func equals[T comparable](sl1 []T, sl2 []T) bool {
	if len(sl1) != len(sl2) {
		return false
	}
	for i, el1 := range sl1 {
		if el1 != sl2[i] {
			return false
		}
	}
	return true
}

func assertEq(actual int, expected int, t *testing.T) {
	if actual != expected {
		fmt.Printf("Actual: %v Expected: %v\n", actual, expected)
		t.FailNow()
	}

}
