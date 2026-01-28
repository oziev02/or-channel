package or

import (
	"testing"
	"time"
)

// sig creates a channel that closes after the specified duration.
func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func TestOr_NoChannels(t *testing.T) {
	result := Or()
	if result != nil {
		t.Error("Or() with no channels should return nil")
	}
}

func TestOr_SingleChannel(t *testing.T) {
	ch := make(chan interface{})
	result := Or(ch)
	if result != ch {
		t.Error("Or() with single channel should return that channel")
	}
	close(ch)
}

func TestOr_TwoChannels(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})

	result := Or(ch1, ch2)

	// Close the first channel
	close(ch1)

	// The result channel should close immediately
	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close when first channel closes")
	}
}

func TestOr_MultipleChannels_FirstCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	result := Or(ch1, ch2, ch3)

	// Close the first channel
	close(ch1)

	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close when first channel closes")
	}
}

func TestOr_MultipleChannels_MiddleCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	result := Or(ch1, ch2, ch3)

	// Close the middle channel
	close(ch2)

	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close when middle channel closes")
	}
}

func TestOr_MultipleChannels_LastCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	result := Or(ch1, ch2, ch3)

	// Close the last channel
	close(ch3)

	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close when last channel closes")
	}
}

func TestOr_WithTimeBasedChannels(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)

	elapsed := time.Since(start)

	// Should complete in approximately 1 second (the shortest duration)
	// Allow some margin for test execution time
	if elapsed < 900*time.Millisecond || elapsed > 2*time.Second {
		t.Errorf("Expected completion in ~1 second, got %v", elapsed)
	}
}

func TestOr_ManyChannels(t *testing.T) {
	// Use bidirectional channels so we can close them
	bidirectionalChannels := make([]chan interface{}, 100)
	for i := range bidirectionalChannels {
		bidirectionalChannels[i] = make(chan interface{})
	}

	// Convert to receive-only for Or function
	channels := make([]<-chan interface{}, 100)
	for i := range channels {
		channels[i] = bidirectionalChannels[i]
	}

	result := Or(channels...)

	// Close channel at index 50
	close(bidirectionalChannels[50])

	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close when any channel closes")
	}
}

func TestOr_AlreadyClosedChannels(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	close(ch1)
	close(ch2)

	result := Or(ch1, ch2)

	// Should close immediately since both are already closed
	select {
	case <-result:
		// Expected: channel closed
	case <-time.After(100 * time.Millisecond):
		t.Error("Result channel should close immediately for already closed channels")
	}
}

func BenchmarkOr_TwoChannels(b *testing.B) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := Or(ch1, ch2)
		close(ch1)
		<-result
		ch1 = make(chan interface{})
	}
}

func BenchmarkOr_ManyChannels(b *testing.B) {
	// Use bidirectional channels so we can close them
	bidirectionalChannels := make([]chan interface{}, 10)
	for i := range bidirectionalChannels {
		bidirectionalChannels[i] = make(chan interface{})
	}

	// Convert to receive-only for Or function
	channels := make([]<-chan interface{}, 10)
	for i := range channels {
		channels[i] = bidirectionalChannels[i]
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := Or(channels...)
		close(bidirectionalChannels[5])
		<-result
		bidirectionalChannels[5] = make(chan interface{})
		channels[5] = bidirectionalChannels[5]
	}
}
