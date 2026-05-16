package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
)

type user struct {
	name       string
	props      map[string][]string
	propsNames []string
}

var users = make(map[string]*user)

func init() {
	addUserProp("default", "flags", []string{"nopass"})
	addUserProp("default", "passwords", []string{})

	acl.register()
	auth.register()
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
		case "SETUSER":
			if err := validateNumOfArgs(args, "ACL", "SETUSER", "user", "prop"); err != nil {
				return result{}, err
			}
			uname := args[1]
			prop := args[2]
			if strings.HasPrefix(prop, ">") {
				addUserProp(uname, "passwords", []string{getHash(prop[1:])})
				removeFlag(uname, "nopass")
				cl.authenticated = true
			}
			return result{msg{STRING_T, "OK", 0}, false, nil}, nil
		default:
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
	},
}

var auth = command{
	name:                 "AUTH",
	allowUnauthenticated: true,
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "AUTH", "user", "pwd"); err != nil {
			return result{}, err
		}
		errMsg := "WRONGPASS invalid username-password pair or user is disabled."
		name := args[0]
		u, ok := users[name]
		if !ok {
			return result{}, errors.New(errMsg)
		}
		pwds, ok := u.props["passwords"]
		if !ok {
			return result{}, errors.New(errMsg)
		}
		if slices.Contains(pwds, getHash(args[1])) {
			cl.user = u
			cl.authenticated = true
			return result{msg{STRING_T, "OK", 0}, false, nil}, nil
		} else {
			return result{msg{ERROR_T, errors.New(errMsg), 0}, false, nil}, nil
		}

	},
}

func authenticatedByDefault() bool {
	return slices.Contains(users["default"].props["flags"], "nopass")
}

func addUserProp(uname string, name string, value []string) {
	if u, ok := users[uname]; !ok {
		props := make(map[string][]string)
		props[name] = value
		propNames := []string{name}
		users[uname] = &user{uname, props, propNames}
	} else {
		if _, ok := u.props[name]; !ok {
			u.propsNames = append(u.propsNames, name)
		}
		u.props[name] = value
	}
}

func removeFlag(uname string, name string) {
	u, ok := users[uname]
	if !ok {
		return
	}
	flags, ok1 := u.props["flags"]
	if ok1 {
		newFlags := []string{}
		for i := range flags {
			if flags[i] != name {
				newFlags = append(newFlags, flags[i])
			}
		}
		u.props["flags"] = newFlags
	}
}

func getHash(pwd string) string {
	h := sha256.Sum256([]byte(pwd))
	return hex.EncodeToString(h[:])
}
