package main

// autoRAM picks the game's memory from the computer's RAM (same rule as the Linux setup).
func autoRAM(totalMB int) int {
	switch {
	case totalMB < 7000:
		return 3072
	case totalMB < 12000:
		return 4096
	}
	return 6144
}
