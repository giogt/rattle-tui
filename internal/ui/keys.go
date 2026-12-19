package ui

// Key is a game action decoded from terminal input.
type Key int

const (
	KeyUp Key = iota
	KeyDown
	KeyLeft
	KeyRight
	KeySpeed
	KeyPause
	KeyRestart
	KeyQuit
)

// Parser turns raw terminal bytes into keys. It keeps incomplete escape
// sequences between calls to Feed, so arrow keys work even when their bytes
// arrive in separate reads.
type Parser struct {
	pending []byte
}

// Feed adds bytes from the terminal and returns every complete key found.
func (p *Parser) Feed(data []byte) []Key {
	p.pending = append(p.pending, data...)
	var keys []Key

parse:
	for len(p.pending) > 0 {
		b := p.pending[0]

		if b == 0x1b {
			if len(p.pending) == 1 {
				break parse
			}

			switch p.pending[1] {
			case '[':
				// CSI sequence: parameters/intermediates followed by a
				// final byte in the range 0x40-0x7e.
				end := -1
				for i := 2; i < len(p.pending); i++ {
					if p.pending[i] >= 0x40 && p.pending[i] <= 0x7e {
						end = i
						break
					}
				}
				if end == -1 {
					// Avoid growing forever on malformed input.
					if len(p.pending) > 64 {
						p.pending = p.pending[:0]
					}
					break parse
				}
				if end == 2 {
					if k, ok := arrowKey(p.pending[2]); ok {
						keys = append(keys, k)
					}
				}
				p.pending = p.pending[end+1:]
				continue

			case 'O':
				// SS3 sequence, sent for arrows in application cursor mode.
				if len(p.pending) < 3 {
					break parse
				}
				if k, ok := arrowKey(p.pending[2]); ok {
					keys = append(keys, k)
				}
				p.pending = p.pending[3:]
				continue

			default:
				// A bare Escape or an unknown sequence: drop the Escape and
				// let the following bytes be parsed normally.
				p.pending = p.pending[1:]
				continue
			}
		}

		p.pending = p.pending[1:]
		if k, ok := byteKey(b); ok {
			keys = append(keys, k)
		}
	}

	if len(p.pending) == 0 {
		p.pending = p.pending[:0]
	}
	return keys
}

func arrowKey(b byte) (Key, bool) {
	switch b {
	case 'A':
		return KeyUp, true
	case 'B':
		return KeyDown, true
	case 'C':
		return KeyRight, true
	case 'D':
		return KeyLeft, true
	default:
		return 0, false
	}
}

func byteKey(b byte) (Key, bool) {
	switch b {
	case 'w', 'W':
		return KeyUp, true
	case 's', 'S':
		return KeyDown, true
	case 'a', 'A':
		return KeyLeft, true
	case 'd', 'D':
		return KeyRight, true
	case '\t':
		return KeySpeed, true
	case 'p', 'P', ' ':
		return KeyPause, true
	case 'r', 'R':
		return KeyRestart, true
	case 'q', 'Q', 0x03: // Ctrl+C arrives as a byte in raw mode
		return KeyQuit, true
	default:
		return 0, false
	}
}
