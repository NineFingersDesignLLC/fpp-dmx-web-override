package main

import "time"

const inputTimeout = 250 * time.Millisecond
const standalonePeriod = 33333 * time.Microsecond

type packet struct {
	data frame
	size int // includes start code
	at   time.Time
}

type source struct {
	last     time.Time
	clearing int
}

// A single writer switches sources. Never copy stale XLR slots into web-only frames.
func (s *source) next(now time.Time, p *packet, q *cue, ignore bool) (packet, string) {
	valid := q != nil && now.Before(q.until) && q.slots.count > 0
	if !ignore {
		if p != nil && now.Sub(p.at) < inputTimeout {
			s.last = p.at
			s.clearing = 0
			result := *p
			if valid {
				// Match the gateway's all-or-nothing minimum packet length check.
				for i := p.size; i <= 512; i++ {
					if q.slots.mask.contains(i) {
						return result, "XLR · frame too short for override"
					}
				}
				result.data = merge(p.data, q, now)
				return result, "XLR + web"
			}
			return result, "XLR"
		}
		if !s.last.IsZero() && now.Sub(s.last) < inputTimeout {
			return packet{}, ""
		}
	}
	if valid {
		s.clearing = 3
		return packet{data: merge(frame{}, q, now), size: 513}, "Web only"
	}
	if s.clearing > 0 {
		s.clearing--
		return packet{size: 513}, "Clearing web output"
	}
	return packet{}, ""
}

// End standalone output with zero frames even when settings change mid-cue.
func (s *source) finish(write func([]byte) error) error {
	for s.clearing > 0 {
		if err := write(make([]byte, 513)); err != nil {
			return err
		}
		s.clearing--
	}
	return nil
}
