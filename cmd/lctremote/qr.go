package main

import (
	"errors"
	"fmt"
	"strings"
)

// pairQRSVG generates a standards-compliant QR Code Model 2 symbol for the
// short-lived LAN pairing URI. The implementation intentionally supports one
// bounded profile only: version 6, error correction L, UTF-8 byte mode. This
// keeps the release self-contained and avoids loading code from a CDN.
func pairQRSVG(payload string) (string, error) {
	modules, err := qrVersion6L([]byte(payload))
	if err != nil {
		return "", err
	}
	const border = 4
	size := len(modules)
	total := size + border*2
	var b strings.Builder
	b.Grow(size*size*16 + 512)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="LCT Remote pairing QR code" shape-rendering="crispEdges">`, total, total)
	b.WriteString(`<title>Scan with LCT Remote Mobile to pair</title><rect width="100%" height="100%" rx="2" fill="#fff"/>`)
	b.WriteString(`<path fill="#101828" d="`)
	for y, row := range modules {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x+border, y+border)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

const qrVersion = 6
const qrSize = qrVersion*4 + 17
const qrMask = 2

var qrExp [256]int
var qrLog [256]int

func init() {
	for i := 0; i < 8; i++ {
		qrExp[i] = 1 << i
	}
	for i := 8; i < 256; i++ {
		qrExp[i] = qrExp[i-4] ^ qrExp[i-5] ^ qrExp[i-6] ^ qrExp[i-8]
	}
	for i := 0; i < 255; i++ {
		qrLog[qrExp[i]] = i
	}
}

func qrGExp(n int) int {
	for n < 0 {
		n += 255
	}
	return qrExp[n%255]
}

func qrVersion6L(data []byte) ([][]bool, error) {
	// Version 6-L has two RS blocks of 68 data + 18 ECC codewords.
	if len(data) > 134 {
		return nil, errors.New("pairing payload is too large for QR profile")
	}
	bits := &qrBitBuffer{}
	bits.put(0b0100, 4) // byte mode
	bits.put(len(data), 8)
	for _, c := range data {
		bits.put(int(c), 8)
	}
	const dataCodewords = 136
	bitLimit := dataCodewords * 8
	for i := 0; i < 4 && bits.length < bitLimit; i++ {
		bits.putBit(false)
	}
	for bits.length%8 != 0 {
		bits.putBit(false)
	}
	pads := []int{0xEC, 0x11}
	for i := 0; len(bits.buf) < dataCodewords; i++ {
		bits.put(pads[i%2], 8)
	}

	dc := [][]int{make([]int, 68), make([]int, 68)}
	for block := 0; block < 2; block++ {
		for i := 0; i < 68; i++ {
			dc[block][i] = int(bits.buf[block*68+i])
		}
	}
	ec := [][]int{qrECC(dc[0], 18), qrECC(dc[1], 18)}
	codewords := make([]int, 0, 172)
	for i := 0; i < 68; i++ {
		codewords = append(codewords, dc[0][i], dc[1][i])
	}
	for i := 0; i < 18; i++ {
		codewords = append(codewords, ec[0][i], ec[1][i])
	}

	matrix := make([][]int8, qrSize)
	for y := range matrix {
		matrix[y] = make([]int8, qrSize)
		for x := range matrix[y] {
			matrix[y][x] = -1
		}
	}
	qrFinder(matrix, 0, 0)
	qrFinder(matrix, qrSize-7, 0)
	qrFinder(matrix, 0, qrSize-7)
	qrAlignment(matrix, 34, 34)
	qrTiming(matrix)
	qrTypeInfo(matrix, qrMask)
	qrMapData(matrix, codewords, qrMask)

	out := make([][]bool, qrSize)
	for y := range out {
		out[y] = make([]bool, qrSize)
		for x := range out[y] {
			out[y][x] = matrix[y][x] == 1
		}
	}
	return out, nil
}

type qrBitBuffer struct {
	buf    []byte
	length int
}

func (b *qrBitBuffer) put(num, length int) {
	for i := 0; i < length; i++ {
		b.putBit(((num >> (length - i - 1)) & 1) == 1)
	}
}
func (b *qrBitBuffer) putBit(bit bool) {
	idx := b.length / 8
	if len(b.buf) <= idx {
		b.buf = append(b.buf, 0)
	}
	if bit {
		b.buf[idx] |= byte(0x80 >> (b.length % 8))
	}
	b.length++
}

func qrECC(data []int, count int) []int {
	generator := []int{1}
	for i := 0; i < count; i++ {
		next := make([]int, len(generator)+1)
		alpha := qrGExp(i)
		for j, v := range generator {
			next[j] ^= v
			if v != 0 {
				next[j+1] ^= qrGExp(qrLog[v] + qrLog[alpha])
			}
		}
		generator = next
	}
	work := make([]int, len(data)+count)
	copy(work, data)
	for i := 0; i < len(data); i++ {
		factor := work[i]
		if factor == 0 {
			continue
		}
		logFactor := qrLog[factor]
		for j, g := range generator {
			if g != 0 {
				work[i+j] ^= qrGExp(logFactor + qrLog[g])
			}
		}
	}
	return append([]int(nil), work[len(data):]...)
}

func qrFinder(m [][]int8, row, col int) {
	for r := -1; r <= 7; r++ {
		y := row + r
		if y < 0 || y >= qrSize {
			continue
		}
		for c := -1; c <= 7; c++ {
			x := col + c
			if x < 0 || x >= qrSize {
				continue
			}
			dark := (r >= 0 && r <= 6 && (c == 0 || c == 6)) ||
				(c >= 0 && c <= 6 && (r == 0 || r == 6)) ||
				(r >= 2 && r <= 4 && c >= 2 && c <= 4)
			if dark {
				m[y][x] = 1
			} else {
				m[y][x] = 0
			}
		}
	}
}

func qrAlignment(m [][]int8, row, col int) {
	if m[row][col] != -1 {
		return
	}
	for r := -2; r <= 2; r++ {
		for c := -2; c <= 2; c++ {
			if r == -2 || r == 2 || c == -2 || c == 2 || (r == 0 && c == 0) {
				m[row+r][col+c] = 1
			} else {
				m[row+r][col+c] = 0
			}
		}
	}
}

func qrTiming(m [][]int8) {
	for r := 8; r < qrSize-8; r++ {
		if m[r][6] == -1 {
			if r%2 == 0 {
				m[r][6] = 1
			} else {
				m[r][6] = 0
			}
		}
	}
	for c := 8; c < qrSize-8; c++ {
		if m[6][c] == -1 {
			if c%2 == 0 {
				m[6][c] = 1
			} else {
				m[6][c] = 0
			}
		}
	}
}

func qrBCHDigit(v int) int {
	n := 0
	for v != 0 {
		n++
		v >>= 1
	}
	return n
}

func qrBCHTypeInfo(data int) int {
	const g15 = (1 << 10) | (1 << 8) | (1 << 5) | (1 << 4) | (1 << 2) | (1 << 1) | 1
	const mask = (1 << 14) | (1 << 12) | (1 << 10) | (1 << 4) | (1 << 1)
	d := data << 10
	for qrBCHDigit(d)-qrBCHDigit(g15) >= 0 {
		d ^= g15 << (qrBCHDigit(d) - qrBCHDigit(g15))
	}
	return ((data << 10) | d) ^ mask
}

func qrTypeInfo(m [][]int8, maskPattern int) {
	// Error correction L has format value 1.
	bits := qrBCHTypeInfo((1 << 3) | maskPattern)
	for i := 0; i < 15; i++ {
		v := int8(0)
		if ((bits >> i) & 1) == 1 {
			v = 1
		}
		if i < 6 {
			m[i][8] = v
		} else if i < 8 {
			m[i+1][8] = v
		} else {
			m[qrSize-15+i][8] = v
		}
		if i < 8 {
			m[8][qrSize-i-1] = v
		} else if i < 9 {
			m[8][15-i] = v
		} else {
			m[8][15-i-1] = v
		}
	}
	m[qrSize-8][8] = 1
}

func qrMaskFunc(pattern, i, j int) bool {
	switch pattern {
	case 0:
		return (i+j)%2 == 0
	case 1:
		return i%2 == 0
	case 2:
		return j%3 == 0
	case 3:
		return (i+j)%3 == 0
	case 4:
		return (i/2+j/3)%2 == 0
	case 5:
		return (i*j)%2+(i*j)%3 == 0
	case 6:
		return ((i*j)%2+(i*j)%3)%2 == 0
	default:
		return ((i*j)%3+(i+j)%2)%2 == 0
	}
}

func qrMapData(m [][]int8, data []int, maskPattern int) {
	inc := -1
	row := qrSize - 1
	bitIndex := 7
	byteIndex := 0
	for col := qrSize - 1; col > 0; col -= 2 {
		if col <= 6 {
			col--
		}
		for {
			for _, c := range []int{col, col - 1} {
				if m[row][c] == -1 {
					dark := false
					if byteIndex < len(data) {
						dark = ((data[byteIndex] >> bitIndex) & 1) == 1
					}
					if qrMaskFunc(maskPattern, row, c) {
						dark = !dark
					}
					if dark {
						m[row][c] = 1
					} else {
						m[row][c] = 0
					}
					bitIndex--
					if bitIndex < 0 {
						byteIndex++
						bitIndex = 7
					}
				}
			}
			row += inc
			if row < 0 || row >= qrSize {
				row -= inc
				inc = -inc
				break
			}
		}
	}
}
