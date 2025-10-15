package mem

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBufferArray(t *testing.T) {
	tests := []struct {
		name       string
		capacity   int
		wantNil    bool
		wantErr    bool
		wantLen    int
		wantCursor int
	}{
		{
			name:       "positive capacity",
			capacity:   10,
			wantNil:    false,
			wantErr:    false,
			wantLen:    10,
			wantCursor: 0,
		},
		{
			name:       "zero capacity",
			capacity:   0,
			wantNil:    false,
			wantErr:    false,
			wantLen:    0,
			wantCursor: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := NewBufferArray[string](tt.capacity)

			assert.NotNil(t, buffer)
			assert.Len(t, buffer.items, tt.wantLen)
			assert.Equal(t, tt.wantCursor, buffer.cursor)
		})
	}
}

func TestBufferArray_Push(t *testing.T) {
	tests := []struct {
		name           string
		capacity       int
		itemsToAdd     []int
		expectedCursor int
	}{
		{
			name:           "add within capacity",
			capacity:       3,
			itemsToAdd:     []int{1, 2, 3},
			expectedCursor: 3,
		},
		{
			name:           "add beyond capacity",
			capacity:       2,
			itemsToAdd:     []int{1, 2, 3, 4},
			expectedCursor: 2,
		},
		{
			name:           "zero capacity",
			capacity:       0,
			itemsToAdd:     []int{1},
			expectedCursor: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := NewBufferArray[int](tt.capacity)
			assert.NotNil(t, buffer)

			for _, item := range tt.itemsToAdd {
				buffer.Push(item)
			}

			assert.Equal(t, tt.expectedCursor, buffer.cursor)
		})
	}
}

func TestBufferArray_Get(t *testing.T) {
	tests := []struct {
		name          string
		capacity      int
		itemsToAdd    []int
		expectedItems []int
	}{
		{
			name:          "get added items",
			capacity:      5,
			itemsToAdd:    []int{10, 20, 30},
			expectedItems: []int{10, 20, 30},
		},
		{
			name:          "get empty buffer",
			capacity:      3,
			itemsToAdd:    []int{},
			expectedItems: []int{},
		},
		{
			name:          "get after adding beyond capacity",
			capacity:      2,
			itemsToAdd:    []int{1, 2, 3},
			expectedItems: []int{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := NewBufferArray[int](tt.capacity)
			assert.NotNil(t, buffer)

			for _, item := range tt.itemsToAdd {
				buffer.Push(item)
			}

			items := buffer.Get()
			assert.Equal(t, tt.expectedItems, items)
			assert.Len(t, items, len(tt.expectedItems))
		})
	}
}

func TestBufferArray_Reset(t *testing.T) {
	tests := []struct {
		name          string
		capacity      int
		itemsToAdd    []int
		resetThenAdd  []int
		expectedItems []int
	}{
		{
			name:          "reset after adding",
			capacity:      4,
			itemsToAdd:    []int{1, 2, 3},
			resetThenAdd:  []int{100},
			expectedItems: []int{100},
		},
		{
			name:          "reset empty buffer",
			capacity:      2,
			itemsToAdd:    []int{},
			resetThenAdd:  []int{5, 6},
			expectedItems: []int{5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := NewBufferArray[int](tt.capacity)
			assert.NotNil(t, buffer)

			for _, item := range tt.itemsToAdd {
				buffer.Push(item)
			}

			buffer.ResetFast()

			assert.Equal(t, 0, buffer.cursor)

			for _, item := range tt.resetThenAdd {
				buffer.Push(item)
			}

			items := buffer.Get()
			assert.Equal(t, tt.expectedItems, items)
		})
	}
}

func BenchmarkNewBufferArray_SmallCapacity(b *testing.B) {
	capacity := 10
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer := NewBufferArray[int](capacity)
		_ = buffer
	}
}

func BenchmarkNewBufferArray_LargeCapacity(b *testing.B) {
	capacity := 1000
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer := NewBufferArray[int](capacity)
		_ = buffer
	}
}

func BenchmarkBufferArray_Push_SmallCapacity(b *testing.B) {
	buffer := NewBufferArray[int](10)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.Push(i)
		if buffer.cursor >= 10 {
			buffer.ResetFast()
		}
	}
}

func BenchmarkBufferArray_Push_LargeCapacity(b *testing.B) {
	buffer := NewBufferArray[int](1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.Push(i)
		if buffer.cursor >= 1000 {
			buffer.ResetFast()
		}
	}
}

func BenchmarkBufferArray_Get_SmallBuffer(b *testing.B) {
	buffer := NewBufferArray[int](10)
	for i := 0; i < 10; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buffer.Get()
	}
}

func BenchmarkBufferArray_Get_LargeBuffer(b *testing.B) {
	buffer := NewBufferArray[int](1000)
	for i := 0; i < 1000; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buffer.Get()
	}
}

func BenchmarkBufferArray_ResetFast_SmallBuffer(b *testing.B) {
	buffer := NewBufferArray[int](10)
	for i := 0; i < 10; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.ResetFast()
		for j := 0; j < 10; j++ {
			buffer.Push(j)
		}
	}
}

func BenchmarkBufferArray_ResetFast_LargeBuffer(b *testing.B) {
	buffer := NewBufferArray[int](1000)
	for i := 0; i < 1000; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.ResetFast()
		for j := 0; j < 1000; j++ {
			buffer.Push(j)
		}
	}
}

func BenchmarkBufferArray_Reset_SmallBuffer(b *testing.B) {
	buffer := NewBufferArray[int](10)
	for i := 0; i < 10; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.Reset()
		for j := 0; j < 10; j++ {
			buffer.Push(j)
		}
	}
}

func BenchmarkBufferArray_Reset_LargeBuffer(b *testing.B) {
	buffer := NewBufferArray[int](1000)
	for i := 0; i < 1000; i++ {
		buffer.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buffer.Reset()
		for j := 0; j < 1000; j++ {
			buffer.Push(j)
		}
	}
}
