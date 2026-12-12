package owner

import "venbotgo/commands"

const category = "Owner"

func Register(r *commands.Registry) {
	addRestart(r)
	addSay(r)
}
