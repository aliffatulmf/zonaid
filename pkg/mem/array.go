package mem

type BufferArray[T any] struct {
	items  []T
	cursor int
}

func (b *BufferArray[T]) IsFull() bool {
	return b.cursor >= len(b.items)
}

func (b *BufferArray[T]) PushUnchecked(item T) {
	b.items[b.cursor] = item
	b.cursor++
}

func (b *BufferArray[T]) Push(item T) bool {
	if b.IsFull() {
		return false
	}
	b.PushUnchecked(item)
	return true
}

func (b *BufferArray[T]) Get() []T {
	return b.items[:b.cursor]
}

func (b *BufferArray[T]) ResetFast() {
	b.cursor = 0
}

func (b *BufferArray[T]) Reset() {
	for i := 0; i < b.cursor; i++ {
		var zero T
		b.items[i] = zero
	}
	b.ResetFast()
}

func NewBufferArray[T any](capacity int) *BufferArray[T] {
	return &BufferArray[T]{items: make([]T, capacity)}
}
