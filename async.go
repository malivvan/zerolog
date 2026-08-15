package zero

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/malivvan/zero/internal/diode"
)

var bufPool = &sync.Pool{
	New: func() interface{} {
		return make([]byte, 0, 500)
	},
}

// AsyncAlerter is called when the diode drops messages because the
// underlying writer cannot keep up.
type AsyncAlerter func(missed int)

type diodeFetcher interface {
	diode.Diode
	Next() diode.GenericDataType
}

// AsyncWriter is an io.Writer wrapper that uses a diode to make Write
// lock-free, non-blocking and thread safe.
type AsyncWriter struct {
	w    io.Writer
	d    diodeFetcher
	c    context.CancelFunc
	done chan struct{}
}

// NewAsyncWriter creates a writer wrapping w with a many-to-one diode in order
// to never block log producers and drop events if the writer can't keep up
// with the flow of data.
//
// Use an AsyncWriter when
//
//	wr := zero.NewAsyncWriter(w, 1000, 0, func(missed int) {
//	    log.Printf("Dropped %d messages", missed)
//	})
//	log := zero.New(wr)
//
// If pollInterval is greater than 0, a poller is used otherwise a waiter is
// used.
//
// A size of zero or less is treated as 1.
//
// See code.cloudfoundry.org/go-diodes for more info on diode.
func NewAsyncWriter(w io.Writer, size int, pollInterval time.Duration, f AsyncAlerter) AsyncWriter {
	if size <= 0 {
		size = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	dw := AsyncWriter{
		w:    w,
		c:    cancel,
		done: make(chan struct{}),
	}
	if f == nil {
		f = func(int) {}
	}
	d := diode.NewManyToOne(size, diode.AlertFunc(f))
	if pollInterval > 0 {
		dw.d = diode.NewPoller(d,
			diode.WithPollingInterval(pollInterval),
			diode.WithPollingContext(ctx))
	} else {
		dw.d = diode.NewWaiter(d,
			diode.WithWaiterContext(ctx))
	}
	go dw.poll()
	return dw
}

// Write implements io.Writer.
func (dw AsyncWriter) Write(p []byte) (n int, err error) {
	// p is pooled in zero so we can't hold it passed this call, hence the
	// copy.
	p = append(bufPool.Get().([]byte), p...)
	dw.d.Set(diode.GenericDataType(&p))
	return len(p), nil
}

// Close releases the diode poller and call Close on the wrapped writer if
// io.Closer is implemented.
func (dw AsyncWriter) Close() error {
	dw.c()
	<-dw.done
	if w, ok := dw.w.(io.Closer); ok {
		return w.Close()
	}
	return nil
}

func (dw AsyncWriter) poll() {
	defer close(dw.done)
	for {
		d := dw.d.Next()
		if d == nil {
			return
		}
		p := *(*[]byte)(d)
		dw.w.Write(p)

		// Proper usage of a sync.Pool requires each entry to have approximately
		// the same memory cost. To obtain this property when the stored type
		// contains a variably-sized buffer, we add a hard limit on the maximum buffer
		// to place back in the pool.
		//
		// See https://golang.org/issue/23199
		const maxSize = 1 << 16 // 64KiB
		if cap(p) <= maxSize {
			bufPool.Put(p[:0])
		}
	}
}
