package onvifback

import (
	"bufio"
	"context"
	"fmt"
	"github.com/HuskerMinion/techo5/echod/internal/lib/g711"
	"net"
	"strings"
	"testing"
	"time"
)

func TestVisitorAudio(t *testing.T) {
	for _, codec := range []string{"PCMA", "PCMU"} {
		t.Run(codec, func(t *testing.T) {
			ln, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			defer ln.Close()
			done := make(chan error, 1)
			go func() {
				c, e := ln.Accept()
				if e != nil {
					done <- e
					return
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(4 * time.Second))
				br := bufio.NewReader(c)
				for _, method := range []string{"DESCRIBE", "SETUP", "PLAY", "TEARDOWN"} {
					req, h, _, e := readMessage(br)
					if e != nil || !strings.HasPrefix(req, method+" ") || h["require"] != "" {
						done <- fmt.Errorf("bad %s %q %v", method, req, e)
						return
					}
					if method == "TEARDOWN" {
						done <- nil
						return
					}
					body := ""
					if method == "DESCRIBE" {
						body = "v=0\r\nm=audio 0 RTP/AVP 98\r\na=control:visitor\r\na=rtpmap:98 " + codec + "/8000\r\n"
					}
					fmt.Fprintf(c, "RTSP/1.0 200 OK\r\nCSeq: %s\r\nTransport: RTP/AVP/TCP;unicast;interleaved=4-5\r\nSession: visitor\r\nContent-Length: %d\r\n\r\n%s", h["cseq"], len(body), body)
					if method == "PLAY" {
						c.Write([]byte{'$', 5, 0, 1, 0, '$', 4, 0, 14, 128, 98, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 10, 40})
					}
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			s, err := Listen(ctx, "rtsp://"+ln.Addr().String()+"/live", "", "")
			if err != nil {
				t.Fatal(err)
			}
			select {
			case a := <-s.Audio():
				decode := g711.ALawDecode
				if codec == "PCMU" {
					decode = g711.ULawDecode
				}
				if len(a) != 2 || a[0] != decode(10) || a[1] != decode(40) {
					t.Fatal(a)
				}
			case <-ctx.Done():
				t.Fatal("no audio")
			}
			s.Close()
			if e := <-done; e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestVisitorRequiresSupportedMono(t *testing.T) {
	for _, line := range []string{"PCMU/8000/2", "MPEG4-GENERIC/16000", "PCMA/80000"} {
		if _, e := selectTrack("m=audio 0 RTP/AVP 98\r\na=rtpmap:98 "+line+"\r\na=control:visitor\r\n", true); e == nil {
			t.Fatal(line)
		}
	}
}
