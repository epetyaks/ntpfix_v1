package ntpfix

import (
	"context"
	"encoding/binary"
	"net"
	"sync/atomic"
	"time"

	"github.com/beevik/ntp"
)

const ntpEpochOffset = 2208988800

type Service struct {
	servers    []string
	yearOffset int

	ntpOffset atomic.Int64
}

func New(servers []string, yearOffset int) *Service {
	return &Service{
		servers:    servers,
		yearOffset: yearOffset,
	}
}

func (s *Service) Run(ctx context.Context, listenAddr string) error {
	go s.syncLoop(ctx)
	if listenAddr == "" {
		listenAddr = "0.0.0.0:123"
	}
	conn, err := net.ListenPacket("udp", listenAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	buf := make([]byte, 1500)

	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}

		if n < 48 {
			continue
		}

		resp := s.buildResponse(buf[:48])

		_, _ = conn.WriteTo(resp, addr)
	}
}

func (s *Service) syncLoop(ctx context.Context) {
	s.sync()
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			s.sync()
		}
	}
}

func (s *Service) sync() {
	for _, server := range s.servers {
		resp, err := ntp.Query(server)
		if err != nil {
			continue
		}
		s.ntpOffset.Store(
			resp.ClockOffset.Nanoseconds(),
		)
		return
	}
}

func (s *Service) now() time.Time {
	real := time.Now().Add(
		time.Duration(
			s.ntpOffset.Load(),
		),
	)
	return real.AddDate(
		s.yearOffset,
		0,
		0,
	)
}

func (s *Service) buildResponse(
	req []byte,
) []byte {
	resp := make([]byte, 48)

	// LI=0, VN=4, MODE=4(server)
	resp[0] = 0x24

	// Stratum 2
	resp[1] = 2

	// Poll interval
	resp[2] = 6

	// Precision
	resp[3] = 0xEC

	// Originate Timestamp = клиентский Transmit Timestamp
	copy(resp[24:32], req[40:48])

	ts := toNTP(s.now())

	// Reference Timestamp
	binary.BigEndian.PutUint64(
		resp[16:24],
		ts,
	)

	// Receive Timestamp
	binary.BigEndian.PutUint64(
		resp[32:40],
		ts,
	)

	// Transmit Timestamp
	binary.BigEndian.PutUint64(
		resp[40:48],
		ts,
	)

	return resp
}

func toNTP(t time.Time) uint64 {
	sec := uint64(
		t.Unix() + ntpEpochOffset,
	)
	frac := uint64(
		float64(t.Nanosecond()) *
			(1 << 32) / 1e9,
	)
	return (sec << 32) | frac
}
