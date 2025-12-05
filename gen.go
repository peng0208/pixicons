package pixicons

import (
	"crypto/md5"
	"fmt"
	"time"
)

func getRandomColor(hash string) string {
	r := hash[0]
	g := hash[1]
	b := hash[2]
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

func getRandomMode(hash string) TransformMode {
	return TransformMode(hash[0] % 4)
}

func GenerateRandom() Grid {
	sum := md5.Sum(fmt.Appendf(nil, "%d", time.Now().UnixNano()))
	hash := fmt.Sprintf("%x", sum)

	base := fromHash(hash)
	mode := getRandomMode(hash)
	fgHex := getRandomColor(hash)
	bgHex := ""

	grid8 := base.expandTo8x8(mode)
	return Grid{grid8, fgHex, bgHex}

}
