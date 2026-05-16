package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func init() {
	multi.register()
	exec.register()
	discard.register()
	watch.register()
	unwatch.register()
}

var multi = command{
	name: "MULTI",
	handler: func(cl *client, m msg) (result, error) {
		cl.transaction.inprogress = true
		cl.transaction.queue = []msg{}
		fmt.Printf("%v. Started transaction.\n", cl)
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
	transactionHandler: func(cl *client, m msg) (result, error) {
		return result{}, errors.New("ERR MULTI after MULTI")
	},
}

var exec = command{
	name: "EXEC",
	handler: func(cl *client, m msg) (result, error) {
		return result{}, errors.New("ERR EXEC without MULTI")
	},
	transactionHandler: func(cl *client, m msg) (result, error) {
		fmt.Printf("%v. Executing transaction\n", cl)
		for k, v := range cl.transaction.watchedKeys {
			if isChangedSince(k, v) {
				fmt.Printf("%v. Watched var %s changed in another transaction. Discarding transaction.\n", cl, k)
				cl.transaction = transaction{}
				return result{msg{NIL_ARRAY_T, nil, 0}, false, nil}, nil
			}
		}
		res := commit(cl.transaction.queue, cl)
		cl.transaction = transaction{}
		return res, nil
	},
}

func commit(cmds []msg, cl *client) result {
	cmdResults := []msg{}
	for _, outCmd := range cmds {
		name := strings.ToUpper(outCmd.val.([]string)[0])
		cmd, ok := commands[name]
		if ok {
			res, err := cmd.handler(cl, outCmd)
			if err != nil {
				cmdResults = append(cmdResults, msg{ERROR_T, err, 0})
			} else {
				cmdResults = append(cmdResults, res.outMsg)
				resendCommandToReplicas(outCmd, res, cl)
			}
		}
	}
	return result{msg{ARRAY_OF_MSG_T, cmdResults, 0}, false, nil}
}

var discard = command{
	name: "DISCARD",
	handler: func(cl *client, m msg) (result, error) {
		return result{}, errors.New("ERR DISCARD without MULTI")
	},
	transactionHandler: func(cl *client, m msg) (result, error) {
		fmt.Printf("%v. Discarded transaction.\n", cl)
		cl.transaction = transaction{}
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
}

var watch = command{
	name: "WATCH",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "WATCH", "key"); err != nil {
			return result{}, err
		}
		keys := args[0:]
		if cl.transaction.watchedKeys == nil {
			cl.transaction.watchedKeys = make(map[string]time.Time)
		}
		for i := range keys {
			cl.transaction.watchedKeys[keys[i]] = time.Now()
		}
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
	transactionHandler: func(cl *client, m msg) (result, error) {
		return result{}, errors.New("ERR watch not allowed inside multi")
	},
}

var unwatch = command{
	name: "UNWATCH",
	handler: func(cl *client, m msg) (result, error) {
		cl.transaction.watchedKeys = nil
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
}
