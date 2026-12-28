package sub

// A small QR Code encoder for the subscription page. It writes the byte
// mode symbols of the QR Code Model 2 standard, choosing the smallest
// version that holds the text and the mask that scans best, and renders
// the result as one SVG path. The algorithm and tables follow the public
// domain reference implementation by Project Nayuki.

import (
	"errors"
	"fmt"
	"strings"
)

type qrECC int

const (
	qrLow qrECC = iota
	qrMedium
	qrQuartile
	qrHigh
)

// formatBits is the two-bit error correction level as it goes into the
// format information of a symbol.
func (e qrECC) formatBits() int {
	return [...]int{1, 0, 3, 2}[e]
}

var qrECCCodewordsPerBlock = [4][41]int{
	{-1, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{-1, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},
	{-1, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{-1, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
}

var qrNumErrorCorrectionBlocks = [4][41]int{
	{-1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},
	{-1, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},
	{-1, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},
	{-1, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},
}

// qrRawDataModules is how many data modules a version has, without the
// function patterns and including the remainder bits.
func qrRawDataModules(ver int) int {
	result := (16*ver+128)*ver + 64
	if ver >= 2 {
		numAlign := ver/7 + 2
		result -= (25*numAlign-10)*numAlign - 55
		if ver >= 7 {
			result -= 36
		}
	}
	return result
}

func qrDataCodewords(ver int, ecl qrECC) int {
	return qrRawDataModules(ver)/8 - qrECCCodewordsPerBlock[ecl][ver]*qrNumErrorCorrectionBlocks[ecl][ver]
}

// qrBitBuffer collects the data bits of a symbol.
type qrBitBuffer struct {
	bits []bool
}

func (b *qrBitBuffer) append(val, length int) {
	for i := length - 1; i >= 0; i-- {
		b.bits = append(b.bits, (val>>i)&1 != 0)
	}
}

// qrVersionFor picks the smallest version that fits text as byte mode with
// count bits of 8 for versions 1 to 9 and 16 from version 10.
func qrVersionFor(text string, ecl qrECC) (int, bool) {
	for ver := 1; ver <= 40; ver++ {
		countBits := 8
		if ver >= 10 {
			countBits = 16
		}
		needed := 4 + countBits + len(text)*8
		if needed <= qrDataCodewords(ver, ecl)*8 {
			return ver, true
		}
	}
	return 0, false
}

// qrDataCodewordsFor builds the data codewords of text in byte mode at the
// given version: the segment header, the bytes, the terminator and the pad
// bytes, in that order.
func qrDataCodewordsFor(text string, ver int, ecl qrECC) []byte {
	var bb qrBitBuffer
	bb.append(0x4, 4) // byte mode
	if ver >= 10 {
		bb.append(len(text), 16)
	} else {
		bb.append(len(text), 8)
	}
	for i := 0; i < len(text); i++ {
		bb.append(int(text[i]), 8)
	}
	capacity := qrDataCodewords(ver, ecl) * 8
	terminator := 4
	if capacity-len(bb.bits) < terminator {
		terminator = capacity - len(bb.bits)
	}
	bb.append(0, terminator)
	bb.append(0, (8-len(bb.bits)%8)%8)

	codewords := make([]byte, 0, capacity/8)
	for i := 0; i < len(bb.bits); i += 8 {
		var c byte
		for j := 0; j < 8; j++ {
			c <<= 1
			if bb.bits[i+j] {
				c |= 1
			}
		}
		codewords = append(codewords, c)
	}
	for pad := byte(0xEC); len(codewords) < capacity/8; pad ^= 0xEC ^ 0x11 {
		codewords = append(codewords, pad)
	}
	return codewords
}

// qrReedSolomonMultiply multiplies two field elements modulo
// GF(2^8) with the polynomial 0x11D.
func qrReedSolomonMultiply(x, y byte) byte {
	var z byte
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x1D)
		z ^= ((y >> uint(i)) & 1) * x
	}
	return z
}

func qrReedSolomonDivisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < len(result); j++ {
			result[j] = qrReedSolomonMultiply(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = qrReedSolomonMultiply(root, 0x02)
	}
	return result
}

func qrReedSolomonRemainder(data, divisor []byte) []byte {
	result := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i, coef := range divisor {
			result[i] ^= qrReedSolomonMultiply(coef, factor)
		}
	}
	return result
}

type qrCode struct {
	version    int
	size       int
	ecl        qrECC
	modules    [][]bool
	isFunction [][]bool
	mask       int
}

func newQrCode(ver int, ecl qrECC, data []byte, msk int) (*qrCode, error) {
	if len(data) != qrDataCodewords(ver, ecl) {
		return nil, errors.New("qr: wrong data length")
	}
	size := ver*4 + 17
	qr := &qrCode{version: ver, size: size, ecl: ecl, mask: -1}
	qr.modules = make([][]bool, size)
	qr.isFunction = make([][]bool, size)
	for i := range qr.modules {
		qr.modules[i] = make([]bool, size)
		qr.isFunction[i] = make([]bool, size)
	}
	qr.drawFunctionPatterns()
	qr.drawCodewords(qr.addECCAndInterleave(data))
	if msk == -1 {
		minPenalty := 1 << 30
		for i := 0; i < 8; i++ {
			qr.applyMask(i)
			qr.drawFormatBits(i)
			penalty := qr.penaltyScore()
			if penalty < minPenalty {
				qr.mask = i
				minPenalty = penalty
			}
			qr.applyMask(i)
		}
	} else {
		qr.mask = msk
	}
	qr.applyMask(qr.mask)
	qr.drawFormatBits(qr.mask)
	qr.isFunction = nil
	return qr, nil
}

func (q *qrCode) setFunctionModule(x, y int, dark bool) {
	q.modules[y][x] = dark
	q.isFunction[y][x] = true
}

func (q *qrCode) drawFunctionPatterns() {
	for i := 0; i < q.size; i++ {
		q.setFunctionModule(6, i, i%2 == 0)
		q.setFunctionModule(i, 6, i%2 == 0)
	}
	q.drawFinderPattern(3, 3)
	q.drawFinderPattern(q.size-4, 3)
	q.drawFinderPattern(3, q.size-4)

	positions := q.alignmentPatternPositions()
	for i := 0; i < len(positions); i++ {
		for j := 0; j < len(positions); j++ {
			if (i == 0 && j == 0) || (i == 0 && j == len(positions)-1) || (i == len(positions)-1 && j == 0) {
				continue
			}
			q.drawAlignmentPattern(positions[i], positions[j])
		}
	}
	q.drawFormatBits(0)
	q.drawVersion()
}

func (q *qrCode) alignmentPatternPositions() []int {
	if q.version == 1 {
		return nil
	}
	numAlign := q.version/7 + 2
	step := ((q.version*8 + numAlign*3 + 5) / (numAlign*4 - 4)) * 2
	result := []int{6}
	for pos := q.size - 7; len(result) < numAlign; pos -= step {
		result = append(result[:1], append([]int{pos}, result[1:]...)...)
	}
	return result
}

func (q *qrCode) drawFormatBits(mask int) {
	data := q.ecl.formatBits()<<3 | mask
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	for i := 0; i <= 5; i++ {
		q.setFunctionModule(8, i, qrBit(bits, i))
	}
	q.setFunctionModule(8, 7, qrBit(bits, 6))
	q.setFunctionModule(8, 8, qrBit(bits, 7))
	q.setFunctionModule(7, 8, qrBit(bits, 8))
	for i := 9; i < 15; i++ {
		q.setFunctionModule(14-i, 8, qrBit(bits, i))
	}
	for i := 0; i < 8; i++ {
		q.setFunctionModule(q.size-1-i, 8, qrBit(bits, i))
	}
	for i := 8; i < 15; i++ {
		q.setFunctionModule(8, q.size-15+i, qrBit(bits, i))
	}
	q.setFunctionModule(8, q.size-8, true)
}

func (q *qrCode) drawVersion() {
	if q.version < 7 {
		return
	}
	rem := q.version
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	bits := q.version<<12 | rem
	for i := 0; i < 18; i++ {
		color := qrBit(bits, i)
		a := q.size - 11 + i%3
		b := i / 3
		q.setFunctionModule(a, b, color)
		q.setFunctionModule(b, a, color)
	}
}

func (q *qrCode) drawFinderPattern(x, y int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			dist := maxInt(absInt(dx), absInt(dy))
			xx, yy := x+dx, y+dy
			if xx >= 0 && xx < q.size && yy >= 0 && yy < q.size {
				q.setFunctionModule(xx, yy, dist != 2 && dist != 4)
			}
		}
	}
}

func (q *qrCode) drawAlignmentPattern(x, y int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			q.setFunctionModule(x+dx, y+dy, maxInt(absInt(dx), absInt(dy)) != 1)
		}
	}
}

func (q *qrCode) addECCAndInterleave(data []byte) []byte {
	numBlocks := qrNumErrorCorrectionBlocks[q.ecl][q.version]
	blockECCLen := qrECCCodewordsPerBlock[q.ecl][q.version]
	rawCodewords := qrRawDataModules(q.version) / 8
	numShortBlocks := numBlocks - rawCodewords%numBlocks
	shortBlockLen := rawCodewords / numBlocks

	blocks := make([][]byte, 0, numBlocks)
	divisor := qrReedSolomonDivisor(blockECCLen)
	for i, k := 0, 0; i < numBlocks; i++ {
		datLen := shortBlockLen - blockECCLen
		if i >= numShortBlocks {
			datLen++
		}
		dat := append([]byte(nil), data[k:k+datLen]...)
		k += datLen
		ecc := qrReedSolomonRemainder(dat, divisor)
		if i < numShortBlocks {
			dat = append(dat, 0)
		}
		blocks = append(blocks, append(dat, ecc...))
	}
	result := make([]byte, 0, rawCodewords)
	for i := 0; i < len(blocks[0]); i++ {
		for j, block := range blocks {
			if i != shortBlockLen-blockECCLen || j >= numShortBlocks {
				result = append(result, block[i])
			}
		}
	}
	return result
}

func (q *qrCode) drawCodewords(data []byte) {
	i := 0
	for right := q.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < q.size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := (right+1)&2 == 0
				y := vert
				if upward {
					y = q.size - 1 - vert
				}
				if !q.isFunction[y][x] && i < len(data)*8 {
					q.modules[y][x] = qrBit(int(data[i>>3]), 7-(i&7))
					i++
				}
			}
		}
	}
}

func (q *qrCode) applyMask(mask int) {
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			var invert bool
			switch mask {
			case 0:
				invert = (x+y)%2 == 0
			case 1:
				invert = y%2 == 0
			case 2:
				invert = x%3 == 0
			case 3:
				invert = (x+y)%3 == 0
			case 4:
				invert = (x/3+y/2)%2 == 0
			case 5:
				invert = x*y%2+x*y%3 == 0
			case 6:
				invert = (x*y%2+x*y%3)%2 == 0
			case 7:
				invert = ((x+y)%2+x*y%3)%2 == 0
			}
			if !q.isFunction[y][x] && invert {
				q.modules[y][x] = !q.modules[y][x]
			}
		}
	}
}

func (q *qrCode) penaltyScore() int {
	result := 0
	for y := 0; y < q.size; y++ {
		runColor := false
		runX := 0
		runHistory := [7]int{}
		for x := 0; x < q.size; x++ {
			if q.modules[y][x] == runColor {
				runX++
				if runX == 5 {
					result += 3
				} else if runX > 5 {
					result++
				}
			} else {
				q.finderPenaltyAddHistory(runX, &runHistory)
				if !runColor {
					result += q.finderPenaltyCountPatterns(&runHistory) * 40
				}
				runColor = q.modules[y][x]
				runX = 1
			}
		}
		result += q.finderPenaltyTerminateAndCount(runColor, runX, &runHistory) * 40
	}
	for x := 0; x < q.size; x++ {
		runColor := false
		runY := 0
		runHistory := [7]int{}
		for y := 0; y < q.size; y++ {
			if q.modules[y][x] == runColor {
				runY++
				if runY == 5 {
					result += 3
				} else if runY > 5 {
					result++
				}
			} else {
				q.finderPenaltyAddHistory(runY, &runHistory)
				if !runColor {
					result += q.finderPenaltyCountPatterns(&runHistory) * 40
				}
				runColor = q.modules[y][x]
				runY = 1
			}
		}
		result += q.finderPenaltyTerminateAndCount(runColor, runY, &runHistory) * 40
	}
	for y := 0; y < q.size-1; y++ {
		for x := 0; x < q.size-1; x++ {
			color := q.modules[y][x]
			if color == q.modules[y][x+1] && color == q.modules[y+1][x] && color == q.modules[y+1][x+1] {
				result += 3
			}
		}
	}
	dark := 0
	for _, row := range q.modules {
		for _, c := range row {
			if c {
				dark++
			}
		}
	}
	total := q.size * q.size
	k := (absInt(dark*20-total*10)+total-1)/total - 1
	result += k * 10
	return result
}

func (q *qrCode) finderPenaltyCountPatterns(runHistory *[7]int) int {
	n := runHistory[1]
	core := n > 0 && runHistory[2] == n && runHistory[3] == n*3 && runHistory[4] == n && runHistory[5] == n
	result := 0
	if core && runHistory[0] >= n*4 && runHistory[6] >= n {
		result++
	}
	if core && runHistory[6] >= n*4 && runHistory[0] >= n {
		result++
	}
	return result
}

func (q *qrCode) finderPenaltyTerminateAndCount(currentRunColor bool, currentRunLength int, runHistory *[7]int) int {
	if currentRunColor {
		q.finderPenaltyAddHistory(currentRunLength, runHistory)
		currentRunLength = 0
	}
	currentRunLength += q.size
	q.finderPenaltyAddHistory(currentRunLength, runHistory)
	return q.finderPenaltyCountPatterns(runHistory)
}

func (q *qrCode) finderPenaltyAddHistory(currentRunLength int, runHistory *[7]int) {
	if runHistory[0] == 0 {
		currentRunLength += q.size
	}
	copy(runHistory[1:], runHistory[:6])
	runHistory[0] = currentRunLength
}

func qrBit(x, i int) bool {
	return (x>>uint(i))&1 != 0
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// qrSymbol encodes text as a QR Code symbol with medium error correction.
func qrSymbol(text string) (*qrCode, error) {
	ver, ok := qrVersionFor(text, qrMedium)
	if !ok {
		return nil, errors.New("qr: text too long")
	}
	return newQrCode(ver, qrMedium, qrDataCodewordsFor(text, ver, qrMedium), -1)
}

// qrResult is the drawn symbol: the width of the square in modules with the
// four-module quiet zone, and the path of its dark modules.
type qrResult struct {
	ViewBox int
	Path    string
}

// qrSVGPath encodes text and returns it as an SVG path in module units,
// with the standard four-module quiet border around the symbol.
func qrSVGPath(text string) (qrResult, error) {
	symbol, err := qrSymbol(text)
	if err != nil {
		return qrResult{}, err
	}
	const border = 4
	var path strings.Builder
	for y := 0; y < symbol.size; y++ {
		for x := 0; x < symbol.size; x++ {
			if symbol.modules[y][x] {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+border, y+border)
			}
		}
	}
	return qrResult{ViewBox: symbol.size + border*2, Path: path.String()}, nil
}
