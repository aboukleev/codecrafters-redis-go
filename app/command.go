package main

type result struct {
	outMsg       msg
	storeWritten bool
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
