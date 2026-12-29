// Command cx is cx of skycoin-cx with the tcell library, sys/tcell.
package main

import (
	cxtcell "github.com/skycoin/cx-tcell"
	cx "github.com/skycoin/skycoin-cx/t8-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxtcell.Library()) }
