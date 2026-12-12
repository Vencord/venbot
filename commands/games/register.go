package games

import "venbotgo/commands"

const category = "Games"

func Register(r *commands.Registry) {
	addCoinflip(r)
	addHowGay(r)
	addRoll(r)
}
