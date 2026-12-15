package bus

import "time"

// maxResyncBuffer caps how much unparsable garbage we hold while hunting for
// frame alignment. Four frames' worth is plenty on a 9600 baud line.
const maxResyncBuffer = 64

// StaleGap is how long the line must stay silent before leftover bytes count
// as the remains of a broken telegram. A telegram takes about 4 ms at
// 9600 baud, but the USB adapter delivers it in pieces: a raw capture at the
// layout on 2026-12-13 had single telegrams arrive in two parts 53 and 56 ms
// apart. The read timeout of 50 ms is therefore too short to call a gap a
// frame boundary; 200 ms is well clear of that and still shorter than the
// 400 ms rhythm of a handheld.
const StaleGap = 200 * time.Millisecond

// Parser reassembles the byte stream from the interface into telegrams.
//
// The line carries no start or stop markers, so alignment can only be found
// through the checksum. After a desync we therefore require two consecutive
// valid telegrams before trusting the alignment again — a single valid-looking
// quadruple happens by chance roughly once in 256 bytes.
type Parser struct {
	buf    []byte
	locked bool
	last   time.Time // when the last byte arrived

	// Dropped counts bytes discarded while hunting for alignment; the bus
	// debug page surfaces this as a line-quality indicator.
	Dropped int
}

// Feed appends received bytes and returns every telegram that could be decoded.
func (p *Parser) Feed(b []byte) []Frame {
	if len(b) > 0 {
		p.last = time.Now()
	}
	p.buf = append(p.buf, b...)
	var out []Frame

	for {
		if !p.locked {
			off, ok := p.findAlignment()
			if !ok {
				break
			}
			p.Dropped += off
			p.buf = p.buf[off:]
			p.locked = true
		}
		if len(p.buf) < FrameLen {
			break
		}
		f, ok := Decode(p.buf[:FrameLen])
		if !ok {
			// Lost alignment: drop a single byte and hunt again.
			p.locked = false
			p.Dropped++
			p.buf = p.buf[1:]
			continue
		}
		out = append(out, f)
		p.buf = p.buf[FrameLen:]
	}

	if !p.locked && len(p.buf) > maxResyncBuffer {
		drop := len(p.buf) - maxResyncBuffer
		p.Dropped += drop
		p.buf = p.buf[drop:]
	}
	return out
}

// findAlignment looks for an offset where two telegrams in a row validate.
func (p *Parser) findAlignment() (int, bool) {
	for off := 0; off+2*FrameLen <= len(p.buf); off++ {
		if _, ok := Decode(p.buf[off:]); !ok {
			continue
		}
		if _, ok := Decode(p.buf[off+FrameLen:]); ok {
			return off, true
		}
	}
	return 0, false
}

// Reset clears all buffered bytes and forces a fresh hunt for alignment.
func (p *Parser) Reset() {
	p.buf = p.buf[:0]
	p.locked = false
}

// FlushIdle is called by the read loop when the line has fallen silent. A gap
// in the stream is itself a frame boundary, so a lone telegram waiting for
// confirmation can be released instead of being held back until the next one
// happens to arrive.
//
// Bytes that are still left over once the line has been silent for StaleGap
// are the remains of a broken telegram and are dropped. Kept, they would be
// read as the start of the next telegram — and the shift goes unnoticed: read
// one byte late, ADR DATA XOR plus the next command byte always checks out
// when two telegrams with the same command follow each other. That happened
// at the layout on 2026-12-13: three stale bytes turned a handheld's two
// telegrams for turnout 1 into "turnout 3", "loco 1" and "loco 0".
func (p *Parser) FlushIdle(now time.Time) []Frame {
	if out := p.flushLoneFrame(); out != nil {
		return out
	}
	if len(p.buf) > 0 && now.Sub(p.last) >= StaleGap {
		p.Dropped += len(p.buf)
		p.buf = p.buf[:0]
	}
	return nil
}

// flushLoneFrame releases a single valid telegram that is waiting, unlocked,
// for a second one to confirm the alignment.
func (p *Parser) flushLoneFrame() []Frame {
	if p.locked || len(p.buf) != FrameLen {
		return nil
	}
	f, ok := Decode(p.buf)
	if !ok {
		return nil
	}
	p.buf = p.buf[:0]
	p.locked = true
	return []Frame{f}
}
