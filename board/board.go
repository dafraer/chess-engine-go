package board

import (
	"fmt"
	"strings"
)

const boardSize int = 64
const rowSize int = 8
const white = false
const black = true

type Board struct {
	b    [boardSize]int8
	side bool
}

func New(fen string) *Board {
	if fen == "" {
		return &Board{
			b:    startingPosition,
			side: white,
		}
	}
	return &Board{}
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
