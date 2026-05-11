package main

import (
	"strconv"
)

type sortedSetMember struct {
	key   string
	score float64
}

var sortedSets = make(map[string][]sortedSetMember)

func init() {
	zadd.register()
}

var zadd = command{
	name: "ZADD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZADD", "key", "score", "member"); err != nil {
			return result{}, err
		}
		key := args[0]
		score, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return result{}, err
		}
		member := args[2]
		sortedSets[key] = append(sortedSets[key], sortedSetMember{member, score})
		return result{msg{INT_T, 1, 0}, true, nil}, nil
	},
}
