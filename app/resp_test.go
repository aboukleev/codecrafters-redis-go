package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func TestEmptyBulkString(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$0\r\n\r\n")))
	assert(str, "", err, t)
}

func TestHelloString(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader(("$5\r\nhello\r\n"))))
	assert(str, "hello", err, t)
}

func TestHelloStringWithRemainder(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$5\r\nhello\r\nabc")))
	assert(str, "hello", err, t)
}

func TestHelloWithCrLf(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$8\r\nhel\r\nl\no\r\nabc\r\n")))
	assert(str, "hel\r\nl\no", err, t)
}

func TestStartString(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("-21\r\nhello\r\nabc")))
	assertError(str, err, t)
}

func TestBadLengthFormat(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$badlength\r\nhello\r\nabc")))
	assertError(str, err, t)
}

func TestIncorrectLength(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$5\r\nhe")))
	assertError(str, err, t)
}

func TestBadLengthDelimiter(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$2\r\nhe")))
	assertError(str, err, t)
}

func TestNilString(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$-1\r\n")))
	assert(str, "", err, t)
}

func TestNilStringWithRemainder(t *testing.T) {
	str, err := parseBulkString(bufio.NewReader(strings.NewReader("$-1\r\nabc")))
	assert(str, "", err, t)
}

//ARRAYS

func TestNilArray(t *testing.T) {
	arr, err := parseRequest(bufio.NewReader(strings.NewReader("*-1\r\n")))
	assertArr(arr, err, nil, "", t)
}

func TestEmptyArray(t *testing.T) {
	arr, err := parseRequest(bufio.NewReader(strings.NewReader("*0\r\n")))
	assertArr(arr, err, []string{}, "", t)
}

func TestHelloWorldArray(t *testing.T) {
	arr, err := parseRequest(bufio.NewReader(strings.NewReader("*2\r\n$5\r\nhello\r\n$5\r\nworld\r\n")))
	assertArr(arr, err, []string{"hello", "world"}, "", t)
}

func TestEchoArray(t *testing.T) {
	arr, err := parseRequest(bufio.NewReader(strings.NewReader("*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n")))
	assertArr(arr, err, []string{"ECHO", "hey"}, "", t)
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
