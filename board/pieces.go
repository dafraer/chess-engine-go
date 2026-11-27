package board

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
