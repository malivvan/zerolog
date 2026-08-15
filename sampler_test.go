package zero

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var samplers = []struct {
	name    string
	sampler func() Sampler
	total   int
	wantMin int
	wantMax int
}{
	{
		"BasicSampler_1",
		func() Sampler {
			return &BasicSampler{N: 1}
		},
		100, 100, 100,
	},
	{
		"BasicSampler_5",
		func() Sampler {
			return &BasicSampler{N: 5}
		},
		100, 20, 20,
	},
	{
		"BasicSampler_0",
		func() Sampler {
			return &BasicSampler{N: 0}
		},
		100, 0, 0,
	},
	{
		"RandomSampler",
		func() Sampler {
			return RandomSampler(5)
		},
		100, 10, 30,
	},
	{
		"RandomSampler_0",
		func() Sampler {
			return RandomSampler(0)
		},
		100, 0, 0,
	},
	{
		"BurstSampler",
		func() Sampler {
			return &BurstSampler{Burst: 20, Period: time.Second}
		},
		100, 20, 20,
	},
	{
		"BurstSampler_0",
		func() Sampler {
			return &BurstSampler{Burst: 0, Period: time.Second}
		},
		100, 0, 0,
	},
	{
		"BurstSamplerNext",
		func() Sampler {
			return &BurstSampler{Burst: 20, Period: time.Second, NextSampler: &BasicSampler{N: 5}}
		},
		120, 40, 40,
	},
}

func TestSamplers(t *testing.T) {
	for i := range samplers {
		s := samplers[i]
		t.Run(s.name, func(t *testing.T) {
			sampler := s.sampler()
			got := 0
			for t := s.total; t > 0; t-- {
				if sampler.Sample(0) {
					got++
				}
			}
			if got < s.wantMin || got > s.wantMax {
				t.Errorf("%s.Sample(0) == true %d on %d, want [%d, %d]", s.name, got, s.total, s.wantMin, s.wantMax)
			}
		})
	}
}

func BenchmarkSamplers(b *testing.B) {
	for i := range samplers {
		s := samplers[i]
		b.Run(s.name, func(b *testing.B) {
			sampler := s.sampler()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					sampler.Sample(0)
				}
			})
		})
	}
}

func TestBurst(t *testing.T) {
	sampler := &BurstSampler{Burst: 1, Period: time.Second}

	t0 := time.Now()
	now := t0
	mockedTime := func() time.Time {
		return now
	}

	TimestampFunc = mockedTime
	defer func() { TimestampFunc = time.Now }()

	scenario := []struct {
		tm   time.Time
		want bool
	}{
		{t0, true},
		{t0.Add(time.Second - time.Nanosecond), false},
		{t0.Add(time.Second), true},
		{t0.Add(time.Second + time.Nanosecond), false},
	}

	for i, step := range scenario {
		now = step.tm
		got := sampler.Sample(NoLevel)
		if got != step.want {
			t.Errorf("step %d (t=%s): expect %t got %t", i, step.tm, step.want, got)
		}
	}
}

func TestLevelSampler(t *testing.T) {
	// Create mock samplers that return true for specific levels
	traceSampler := &BasicSampler{N: 1} // Always sample
	debugSampler := &BasicSampler{N: 0} // Never sample
	infoSampler := &BasicSampler{N: 1}  // Always sample
	warnSampler := &BasicSampler{N: 0}  // Never sample
	errorSampler := &BasicSampler{N: 1} // Always sample

	sampler := LevelSampler{
		TraceSampler: traceSampler,
		DebugSampler: debugSampler,
		InfoSampler:  infoSampler,
		WarnSampler:  warnSampler,
		ErrorSampler: errorSampler,
	}

	// Test each level
	if !sampler.Sample(TraceLevel) {
		t.Error("TraceLevel should be sampled")
	}
	if sampler.Sample(DebugLevel) {
		t.Error("DebugLevel should not be sampled")
	}
	if !sampler.Sample(InfoLevel) {
		t.Error("InfoLevel should be sampled")
	}
	if sampler.Sample(WarnLevel) {
		t.Error("WarnLevel should not be sampled")
	}
	if !sampler.Sample(ErrorLevel) {
		t.Error("ErrorLevel should be sampled")
	}

	// Test levels not covered by the LevelSampler sampler (FatalLevel, PanicLevel, NoLevel) - should return true
	if !sampler.Sample(FatalLevel) {
		t.Error("FatalLevel should return true when no sampler is set")
	}
	if !sampler.Sample(PanicLevel) {
		t.Error("PanicLevel should return true when no sampler is set")
	}
	if !sampler.Sample(NoLevel) {
		t.Error("NoLevel should return true when no sampler is set")
	}
}

func TestBurstSamplerConcurrentReset(t *testing.T) {
	ts := time.Now()
	TimestampFunc = func() time.Time { return ts }
	defer func() { TimestampFunc = time.Now }()

	// Release all goroutines at once so they race to reset the burst
	// window; all but one lose the CAS, exercising the lost-race branch
	// of BurstSampler.inc.
	s := &BurstSampler{Burst: 1000, Period: time.Second}
	const n = 32
	for round := 0; round < 3; round++ {
		atomic.StoreInt64(&s.resetAt, 0)
		atomic.StoreUint32(&s.counter, 0)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if !s.Sample(NoLevel) {
					t.Error("event within burst should be accepted")
				}
			}()
		}
		close(start)
		wg.Wait()
		// The counter is approximate under concurrent resets: goroutines
		// that lose the reset race may clobber it, so only assert it
		// stayed within bounds. The point of the test is to exercise the
		// lost-CAS branch of BurstSampler.inc.
		if c := atomic.LoadUint32(&s.counter); c < 1 || c > n {
			t.Errorf("round %d: counter = %d, want 1 <= c <= %d", round, c, n)
		}
	}
}
