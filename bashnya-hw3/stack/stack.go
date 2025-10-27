package stack

type Stack struct {
	data []int
}

func NewStack() *Stack {
	return &Stack{
		data: make([]int, 0),
	}
}

func (s *Stack) Pop() (int, bool) {
	if !s.IsEmpty() {
		elem := s.data[len(s.data)-1]
		s.data = s.data[:len(s.data)-1]
		return elem, true
	}
	return 0, false
}

func (s *Stack) IsEmpty() bool {
	return len(s.data) == 0
}

func (s *Stack) Push(elem int) {
	s.data = append(s.data, elem)
}

func (s *Stack) Size() int {
	return len(s.data)
}

func (s *Stack) Clear() {
	s.data = make([]int, 0)
}

