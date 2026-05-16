package main

type result struct {
	//msg to send by server
	outMsg msg
	//if command has written to the store
	storeWritten bool
	//commands to execute by server
	outCmds []msg
}

type handler func(cl *client, m msg) (result, error)

type command struct {
	name string
	handler
	transactionHandler   handler
	subscribeMode        bool
	allowUnauthenticated bool
}

var commands = map[string]command{}

func (cmd command) register() {
	if cmd.transactionHandler == nil {
		cmd.transactionHandler = func(cl *client, m msg) (result, error) {
			cl.transaction.queue = append(cl.transaction.queue, m)
			return result{msg{STRING_T, "QUEUED", 0}, false, nil}, nil
		}
	}
	commands[cmd.name] = cmd
}
