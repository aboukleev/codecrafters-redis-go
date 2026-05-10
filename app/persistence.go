package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

type lenType int

const (
	LENGTH_ZERO lenType = iota
	LENGTH_ONE
	LENGTH_FOUR
	LENGTH_SPECIAL
)

func loadRdb(r *bufio.Reader) error {
	buf := make([]byte, 9)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	if "REDIS00" != string(buf[0:7]) {
		return errors.New("Not a REDIS file")
	}

	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}
		switch b {
		case 0xFA:
			fmt.Printf("AUX section:")
			k, err := readStringEncoded(r)
			if err != nil {
				return err
			}
			v, err := readStringEncoded(r)
			if err != nil {
				return err
			}
			fmt.Printf(" %v = %v\n", k, v)
		case 0xFB:
			fmt.Printf("RESIZEDB section\n")
			readLenEncoded(r)
			readLenEncoded(r)
		case 0xFC:
			fmt.Printf("EXPIRETIMEMS section\n")
			buf := make([]byte, 8)
			_, err := io.ReadFull(r, buf)
			if err != nil {
				return err
			}
			expiry := time.UnixMilli(int64(binary.LittleEndian.Uint64(buf)))
			b, err := r.ReadByte()
			if err != nil {
				return err
			}
			k, v, err := readValue(b, r)
			if err != nil {
				return err
			}
			fmt.Printf("Key: %s value: %s expiration: %v\n", k, v, expiry)
			storeWithExpiry(k, v, "string", expiry)
		case 0xFD:
			fmt.Printf("EXPIRETIME section\n")
			buf := make([]byte, 4)
			_, err := io.ReadFull(r, buf)
			if err != nil {
				return err
			}
			expiry := time.Unix(int64(binary.LittleEndian.Uint64(buf)), 0)
			b, err := r.ReadByte()
			if err != nil {
				return err
			}
			k, v, err := readValue(b, r)
			if err != nil {
				return err
			}
			fmt.Printf("Key: %s value: %s expiration: %v\n", k, v, expiry)
			storeWithExpiry(k, v, "string", expiry)
		case 0xFE:
			fmt.Printf("SELECTDB section\n")
			readLenEncoded(r)
		case 0xFF:
			fmt.Printf("EOF section\n")
			return nil
		default:
			k, v, err := readValue(b, r)
			if err != nil {
				return err
			}
			store(k, v, "string")
		}
	}

}

func readValue(valType byte, r *bufio.Reader) (string, string, error) {
	switch valType {
	case 0:
		//string
		k, v, err := readStringKevValue(r)
		if err != nil {
			return "", "", err
		}
		fmt.Printf("Key: %s value: %s\n", k, v)
		return k, v, nil
	default:
		return "", "", errors.New("Value type not supported")
	}
}

func readStringKevValue(r *bufio.Reader) (string, string, error) {
	k, err := readStringEncoded(r)
	if err != nil {
		return "", "", err
	}
	v, err := readStringEncoded(r)
	if err != nil {
		return "", "", err
	}
	return k, v, nil
}

func readStringEncoded(r *bufio.Reader) (string, error) {
	t, l, err := readLenEncoded(r)
	if err != nil {
		return "", err
	}
	if t == LENGTH_SPECIAL {
		return strconv.Itoa(int(int64(l))), nil
	}
	buf := make([]byte, l)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

func getLenEncoding(r *bufio.Reader) (lenType, byte, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, 0, err
	}

	masked := b & 0b00111111
	var lt lenType

	switch b & 0b11000000 {
	case 0b00000000:
		lt = LENGTH_ZERO
	case 0b01000000:
		lt = LENGTH_ONE
	case 0b10000000:
		lt = LENGTH_FOUR
	case 0b11000000:
		lt = LENGTH_SPECIAL
	}

	return lt, masked, nil
}

func readLenEncoded(r *bufio.Reader) (lenType, uint32, error) {
	t, v, err := getLenEncoding(r)
	if err != nil {
		return 0, 0, err
	}
	switch t {
	case LENGTH_ZERO:
		return LENGTH_ZERO, uint32(v), nil
	case LENGTH_ONE:
		b, err := r.ReadByte()
		if err != nil {
			return 0, 0, err
		}
		return LENGTH_ONE, uint32(b)<<8 | uint32(b), nil
	case LENGTH_FOUR:
		buf := make([]byte, 4)
		_, err = io.ReadFull(r, buf)
		if err != nil {
			return 0, 0, err
		}
		return LENGTH_FOUR, binary.BigEndian.Uint32(buf), nil
	case LENGTH_SPECIAL:
		l := 0
		switch v {
		case 0:
			l = 1
		case 1:
			l = 2
		case 2:
			l = 4

		}
		buf := make([]byte, 4)
		_, err = io.ReadFull(r, buf[4-l:])
		if err != nil {
			return 0, 0, err
		}
		return LENGTH_SPECIAL, binary.BigEndian.Uint32(buf), nil
	default:
		return 0, 0, errors.New("Unsupported len type")
	}
}

func parseRdb(r *bufio.Reader) (msg, error) {
	lb, err := r.ReadByte()
	if err != nil {
		return msg{}, err
	}
	if lb != '$' {
		return msg{}, errors.New("Bad RDB file start: " + string(lb))
	}
	lStr, err := readString(r)
	if err != nil {
		return msg{}, err
	}
	ln, err := strconv.Atoi(lStr)
	if err != nil {
		return msg{}, err
	}
	rdb := make([]byte, ln)
	if n, err := io.ReadFull(r, rdb); n < ln {
		return msg{}, fmt.Errorf("Read less than declared RDB length: %d insteadd of %d", n, ln)
	} else if err != nil {
		return msg{}, err
	}
	return msg{RDB_T, rdb, len(rdb)}, nil

}
