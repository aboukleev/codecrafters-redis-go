package main

func init() {
	ping.register()
	echo.register()
	info.register()
	pause.register()
	resume.register()
}

var paused bool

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

var pause = command{
	name: "PAUSE",
	handler: func(cl *client, m msg) (result, error) {
		paused = true
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
}

var resume = command{
	name: "RESUME",
	handler: func(cl *client, m msg) (result, error) {
		paused = false
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
}
