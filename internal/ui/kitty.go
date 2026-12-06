package ui

import (
	"encoding/base64"
	"fmt"
	"image/color"
	"strings"
)

// Icons are drawn with the Kitty graphics protocol's Unicode placeholders.
// Each image is sent once with an ID. A cell shows part of it when it holds
// U+10EEEE with its foreground colour set to the ID and combining marks that
// give the row and column. An icon covers two columns of one row.
const (
	_placeholder = "\U0010EEEE"
	_row0        = "̅"
	_col0        = "̅"
	_col1        = "̍"
	_chunkSize   = 4096
)

// transmit returns the escape sequences that send a PNG as image id and
// create its two-cell placement. q=2 keeps the terminal from replying.
func transmit(id uint32, png []byte) string {
	data := base64.StdEncoding.EncodeToString(png)
	var b strings.Builder
	for i := 0; i < len(data); i += _chunkSize {
		end := min(i+_chunkSize, len(data))
		more := 0
		if end < len(data) {
			more = 1
		}
		if i == 0 {
			fmt.Fprintf(&b, "\x1b_Ga=T,f=100,t=d,i=%d,U=1,c=2,r=1,q=2,m=%d;%s\x1b\\", id, more, data[i:end])
		} else {
			fmt.Fprintf(&b, "\x1b_Gm=%d,q=2;%s\x1b\\", more, data[i:end])
		}
	}
	return b.String()
}

// placeholder returns two cells showing image id over background bg.
func placeholder(id uint32, bg color.Color) string {
	r, g, b, _ := bg.RGBA()
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm\x1b[38;2;%d;%d;%dm%s%s%s%s%s%s\x1b[0m",
		r>>8, g>>8, b>>8, (id>>16)&0xff, (id>>8)&0xff, id&0xff,
		_placeholder, _row0, _col0, _placeholder, _row0, _col1)
}
