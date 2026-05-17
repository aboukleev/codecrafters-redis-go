package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type lenType int

type writeRes struct {
	error
}

type msgWithRespChannel struct {
	msg
	resp chan writeRes
}

const (
	LENGTH_ZERO lenType = iota
	LENGTH_ONE
	LENGTH_FOUR
	LENGTH_SPECIAL
)

var aofIn = make(chan msgWithRespChannel)

func loadPersistedState() {
	dir, ok := getConfigParam("dir")
	dbfilename, ok1 := getConfigParam("dbfilename")
	if ok && ok1 {
		f, err := os.Open(dir + "/" + dbfilename)
		if err != nil {
			fmt.Printf("Error reading rdb file: %v\n", err)
		} else {
			defer f.Close()
			loadRdb(bufio.NewReader(f))
		}
	}
}

func startAofReplication() {
	if val, ok := getConfigParam("appendonly"); ok && val == "yes" {
		dir, ok := getConfigParam("dir")
		if !ok {
			return
		}
		subdir, ok := getConfigParam("appenddirname")
		if !ok {
			return
		}
		path := dir + "/" + subdir
		if err := os.MkdirAll(path, 0o776); err != nil {
			fmt.Printf("Error accessing or creating AOF dir %s: %v\n", path, err)
		}

		appendfilename, ok := getConfigParam("appendfilename")
		if !ok {
			return
		}

		manifpath := path + "/" + appendfilename + ".manifest"
		maniffile, err := os.OpenFile(manifpath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o776)
		if err != nil {
			fmt.Printf("Error accessing manifest file %s: %v\n", manifpath, err)
			return
		}

		seq, err := loadStateFromAof(maniffile, path)
		if err != nil {
			fmt.Printf("Error restoring state from AOF: %v\n", err)
			maniffile.Truncate(0)
		}

		fname := appendfilename + "." + strconv.Itoa(seq+1) + ".incr.aof"
		filepath := path + "/" + fname
		file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o776)
		if err != nil {
			fmt.Printf("Error accessing or creating AOF file %s: %v\n", filepath, err)
			return
		}

		_, err = maniffile.WriteString("file " + fname + " seq " + strconv.Itoa(seq+1) + " type i\n")
		if err != nil {
			fmt.Printf("Error writing manifest file %s: %v\n", manifpath, err)
			return
		}
		maniffile.Close()

		go receiveAofWrites(file)
	}
}

func receiveAofWrites(file *os.File) {
	defer file.Close()

	fmt.Printf("Started saving changes to AOF %s\n", file.Name())

	for {
		select {
		case r, ok := <-aofIn:
			//channel closed
			if !ok {
				return
			}
			_, err := marshal(r.msg, file)
			if err != nil {
				r.resp <- writeRes{err}
				continue
			}

			fmt.Printf("Stored to file\n")

			//flush to disk
			if val, ok := getConfigParam("appendfsync"); ok && val == "always" {
				err = file.Sync()
				if err != nil {
					r.resp <- writeRes{err}
					continue
				}
			}

			r.resp <- writeRes{}
		case <-time.After(1 * time.Second):
			if val, ok := getConfigParam("appendfsync"); ok && val != "always" {
				fmt.Printf("Fsyncing to file\n")
				file.Sync()
			}
		}
	}
}

func writeToAof(m msg, r result) error {
	if val, ok := getConfigParam("appendonly"); !ok || val != "yes" {
		return nil
	}
	if !r.storeWritten {
		return nil
	}
	respChan := make(chan writeRes, 1)
	aofIn <- msgWithRespChannel{m, respChan}
	res, ok := <-respChan
	if !ok {
		return nil
	}
	return res.error
}

// returns seq of the last file
func loadStateFromAof(manifestFile *os.File, dir string) (int, error) {
	r := bufio.NewReader(manifestFile)
	last := 0
	for {
		l, err := r.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
		inf := strings.Split(l, " ")
		//file appendonly.aof.1.incr.aof seq 1 type i
		if len(inf) != 6 {
			return 0, errors.New("Bad AOF metainfo")
		}
		fileName := inf[1]
		seq, err := strconv.Atoi(inf[3])
		if err != nil {
			return 0, err
		}
		last = seq

		if err := loadAof(dir + "/" + fileName); err != nil {
			return 0, err
		}
	}
	return last, nil
}

func loadAof(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for {
		m, err := parseMsg(r)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if m.msgType != ARR_STRING_T || len(m.val.([]string)) == 0 {
			return errors.New("Bad command in AOF.")
		}
		name := strings.ToUpper(m.val.([]string)[0])
		cmd, ok := commands[name]
		if !ok {
			return errors.New("Unsupported command " + name)
		}
		if _, err = cmd.handler(nil, m); err != nil {
			return err
		}
	}
}

func loadRdb(r *bufio.Reader) error {
	buf := make([]byte, 9)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	if "REDIS00" != string(buf[0:7]) {
		return errors.New("ERR Not a REDIS file")
	}

	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}
		switch b {
		case 0xFA:
			fmt.Printf("AUX section:")
			k, v, err := readStringKevValue(r)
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
			readAndStoreValueWithExpiry(r, time.Millisecond)
		case 0xFD:
			fmt.Printf("EXPIRETIME section\n")
			readAndStoreValueWithExpiry(r, time.Second)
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

func readAndStoreValueWithExpiry(r *bufio.Reader, timeUnit time.Duration) error {
	bufSize := 0
	if timeUnit == time.Millisecond {
		bufSize = 8
	} else if timeUnit == time.Second {
		bufSize = 4
	} else {
		return errors.New("ERR Not supported time unit ")
	}
	buf := make([]byte, bufSize)
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return err
	}

	var expiry time.Time
	if timeUnit == time.Millisecond {
		expiry = time.UnixMilli(int64(binary.LittleEndian.Uint64(buf)))
	} else {
		expiry = time.Unix(int64(binary.LittleEndian.Uint64(buf)), 0)
	}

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
	return nil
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
		return "", "", errors.New("ERR Value type not supported")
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

func readLenEncoded(r *bufio.Reader) (lenType, uint32, error) {
	t, v, err := readLength(r)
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
		return 0, 0, errors.New("ERR Unsupported len type")
	}
}

func readLength(r *bufio.Reader) (lenType, byte, error) {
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

func parseRdb(r *bufio.Reader) (msg, error) {
	lb, err := r.ReadByte()
	if err != nil {
		return msg{}, err
	}
	if lb != '$' {
		return msg{}, errors.New("ERR Bad RDB file start: " + string(lb))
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
