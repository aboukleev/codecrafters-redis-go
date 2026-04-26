package main

import (
	"io"
)

func init() {
	ping.register()
	echo.register()
}

var ping = command{
	name: "PING",
	handler: func(cl *client, m msg) (result, error) {
		return result{msg{STRING_T, "PONG", 0}, false, nil}, nil
	},
}

var echo = command{
	name: "ECHO",
	handler: func(cl *client, m msg) (result, error) {
		if err := validateNumOfArgs(m.val.([]string), "ECHO", "arg1"); err != nil {
			return result{}, err
		}
		return result{msg{BULK_STRING_T, m.val.([]string)[1], 0}, false, nil}, nil
	},
}

func handleInfo(args []string, wr io.Writer) (int, error) {
	if masterHost == "" {
		return marshalBulkString(
			`role:master
			master_replid:8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb
            master_repl_offset:0`, wr)
	} else {
		return marshalBulkString("role:slave", wr)
	}

}
