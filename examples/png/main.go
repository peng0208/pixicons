package main

import (
	"fmt"
	"github.com/peng0208/pixicons"
)

func main() {
	grid := pixicons.GenerateRandom()
	fmt.Println(grid.ToPNGBase64())
	grid.SavePNG("output.png")
}
