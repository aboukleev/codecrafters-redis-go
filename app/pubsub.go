package main

import "fmt"

var subs = make(map[string][]*client)
var clientSubs = make(map[*client][]string)

func init() {
	subscribe.register()
	publish.register()
	unsubscribe.register()
}

var subscribe = command{
	name: "SUBSCRIBE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "SUBSCRIBE", "<topic>"); err != nil {
			return result{}, err
		}
		topic := args[0]

		subs[topic] = append(subs[topic], cl)
		clientSubs[cl] = append(clientSubs[cl], topic)
		cl.subscribeMode = true

		return result{msg{ARRAY_OF_MSG_T, []msg{
			{BULK_STRING_T, "subscribe", 0},
			{BULK_STRING_T, topic, 0},
			{INT_T, len(clientSubs[cl]), 0},
		}, 0}, false, nil}, nil
	},
	subscribeMode: true,
}

var publish = command{
	name: "PUBLISH",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "PUBLISH", "topic", "message"); err != nil {
			return result{}, err
		}
		topic := args[0]
		message := args[1]
		for _, cl := range subs[topic] {
			if _, err := marshal(msg{ARR_STRING_T, []string{"message", topic, message}, 0}, cl.conn); err != nil {
				fmt.Printf("%v. Error publishing to client. %v", cl, err)
			}
		}
		return result{msg{INT_T, len(subs[topic]), 0}, false, nil}, nil
	},
}

var unsubscribe = command{
	name: "UNSUBSCRIBE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "UNSUBSCRIBE", "<topic>"); err != nil {
			return result{}, err
		}
		topic := args[0]

		subs[topic] = remove(subs[topic], cl)
		clientSubs[cl] = remove(clientSubs[cl], topic)
		cl.subscribeMode = false

		return result{msg{ARRAY_OF_MSG_T, []msg{
			{BULK_STRING_T, "unsubscribe", 0},
			{BULK_STRING_T, topic, 0},
			{INT_T, len(clientSubs[cl]), 0},
		}, 0}, false, nil}, nil
	},
	subscribeMode: true,
}

func remove[T comparable](l []T, m T) []T {
	nl := make([]T, 0, len(l))
	for i := range l {
		if l[i] != m {
			nl = append(nl, l[i])
		}
	}
	return nl
}
