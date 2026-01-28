package or_test

import (
	"fmt"
	"time"

	"github.com/oziev02/or-channel/or"
)

// ExampleOr demonstrates how to use the Or function to combine multiple
// done channels. The function returns a channel that closes as soon as
// any of the input channels closes.
func ExampleOr() {
	// sig creates a channel that closes after the specified duration
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-or.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)
	fmt.Printf("done after %v", time.Since(start))
	// The output will show approximately 1 second, as the shortest channel closes first
}

// ExampleOr_singleChannel demonstrates that Or works with a single channel.
func ExampleOr_singleChannel() {
	ch := make(chan interface{})
	go func() {
		time.Sleep(100 * time.Millisecond)
		close(ch)
	}()

	<-or.Or(ch)
	fmt.Println("Channel closed")
	// Output: Channel closed
}

// ExampleOr_twoChannels demonstrates combining two channels.
func ExampleOr_twoChannels() {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})

	go func() {
		time.Sleep(200 * time.Millisecond)
		close(ch1)
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		close(ch2)
	}()

	<-or.Or(ch1, ch2)
	fmt.Println("One of the channels closed")
	// Output: One of the channels closed
}
