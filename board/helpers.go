package board

var startingPosition = [boardSize]int8{5, 4, 3, 2, 1, 3, 4, 5,
	6, 6, 6, 6, 6, 6, 6, 6,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	-6, -6, -6, -6, -6, -6, -6, -6,
	-5, -4, -3, -2, -1, -3, -4, -5}

// getPieceSymbols returns a map of numerical to UTF representations of pieces
func getPieceSymbols() map[int8]string {
	return map[int8]string{
		1:  "♚",
		2:  "♛",
		3:  "♝",
		4:  "♞",
		5:  "♜",
		6:  "♟",
		-1: "♔",
		-2: "♕",
		-3: "♗",
		-4: "♘",
		-5: "♖",
		-6: "♙",
	}
}
