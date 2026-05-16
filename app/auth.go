package main

import "strings"

type user struct {
	name       string
	props      map[string][]string
	propsNames []string
}

var users = make(map[string]user)

func init() {
	props := make(map[string][]string)
	props["flags"] = []string{"nopass"}
	props["passwords"] = []string{}
	users["default"] = user{"default", props, []string{"flags", "passwords"}}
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
		case "GETUSER":
			if err := validateNumOfArgs(args, "ACL", "GETUSER", "user"); err != nil {
				return result{}, err
			}
			name := args[1]
			user, ok := users[name]
			if !ok {
				return result{msg{NIL_ARRAY_T, nil, 0}, false, nil}, nil
			}
			resp := []msg{}
			for _, k := range user.propsNames {
				resp = append(resp, msg{BULK_STRING_T, k, 0})
				resp = append(resp, msg{ARR_STRING_T, user.props[k], 0})
			}
			return result{msg{ARRAY_OF_MSG_T, resp, 0}, false, nil}, nil
		default:
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
	},
}
