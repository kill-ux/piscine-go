package piscine

func ListPushFront(l *List, data interface{}) {
	newA := &NodeL{Data: data}
	if l.Tail == nil {
		l.Tail = newA
	} else {
		newA.Next = l.Head
	}
	l.Head = newA
}
