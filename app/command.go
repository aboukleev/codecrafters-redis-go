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
}

var commands = map[string]command{}

func (cmd command) register() {
	commands[cmd.name] = cmd
}
