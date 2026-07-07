package main

import (
	"github.com/arashrasoulzadeh/xli/cmd"
	"github.com/arashrasoulzadeh/xli/internal/log"
)

func main() {
	log.InitializeLog()
	cmd.Execute()
}
