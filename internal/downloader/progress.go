package downloader

import (
	"context"
	"math"
	"time"
)

const (
	sampleEvery = 300 * time.Millisecond // shortest interval a speed is taken over
	smoothing   = time.Second            // time constant of the moving average
	stallAfter  = 2 * time.Second        // without data for this long, the speed is 0
)

// speedMeter is an exponential moving average of a transfer's speed.
type speedMeter struct {
	at    time.Time // end of the last sample
	bytes int64     // transferred by then
	rate  float64   // bytes per second
}

// add records that done bytes had been transferred at now.
func (m *speedMeter) add(now time.Time, done int64) {
	if m.at.IsZero() {
		m.at, m.bytes = now, done
		return
	}
	elapsed := now.Sub(m.at) // monotonic for times from time.Now
	if elapsed < sampleEvery {
		return
	}
	sample := float64(done-m.bytes) / elapsed.Seconds()
	if m.rate == 0 {
		m.rate = sample
	} else {
		// Weighted by time, so uneven intervals average correctly.
		m.rate += (1 - math.Exp(-elapsed.Seconds()/smoothing.Seconds())) * (sample - m.rate)
	}
	m.at, m.bytes = now, done
}

func (m *speedMeter) bps(now time.Time) int64 {
	if now.Sub(m.at) > stallAfter {
		return 0
	}
	return int64(m.rate)
}

// activeJob is the state of the job being processed; currentMu guards it.
type activeJob struct {
	id                   string
	stop                 context.CancelFunc
	cancelled, finishing bool
	done, total          int64 // bytes; total is 0 if unknown
	meter                speedMeter
}

// Live is what is known of a running download beyond its database row.
type Live struct {
	BytesDownloaded int64
	TotalBytes      int64 // 0 if unknown
	SpeedBPS        int64 // bytes per second; 0 unless transferring
	Finishing       bool  // downloaded and being added to the library
}

// Live returns the running state of the download; false if it is not running.
func (w *Worker) Live(id string) (Live, bool) {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	job := w.current
	if job == nil || job.id != id || job.cancelled {
		return Live{}, false
	}
	live := Live{BytesDownloaded: job.done, TotalBytes: job.total, Finishing: job.finishing}
	if !job.finishing {
		live.SpeedBPS = job.meter.bps(time.Now())
	}
	return live, true
}

// transferred records the progress of the running job.
func (w *Worker) transferred(done, total int64) {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	if job := w.current; job != nil {
		job.done, job.total = done, max(total, 0)
		job.meter.add(time.Now(), done)
	}
}
