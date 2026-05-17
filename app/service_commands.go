package main

import "fmt"

var configParams = make(map[string]*string)

func init() {
	ping.register()
	echo.register()
	info.register()
	config.register()
}

var ping = command{
	name:          "PING",
	subscribeMode: true,
	handler: func(cl *client, m msg) (result, error) {
		if cl.subscribeMode {
			return result{msg{ARR_STRING_T, []string{"pong", ""}, 0}, false, nil}, nil
		} else {
			return result{msg{STRING_T, "PONG", 0}, false, nil}, nil
		}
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

var info = command{
	name: "INFO",
	handler: func(cl *client, m msg) (result, error) {
		if masterCl == nil {
			return result{msg{BULK_STRING_T,
				`role:master
			master_replid:8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb
            master_repl_offset:0`, 0}, false, nil}, nil
		} else {
			return result{msg{BULK_STRING_T, "role:slave", 0}, false, nil}, nil
		}
	},
}

var config = command{
	name: "CONFIG",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "CONFIG", "GET", "<param name>"); err != nil {
			return result{}, err
		}
		name := args[1]
		val, _ := getConfigParam(name)
		return result{msg{ARR_STRING_T, []string{name, val}, 0}, false, nil}, nil
	},
}

func setConfigParam(name string, value *string) {
	if value != nil {
		fmt.Printf("Config param %s value %s\n", name, *value)
		configParams[name] = value
	}
}

func getConfigParam(name string) (string, bool) {
	val, ok := configParams[name]
	return *val, ok
}
