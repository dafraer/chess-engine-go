package board

import (
	"fmt"
	"strings"
)

const boardSize int = 64
const rowSize int = 8

type Board struct {
	b    [boardSize]int8
	side bool
}

func New(fen string) *Board {
	var b [boardSize]int8
	if fen == "" {
		b = [boardSize]int8{5, 4, 3, 2, 1, 3, 4, 5,
			6, 6, 6, 6, 6, 6, 6, 6,
			0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0,
			-6, -6, -6, -6, -6, -6, -6, -6,
			-5, -4, -3, -2, -1, -3, -4, -5}
	}
	return &Board{b: b}
}

func (b *Board) String() string {
	res := strings.Builder{}
	for i := boardSize - rowSize; i >= 0; i -= 8 {
		res.WriteByte(byte('0' + i/8 + 1))
		res.WriteRune(' ')
		for j := 0; j < rowSize; j++ {
			res.WriteString(fmt.Sprintf("%s ", getPieceSymbols()[b.b[i+j]]))
		}
		res.WriteString("\n")
	}
	res.WriteString("  a b c d e f g h")
	return res.String()
}
