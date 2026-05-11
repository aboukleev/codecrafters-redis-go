package main

import (
	"strconv"
)

var sortedSets = make(map[string]map[string]float64)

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
		if _, ok := sortedSets[key]; !ok {
			sortedSets[key] = make(map[string]float64)
		}
		if _, ok := sortedSets[key][member]; ok {
			sortedSets[key][member] = score
			return result{msg{INT_T, 0, 0}, true, nil}, nil
		} else {
			sortedSets[key][member] = score
			return result{msg{INT_T, 1, 0}, true, nil}, nil
		}

	},
}
