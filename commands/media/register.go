package media

import "venbotgo/commands"

const category = "Media"

type group struct {
	*commands.Registry
}

func Register(registry *commands.Registry) {
	r := group{registry}

	r.addAnti()
	r.addBlobcatCozy()
	r.addGIF()
	r.addMinky()
}
