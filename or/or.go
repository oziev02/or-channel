// Package or provides functionality to combine multiple done channels into one.
// The returned channel closes as soon as any of the input channels closes.
package or

// Or combines one or more done channels into a single channel.
// The returned channel will close as soon as any of the input channels closes.
// If no channels are provided, returns nil.
// If a single channel is provided, returns that channel.
//
// Example:
//
//	sig := func(after time.Duration) <-chan interface{} {
//		c := make(chan interface{})
//		go func() {
//			defer close(c)
//			time.Sleep(after)
//		}()
//		return c
//	}
//
//	<-Or(
//		sig(2*time.Hour),
//		sig(5*time.Minute),
//		sig(1*time.Second),
//	)
func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	case 2:
		return orTwo(channels[0], channels[1])
	default:
		// Recursively combine channels pairwise
		return orTwo(channels[0], Or(channels[1:]...))
	}
}

// orTwo combines two channels into one.
// The returned channel closes when either of the input channels closes.
func orTwo(ch1, ch2 <-chan interface{}) <-chan interface{} {
	orDone := make(chan interface{})

	go func() {
		defer close(orDone)
		select {
		case <-ch1:
		case <-ch2:
		}
	}()

	return orDone
}
