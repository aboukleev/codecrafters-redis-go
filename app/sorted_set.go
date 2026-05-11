package main

import (
	"strconv"
)

var sortedSets = make(map[string]map[string]float64)

func init() {
	zadd.register()
	zrank.register()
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

var zrank = command{
	name: "ZRANK",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZRANK", "key", "member"); err != nil {
			return result{}, err
		}
		key := args[0]
		member := args[1]
		if _, ok := sortedSets[key]; !ok {
			return result{msg{NIL_BULK_STRING_T, 0, 0}, false, nil}, nil
		}
		if val, ok := sortedSets[key][member]; !ok {
			return result{msg{NIL_BULK_STRING_T, 0, 0}, false, nil}, nil
		} else {
			r := 0
			for k, v := range sortedSets[key] {
				if v < val {
					r++
				} else if v == val && k < member {
					r++
				}
			}
			return result{msg{INT_T, r, 0}, false, nil}, nil
		}
	},
}
