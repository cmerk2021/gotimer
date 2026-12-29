// Package audio generates and plays a programmatic beep via oto.
package audio

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

const sampleRate = 44100

var (
	once    sync.Once
	ctx     *oto.Context
	initErr error
	mu      sync.Mutex // serialize playback
)

// GenerateBeep returns mono 16-bit LE PCM: 3 x (0.4s 880Hz tone + 0.2s silence).
func GenerateBeep() []byte {
	var buf bytes.Buffer
	tone := int(0.4 * sampleRate)
	gap := int(0.2 * sampleRate)
	fade := sampleRate / 100 // 10ms fade to avoid clicks
	for r := 0; r < 3; r++ {
		for i := 0; i < tone; i++ {
			amp := 0.5
			if i < fade {
				amp *= float64(i) / float64(fade)
			} else if tone-i < fade {
				amp *= float64(tone-i) / float64(fade)
			}
			v := int16(amp * math.MaxInt16 * math.Sin(2*math.Pi*880*float64(i)/sampleRate))
			binary.Write(&buf, binary.LittleEndian, v)
		}
		buf.Write(make([]byte, gap*2))
	}
	return buf.Bytes()
}

// Beep plays the beep asynchronously. Failures are logged, never fatal.
func Beep() {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("audio: panic: %v", r)
			}
		}()
		once.Do(func() {
			var ready chan struct{}
			ctx, ready, initErr = oto.NewContext(&oto.NewContextOptions{
				SampleRate: sampleRate, ChannelCount: 1, Format: oto.FormatSignedInt16LE,
			})
			if initErr == nil {
				<-ready
			}
		})
		if initErr != nil {
			log.Printf("audio: init failed: %v", initErr)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		p := ctx.NewPlayer(bytes.NewReader(GenerateBeep()))
		p.Play()
		for p.IsPlaying() {
			time.Sleep(50 * time.Millisecond)
		}
		p.Close()
	}()
}
