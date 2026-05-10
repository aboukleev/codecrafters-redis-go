package main

func init() {
	subscribe.register()
}

var subscribe = command{
	name: "SUBSCRIBE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "SUBSCRIBE", "<topic>"); err != nil {
			return result{}, err
		}
		topic := args[0]
		return result{msg{ARRAY_OF_MSG_T, []msg{
			{BULK_STRING_T, "subscribe", 0},
			{BULK_STRING_T, topic, 0},
			{INT_T, 1, 0},
		}, 0}, false, nil}, nil
	},
}
