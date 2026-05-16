package main

import "strings"

type user struct {
	name  string
	flags map[string]string
}

var users = make(map[string]user)

func init() {
	users["default"] = user{name: "default"}
	acl.register()
}

var acl = command{
	name: "ACL",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ACL", "subcommand"); err != nil {
			return result{}, err
		}
		subc := strings.ToUpper(args[0])
		switch subc {
		case "WHOAMI":
			return result{msg{BULK_STRING_T, cl.user.name, 0}, false, nil}, nil
		default:
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
	},
}
