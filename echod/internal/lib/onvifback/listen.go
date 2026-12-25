package onvifback

import (
	"context"
	"encoding/binary"
	"github.com/HuskerMinion/techo5/echod/internal/lib/g711"
	"github.com/pion/rtp"
	"io"
)

// Listen opens an ordinary RTSP session, without requesting a backchannel.
// Receive only. Raw mono 8 kHz frames are delivered until Done closes.
func Listen(ctx context.Context, addr, user, password string) (*Session, error) {
	return connect(ctx, addr, user, password, true)
}

func (s *Session) Audio() <-chan []int16 { return s.incoming }

func (s *Session) receivePacket() error {
	var hdr [4]byte
	if _, err := io.ReadFull(s.br, hdr[:]); err != nil {
		return err
	}
	n := int(binary.BigEndian.Uint16(hdr[2:]))
	if hdr[1] != s.channel || n > 4096 {
		_, err := s.br.Discard(n)
		return err
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(s.br, buf); err != nil {
		return err
	}
	var packet rtp.Packet
	if packet.Unmarshal(buf) != nil || packet.Version != 2 || packet.PayloadType != s.pt || len(packet.Payload) == 0 || len(packet.Payload) > 1600 {
		return nil
	}
	decode := g711.ULawDecode
	if s.alaw {
		decode = g711.ALawDecode
	}
	samples := make([]int16, len(packet.Payload))
	for i, v := range packet.Payload {
		samples[i] = decode(v)
	}
	// Bound latency when the speaker is busy.
	select {
	case s.incoming <- samples:
	default:
	}
	return nil
}
