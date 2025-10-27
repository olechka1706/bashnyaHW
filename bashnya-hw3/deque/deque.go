package deque

type Deque struct {
	data  []int
	cap   int
	count int
	head  int
	tail  int
}

func NewDeque(n int) *Deque {
	return &Deque{
		data:  make([]int, n),
		cap:   n,
		count: 0,
		head:  0,
		tail:  0,
	}
}

func (d *Deque) PushFront(elem int) {
	if d.count != d.cap {
		d.head = (d.head - 1 + d.cap) % d.cap
		d.data[d.head] = elem
		d.count++
	}
}

func (d *Deque) PushBack(elem int) {
	if d.count != d.cap {
		d.data[d.tail] = elem
		d.tail = (d.tail + 1) % d.cap
		d.count++
	}
}

func (d *Deque) PopFront() (int, bool) {
	if d.count != 0 {
		elem := d.data[d.head]
		d.head = (d.head + 1) % d.cap
		d.count--
		return elem, true
	}
	return 0, false

}

func (d *Deque) PopBack() (int, bool) {
	if d.count != 0 {
		d.tail = (d.tail - 1 + d.cap) % d.cap
		d.count--
		return d.data[d.tail], true
	}
	return 0, false
}

func (d *Deque) IsEmpty() bool {
	return d.count == 0
}

func (d *Deque) Size() int {
	return d.count
}

func (d *Deque) Clear() {
	d.data = make([]int, d.cap)
	d.count = 0
	d.head = 0
	d.tail = 0
}

