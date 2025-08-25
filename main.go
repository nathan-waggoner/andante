package main

import (
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/wav"
	"log/slog"
	"os"
	"time"
)

type Channel struct {
	position int
	buffer   *beep.Buffer
	sequence []bool
}

const BPM = 80
const SAMPLE_RATE beep.SampleRate = 48000

func main() {

	slog.Info("andante started", "BPM", BPM, "SAMPLE_RATE", SAMPLE_RATE)

	beatTicker := time.NewTicker(time.Minute / (4 * BPM))

	var snareSequence [16]bool
	var kickSequence [16]bool
	var hhSequence [16]bool

	for i := range 16 {
		snareSequence[i] = i%8 == 0
		kickSequence[i] = i%8 == 0
		hhSequence[i] = true
	}
	defer beatTicker.Stop() // Ensure the ticker is stopped when main exits
	channels := []*Channel{
		createChannel("samples/Snare.wav", snareSequence[:]),
		createChannel("samples/Kick.wav", kickSequence[:]),
		createChannel("samples/HighHat2.wav", hhSequence[:]),
	}
	speaker.Init(SAMPLE_RATE, SAMPLE_RATE.N(time.Minute/(4*BPM)))
	// Run the callback in a goroutine
	go func() {
		for range beatTicker.C { // Receive from the ticker channel
			handleTick(beatTicker, channels)
		}
	}()

	select {} // Block indefinitely
}

func createChannel(path string, sequence []bool) *Channel {
	buffer := loadSample(path)
	channel := Channel{
		buffer:   buffer,
		sequence: sequence,
	}
	return &channel
}

func handleTick(ticker *time.Ticker, channels []*Channel) {

	// play channels for this tick
	speaker.Play(
		Map(
			Filter(channels,
				func(c *Channel) bool { return c.sequence[c.position] },
			),
			func(c *Channel) beep.Streamer { return c.buffer.Streamer(0, c.buffer.Len()) },
		)...,
	)

	// update channel position
	for _, channel := range channels {
		channel.position++
		if channel.position >= len(channel.sequence) {
			// ticker.Stop()
			channel.position = 0
		}
	}
}

func loadSample(path string) *beep.Buffer {
	f, err := os.Open(path)
	if err != nil {
		slog.Error(err.Error())
	}
	streamer, format, err := wav.Decode(f)

	if err != nil {
		slog.Error(err.Error())
	}

	resampled := beep.Resample(3, format.SampleRate, SAMPLE_RATE, streamer)
	format.SampleRate = SAMPLE_RATE

	buffer := beep.NewBuffer(format)
	buffer.Append(resampled)
	streamer.Close()

	return buffer
}
