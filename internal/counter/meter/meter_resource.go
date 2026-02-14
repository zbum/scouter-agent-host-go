package meter

import (
	"sync"
	"time"
)

const bucketCount = 301

type MeterResource struct {
	mu      sync.Mutex
	buckets [bucketCount]float64
	counts  [bucketCount]int
	current int
	lastSec int64
}

func NewMeterResource() *MeterResource {
	return &MeterResource{
		lastSec: time.Now().Unix(),
	}
}

func (m *MeterResource) Add(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shift()
	m.buckets[m.current] += value
	m.counts[m.current]++
}

func (m *MeterResource) GetAvg(periodSec int) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shift()

	if periodSec <= 0 || periodSec >= bucketCount {
		periodSec = bucketCount - 1
	}

	sum := 0.0
	cnt := 0
	for i := 0; i < periodSec; i++ {
		idx := (m.current - i + bucketCount) % bucketCount
		sum += m.buckets[idx]
		cnt += m.counts[idx]
	}
	if cnt == 0 {
		return 0
	}
	return sum / float64(cnt)
}

func (m *MeterResource) GetSum(periodSec int) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shift()

	if periodSec <= 0 || periodSec >= bucketCount {
		periodSec = bucketCount - 1
	}

	sum := 0.0
	for i := 0; i < periodSec; i++ {
		idx := (m.current - i + bucketCount) % bucketCount
		sum += m.buckets[idx]
	}
	return sum
}

func (m *MeterResource) shift() {
	now := time.Now().Unix()
	gap := int(now - m.lastSec)
	if gap <= 0 {
		return
	}
	if gap > bucketCount {
		gap = bucketCount
	}
	for i := 0; i < gap; i++ {
		m.current = (m.current + 1) % bucketCount
		m.buckets[m.current] = 0
		m.counts[m.current] = 0
	}
	m.lastSec = now
}
